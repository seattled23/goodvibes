package adapters

import (
	"context"
	"fmt"
	"time"

	"github.com/seattled23/goodvibes/pkg/contracts"
	"github.com/seattled23/goodvibes/pkg/orchestration"
	"github.com/seattled23/goodvibes/pkg/ssot"
	"github.com/seattled23/goodvibes/pkg/storage"
)

// SQLRegistryAdapter adapts the SQL storage to the orchestration Registry interface.
type SQLRegistryAdapter struct {
	storage storage.Storage
}

// Ensure SQLRegistryAdapter implements orchestration.Registry interface
var _ orchestration.Registry = (*SQLRegistryAdapter)(nil)

// NewSQLRegistryAdapter creates a new adapter.
func NewSQLRegistryAdapter(store storage.Storage) *SQLRegistryAdapter {
	contracts.Pre(store != nil, "storage cannot be nil")
	return &SQLRegistryAdapter{storage: store}
}

// Register persists an artifact to the database.
//
// Layer 4: Contracts enforced (Pre/Post)
func (a *SQLRegistryAdapter) Register(artifact orchestration.Artifact) error {
	contracts.Pre(artifact != nil, "artifact cannot be nil")
	contracts.Pre(artifact.ID() != "", "artifact ID cannot be empty")

	// Create storage artifact
	sa := &storage.Artifact{
		ID:          artifact.ID(),
		Type:        storage.ArtifactType(artifact.Type()),
		Name:        artifact.Name(),
		Description: artifact.Description(),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Convert State to Status
	switch artifact.State() {
	case orchestration.StatePlanned:
		sa.Status = storage.ArtifactStatusPending
	case orchestration.StateInProgress:
		sa.Status = storage.ArtifactStatusInProgress
	case orchestration.StateCompleted:
		sa.Status = storage.ArtifactStatusCompleted
	case orchestration.StateFailed:
		sa.Status = storage.ArtifactStatusFailed
	case orchestration.StateValidated:
		sa.Status = storage.ArtifactStatusCompleted // Or should we have a Validated status in storage?
	default:
		sa.Status = storage.ArtifactStatusPending
	}

	err := a.storage.CreateArtifact(context.Background(), sa)
	if err != nil {
		return fmt.Errorf("failed to register artifact: %w", err)
	}

	return nil
}

// Get retrieves an artifact from the database.
func (a *SQLRegistryAdapter) Get(id string) (orchestration.Artifact, error) {
	contracts.Pre(id != "", "id cannot be empty")

	sa, err := a.storage.GetArtifact(context.Background(), id)
	if err != nil {
		return nil, err
	}

	// Convert storage.Artifact -> orchestration.Artifact
	entity := &ssot.ArtifactEntity{
		ID:          sa.ID,
		Type:        orchestration.ArtifactType(sa.Type),
		Name:        sa.Name,
		Description: sa.Description,
		Path:        sa.Path,
		ContentHash: sa.ContentHash,
		CreatedAt:   sa.CreatedAt,
		UpdatedAt:   sa.UpdatedAt,
	}

	// Map status back to state
	switch sa.Status {
	case storage.ArtifactStatusPending:
		entity.State = orchestration.StatePlanned
	case storage.ArtifactStatusInProgress:
		entity.State = orchestration.StateInProgress
	case storage.ArtifactStatusCompleted:
		entity.State = orchestration.StateCompleted
	case storage.ArtifactStatusFailed:
		entity.State = orchestration.StateFailed
	}

	return entity.ToInterface(), nil
}

// List returns all artifacts (warning: could be large).
func (a *SQLRegistryAdapter) List() []orchestration.Artifact {
	list, err := a.storage.ListArtifacts(context.Background(), nil)
	if err != nil {
		return []orchestration.Artifact{}
	}

	result := make([]orchestration.Artifact, len(list))
	for i, sa := range list {
		entity := &ssot.ArtifactEntity{
			ID:          sa.ID,
			Type:        orchestration.ArtifactType(sa.Type),
			Name:        sa.Name,
			Description: sa.Description,
			Path:        sa.Path,
			ContentHash: sa.ContentHash,
			CreatedAt:   sa.CreatedAt,
			UpdatedAt:   sa.UpdatedAt,
		}
		// Map status back to state
		switch sa.Status {
		case storage.ArtifactStatusPending:
			entity.State = orchestration.StatePlanned
		case storage.ArtifactStatusInProgress:
			entity.State = orchestration.StateInProgress
		case storage.ArtifactStatusCompleted:
			entity.State = orchestration.StateCompleted
		case storage.ArtifactStatusFailed:
			entity.State = orchestration.StateFailed
		}
		result[i] = entity.ToInterface()
	}
	return result
}

// GetByType returns artifacts of a specific type.
func (a *SQLRegistryAdapter) GetByType(t orchestration.ArtifactType) []orchestration.Artifact {
	sType := storage.ArtifactType(t)
	filter := &storage.ArtifactFilter{Type: &sType}

	list, err := a.storage.ListArtifacts(context.Background(), filter)
	if err != nil {
		return []orchestration.Artifact{}
	}

	result := make([]orchestration.Artifact, len(list))
	for i, sa := range list {
		entity := &ssot.ArtifactEntity{
			ID:          sa.ID,
			Type:        orchestration.ArtifactType(sa.Type),
			Name:        sa.Name,
			Description: sa.Description,
			Path:        sa.Path,
			ContentHash: sa.ContentHash,
			CreatedAt:   sa.CreatedAt,
			UpdatedAt:   sa.UpdatedAt,
		}
		// Map status back to state
		switch sa.Status {
		case storage.ArtifactStatusPending:
			entity.State = orchestration.StatePlanned
		case storage.ArtifactStatusInProgress:
			entity.State = orchestration.StateInProgress
		case storage.ArtifactStatusCompleted:
			entity.State = orchestration.StateCompleted
		case storage.ArtifactStatusFailed:
			entity.State = orchestration.StateFailed
		}
		result[i] = entity.ToInterface()
	}
	return result
}
