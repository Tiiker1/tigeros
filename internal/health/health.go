// Package health provides liveness and readiness HTTP handlers.
package health

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
)

// Response is the stable JSON body returned by health endpoints.
type Response struct {
	Status  string    `json:"status"`
	Service string    `json:"service"`
	Version string    `json:"version"`
	Time    time.Time `json:"time"`
}

// Handler returns a read-only health handler for a named service.
func Handler(logger *slog.Logger, service, version string) http.Handler {
	if logger == nil {
		logger = slog.Default()
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		body, err := json.Marshal(Response{
			Status:  "ok",
			Service: service,
			Version: version,
			Time:    time.Now().UTC(),
		})
		if err != nil {
			logger.Error("failed to marshal health response", "error", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)

		if _, err := w.Write(append(body, '\n')); err != nil {
			logger.Warn("failed to write health response", "error", err)
		}
	})
}
