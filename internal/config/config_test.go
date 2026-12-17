package config

import (
	"strings"
	"testing"
)

func clearDatabaseEnv(t *testing.T) {
	t.Helper()
	t.Setenv("TIGEROS_DATABASE_URL", "")
	t.Setenv("TIGEROS_DB_HOST", "127.0.0.1")
	t.Setenv("TIGEROS_DB_PORT", "5432")
	t.Setenv("TIGEROS_DB_NAME", "tigeros_dev")
	t.Setenv("TIGEROS_DB_USER", "tigeros")
	t.Setenv("TIGEROS_DB_PASSWORD", "change-me-dev-only")
	t.Setenv("TIGEROS_DB_SSLMODE", "disable")
}

func TestLoadBuildsDatabaseURLFromDiscreteVariables(t *testing.T) {
	clearDatabaseEnv(t)
	t.Setenv("TIGEROS_API_ADDR", "127.0.0.1:9000")
	t.Setenv("TIGEROS_LOG_LEVEL", "debug")
	t.Setenv("TIGEROS_DB_NAME", "custom_db")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned an error: %v", err)
	}
	if cfg.APIAddr != "127.0.0.1:9000" {
		t.Fatalf("APIAddr = %q", cfg.APIAddr)
	}
	if cfg.LogLevel != "debug" {
		t.Fatalf("LogLevel = %q", cfg.LogLevel)
	}
	if !strings.Contains(cfg.DatabaseURL, "/custom_db") {
		t.Fatalf("DatabaseURL = %q, want custom_db", cfg.DatabaseURL)
	}
	if !strings.Contains(cfg.DatabaseURL, "sslmode=disable") {
		t.Fatalf("DatabaseURL = %q, want sslmode=disable", cfg.DatabaseURL)
	}
}

func TestValidateRejectsInvalidValues(t *testing.T) {
	valid := Config{
		APIAddr:     "127.0.0.1:8080",
		LogLevel:    "info",
		DatabaseURL: "postgres://tigeros:pass@127.0.0.1:5432/tigeros?sslmode=disable",
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("valid config rejected: %v", err)
	}

	tests := []struct {
		name string
		cfg  Config
	}{
		{"empty address", Config{APIAddr: "", LogLevel: "info", DatabaseURL: valid.DatabaseURL}},
		{"invalid level", Config{APIAddr: valid.APIAddr, LogLevel: "verbose", DatabaseURL: valid.DatabaseURL}},
		{"invalid scheme", Config{APIAddr: valid.APIAddr, LogLevel: "info", DatabaseURL: "mysql://user:pass@host/db"}},
		{"missing host", Config{APIAddr: valid.APIAddr, LogLevel: "info", DatabaseURL: "postgres://user:pass@/db"}},
		{"missing user", Config{APIAddr: valid.APIAddr, LogLevel: "info", DatabaseURL: "postgres://:pass@host/db"}},
		{"missing database", Config{APIAddr: valid.APIAddr, LogLevel: "info", DatabaseURL: "postgres://user:pass@host/"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.cfg.Validate(); err == nil {
				t.Fatal("Validate() accepted an invalid config")
			}
		})
	}
}
