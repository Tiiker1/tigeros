package health

import (
	"encoding/json"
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
	handler := Handler(testLogger(), "tigeros-api", "0.1.0-dev")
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
	if response.Version != "0.1.0-dev" {
		t.Fatalf("version field = %q", response.Version)
	}
	if response.Time.IsZero() {
		t.Fatal("time field is zero")
	}
}

func TestHandlerRejectsNonGET(t *testing.T) {
	handler := Handler(testLogger(), "tigeros-api", "0.1.0-dev")
	req := httptest.NewRequest(http.MethodPost, "/healthz", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
	if got := rec.Header().Get("Allow"); got != http.MethodGet {
		t.Fatalf("Allow = %q, want GET", got)
	}
}
