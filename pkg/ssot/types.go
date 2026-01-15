package ssot

import (
	"time"

	"github.com/seattled23/goodvibes/pkg/contracts"
	"github.com/seattled23/goodvibes/pkg/orchestration"
)

// ArtifactEntity represents the storage model for an artifact
// Maps to the 'artifacts' table in SQLite
type ArtifactEntity struct {
	ID          string                     `json:"id" db:"id"`
	Type        orchestration.ArtifactType `json:"type" db:"type"`
	Name        string                     `json:"name" db:"name"`
	Description string                     `json:"description" db:"description"`
	Path        string                     `json:"path" db:"path"`
	ContentHash string                     `json:"content_hash" db:"content_hash"`
	State       orchestration.ArtifactState `json:"status" db:"status"` // DB uses 'status', code uses 'state'
	CreatedAt   time.Time                  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time                  `json:"updated_at" db:"updated_at"`
}

// ToArtifact converts the storage entity to the orchestration interface
// Note: This requires a wrapper struct that implements orchestration.Artifact
func (e *ArtifactEntity) ToInterface() orchestration.Artifact {
	return &ArtifactWrapper{Entity: e}
}

// ArtifactWrapper implements orchestration.Artifact
type ArtifactWrapper struct {
	Entity *ArtifactEntity
}

func (w *ArtifactWrapper) ID() string {
	contracts.Pre(w.Entity != nil, "entity cannot be nil")
	return w.Entity.ID
}

func (w *ArtifactWrapper) Type() orchestration.ArtifactType {
	contracts.Pre(w.Entity != nil, "entity cannot be nil")
	return w.Entity.Type
}

func (w *ArtifactWrapper) Name() string {
	contracts.Pre(w.Entity != nil, "entity cannot be nil")
	return w.Entity.Name
}

func (w *ArtifactWrapper) Description() string {
	contracts.Pre(w.Entity != nil, "entity cannot be nil")
	return w.Entity.Description
}

func (w *ArtifactWrapper) State() orchestration.ArtifactState {
	contracts.Pre(w.Entity != nil, "entity cannot be nil")
	return w.Entity.State
}

func (w *ArtifactWrapper) Spec() interface{} {
	contracts.Pre(w.Entity != nil, "entity cannot be nil")
	return w.Entity
}

func (w *ArtifactWrapper) Dependencies() []string {
	// Dependencies are managed separately via the Relationships table
	// and accessed through the Storage.GetRelationships() method.
	// This method returns an empty list for the lightweight interface wrapper.
	return []string{}
}