package orchestration

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockArtifact implements Artifact interface for testing
type MockArtifact struct {
	id    string
	aType ArtifactType
	state ArtifactState
	deps  []string
}

func (m *MockArtifact) ID() string { return m.id }
func (m *MockArtifact) Type() ArtifactType { return m.aType }
func (m *MockArtifact) Name() string { return m.id }
func (m *MockArtifact) Description() string { return "" }
func (m *MockArtifact) State() ArtifactState { return m.state }
func (m *MockArtifact) Spec() interface{} { return nil }
func (m *MockArtifact) Dependencies() []string { return m.deps }

func TestDecisionEngine(t *testing.T) {
	reg := NewInMemoryRegistry()
	engine := NewDecisionEngine(reg)
	ctx := context.Background()

	// Case 1: Artifact not found
	_, err := engine.Decide(ctx, "missing")
	assert.Error(t, err)

	// Case 2: Dependency missing
	a1 := &MockArtifact{
		id:    "a1",
		aType: ArtifactFeature,
		state: StatePlanned,
		deps:  []string{"missing_dep"},
	}
	reg.Register(a1)
	
	dec, err := engine.Decide(ctx, "a1")
	require.NoError(t, err) // Should not error, but return Fail decision
	assert.Equal(t, ActionFail, dec.Action)
	assert.Contains(t, dec.Reason, "dependency missing")

	// Case 3: Waiting for dependency
	dep := &MockArtifact{id: "dep", state: StateInProgress}
	a2 := &MockArtifact{
		id:    "a2",
		state: StatePlanned,
		deps:  []string{"dep"},
	}
	reg.Register(dep)
	reg.Register(a2)

	dec, err = engine.Decide(ctx, "a2")
	require.NoError(t, err)
	assert.Equal(t, ActionWait, dec.Action)

	// Case 4: Dependency Complete -> Implement
	dep.state = StateCompleted
	// Note: In a real system we would update registry state, but here pointer mod works for mock
	// Actually, registry stores INTERFACE. If we modify struct behind interface, it reflects.
	
	dec, err = engine.Decide(ctx, "a2")
	require.NoError(t, err)
	assert.Equal(t, ActionImplement, dec.Action)

	// Case 5: Completed -> Validate
	a3 := &MockArtifact{id: "a3", state: StateCompleted}
	reg.Register(a3)
	dec, err = engine.Decide(ctx, "a3")
	require.NoError(t, err)
	assert.Equal(t, ActionValidate, dec.Action)
}

func TestRegistry(t *testing.T) {
	reg := NewInMemoryRegistry()
	a := &MockArtifact{id: "test", aType: ArtifactCode}

	// Register
	err := reg.Register(a)
	require.NoError(t, err)

	// Get
	got, err := reg.Get("test")
	require.NoError(t, err)
	assert.Equal(t, "test", got.ID())

	// List
	list := reg.List()
	assert.Len(t, list, 1)

	// GetByType
	typeList := reg.GetByType(ArtifactCode)
	assert.Len(t, typeList, 1)
	assert.Equal(t, "test", typeList[0].ID())
}

