package ssot

import (
	"testing"
	"time"

	"github.com/seattled23/goodvibes/pkg/orchestration"
	"github.com/stretchr/testify/assert"
)

func TestArtifactWrapper(t *testing.T) {
	now := time.Now()
	entity := &ArtifactEntity{
		ID:          "art-1",
		Type:        orchestration.ArtifactCode,
		Name:        "main.go",
		Description: "Entry point",
		State:       orchestration.StateCompleted,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	// Test ToInterface
	wrapper := entity.ToInterface()
	
	// Test Interface Methods
	assert.Equal(t, "art-1", wrapper.ID())
	assert.Equal(t, orchestration.ArtifactCode, wrapper.Type())
	assert.Equal(t, "main.go", wrapper.Name())
	assert.Equal(t, "Entry point", wrapper.Description())
	assert.Equal(t, orchestration.StateCompleted, wrapper.State())
	
	// Spec returns the underlying entity
	assert.Equal(t, entity, wrapper.Spec())
	
	// Dependencies (currently empty)
	assert.Empty(t, wrapper.Dependencies())
}

func TestArtifactWrapper_PanicsOnNil(t *testing.T) {
	wrapper := &ArtifactWrapper{Entity: nil}

	assert.Panics(t, func() { wrapper.ID() })
	assert.Panics(t, func() { wrapper.Type() })
	assert.Panics(t, func() { wrapper.Name() })
	assert.Panics(t, func() { wrapper.Description() })
	assert.Panics(t, func() { wrapper.State() })
	assert.Panics(t, func() { wrapper.Spec() })
}
