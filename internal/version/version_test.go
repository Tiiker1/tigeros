package version

import "testing"

func TestString(t *testing.T) {
	if got := String(); got != Version {
		t.Fatalf("String() = %q, want %q", got, Version)
	}
}

func TestGoVersion(t *testing.T) {
	if got := GoVersion(); got == "" {
		t.Fatal("GoVersion() returned an empty string")
	}
}
