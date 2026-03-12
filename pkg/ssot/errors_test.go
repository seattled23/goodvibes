package ssot

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

// TestSentinelErrors tests that sentinel errors are defined correctly
func TestSentinelErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		msg  string
	}{
		{"ArtifactNotFound", ErrArtifactNotFound, "artifact not found"},
		{"ArtifactExists", ErrArtifactExists, "artifact already exists"},
		{"DependencyCycle", ErrDependencyCycle, "dependency cycle detected"},
		{"InvalidState", ErrInvalidState, "invalid state transition"},
		{"ValidationFailed", ErrValidationFailed, "validation failed"},
		{"ConstraintViolation", ErrConstraintViolation, "constraint violation"},
		{"DatabaseError", ErrDatabaseError, "database error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err == nil {
				t.Errorf("Expected non-nil error for %s", tt.name)
			}
			if tt.err.Error() != tt.msg {
				t.Errorf("Expected error message %q, got %q", tt.msg, tt.err.Error())
			}
		})
	}
}

// TestValidationError tests ValidationError creation and methods
func TestValidationError(t *testing.T) {
	err := &ValidationError{
		Validator:  "openapi-validator",
		ArtifactID: "art-123",
		Details: map[string]interface{}{
			"line": 42,
			"path": "paths./users.get",
		},
		Err: ErrValidationFailed,
	}

	// Test Error() method
	msg := err.Error()
	if !strings.Contains(msg, "openapi-validator") {
		t.Error("Error message should contain validator name")
	}
	if !strings.Contains(msg, "art-123") {
		t.Error("Error message should contain artifact ID")
	}
	if !strings.Contains(msg, "validation failed") {
		t.Error("Error message should contain underlying error")
	}

	// Test Unwrap() method
	unwrapped := err.Unwrap()
	if !errors.Is(unwrapped, ErrValidationFailed) {
		t.Error("Unwrap should return ErrValidationFailed")
	}
}

// TestValidationErrorWrapping tests error wrapping with errors.Is
func TestValidationErrorWrapping(t *testing.T) {
	err := &ValidationError{
		Validator:  "test-validator",
		ArtifactID: "art-456",
		Details:    map[string]interface{}{},
		Err:        ErrValidationFailed,
	}

	// errors.Is should work with wrapped errors
	if !errors.Is(err, ErrValidationFailed) {
		t.Error("errors.Is should recognize wrapped ErrValidationFailed")
	}

	// Should not match different error types
	if errors.Is(err, ErrDependencyCycle) {
		t.Error("errors.Is should not match different error types")
	}
}

// TestValidationErrorUnwrapping tests error unwrapping with errors.As
func TestValidationErrorUnwrapping(t *testing.T) {
	originalErr := &ValidationError{
		Validator:  "test-validator",
		ArtifactID: "art-789",
		Details: map[string]interface{}{
			"severity": "high",
		},
		Err: ErrValidationFailed,
	}

	// Wrap the error
	wrappedErr := fmt.Errorf("processing failed: %w", originalErr)

	// errors.As should extract the ValidationError
	var valErr *ValidationError
	if !errors.As(wrappedErr, &valErr) {
		t.Fatal("errors.As should extract ValidationError")
	}

	// Verify extracted error has correct fields
	if valErr.Validator != "test-validator" {
		t.Errorf("Expected validator 'test-validator', got %q", valErr.Validator)
	}
	if valErr.ArtifactID != "art-789" {
		t.Errorf("Expected artifact ID 'art-789', got %q", valErr.ArtifactID)
	}
	if severity, ok := valErr.Details["severity"]; !ok || severity != "high" {
		t.Error("Details map not preserved correctly")
	}
}

// TestStateTransitionError tests StateTransitionError creation and methods
func TestStateTransitionError(t *testing.T) {
	err := &StateTransitionError{
		ArtifactID: "art-100",
		FromState:  "planned",
		ToState:    "validated",
		Reason:     "must be completed first",
	}

	msg := err.Error()
	if !strings.Contains(msg, "art-100") {
		t.Error("Error message should contain artifact ID")
	}
	if !strings.Contains(msg, "planned") {
		t.Error("Error message should contain from state")
	}
	if !strings.Contains(msg, "validated") {
		t.Error("Error message should contain to state")
	}
	if !strings.Contains(msg, "must be completed first") {
		t.Error("Error message should contain reason")
	}
}

// TestDependencyError tests DependencyError creation and methods
func TestDependencyError(t *testing.T) {
	err := &DependencyError{
		ArtifactID:   "art-200",
		Dependencies: []string{"dep-1", "dep-2"},
		Err:          ErrDependencyCycle,
	}

	msg := err.Error()
	if !strings.Contains(msg, "art-200") {
		t.Error("Error message should contain artifact ID")
	}
	if !strings.Contains(msg, "dep-1") || !strings.Contains(msg, "dep-2") {
		t.Error("Error message should contain dependencies")
	}
	if !strings.Contains(msg, "dependency cycle detected") {
		t.Error("Error message should contain underlying error")
	}

	// Test Unwrap()
	unwrapped := err.Unwrap()
	if !errors.Is(unwrapped, ErrDependencyCycle) {
		t.Error("Unwrap should return ErrDependencyCycle")
	}
}

