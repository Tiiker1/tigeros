package docker

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"sort"
	"strings"
	"time"

	"github.com/Tiiker1/tigeros/internal/runtime"
)

type Runtime struct {
	dockerPath string
	host       string
	network    string
}

func New(dockerPath, host string) *Runtime {
	if strings.TrimSpace(dockerPath) == "" {
		dockerPath = "docker"
	}
	return &Runtime{dockerPath: dockerPath, host: host, network: "tigeros"}
}

func (r *Runtime) Ping(ctx context.Context) error {
	_, err := r.run(ctx, "version", "--format", "{{.Server.Version}}")
	if err != nil {
		return fmt.Errorf("docker ping: %w", err)
	}
	return nil
}

func (r *Runtime) EnsureNetwork(ctx context.Context) error {
	// Idempotent: inspect then create if missing.
	_, err := r.run(ctx, "network", "inspect", r.network)
	if err == nil {
		return nil
	}
	_, err = r.run(ctx, "network", "create", r.network)
	if err != nil {
		// Race-safe: if created by another process, treat as success.
		if strings.Contains(err.Error(), "already exists") {
			return nil
		}
		return fmt.Errorf("create network: %w", err)
	}
	return nil
}

func (r *Runtime) Create(ctx context.Context, spec runtime.Spec) (string, error) {
	if err := runtime.ValidateSpec(spec); err != nil {
		return "", err
	}
	name := containerName(spec.AppID)

	args := []string{
		"create",
		"--name", name,
		"--label", "tigeros.managed=true",
		"--label", "tigeros.app_id=" + spec.AppID,
		"--network", r.network,
		"--user", "65532:65532",
		"--cap-drop", "ALL",
		"--security-opt", "no-new-privileges",
		"--read-only",
		"--tmpfs", "/tmp:rw,noexec,nosuid,size=64m",
		"--pids-limit", "256",
		"--memory", fmt.Sprintf("%dm", spec.MemoryMB),
		"--cpus", fmt.Sprintf("%.3f", float64(spec.CPUMillis)/1000.0),
		"--restart", spec.RestartPolicy,
		"--pull", "missing",
	}

	// stable env ordering
	keys := make([]string, 0, len(spec.Env))
	for k := range spec.Env {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		args = append(args, "--env", k+"="+spec.Env[k])
	}

	args = append(args, spec.Image)

	out, err := r.run(ctx, args...)
	if err != nil {
		return "", fmt.Errorf("docker create: %w", err)
	}
	id := strings.TrimSpace(out)
	if id == "" {
		id = name
	}
	return id, nil
}

func (r *Runtime) Start(ctx context.Context, id string) error {
	if err := validateRuntimeID(id); err != nil {
		return err
	}
	_, err := r.run(ctx, "start", id)
	if err != nil {
		return fmt.Errorf("docker start: %w", err)
	}
	return nil
}

func (r *Runtime) Stop(ctx context.Context, id string) error {
	if err := validateRuntimeID(id); err != nil {
		return err
	}
	_, err := r.run(ctx, "stop", "-t", "10", id)
	if err != nil {
		return fmt.Errorf("docker stop: %w", err)
	}
	return nil
}

func (r *Runtime) Restart(ctx context.Context, id string) error {
	if err := validateRuntimeID(id); err != nil {
		return err
	}
	_, err := r.run(ctx, "restart", "-t", "10", id)
	if err != nil {
		return fmt.Errorf("docker restart: %w", err)
	}
	return nil
}

func (r *Runtime) Delete(ctx context.Context, id string) error {
	if err := validateRuntimeID(id); err != nil {
		return err
	}
	_, err := r.run(ctx, "rm", "-f", id)
	if err != nil {
		return fmt.Errorf("docker rm: %w", err)
	}
	return nil
}

func (r *Runtime) Inspect(ctx context.Context, id string) (runtime.Status, error) {
	if err := validateRuntimeID(id); err != nil {
		return runtime.Status{}, err
	}
	out, err := r.run(ctx, "inspect", "--type", "container", id)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "no such") {
			return runtime.Status{}, runtime.ErrNotFound
		}
		return runtime.Status{}, fmt.Errorf("docker inspect: %w", err)
	}
	var payload []struct {
		ID    string `json:"Id"`
		State struct {
			Status   string `json:"Status"`
			Running  bool   `json:"Running"`
			ExitCode int    `json:"ExitCode"`
			Health   *struct {
				Status string `json:"Status"`
			} `json:"Health"`
		} `json:"State"`
	}
	if err := json.Unmarshal([]byte(out), &payload); err != nil {
		return runtime.Status{}, fmt.Errorf("parse inspect: %w", err)
	}
	if len(payload) == 0 {
		return runtime.Status{}, runtime.ErrNotFound
	}
	p := payload[0]
	st := runtime.Status{
		ID:      p.ID,
		Running: p.State.Running,
		State:   p.State.Status,
	}
	if p.State.Health != nil {
		st.Health = p.State.Health.Status
	}
	exit := p.State.ExitCode
	st.ExitCode = &exit
	return st, nil
}

func (r *Runtime) Logs(ctx context.Context, id string, lines int) ([]string, error) {
	if err := validateRuntimeID(id); err != nil {
		return nil, err
	}
	if lines <= 0 {
		lines = 100
	}
	if lines > 1000 {
		lines = 1000
	}
	out, err := r.run(ctx, "logs", "--tail", fmt.Sprintf("%d", lines), "--timestamps", id)
	if err != nil {
		return nil, fmt.Errorf("docker logs: %w", err)
	}
	out = strings.ReplaceAll(out, "\r\n", "\n")
	out = strings.TrimRight(out, "\n")
	if out == "" {
		return []string{}, nil
	}
	return strings.Split(out, "\n"), nil
}

func (r *Runtime) run(ctx context.Context, args ...string) (string, error) {
	// Fixed command binary; args are passed as discrete argv entries (no shell).
	baseArgs := make([]string, 0, len(args)+4)
	if strings.TrimSpace(r.host) != "" {
		baseArgs = append(baseArgs, "--host", r.host)
	}
	baseArgs = append(baseArgs, args...)

	cmd := exec.CommandContext(ctx, r.dockerPath, baseArgs...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	// Keep a sane default timeout if caller didn't set one.
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		cmd = exec.CommandContext(ctx, r.dockerPath, baseArgs...)
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
	}
	err := cmd.Run()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = strings.TrimSpace(stdout.String())
		}
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("%s", msg)
	}
	return stdout.String(), nil
}

func containerName(appID string) string {
	// appID is a UUID-like string from our own generator; keep it safe.
	safe := strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z':
			return r
		case r >= 'A' && r <= 'Z':
			return r
		case r >= '0' && r <= '9':
			return r
		case r == '-' || r == '_':
			return r
		default:
			return '-'
		}
	}, appID)
	return "tigeros-" + safe
}

func validateRuntimeID(id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return fmt.Errorf("runtime id is required")
	}
	// Allow docker container IDs/names we create.
	for _, r := range id {
		switch {
		case r >= 'a' && r <= 'z':
		case r >= 'A' && r <= 'Z':
		case r >= '0' && r <= '9':
		case r == '-', r == '_', r == '.', r == ':':
		default:
			return fmt.Errorf("runtime id is invalid")
		}
	}
	return nil
}
