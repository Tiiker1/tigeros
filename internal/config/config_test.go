package config

import "testing"

func TestLoadDefaults(t *testing.T) {
	t.Setenv("TIGEROS_ADDR", "")
	t.Setenv("TIGEROS_DB_PATH", "")
	t.Setenv("TIGEROS_WEB_DIR", "")
	t.Setenv("TIGEROS_TLS_CERT", "")
	t.Setenv("TIGEROS_TLS_KEY", "")
	t.Setenv("TIGEROS_SECURE_COOKIES", "")
	t.Setenv("TIGEROS_INITIAL_ADMIN_EMAIL", "")
	t.Setenv("TIGEROS_INITIAL_ADMIN_PASSWORD", "")
	t.Setenv("TIGEROS_LOG_LEVEL", "")
	t.Setenv("TIGEROS_RUNTIME", "")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Addr != ":8443" {
		t.Fatalf("addr=%q", cfg.Addr)
	}
	if cfg.DBPath != "/var/lib/tigeros/tigeros.db" {
		t.Fatalf("db path=%q", cfg.DBPath)
	}
	if cfg.WebDir != "/opt/tigeros/web" {
		t.Fatalf("web dir=%q", cfg.WebDir)
	}
	if !cfg.SecureCookies {
		t.Fatalf("secure cookies should default true")
	}
}

func TestValidateTLSMismatch(t *testing.T) {
	t.Setenv("TIGEROS_TLS_CERT", "cert.pem")
	t.Setenv("TIGEROS_TLS_KEY", "")
	_, err := Load()
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestValidateAdminPair(t *testing.T) {
	t.Setenv("TIGEROS_INITIAL_ADMIN_EMAIL", "admin@example.com")
	t.Setenv("TIGEROS_INITIAL_ADMIN_PASSWORD", "")
	_, err := Load()
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestValidateBadRuntime(t *testing.T) {
	t.Setenv("TIGEROS_RUNTIME", "podman")
	_, err := Load()
	if err == nil {
		t.Fatalf("expected error")
	}
}
