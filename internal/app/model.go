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
	Image     string            `json:"image"`
	Command   []string          `json:"command,omitempty"`
	Env       map[string]string `json:"env,omitempty"`
	Status    Status            `json:"status"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

type CreateAppRequest struct {
	Name    string            `json:"name"`
	Image   string            `json:"image"`
	Command []string          `json:"command,omitempty"`
	Env     map[string]string `json:"env,omitempty"`
}

func (r CreateAppRequest) Validate() error {
	r.Name = strings.TrimSpace(r.Name)
	r.Image = strings.TrimSpace(r.Image)
	if r.Name == "" {
		return errors.New("name is required")
	}
	if len(r.Name) > 100 {
		return errors.New("name is too long")
	}
	if r.Image == "" {
		return errors.New("image is required")
	}
	if len(r.Image) > 500 {
		return errors.New("image is too long")
	}
	for k, v := range r.Env {
		if strings.TrimSpace(k) == "" {
			return errors.New("env keys must not be empty")
		}
		_ = v
	}
	return nil
}

func (r CreateAppRequest) Normalized() CreateAppRequest {
	r.Name = strings.TrimSpace(r.Name)
	r.Image = strings.TrimSpace(r.Image)
	if r.Env == nil {
		r.Env = map[string]string{}
	}
	if r.Command == nil {
		r.Command = []string{}
	}
	return r
}
