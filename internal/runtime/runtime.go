package runtime

import (
	"context"
	"errors"
	"regexp"
	"strings"
)

var ErrNotFound = errors.New("runtime app not found")

type Spec struct {
	AppID         string
	Name          string
	Image         string
	Env           map[string]string
	CPUMillis     int
	MemoryMB      int
	RestartPolicy string
}

type Status struct {
	ID       string `json:"id,omitempty"`
	Running  bool   `json:"running"`
	State    string `json:"state"`
	Health   string `json:"health,omitempty"`
	ExitCode *int   `json:"exit_code,omitempty"`
}

type Runtime interface {
	Create(ctx context.Context, spec Spec) (string, error)
	Start(ctx context.Context, id string) error
	Stop(ctx context.Context, id string) error
	Restart(ctx context.Context, id string) error
	Delete(ctx context.Context, id string) error
	Inspect(ctx context.Context, id string) (Status, error)
	Logs(ctx context.Context, id string, lines int) ([]string, error)
	Ping(ctx context.Context) error
}

var (
	// Conservative image ref validation: registry/name[:tag][@digest]
	imageRefRE = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._@:/-]{0,255}$`)
	envKeyRE   = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,127}$`)
	nameRE     = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,63}$`)
)

func ValidateSpec(spec Spec) error {
	if strings.TrimSpace(spec.AppID) == "" {
		return errors.New("app id is required")
	}
	if strings.TrimSpace(spec.Name) == "" || !nameRE.MatchString(spec.Name) {
		return errors.New("app name is invalid")
	}
	if err := ValidateImageRef(spec.Image); err != nil {
		return err
	}
	if spec.CPUMillis < 1 || spec.CPUMillis > 4000 {
		return errors.New("cpu_millis must be between 1 and 4000")
	}
	if spec.MemoryMB < 32 || spec.MemoryMB > 8192 {
		return errors.New("memory_mb must be between 32 and 8192")
	}
	switch spec.RestartPolicy {
	case "no", "on-failure", "always", "unless-stopped":
	default:
		return errors.New("restart_policy is invalid")
	}
	for k, v := range spec.Env {
		if !envKeyRE.MatchString(k) {
			return errors.New("env key is invalid: " + k)
		}
		if strings.ContainsAny(v, "\x00\n\r") {
			return errors.New("env value contains invalid control characters")
		}
		if len(v) > 32768 {
			return errors.New("env value too large")
		}
	}
	return nil
}

func ValidateImageRef(ref string) error {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return errors.New("image is required")
	}
	if !imageRefRE.MatchString(ref) {
		return errors.New("image reference is invalid")
	}
	if strings.Contains(ref, "..") || strings.Contains(ref, "//") && !strings.Contains(ref, "://") {
		// reject obvious traversal-ish forms; allow digest prefix is not used here
		// "//" is rare in refs but be conservative except after scheme which we don't allow.
		if strings.Contains(ref, "..") {
			return errors.New("image reference is invalid")
		}
	}
	// Disallow whitespace/control chars already by regex; also disallow leading '-'
	if strings.HasPrefix(ref, "-") {
		return errors.New("image reference is invalid")
	}
	return nil
}

func ValidateEnvKey(key string) error {
	if !envKeyRE.MatchString(key) {
		return errors.New("env key is invalid")
	}
	return nil
}
