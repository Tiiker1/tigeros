// Package config loads and validates TigerOS configuration from the environment.
package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"
)

// Config contains runtime configuration shared by TigerOS services.
type Config struct {
	APIAddr     string
	LogLevel    string
	DatabaseURL string
}

// Load reads configuration from the environment and validates it.
func Load() (Config, error) {
	cfg := Config{
		APIAddr:     envOrDefault("TIGEROS_API_ADDR", "127.0.0.1:8080"),
		LogLevel:    envOrDefault("TIGEROS_LOG_LEVEL", "info"),
		DatabaseURL: os.Getenv("TIGEROS_DATABASE_URL"),
	}

	if cfg.DatabaseURL == "" {
		cfg.DatabaseURL = buildDatabaseURL()
	}

	return cfg, cfg.Validate()
}

// Validate rejects configuration that would be unsafe or unusable.
func (c Config) Validate() error {
	if strings.TrimSpace(c.APIAddr) == "" {
		return fmt.Errorf("TIGEROS_API_ADDR must not be empty")
	}

	switch strings.ToLower(strings.TrimSpace(c.LogLevel)) {
	case "debug", "info", "warn", "warning", "error":
	default:
		return fmt.Errorf("invalid log level %q", c.LogLevel)
	}

	u, err := url.Parse(c.DatabaseURL)
	if err != nil {
		return fmt.Errorf("invalid database URL: %w", err)
	}
	if u.Scheme != "postgres" && u.Scheme != "postgresql" {
		return fmt.Errorf("database URL scheme must be postgres or postgresql")
	}
	if u.Host == "" {
		return fmt.Errorf("database URL must include a host")
	}
	if u.User == nil || u.User.Username() == "" {
		return fmt.Errorf("database URL must include a user")
	}
	if strings.TrimPrefix(u.Path, "/") == "" {
		return fmt.Errorf("database URL must include a database name")
	}

	return nil
}

func buildDatabaseURL() string {
	host := envOrDefault("TIGEROS_DB_HOST", "127.0.0.1")
	port := envOrDefault("TIGEROS_DB_PORT", "5432")
	name := envOrDefault("TIGEROS_DB_NAME", "tigeros_dev")
	user := envOrDefault("TIGEROS_DB_USER", "tigeros")
	password := envOrDefault("TIGEROS_DB_PASSWORD", "change-me-dev-only")
	sslMode := envOrDefault("TIGEROS_DB_SSLMODE", "disable")

	u := &url.URL{
		Scheme: "postgres",
		Host:   net.JoinHostPort(host, port),
		Path:   "/" + name,
		User:   url.UserPassword(user, password),
	}

	query := u.Query()
	query.Set("sslmode", sslMode)
	u.RawQuery = query.Encode()
	return u.String()
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
