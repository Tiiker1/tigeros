package apierror

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestWriteSerializesAPIError(t *testing.T) {
	rec := httptest.NewRecorder()
	err := BadRequest("invalid_request", "name is required")
	err.Details = map[string]any{"field": "name"}

	Write(rec, testLogger(), err)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}

	var body struct {
		Error struct {
			Code    string         `json:"code"`
			Message string         `json:"message"`
			Details map[string]any `json:"details"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON: %v; body=%s", err, rec.Body.String())
	}
	if body.Error.Code != "invalid_request" {
		t.Fatalf("code = %q", body.Error.Code)
	}
	if body.Error.Details["field"] != "name" {
		t.Fatalf("details = %v", body.Error.Details)
	}
}

func TestWriteHidesInternalCause(t *testing.T) {
	rec := httptest.NewRecorder()
	cause := errors.New("password=super-secret")

	Write(rec, testLogger(), cause)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "super-secret") {
		t.Fatalf("internal cause leaked: %s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "internal server error") {
		t.Fatalf("safe message missing: %s", rec.Body.String())
	}
}

func TestWrapPreservesCause(t *testing.T) {
	cause := errors.New("database unavailable")
	err := ServiceUnavailable("database_unavailable", "database unavailable", cause)

	if !errors.Is(err, cause) {
		t.Fatal("Wrap() did not preserve the cause")
	}
}
