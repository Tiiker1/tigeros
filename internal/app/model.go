package app

import (
	"errors"
	"strings"
	"time"
)

type Status string

const (
	StatusStopped Status = "stopped"
	StatusRunning Status = "running"
	StatusError   Status = "error"
)

type App struct {
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	Command   []string          `json:"command"`
	WorkDir   string            `json:"work_dir,omitempty"`
	Env       map[string]string `json:"-"`
	Status    Status            `json:"status"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

type CreateAppRequest struct {
	Name    string            `json:"name"`
	Command []string          `json:"command"`
	WorkDir string            `json:"work_dir,omitempty"`
	Env     map[string]string `json:"env,omitempty"`
}

func (r CreateAppRequest) Validate() error {
	r.Name = strings.TrimSpace(r.Name)
	r.WorkDir = strings.TrimSpace(r.WorkDir)
	if r.Name == "" {
		return errors.New("name is required")
	}
	if len(r.Name) > 100 {
		return errors.New("name is too long")
	}
	if len(r.Command) == 0 || strings.TrimSpace(r.Command[0]) == "" {
		return errors.New("command must contain an executable as its first element")
	}
	for i, arg := range r.Command {
		if strings.ContainsRune(arg, 0) {
			return errors.New("command arguments must not contain NUL bytes")
		}
		if i > 0 && len(arg) > 4096 {
			return errors.New("command argument is too long")
		}
	}
	if strings.ContainsRune(r.WorkDir, 0) {
		return errors.New("work_dir must not contain NUL bytes")
	}
	for k, v := range r.Env {
		if strings.TrimSpace(k) == "" || strings.ContainsRune(k, '=') || strings.ContainsRune(k, 0) {
			return errors.New("env keys must be non-empty names without '=' or NUL")
		}
		if strings.ContainsRune(v, 0) {
			return errors.New("env values must not contain NUL bytes")
		}
	}
	return nil
}

func (r CreateAppRequest) Normalized() CreateAppRequest {
	r.Name = strings.TrimSpace(r.Name)
	r.WorkDir = strings.TrimSpace(r.WorkDir)
	if r.Env == nil {
		r.Env = map[string]string{}
	}
	if r.Command == nil {
		r.Command = []string{}
	}
	return r
}
