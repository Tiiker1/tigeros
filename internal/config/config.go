package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Addr              string
	DBPath            string
	WebDir            string
	TLSCert           string
	TLSKey            string
	SecureCookies     bool
	InitialAdminEmail string
	InitialAdminPass  string
	LogLevel          string
	Runtime           string
	DockerHost        string
}

func Load() (Config, error) {
	cfg := Config{
		Addr:              getenv("TIGEROS_ADDR", ":8443"),
		DBPath:            getenv("TIGEROS_DB_PATH", "/var/lib/tigeros/tigeros.db"),
		WebDir:            getenv("TIGEROS_WEB_DIR", "/opt/tigeros/web"),
		TLSCert:           os.Getenv("TIGEROS_TLS_CERT"),
		TLSKey:            os.Getenv("TIGEROS_TLS_KEY"),
		SecureCookies:     getenvBool("TIGEROS_SECURE_COOKIES", true),
		InitialAdminEmail: strings.TrimSpace(os.Getenv("TIGEROS_INITIAL_ADMIN_EMAIL")),
		InitialAdminPass:  os.Getenv("TIGEROS_INITIAL_ADMIN_PASSWORD"),
		LogLevel:          getenv("TIGEROS_LOG_LEVEL", "info"),
		Runtime:           getenv("TIGEROS_RUNTIME", "docker"),
		DockerHost:        os.Getenv("TIGEROS_DOCKER_HOST"),
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) Validate() error {
	if strings.TrimSpace(c.Addr) == "" {
		return fmt.Errorf("TIGEROS_ADDR is required")
	}
	if !strings.HasPrefix(c.Addr, ":") && !strings.Contains(c.Addr, ":") {
		return fmt.Errorf("TIGEROS_ADDR must be :port or host:port")
	}
	if strings.TrimSpace(c.DBPath) == "" {
		return fmt.Errorf("TIGEROS_DB_PATH is required")
	}
	if (c.TLSCert == "") != (c.TLSKey == "") {
		return fmt.Errorf("TIGEROS_TLS_CERT and TIGEROS_TLS_KEY must both be set or both be empty")
	}
	if c.InitialAdminEmail != "" && c.InitialAdminPass == "" {
		return fmt.Errorf("TIGEROS_INITIAL_ADMIN_PASSWORD is required when TIGEROS_INITIAL_ADMIN_EMAIL is set")
	}
	if c.InitialAdminEmail == "" && c.InitialAdminPass != "" {
		return fmt.Errorf("TIGEROS_INITIAL_ADMIN_EMAIL is required when TIGEROS_INITIAL_ADMIN_PASSWORD is set")
	}
	if c.InitialAdminEmail != "" && !strings.Contains(c.InitialAdminEmail, "@") {
		return fmt.Errorf("TIGEROS_INITIAL_ADMIN_EMAIL is invalid")
	}
	switch strings.ToLower(c.LogLevel) {
	case "debug", "info", "warn", "warning", "error":
	default:
		return fmt.Errorf("TIGEROS_LOG_LEVEL must be debug, info, warn, or error")
	}
	switch strings.ToLower(c.Runtime) {
	case "docker":
	default:
		return fmt.Errorf("TIGEROS_RUNTIME %q is not supported", c.Runtime)
	}
	return nil
}

func (c Config) TLSEnabled() bool {
	return c.TLSCert != "" && c.TLSKey != ""
}

func getenv(key, def string) string {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	return v
}

func getenvBool(key string, def bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return def
	}
	return b
}
