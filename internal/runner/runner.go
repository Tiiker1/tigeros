// Package runner starts and stops apps as direct OS child processes.
// It uses only the Go standard library and never invokes a shell on user input.
package runner

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"
)

const (
	maxLogBytes     = 64 * 1024
	stopGracePeriod = 5 * time.Second
)

var ErrAlreadyRunning = errors.New("app is already running")

type Spec struct {
	Command []string
	WorkDir string
	Env     map[string]string
}

type Status struct {
	Running   bool
	ExitCode  int
	ExitError string
}

type procState struct {
	cmd      *exec.Cmd
	buf      *ringBuffer
	done     chan struct{}
	running  bool
	stopping bool
	exitCode int
	exitErr  error
}

type Runner struct {
	mu     sync.Mutex
	procs  map[string]*procState
	onExit func(id string, exitCode int)
}

// New creates a process runner. onExit is called outside runner locks when a
// started process exits on its own. A nil callback is allowed.
func New(onExit func(id string, exitCode int)) *Runner {
	return &Runner{
		procs:  make(map[string]*procState),
		onExit: onExit,
	}
}

func (r *Runner) Start(id string, spec Spec) error {
	if len(spec.Command) == 0 || strings.TrimSpace(spec.Command[0]) == "" {
		return errors.New("command is required")
	}

	exe, err := exec.LookPath(spec.Command[0])
	if err != nil {
		return fmt.Errorf("executable %q not found: %w", spec.Command[0], err)
	}

	// Do not tie process lifetime to an HTTP request context.
	// The process runs until Stop is called or it exits on its own.
	cmd := exec.Command(exe, spec.Command[1:]...)
	if spec.WorkDir != "" {
		cmd.Dir = spec.WorkDir
	}
	cmd.Env = buildEnv(spec.Env)

	buf := &ringBuffer{limit: maxLogBytes}
	cmd.Stdout = buf
	cmd.Stderr = buf

	r.mu.Lock()
	if prev, ok := r.procs[id]; ok && prev.running {
		r.mu.Unlock()
		return ErrAlreadyRunning
	}
	if err := cmd.Start(); err != nil {
		r.mu.Unlock()
		return fmt.Errorf("start process: %w", err)
	}
	st := &procState{
		cmd:     cmd,
		buf:     buf,
		done:    make(chan struct{}),
		running: true,
	}
	r.procs[id] = st
	r.mu.Unlock()

	go func() {
		waitErr := cmd.Wait()
		exitCode := 0
		if waitErr != nil {
			exitCode = -1
			var ee *exec.ExitError
			if errors.As(waitErr, &ee) {
				exitCode = ee.ExitCode()
			}
		}

		r.mu.Lock()
		st.running = false
		st.exitCode = exitCode
		st.exitErr = waitErr
		intentional := st.stopping
		close(st.done)
		cb := r.onExit
		// Only report exit if this was not an explicit Stop call and this
		// state was not replaced by a newer start.
		isCurrent := r.procs[id] == st
		r.mu.Unlock()

		if cb != nil && isCurrent && !intentional {
			cb(id, exitCode)
		}
	}()

	return nil
}

// Stop asks a running process to exit and kills it after a grace period.
// It is safe to call Stop on an app that is not running.
func (r *Runner) Stop(id string) error {
	r.mu.Lock()
	st, ok := r.procs[id]
	if !ok || !st.running {
		r.mu.Unlock()
		return nil
	}
	st.stopping = true
	done := st.done
	p := st.cmd.Process
	r.mu.Unlock()

	_ = terminate(p)
	select {
	case <-done:
		return nil
	case <-time.After(stopGracePeriod):
		_ = p.Kill()
		<-done
		return nil
	}
}

// SetOnExit sets the exit callback. Call it before starting processes.
func (r *Runner) SetOnExit(cb func(id string, exitCode int)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.onExit = cb
}

func (r *Runner) Status(id string) Status {
	r.mu.Lock()
	defer r.mu.Unlock()
	st, ok := r.procs[id]
	if !ok {
		return Status{}
	}
	return Status{
		Running:  st.running,
		ExitCode: st.exitCode,
	}
}

func (r *Runner) Logs(id string) string {
	r.mu.Lock()
	st, ok := r.procs[id]
	r.mu.Unlock()
	if !ok {
		return ""
	}
	return st.buf.String()
}

func (r *Runner) StopAll() {
	r.mu.Lock()
	ids := make([]string, 0, len(r.procs))
	for id, st := range r.procs {
		if st.running {
			ids = append(ids, id)
		}
	}
	r.mu.Unlock()

	var wg sync.WaitGroup
	for _, id := range ids {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			_ = r.Stop(id)
		}(id)
	}
	wg.Wait()
}

// buildEnv passes a small allowlist of host environment variables plus the
// app's configured env. Host secrets (tokens, credentials in env) are not leaked
// into child processes.
func buildEnv(appEnv map[string]string) []string {
	allowed := []string{"PATH", "HOME", "USER", "LANG", "TZ"}
	if runtime.GOOS == "windows" {
		allowed = append(allowed, "SystemRoot", "SystemDrive", "TEMP", "TMP", "USERPROFILE", "COMSPEC", "PATHEXT")
	} else {
		allowed = append(allowed, "TMPDIR")
	}

	merged := map[string]string{}
	for _, k := range allowed {
		if v, ok := os.LookupEnv(k); ok {
			merged[k] = v
		}
	}
	for k, v := range appEnv {
		merged[k] = v
	}

	out := make([]string, 0, len(merged))
	for k, v := range merged {
		out = append(out, k+"="+v)
	}
	return out
}

type ringBuffer struct {
	mu    sync.Mutex
	buf   []byte
	limit int
}

func (b *ringBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.buf = append(b.buf, p...)
	if len(b.buf) > b.limit {
		trimmed := make([]byte, b.limit)
		copy(trimmed, b.buf[len(b.buf)-b.limit:])
		b.buf = trimmed
	}
	return len(p), nil
}

func (b *ringBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return string(b.buf)
}
