package logging

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"
	"testing"
)

func TestNewDefaultsToInfo(t *testing.T) {
	var buf bytes.Buffer
	logger, err := New("", "test-service", &buf)
	if err != nil {
		t.Fatalf("New() returned an error: %v", err)
	}

	logger.Debug("hidden")
	logger.Info("visible")

	if strings.Contains(buf.String(), "hidden") {
		t.Fatalf("debug record was emitted at info level: %s", buf.String())
	}
	if !strings.Contains(buf.String(), "visible") {
		t.Fatalf("info record was not emitted: %s", buf.String())
	}
}

func TestNewEmitsJSONWithService(t *testing.T) {
	var buf bytes.Buffer
	logger, err := New("warn", "tigeros-test", &buf)
	if err != nil {
		t.Fatalf("New() returned an error: %v", err)
	}

	logger.Warn("careful", "attempt", 1)

	var record map[string]any
	if err := json.Unmarshal(buf.Bytes(), &record); err != nil {
		t.Fatalf("log output is not valid JSON: %v; output=%s", err, buf.String())
	}
	if record["service"] != "tigeros-test" {
		t.Fatalf("service field = %v, want tigeros-test", record["service"])
	}
	if record["level"] != "WARN" {
		t.Fatalf("level field = %v, want WARN", record["level"])
	}
	if record["msg"] != "careful" {
		t.Fatalf("msg field = %v, want careful", record["msg"])
	}
}

func TestNewRejectsInvalidLevel(t *testing.T) {
	_, err := New("verbose", "test-service", io.Discard)
	if err == nil {
		t.Fatal("New() accepted an invalid log level")
	}
	if !strings.Contains(err.Error(), "invalid log level") {
		t.Fatalf("error = %q, want invalid log level message", err)
	}
}
