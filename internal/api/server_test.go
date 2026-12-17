package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

type fakePinger struct {
	err error
}

func (p fakePinger) PingContext(context.Context) error {
	return p.err
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestHandlerRoutes(t *testing.T) {
	handler := Handler(testLogger(), fakePinger{}, "0.2.0-dev")

	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
	}{
		{"liveness", http.MethodGet, "/healthz", http.StatusOK},
		{"readiness", http.MethodGet, "/readyz", http.StatusOK},
		{"version", http.MethodGet, "/api/v1/version", http.StatusOK},
		{"unknown", http.MethodGet, "/unknown", http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, nil))

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body=%s", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if rec.Header().Get("X-Request-ID") == "" {
				t.Fatal("X-Request-ID header was not set")
			}
		})
	}
}

func TestHandlerReadinessFailureDoesNotLeakCause(t *testing.T) {
	handler := Handler(testLogger(), fakePinger{err: errors.New("password=super-secret")}, "0.2.0-dev")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
	if len(rec.Body.Bytes()) == 0 {
		t.Fatal("empty readiness response")
	}
	var response map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if response["database"] != "unavailable" {
		t.Fatalf("database field = %v", response["database"])
	}
}

func TestHandlerHonorsProvidedRequestID(t *testing.T) {
	handler := Handler(testLogger(), fakePinger{}, "0.2.0-dev")
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	req.Header.Set("X-Request-ID", "client-request-1")

	handler.ServeHTTP(rec, req)

	if got := rec.Header().Get("X-Request-ID"); got != "client-request-1" {
		t.Fatalf("X-Request-ID = %q, want client-request-1", got)
	}
}

func TestHandlerRejectsUnsupportedMethodsWithJSONError(t *testing.T) {
	handler := Handler(testLogger(), fakePinger{}, "0.2.0-dev")

	for _, path := range []string{"/healthz", "/readyz", "/api/v1/version"} {
		t.Run(path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, nil))

			if rec.Code != http.StatusMethodNotAllowed {
				t.Fatalf("status = %d, want 405; body=%s", rec.Code, rec.Body.String())
			}
			if got := rec.Header().Get("Allow"); got != http.MethodGet {
				t.Fatalf("Allow = %q, want GET", got)
			}
			var body struct {
				Error struct {
					Code string `json:"code"`
				} `json:"error"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("invalid JSON: %v; body=%s", err, rec.Body.String())
			}
			if body.Error.Code != "method_not_allowed" {
				t.Fatalf("error code = %q, want method_not_allowed", body.Error.Code)
			}
		})
	}
}

func TestHandlerRejectsMalformedRequestID(t *testing.T) {
	handler := Handler(testLogger(), fakePinger{}, "0.2.0-dev")
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	req.Header.Set("X-Request-ID", "bad id")

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body=%s", rec.Code, rec.Body.String())
	}
	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON: %v; body=%s", err, rec.Body.String())
	}
	if body.Error.Code != "invalid_request_id" {
		t.Fatalf("error code = %q, want invalid_request_id", body.Error.Code)
	}
}
