package orchestration

import (
	"context"
)

// Artifact represents any trackable development entity
// This interface generalizes the concept of "Spec" or "File" from legacy OpenSpec.
type Artifact interface {
	// ID returns the unique identifier of the artifact
	ID() string

	// Type returns the type of the artifact
	Type() ArtifactType

	// Name returns a human-readable name for the artifact
	Name() string

	// Description returns a detailed description of the artifact
	Description() string

	// State returns the current lifecycle state
	State() ArtifactState

	// Spec returns the underlying data/specification (JSON-serializable)
	Spec() interface{}

	// Dependencies returns IDs of artifacts this one directly depends on
	Dependencies() []string
}

// ArtifactType represents the category of an artifact
type ArtifactType string

const (
	ArtifactRequirement ArtifactType = "requirement"
	ArtifactFeature     ArtifactType = "feature"
	ArtifactCode        ArtifactType = "code"
	ArtifactTest        ArtifactType = "test"
	ArtifactDoc         ArtifactType = "doc"
	ArtifactValidation  ArtifactType = "validation"
)

// ArtifactState represents the lifecycle state
type ArtifactState string

const (
	StatePlanned    ArtifactState = "planned"
	StateInProgress ArtifactState = "in_progress"
	StateCompleted  ArtifactState = "completed"
	StateValidated  ArtifactState = "validated"
	StateFailed     ArtifactState = "failed"
)

// Task represents a unit of work to be performed on an artifact
type Task interface {
	// ID returns the unique task identifier
	ID() string

	// ArtifactID returns the target artifact ID
	ArtifactID() string

	// Execute performs the task logic
	Execute(ctx context.Context) error

	// Dependencies returns IDs of tasks that must complete before this one
	Dependencies() []string
}

// Registry defines the interface for managing artifacts
type Registry interface {
	// Register adds a new artifact to the registry
	Register(artifact Artifact) error

	// Get retrieves an artifact by ID
	Get(id string) (Artifact, error)

	// List returns all registered artifacts
	List() []Artifact

	// GetByType returns all artifacts of a specific type
	GetByType(t ArtifactType) []Artifact
}
