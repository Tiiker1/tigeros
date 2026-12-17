// Package api assembles the TigerOS HTTP control plane.
package api

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"regexp"
	"time"

	"github.com/Tiiker1/tigeros/internal/apierror"
	"github.com/Tiiker1/tigeros/internal/health"
	"github.com/Tiiker1/tigeros/internal/id"
)

// Pinger is the database capability required by readiness checks.
type Pinger interface {
	PingContext(ctx context.Context) error
}

type contextKey int

const loggerContextKey contextKey = iota

var requestIDPattern = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

// LoggerFrom returns the request-scoped logger, or slog.Default when absent.
func LoggerFrom(ctx context.Context) *slog.Logger {
	if logger, ok := ctx.Value(loggerContextKey).(*slog.Logger); ok && logger != nil {
		return logger
	}
	return slog.Default()
}

// Handler builds the root HTTP handler for the API.
func Handler(logger *slog.Logger, pinger Pinger, version string) http.Handler {
	if logger == nil {
		logger = slog.Default()
	}

	mux := http.NewServeMux()
	mux.Handle("/healthz", health.Handler(logger, "tigeros-api", version))
	mux.Handle("/readyz", health.ReadinessHandler(logger, "tigeros-api", version, pinger))
	mux.HandleFunc("/api/v1/version", versionHandler(version))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		apierror.Write(w, LoggerFrom(r.Context()), apierror.NotFound("route_not_found", "route not found"))
	})

	return requestContext(logger, mux)
}

// NewServer constructs an HTTP server with safe timeouts.
func NewServer(logger *slog.Logger, addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}

func versionHandler(version string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		logger := LoggerFrom(r.Context())
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			apiErr := apierror.New(http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
			apiErr.Details = map[string]any{"allow": http.MethodGet}
			apierror.Write(w, logger, apiErr)
			return
		}

		writeJSON(w, logger, http.StatusOK, struct {
			Service string `json:"service"`
			Version string `json:"version"`
		}{
			Service: "tigeros-api",
			Version: version,
		})
	}
}

func requestContext(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := r.Header.Get("X-Request-ID")
		if requestID == "" {
			generated, err := id.New()
			if err != nil {
				logger.Error("failed to generate request id", "error", err)
				apierror.Write(w, logger, apierror.Internal("request_id_failed", "internal server error", err))
				return
			}
			requestID = generated
		} else if !requestIDPattern.MatchString(requestID) {
			apiErr := apierror.BadRequest("invalid_request_id", "X-Request-ID contains invalid characters")
			apiErr.Details = map[string]any{"field": "X-Request-ID"}
			apierror.Write(w, logger, apiErr)
			return
		}

		w.Header().Set("X-Request-ID", requestID)
		requestLogger := logger.With("request_id", requestID)
		ctx := context.WithValue(r.Context(), loggerContextKey, requestLogger)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func writeJSON(w http.ResponseWriter, logger *slog.Logger, status int, value any) {
	body, err := json.Marshal(value)
	if err != nil {
		logger.Error("failed to marshal response", "error", err)
		apierror.Write(w, logger, apierror.Internal("response_encoding_failed", "internal server error", err))
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)

	if _, err := w.Write(append(body, '\n')); err != nil {
		logger.Warn("failed to write response", "error", err)
	}
}
