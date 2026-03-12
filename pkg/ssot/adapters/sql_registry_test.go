package adapters

import (
	"fmt"
	"testing"

	"github.com/seattled23/goodvibes/pkg/orchestration"
	"github.com/seattled23/goodvibes/pkg/ssot"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockArtifact for testing
type MockArtifact struct {
	id    string
	name  string
	desc  string
	aType orchestration.ArtifactType
	state orchestration.ArtifactState
}

func (m *MockArtifact) ID() string                          { return m.id }
func (m *MockArtifact) Name() string                        { return m.name }
func (m *MockArtifact) Description() string                 { return m.desc }
func (m *MockArtifact) Type() orchestration.ArtifactType    { return m.aType }
func (m *MockArtifact) State() orchestration.ArtifactState { return m.state }
func (m *MockArtifact) Spec() interface{}                   { return nil }
func (m *MockArtifact) Dependencies() []string              { return []string{} }

func TestSQLRegistryAdapter(t *testing.T) {
	// Setup test database
	testSSOT, err := ssot.New(":memory:")
	require.NoError(t, err)
	defer testSSOT.Close()
	
	adapter := NewSQLRegistryAdapter(testSSOT.Storage())

	artifact := &MockArtifact{
		id:    "test-1",
		name:  "Test Artifact",
		desc:  "A test artifact",
		aType: orchestration.ArtifactCode,
		state: orchestration.StatePlanned,
	}

	// Test Register
	err = adapter.Register(artifact)
	require.NoError(t, err)

	// Test Get
	got, err := adapter.Get("test-1")
	require.NoError(t, err)
	assert.Equal(t, artifact.ID(), got.ID())
	assert.Equal(t, artifact.Name(), got.Name())
	assert.Equal(t, artifact.State(), got.State())

	// Test List
	list := adapter.List()
	assert.Len(t, list, 1)
	assert.Equal(t, artifact.ID(), list[0].ID())

	// Test GetByType
	typeList := adapter.GetByType(orchestration.ArtifactCode)
	assert.Len(t, typeList, 1)
}

func TestSQLRegistryAdapterAllStates(t *testing.T) {
	testSSOT, err := ssot.New(":memory:")
	require.NoError(t, err)
	defer testSSOT.Close()

	adapter := NewSQLRegistryAdapter(testSSOT.Storage())

	states := []orchestration.ArtifactState{
		orchestration.StatePlanned,
		orchestration.StateInProgress,
		orchestration.StateCompleted,
		orchestration.StateFailed,
		orchestration.StateValidated,
	}

	for i, state := range states {
		artifact := &MockArtifact{
			id:    fmt.Sprintf("test-%d", i),
			name:  fmt.Sprintf("Artifact %d", i),
			desc:  fmt.Sprintf("State: %v", state),
			aType: orchestration.ArtifactCode,
			state: state,
		}

		err := adapter.Register(artifact)
		require.NoError(t, err, "Failed to register artifact with state %v", state)

		// Verify retrieval
		got, err := adapter.Get(artifact.ID())
		require.NoError(t, err)
		assert.Equal(t, artifact.ID(), got.ID())
		assert.Equal(t, artifact.Name(), got.Name())
	}

	// All artifacts should be in the list
	list := adapter.List()
	assert.Len(t, list, len(states))
}

func TestSQLRegistryAdapterDifferentTypes(t *testing.T) {
	testSSOT, err := ssot.New(":memory:")
	require.NoError(t, err)
	defer testSSOT.Close()

	adapter := NewSQLRegistryAdapter(testSSOT.Storage())

	types := []orchestration.ArtifactType{
		orchestration.ArtifactCode,
		orchestration.ArtifactTest,
		orchestration.ArtifactDoc,
	}

	for i, aType := range types {
		artifact := &MockArtifact{
			id:    fmt.Sprintf("test-type-%d", i),
			name:  fmt.Sprintf("Type %v", aType),
			desc:  "Testing different types",
			aType: aType,
			state: orchestration.StatePlanned,
		}

		err := adapter.Register(artifact)
		require.NoError(t, err)
	}

	// Test GetByType for each type
	for _, aType := range types {
		typeList := adapter.GetByType(aType)
		assert.Len(t, typeList, 1, "Expected 1 artifact of type %v", aType)
	}
}

func TestSQLRegistryAdapterEmptyList(t *testing.T) {
	testSSOT, err := ssot.New(":memory:")
	require.NoError(t, err)
	defer testSSOT.Close()

	adapter := NewSQLRegistryAdapter(testSSOT.Storage())

	// Test List on empty registry
	list := adapter.List()
	assert.Empty(t, list)

	// Test GetByType on empty registry
	typeList := adapter.GetByType(orchestration.ArtifactCode)
	assert.Empty(t, typeList)
}

func TestSQLRegistryAdapterGetNonExistent(t *testing.T) {
	testSSOT, err := ssot.New(":memory:")
	require.NoError(t, err)
	defer testSSOT.Close()

	adapter := NewSQLRegistryAdapter(testSSOT.Storage())

	// Try to get non-existent artifact
	_, err = adapter.Get("non-existent-id")
	assert.Error(t, err)
}

func TestNewSQLRegistryAdapter(t *testing.T) {
	testSSOT, err := ssot.New(":memory:")
	require.NoError(t, err)
	defer testSSOT.Close()

	adapter := NewSQLRegistryAdapter(testSSOT.Storage())
	assert.NotNil(t, adapter)
	assert.NotNil(t, adapter.storage)
}