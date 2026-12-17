// Package health provides liveness and readiness HTTP handlers.
package health

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/Tiiker1/tigeros/internal/apierror"
)

// Response is the stable JSON body returned by the liveness endpoint.
type Response struct {
	Status  string    `json:"status"`
	Service string    `json:"service"`
	Version string    `json:"version"`
	Time    time.Time `json:"time"`
}

// ReadyResponse is the JSON body returned by the readiness endpoint.
type ReadyResponse struct {
	Status   string    `json:"status"`
	Service  string    `json:"service"`
	Version  string    `json:"version"`
	Database string    `json:"database"`
	Time     time.Time `json:"time"`
}

// Pinger is the subset of database connectivity used by readiness checks.
type Pinger interface {
	PingContext(ctx context.Context) error
}

// Handler returns a read-only liveness handler for a named service.
func Handler(logger *slog.Logger, service, version string) http.Handler {
	if logger == nil {
		logger = slog.Default()
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, logger)
			return
		}

		writeJSON(w, logger, http.StatusOK, Response{
			Status:  "ok",
			Service: service,
			Version: version,
			Time:    time.Now().UTC(),
		})
	})
}

// ReadinessHandler checks a dependency before reporting readiness.
func ReadinessHandler(logger *slog.Logger, service, version string, pinger Pinger) http.Handler {
	if logger == nil {
		logger = slog.Default()
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, logger)
			return
		}

		if err := pinger.PingContext(r.Context()); err != nil {
			logger.Warn("readiness check failed", "error", err)
			writeJSON(w, logger, http.StatusServiceUnavailable, ReadyResponse{
				Status:   "error",
				Service:  service,
				Version:  version,
				Database: "unavailable",
				Time:     time.Now().UTC(),
			})
			return
		}

		writeJSON(w, logger, http.StatusOK, ReadyResponse{
			Status:   "ok",
			Service:  service,
			Version:  version,
			Database: "ok",
			Time:     time.Now().UTC(),
		})
	})
}

func writeMethodNotAllowed(w http.ResponseWriter, logger *slog.Logger) {
	w.Header().Set("Allow", http.MethodGet)
	apiErr := apierror.New(http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
	apiErr.Details = map[string]any{"allow": http.MethodGet}
	apierror.Write(w, logger, apiErr)
}

func writeJSON(w http.ResponseWriter, logger *slog.Logger, status int, value any) {
	body, err := json.Marshal(value)
	if err != nil {
		logger.Error("failed to marshal health response", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)

	if _, err := w.Write(append(body, '\n')); err != nil {
		logger.Warn("failed to write health response", "error", err)
	}
}
