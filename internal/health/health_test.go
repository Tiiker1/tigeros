package health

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

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestHandlerReturnsHealthJSON(t *testing.T) {
	handler := Handler(testLogger(), "tigeros-api", "0.2.0-dev")
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q, want no-store", got)
	}

	var response Response
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("invalid JSON body: %v; body=%s", err, rec.Body.String())
	}
	if response.Status != "ok" {
		t.Fatalf("status field = %q, want ok", response.Status)
	}
	if response.Service != "tigeros-api" {
		t.Fatalf("service field = %q", response.Service)
	}
	if response.Version != "0.2.0-dev" {
		t.Fatalf("version field = %q", response.Version)
	}
	if response.Time.IsZero() {
		t.Fatal("time field is zero")
	}
}

func TestHandlerRejectsNonGET(t *testing.T) {
	handler := Handler(testLogger(), "tigeros-api", "0.2.0-dev")
	req := httptest.NewRequest(http.MethodPost, "/healthz", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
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
}

type fakePinger struct {
	err error
}

func (p fakePinger) PingContext(context.Context) error {
	return p.err
}

func TestReadinessHandlerReportsDatabaseState(t *testing.T) {
	tests := []struct {
		name       string
		pingErr    error
		wantStatus int
		wantState  string
	}{
		{"ready", nil, http.StatusOK, "ok"},
		{"not ready", errors.New("database unavailable"), http.StatusServiceUnavailable, "error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := ReadinessHandler(testLogger(), "tigeros-api", "0.2.0-dev", fakePinger{err: tt.pingErr})
			req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			var response ReadyResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
				t.Fatalf("invalid JSON: %v; body=%s", err, rec.Body.String())
			}
			if response.Status != tt.wantState {
				t.Fatalf("status field = %q, want %q", response.Status, tt.wantState)
			}
		})
	}
}
