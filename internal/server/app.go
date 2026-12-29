package server

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
)

// appEntry is stored on disk and kept in memory.
// Internal process handles are json:"-" so they are never written to apps.json.
type appEntry struct {
	ID      string            `json:"id"`
	Name    string            `json:"name"`
	Runtime string            `json:"runtime"`
	Dir     string            `json:"dir"`
	Entry   string            `json:"entry"`
	Env     map[string]string `json:"env,omitempty"`

	logs *logBuffer    `json:"-"`
	done chan struct{} `json:"-"`
	cmd  *exec.Cmd     `json:"-"`
}

// appView is what the dashboard/API receives. Env values (tokens) are never included.
type appView struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Runtime string `json:"runtime"`
	Dir     string `json:"dir"`
	Entry   string `json:"entry"`
	Running bool   `json:"running"`
}

func (e *appEntry) view() appView {
	return appView{
		ID:      e.ID,
		Name:    e.Name,
		Runtime: e.Runtime,
		Dir:     e.Dir,
		Entry:   e.Entry,
		Running: e.running(),
	}
}

func (e *appEntry) running() bool {
	if e.done == nil {
		return false
	}
	select {
	case <-e.done:
		return false
	default:
		return true
	}
}

// buildCommand maps an app's runtime to the command we run.
// Adding Python later is a new case here plus allowing "python" in validation.
func (e *appEntry) buildCommand() (*exec.Cmd, error) {
	switch e.Runtime {
	case "node":
		if _, err := exec.LookPath("node"); err != nil {
			return nil, fmt.Errorf("node is not installed or not on PATH")
		}
		cmd := exec.Command("node", e.Entry)
		cmd.Dir = e.Dir
		cmd.Env = childEnv(e.Env)
		return cmd, nil
	default:
		return nil, fmt.Errorf("unsupported runtime %q", e.Runtime)
	}
}

// childEnv passes basic OS environment variables (so node and npm work) plus
// the app's own env, without leaking unrelated host secrets into apps.
func childEnv(extra map[string]string) []string {
	keep := map[string]bool{
		"PATH": true, "HOME": true, "USER": true, "USERNAME": true,
		"LANG": true, "TZ": true, "TMPDIR": true, "SHELL": true,
		"SYSTEMROOT": true, "SYSTEMDRIVE": true, "TEMP": true, "TMP": true,
		"USERPROFILE": true, "APPDATA": true, "LOCALAPPDATA": true, "PROGRAMDATA": true,
		"COMSPEC": true, "PATHEXT": true, "HOMEDRIVE": true, "HOMEPATH": true,
	}

	merged := map[string]string{}
	for _, kv := range os.Environ() {
		if k, v, ok := strings.Cut(kv, "="); ok && keep[strings.ToUpper(k)] {
			merged[k] = v
		}
	}
	for k, v := range extra {
		merged[k] = v
	}

	out := make([]string, 0, len(merged))
	for k, v := range merged {
		out = append(out, k+"="+v)
	}
	return out
}

// logBuffer keeps the last 64 KiB of combined stdout/stderr in memory.
type logBuffer struct {
	mu  sync.Mutex
	buf []byte
}

func (b *logBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.buf = append(b.buf, p...)
	const limit = 64 * 1024
	if len(b.buf) > limit {
		trimmed := make([]byte, limit)
		copy(trimmed, b.buf[len(b.buf)-limit:])
		b.buf = trimmed
	}
	return len(p), nil
}

func (b *logBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return string(b.buf)
}
