package orchestration

import (
	"fmt"
	"sync"

	"github.com/seattled23/goodvibes/pkg/contracts"
)

// InMemoryRegistry manages all trackable artifacts in memory
type InMemoryRegistry struct {
	mu        sync.RWMutex
	artifacts map[string]Artifact
	index     map[ArtifactType][]string
}

// NewInMemoryRegistry creates a new artifact registry
func NewInMemoryRegistry() *InMemoryRegistry {
	return &InMemoryRegistry{
		artifacts: make(map[string]Artifact),
		index:     make(map[ArtifactType][]string),
	}
}

// Register adds a new artifact to the registry
func (r *InMemoryRegistry) Register(artifact Artifact) error {
	contracts.Pre(artifact != nil, "artifact cannot be nil")
	contracts.Pre(artifact.ID() != "", "artifact ID cannot be empty")

	r.mu.Lock()
	defer r.mu.Unlock()

	id := artifact.ID()
	if _, exists := r.artifacts[id]; exists {
		return fmt.Errorf("artifact %s is already registered", id)
	}

	r.artifacts[id] = artifact
	
	// Update index
	aType := artifact.Type()
	r.index[aType] = append(r.index[aType], id)

	return nil
}

// Get retrieves an artifact by ID
func (r *InMemoryRegistry) Get(id string) (Artifact, error) {
	contracts.Pre(id != "", "id cannot be empty")

	r.mu.RLock()
	defer r.mu.RUnlock()
	
	artifact, exists := r.artifacts[id]
	if !exists {
		return nil, fmt.Errorf("artifact %s not found", id)
	}
	
	return artifact, nil
}

// List returns all registered artifacts
func (r *InMemoryRegistry) List() []Artifact {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	list := make([]Artifact, 0, len(r.artifacts))
	for _, artifact := range r.artifacts {
		list = append(list, artifact)
	}
	
	return list
}

// GetByType returns all artifacts of a specific type
func (r *InMemoryRegistry) GetByType(t ArtifactType) []Artifact {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	ids := r.index[t]
	list := make([]Artifact, 0, len(ids))
	
	for _, id := range ids {
		if artifact, exists := r.artifacts[id]; exists {
			list = append(list, artifact)
		}
	}
	
	return list
}

// Ensure InMemoryRegistry implements Registry interface
var _ Registry = (*InMemoryRegistry)(nil)

