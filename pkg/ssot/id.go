// Package ssot provides the Single Source of Truth database and utilities.
package ssot

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/seattled23/goodvibes/pkg/contracts"
)

// IDPrefix represents a typed prefix for IDs.
//
// Layer 0 enforcement: Using a semantic type instead of raw strings
// prevents mixing IDs of different types.
type IDPrefix string

const (
	// PrefixTask identifies task IDs
	PrefixTask IDPrefix = "task"

	// PrefixFeature identifies feature IDs
	PrefixFeature IDPrefix = "feature"

	// PrefixArtifact identifies artifact IDs
	PrefixArtifact IDPrefix = "artifact"

	// PrefixContext identifies context package IDs
	PrefixContext IDPrefix = "ctx"

	// PrefixAgent identifies agent IDs
	PrefixAgent IDPrefix = "agent"

	// PrefixSession identifies session IDs
	PrefixSession IDPrefix = "session"
)

// GenerateID creates a unique ID with the given prefix.
//
// Format: <prefix>-<timestamp>-<random>
// Example: task-20260112-a3f9c8
//
// Contracts (Layer 4):
//   - PRE: prefix must not be empty
//   - POST: result is non-empty and starts with prefix
func GenerateID(prefix IDPrefix) string {
	// PRE-CONDITION: prefix must not be empty
	contracts.Pre(string(prefix) != "", "prefix must not be empty")

	// Generate timestamp component (YYYYMMDD)
	timestamp := time.Now().Format("20060102")

	// Generate random component (6 hex chars = 24 bits of randomness)
	randomBytes := make([]byte, 3)
	if _, err := rand.Read(randomBytes); err != nil {
		// Fallback to timestamp-based randomness if crypto/rand fails
		randomBytes = []byte{
			byte(time.Now().UnixNano() & 0xFF),
			byte((time.Now().UnixNano() >> 8) & 0xFF),
			byte((time.Now().UnixNano() >> 16) & 0xFF),
		}
	}
	randomHex := hex.EncodeToString(randomBytes)

	// Construct ID
	id := fmt.Sprintf("%s-%s-%s", prefix, timestamp, randomHex)

	// POST-CONDITION: ID is non-empty and starts with prefix
	contracts.Post(id != "", "generated ID must not be empty")
	contracts.Post(strings.HasPrefix(id, string(prefix)), "ID must start with prefix")

	return id
}

// ParseIDPrefix extracts the prefix from an ID.
//
// Returns the prefix if valid, or empty string if invalid.
//
// Contracts (Layer 4):
//   - PRE: id must not be empty
func ParseIDPrefix(id string) IDPrefix {
	// PRE-CONDITION: id must not be empty
	contracts.Pre(id != "", "id must not be empty")

	parts := strings.SplitN(id, "-", 2)
	if len(parts) < 1 {
		return IDPrefix("")
	}

	return IDPrefix(parts[0])
}

// ValidateID checks if an ID has the expected prefix.
//
// Contracts (Layer 4):
//   - PRE: id must not be empty
//   - PRE: expectedPrefix must not be empty
func ValidateID(id string, expectedPrefix IDPrefix) bool {
	// PRE-CONDITIONS
	contracts.Pre(id != "", "id must not be empty")
	contracts.Pre(string(expectedPrefix) != "", "expectedPrefix must not be empty")

	actualPrefix := ParseIDPrefix(id)
	return actualPrefix == expectedPrefix
}

// IsValidID checks if an ID has valid format (prefix-timestamp-random).
//
// Contracts (Layer 4):
//   - PRE: id must not be empty
func IsValidID(id string) bool {
	// PRE-CONDITION
	contracts.Pre(id != "", "id must not be empty")

	parts := strings.Split(id, "-")
	if len(parts) != 3 {
		return false
	}

	// Check prefix is non-empty
	if parts[0] == "" {
		return false
	}

	// Check timestamp is 8 digits (YYYYMMDD)
	if len(parts[1]) != 8 {
		return false
	}
	for _, c := range parts[1] {
		if c < '0' || c > '9' {
			return false
		}
	}

	// Check random component is 6 hex chars
	if len(parts[2]) != 6 {
		return false
	}
	for _, c := range parts[2] {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}

	return true
}
