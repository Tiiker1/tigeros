package id

import "testing"

func TestNewReturnsUniqueValidUUIDs(t *testing.T) {
	seen := make(map[string]struct{})

	for range 100 {
		generated, err := New()
		if err != nil {
			t.Fatalf("New() returned an error: %v", err)
		}
		if !Valid(generated) {
			t.Fatalf("New() returned invalid UUID %q", generated)
		}
		if _, exists := seen[generated]; exists {
			t.Fatalf("New() returned duplicate UUID %q", generated)
		}
		seen[generated] = struct{}{}
	}
}

func TestValid(t *testing.T) {
	valid := []string{
		"00000000-0000-4000-8000-000000000000",
		"ffffffff-ffff-4fff-bfff-ffffffffffff",
	}
	invalid := []string{
		"",
		"not-a-uuid",
		"00000000-0000-3000-8000-000000000000",
		"00000000-0000-4000-7000-000000000000",
		"00000000-0000-4000-8000-00000000000g",
	}

	for _, s := range valid {
		if !Valid(s) {
			t.Fatalf("Valid(%q) = false, want true", s)
		}
	}
	for _, s := range invalid {
		if Valid(s) {
			t.Fatalf("Valid(%q) = true, want false", s)
		}
	}
}
