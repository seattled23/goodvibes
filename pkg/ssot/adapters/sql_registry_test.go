package adapters

import (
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