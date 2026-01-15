package orchestration

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockTask implements Task interface for testing
type MockTask struct {
	id           string
	artifactID   string
	dependencies []string
	executed     bool
	shouldFail   bool
}

func (m *MockTask) ID() string { return m.id }
func (m *MockTask) ArtifactID() string { return m.artifactID }
func (m *MockTask) Execute(ctx context.Context) error {
	if m.shouldFail {
		return errors.New("task failure")
	}
	m.executed = true
	return nil
}
func (m *MockTask) Dependencies() []string { return m.dependencies }

func TestNewTaskGraph(t *testing.T) {
	tg := NewTaskGraph()
	assert.NotNil(t, tg)
	assert.Empty(t, tg.Tasks)
}

func TestAddTask(t *testing.T) {
	tg := NewTaskGraph()
	task := &MockTask{id: "task1"}

	err := tg.AddTask(task)
	require.NoError(t, err)
	assert.Equal(t, 1, len(tg.Tasks))

	// Test duplicate
	err = tg.AddTask(task)
	assert.Error(t, err)
}

func TestAddEdge(t *testing.T) {
	tg := NewTaskGraph()
	t1 := &MockTask{id: "t1"}
	t2 := &MockTask{id: "t2"}

	tg.AddTask(t1)
	tg.AddTask(t2)

	err := tg.AddEdge("t1", "t2")
	require.NoError(t, err)

	// Verify internal state
	assert.Contains(t, tg.edges["t1"], "t2")
	assert.Equal(t, 1, tg.inDegree["t2"])
}

func TestTopologicalSort(t *testing.T) {
	tg := NewTaskGraph()
	// A -> B -> C
	tg.AddTask(&MockTask{id: "A"})
	tg.AddTask(&MockTask{id: "B"})
	tg.AddTask(&MockTask{id: "C"})

	tg.AddEdge("A", "B")
	tg.AddEdge("B", "C")

	order, err := tg.TopologicalSort()
	require.NoError(t, err)
	assert.Equal(t, []string{"A", "B", "C"}, order)
}

func TestCycleDetection(t *testing.T) {
	tg := NewTaskGraph()
	// A -> B -> A
	tg.AddTask(&MockTask{id: "A"})
	tg.AddTask(&MockTask{id: "B"})

	tg.AddEdge("A", "B")
	tg.AddEdge("B", "A")

	_, err := tg.TopologicalSort()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cycle detected")
}

func TestGetDependenciesFor(t *testing.T) {
	tg := NewTaskGraph()
	tg.AddTask(&MockTask{id: "A"})
	tg.AddTask(&MockTask{id: "B"})
	tg.AddTask(&MockTask{id: "C"})

	// A -> C, B -> C
	tg.AddEdge("A", "C")
	tg.AddEdge("B", "C")

	deps, err := tg.GetDependenciesFor("C")
	require.NoError(t, err)
	assert.Equal(t, []string{"A", "B"}, deps)
}

