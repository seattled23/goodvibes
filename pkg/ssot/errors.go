package ssot

import (
    "errors"
    "fmt"
)

// Sentinel errors for common conditions
var (
    ErrArtifactNotFound    = errors.New("artifact not found")
    ErrArtifactExists      = errors.New("artifact already exists")
    ErrDependencyCycle     = errors.New("dependency cycle detected")
    ErrInvalidState        = errors.New("invalid state transition")
    ErrValidationFailed    = errors.New("validation failed")
    ErrConstraintViolation = errors.New("constraint violation")
    ErrDatabaseError       = errors.New("database error")
)

// ValidationError wraps validation failures with details
type ValidationError struct {
    Validator string
    ArtifactID string
    Details   map[string]interface{}
    Err       error
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("validation %s failed for artifact %s: %v", e.Validator, e.ArtifactID, e.Err)
}

func (e *ValidationError) Unwrap() error { return e.Err }

// StateTransitionError indicates an invalid state change attempt
type StateTransitionError struct {
    ArtifactID string
    FromState  string
    ToState    string
    Reason     string
}

func (e *StateTransitionError) Error() string {
    return fmt.Sprintf("invalid state transition for %s: %s → %s (%s)",
        e.ArtifactID, e.FromState, e.ToState, e.Reason)
}

// DependencyError indicates a dependency-related problem
type DependencyError struct {
    ArtifactID   string
    Dependencies []string
    Err          error
}

func (e *DependencyError) Error() string {
    return fmt.Sprintf("dependency error for %s (depends on %v): %v",
        e.ArtifactID, e.Dependencies, e.Err)
}

func (e *DependencyError) Unwrap() error { return e.Err }
