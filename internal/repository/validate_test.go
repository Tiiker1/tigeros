package repository

import "testing"

func TestNormalizeTextTrimsAndRejectsInvalidValues(t *testing.T) {
	value := "  example  "
	if err := normalizeText(&value, "name", 20); err != nil {
		t.Fatalf("normalizeText() returned an error: %v", err)
	}
	if value != "example" {
		t.Fatalf("value = %q, want example", value)
	}

	if err := normalizeText(&value, "name", 3); err == nil {
		t.Fatal("normalizeText() accepted a value longer than maxLength")
	}

	blank := "   "
	if err := normalizeText(&blank, "name", 20); err == nil {
		t.Fatal("normalizeText() accepted a blank value")
	}
}

func TestValidateJSONObjectRejectsNonObjects(t *testing.T) {
	valid := []byte(`{"key":"value"}`)
	if err := validateJSONObject(valid, "config"); err != nil {
		t.Fatalf("validateJSONObject() rejected an object: %v", err)
	}

	invalid := [][]byte{
		[]byte(`null`),
		[]byte(`[]`),
		[]byte(`"text"`),
		[]byte(`{`),
	}
	for _, value := range invalid {
		if err := validateJSONObject(value, "config"); err == nil {
			t.Fatalf("validateJSONObject() accepted %q", value)
		}
	}
}

func TestValidateJSONArrayRejectsNonArrays(t *testing.T) {
	valid := []byte(`["ref-1"]`)
	if err := validateJSONArray(valid, "environment_refs"); err != nil {
		t.Fatalf("validateJSONArray() rejected an array: %v", err)
	}

	invalid := [][]byte{
		[]byte(`null`),
		[]byte(`{}`),
		[]byte(`"text"`),
		[]byte(`[`),
	}
	for _, value := range invalid {
		if err := validateJSONArray(value, "environment_refs"); err == nil {
			t.Fatalf("validateJSONArray() accepted %q", value)
		}
	}
}
