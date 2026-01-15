package ssot

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateID(t *testing.T) {
	tests := []struct {
		name   string
		prefix IDPrefix
		want   string // Pattern to match
	}{
		{"task prefix", PrefixTask, "task-"},
		{"feature prefix", PrefixFeature, "feature-"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GenerateID(tt.prefix)
			assert.True(t, strings.HasPrefix(got, tt.want), "ID should start with %s, got %s", tt.want, got)

			// Should have 3 parts separated by hyphens
			parts := strings.Split(got, "-")
			assert.Equal(t, 3, len(parts), "ID should have 3 parts")
		})
	}
}

func TestIsValidID(t *testing.T) {
	// Generate a valid ID
	validID := GenerateID(PrefixTask)

	tests := []struct {
		name string
		id   string
		want bool
	}{
		{"valid id", validID, true},
		{"empty", "", false}, // Contracts might panic on empty, but let's see IsValidID impl
		{"invalid format", "invalid-id", false},
		{"wrong parts", "task-123", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// IsValidID has a Pre-condition that ID must not be empty.
			// So we can only test non-empty IDs unless we recover from panic.
			if tt.id == "" {
				assert.Panics(t, func() { IsValidID(tt.id) })
			} else {
				got := IsValidID(tt.id)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

func TestValidateID(t *testing.T) {
	id := GenerateID(PrefixTask)

	assert.True(t, ValidateID(id, PrefixTask))
	assert.False(t, ValidateID(id, PrefixFeature))
}