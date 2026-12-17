package main

import "testing"

func TestEnvOrDefault(t *testing.T) {
	t.Setenv("TIGEROS_TEST_VALUE", "from-env")
	if got := envOrDefault("TIGEROS_TEST_VALUE", "fallback"); got != "from-env" {
		t.Fatalf("envOrDefault() = %q, want from-env", got)
	}

	t.Setenv("TIGEROS_TEST_VALUE", "")
	if got := envOrDefault("TIGEROS_TEST_VALUE", "fallback"); got != "fallback" {
		t.Fatalf("envOrDefault() = %q, want fallback", got)
	}
}
