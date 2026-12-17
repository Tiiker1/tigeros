package integration

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Tiiker1/tigeros/internal/api"
	"github.com/Tiiker1/tigeros/internal/health"
	"github.com/Tiiker1/tigeros/internal/version"
)

func TestAPIHandlerAgainstDatabase(t *testing.T) {
	db := openTestDatabase(t)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := api.Handler(logger, db, version.String())

	t.Run("liveness", func(t *testing.T) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200; body=%s", rec.Code, rec.Body.String())
		}
		var response health.Response
		if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
			t.Fatalf("invalid JSON: %v; body=%s", err, rec.Body.String())
		}
		if response.Status != "ok" || response.Service != "tigeros-api" {
			t.Fatalf("response = %+v", response)
		}
	})

	t.Run("readiness", func(t *testing.T) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200; body=%s", rec.Code, rec.Body.String())
		}
		var response health.ReadyResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
			t.Fatalf("invalid JSON: %v; body=%s", err, rec.Body.String())
		}
		if response.Database != "ok" || response.Status != "ok" {
			t.Fatalf("response = %+v, want database ok", response)
		}
	})

	t.Run("version", func(t *testing.T) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/version", nil))

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200; body=%s", rec.Code, rec.Body.String())
		}
		var response struct {
			Service string `json:"service"`
			Version string `json:"version"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
			t.Fatalf("invalid JSON: %v; body=%s", err, rec.Body.String())
		}
		if response.Service != "tigeros-api" || response.Version != version.String() {
			t.Fatalf("response = %+v", response)
		}
	})
}
