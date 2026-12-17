// Package apierror provides a stable JSON error contract for the TigerOS API.
package apierror

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
)

// Error is a client-safe API error.
type Error struct {
	Status  int
	Code    string
	Message string
	Details map[string]any
	cause   error
}

func (e *Error) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Unwrap exposes the internal cause for logging without serializing it.
func (e *Error) Unwrap() error {
	return e.cause
}

// New creates an API error without an internal cause.
func New(status int, code, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}

// Wrap creates an API error with an internal cause that is logged but not exposed.
func Wrap(status int, code, message string, cause error) *Error {
	return &Error{Status: status, Code: code, Message: message, cause: cause}
}

// BadRequest creates a 400 error.
func BadRequest(code, message string) *Error {
	return New(http.StatusBadRequest, code, message)
}

// NotFound creates a 404 error.
func NotFound(code, message string) *Error {
	return New(http.StatusNotFound, code, message)
}

// Conflict creates a 409 error.
func Conflict(code, message string) *Error {
	return New(http.StatusConflict, code, message)
}

// ServiceUnavailable creates a 503 error.
func ServiceUnavailable(code, message string, cause error) *Error {
	return Wrap(http.StatusServiceUnavailable, code, message, cause)
}

// Internal creates a 500 error with a logged internal cause.
func Internal(code, message string, cause error) *Error {
	return Wrap(http.StatusInternalServerError, code, message, cause)
}

// Write serializes an error to JSON and logs internal causes safely.
func Write(w http.ResponseWriter, logger *slog.Logger, err error) {
	if logger == nil {
		logger = slog.Default()
	}

	apiErr := &Error{}
	if !errors.As(err, &apiErr) {
		apiErr = Internal("internal_error", "internal server error", err)
	}

	if apiErr.Status >= http.StatusInternalServerError {
		logger.Error("request failed", "code", apiErr.Code, "error", apiErr.cause)
	} else {
		logger.Info("request rejected", "code", apiErr.Code)
	}

	body := struct {
		Error struct {
			Code    string         `json:"code"`
			Message string         `json:"message"`
			Details map[string]any `json:"details,omitempty"`
		} `json:"error"`
	}{}
	body.Error.Code = apiErr.Code
	body.Error.Message = apiErr.Message
	body.Error.Details = apiErr.Details

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(apiErr.Status)

	if encodeErr := json.NewEncoder(w).Encode(body); encodeErr != nil {
		logger.Warn("failed to write API error response", "error", encodeErr)
	}
}