// TestDependencyErrorWrapping tests DependencyError with errors.Is
func TestDependencyErrorWrapping(t *testing.T) {
	err := &DependencyError{
		ArtifactID:   "art-300",
		Dependencies: []string{"dep-3"},
		Err:          ErrArtifactNotFound,
	}

	if !errors.Is(err, ErrArtifactNotFound) {
		t.Error("errors.Is should recognize wrapped ErrArtifactNotFound")
	}
}

// TestErrorComposition tests composing multiple error types
func TestErrorComposition(t *testing.T) {
	// Create a dependency error
	depErr := &DependencyError{
		ArtifactID:   "art-400",
		Dependencies: []string{"missing-dep"},
		Err:          ErrArtifactNotFound,
	}

	// Wrap it in a validation error
	valErr := &ValidationError{
		Validator:  "dependency-checker",
		ArtifactID: "art-400",
		Details: map[string]interface{}{
			"missing": []string{"missing-dep"},
		},
		Err: depErr,
	}

	// Should be able to unwrap both
	if !errors.Is(valErr, ErrArtifactNotFound) {
		t.Error("Should be able to unwrap nested errors")
	}

	// Should be able to extract dependency error
	var extractedDepErr *DependencyError
	if !errors.As(valErr, &extractedDepErr) {
		t.Error("Should be able to extract DependencyError from nested error")
	}
}

// TestNilErrorUnwrap tests unwrapping behavior with nil inner errors
func TestNilErrorUnwrap(t *testing.T) {
	// ValidationError with nil Err
	valErr := &ValidationError{
		Validator:  "test",
		ArtifactID: "art-500",
		Details:    map[string]interface{}{},
		Err:        nil,
	}

	unwrapped := valErr.Unwrap()
	if unwrapped != nil {
		t.Error("Unwrapping nil inner error should return nil")
	}

	// DependencyError with nil Err
	depErr := &DependencyError{
		ArtifactID:   "art-600",
		Dependencies: []string{},
		Err:          nil,
	}

	unwrapped = depErr.Unwrap()
	if unwrapped != nil {
		t.Error("Unwrapping nil inner error should return nil")
	}
}

// TestErrorDetailsAccess tests accessing and modifying error details
func TestErrorDetailsAccess(t *testing.T) {
	details := map[string]interface{}{
		"line":     100,
		"column":   50,
		"severity": "error",
	}

	err := &ValidationError{
		Validator:  "syntax-checker",
		ArtifactID: "art-700",
		Details:    details,
		Err:        ErrValidationFailed,
	}

	// Verify details can be accessed
	if line, ok := err.Details["line"]; !ok || line != 100 {
		t.Error("Details should be accessible")
	}

	// Verify details can be modified
	err.Details["fixed"] = true
	if fixed, ok := err.Details["fixed"]; !ok || fixed != true {
		t.Error("Details should be modifiable")
	}
}

// TestErrorChaining tests multiple levels of error wrapping
func TestErrorChaining(t *testing.T) {
	// Create a chain: base -> DependencyError -> ValidationError -> fmt.Errorf
	baseErr := ErrArtifactNotFound

	depErr := &DependencyError{
		ArtifactID:   "art-800",
		Dependencies: []string{"dep-a"},
		Err:          baseErr,
	}

	valErr := &ValidationError{
		Validator:  "chain-validator",
		ArtifactID: "art-800",
		Details:    map[string]interface{}{},
		Err:        depErr,
	}

	topErr := fmt.Errorf("operation failed: %w", valErr)

	// Verify we can still detect the base error
	if !errors.Is(topErr, ErrArtifactNotFound) {
		t.Error("Should be able to detect base error through chain")
	}

	// Verify we can extract intermediate errors
	var extractedVal *ValidationError
	var extractedDep *DependencyError

	if !errors.As(topErr, &extractedVal) {
		t.Error("Should extract ValidationError from chain")
	}
	if !errors.As(topErr, &extractedDep) {
		t.Error("Should extract DependencyError from chain")
	}
}

// BenchmarkValidationErrorCreation benchmarks creating ValidationError
func BenchmarkValidationErrorCreation(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = &ValidationError{
			Validator:  "bench-validator",
			ArtifactID: "art-bench",
			Details: map[string]interface{}{
				"iteration": i,
			},
			Err: ErrValidationFailed,
		}
	}
}

// BenchmarkErrorWrapping benchmarks error wrapping operations
func BenchmarkErrorWrapping(b *testing.B) {
	baseErr := &ValidationError{
		Validator:  "base",
		ArtifactID: "art",
		Details:    map[string]interface{}{},
		Err:        ErrValidationFailed,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = fmt.Errorf("wrapped: %w", baseErr)
	}
}

// BenchmarkErrorUnwrapping benchmarks error unwrapping with errors.As
func BenchmarkErrorUnwrapping(b *testing.B) {
	err := &ValidationError{
		Validator:  "bench",
		ArtifactID: "art",
		Details:    map[string]interface{}{},
		Err:        ErrValidationFailed,
	}
	wrappedErr := fmt.Errorf("wrapped: %w", err)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var valErr *ValidationError
		errors.As(wrappedErr, &valErr)
	}
}
