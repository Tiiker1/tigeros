// Package repository implements PostgreSQL-backed storage for platform resources.
package repository

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Tiiker1/tigeros/internal/id"
)

type scanner interface {
	Scan(dest ...any) error
}

func requireID(value, field string) error {
	if !id.Valid(value) {
		return fmt.Errorf("%s must be a valid version 4 UUID", field)
	}
	return nil
}

func normalizeText(value *string, field string, maxLength int) error {
	if value == nil {
		return fmt.Errorf("%s is required", field)
	}

	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return fmt.Errorf("%s must not be empty", field)
	}
	if len(trimmed) > maxLength {
		return fmt.Errorf("%s must be at most %d characters", field, maxLength)
	}

	*value = trimmed
	return nil
}

func validateJSONObject(value []byte, field string) error {
	if len(value) == 0 {
		return fmt.Errorf("%s must be a JSON object", field)
	}
	var object map[string]any
	if err := json.Unmarshal(value, &object); err != nil || object == nil {
		return fmt.Errorf("%s must be a JSON object", field)
	}
	return nil
}

func validateJSONArray(value []byte, field string) error {
	if len(value) == 0 {
		return fmt.Errorf("%s must be a JSON array", field)
	}
	var array []any
	if err := json.Unmarshal(value, &array); err != nil || array == nil {
		return fmt.Errorf("%s must be a JSON array", field)
	}
	return nil
}

func oneOf(value string, allowed ...string) bool {
	for _, candidate := range allowed {
		if value == candidate {
			return true
		}
	}
	return false
}
