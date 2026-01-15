package orchestration

import (
	"fmt"
	"sort"

	"github.com/seattled23/goodvibes/pkg/contracts"
)

// TaskGraph represents a directed acyclic graph of tasks with dependencies
// Refactored to use the generic Task interface
type TaskGraph struct {
	Tasks map[string]Task
	// edges is an adjacency list: task -> list of dependent task IDs
	edges map[string][]string
	// inDegree tracks the number of incoming edges for each task
	inDegree map[string]int
}

// NewTaskGraph creates an empty task graph
func NewTaskGraph() *TaskGraph {
	return &TaskGraph{
		Tasks:    make(map[string]Task),
		edges:    make(map[string][]string),
		inDegree: make(map[string]int),
	}
}

// AddTask adds a task to the graph
func (tg *TaskGraph) AddTask(task Task) error {
	contracts.Pre(task != nil, "task cannot be nil")
	contracts.Pre(task.ID() != "", "task ID cannot be empty")

	if _, exists := tg.Tasks[task.ID()]; exists {
		return fmt.Errorf("task %s already exists", task.ID())
	}

	tg.Tasks[task.ID()] = task
	tg.inDegree[task.ID()] = 0
	tg.edges[task.ID()] = make([]string, 0)

	return nil
}

// AddEdge adds a dependency edge: from (dependency) -> to (dependent task)
func (tg *TaskGraph) AddEdge(from, to string) error {
	contracts.Pre(from != "", "from ID cannot be empty")
	contracts.Pre(to != "", "to ID cannot be empty")
	contracts.Pre(from != to, "cannot add self-loop")

	_, exists := tg.Tasks[from]
	if !exists {
		return fmt.Errorf("task %s not found", from)
	}

	_, exists = tg.Tasks[to]
	if !exists {
		return fmt.Errorf("task %s not found", to)
	}

	// Check if edge already exists
	for _, existing := range tg.edges[from] {
		if existing == to {
			return fmt.Errorf("edge %s -> %s already exists", from, to)
		}
	}

	tg.edges[from] = append(tg.edges[from], to)
	tg.inDegree[to]++

	return nil
}

// ValidateDAG checks for cycles and returns an error if the graph is not a DAG
func (tg *TaskGraph) ValidateDAG() error {
	visited := make(map[string]bool)
	recStack := make(map[string]bool)

	for taskID := range tg.Tasks {
		if !visited[taskID] {
			if hasCycle := tg.hasCycleDFS(taskID, visited, recStack); hasCycle {
				return fmt.Errorf("cycle detected in task graph starting from %s", taskID)
			}
		}
	}

	return nil
}

// hasCycleDFS performs DFS to detect cycles
func (tg *TaskGraph) hasCycleDFS(taskID string, visited, recStack map[string]bool) bool {
	visited[taskID] = true
	recStack[taskID] = true

	for _, dependent := range tg.edges[taskID] {
		if !visited[dependent] {
			if tg.hasCycleDFS(dependent, visited, recStack) {
				return true
			}
		} else if recStack[dependent] {
			return true
		}
	}

	recStack[taskID] = false
	return false
}

// TopologicalSort returns tasks in execution order (dependencies first)
func (tg *TaskGraph) TopologicalSort() ([]string, error) {
	// Validate DAG first
	if err := tg.ValidateDAG(); err != nil {
		return nil, err
	}

	// Kahn's algorithm
	inDegree := make(map[string]int)
	for taskID, degree := range tg.inDegree {
		inDegree[taskID] = degree
	}

	queue := make([]string, 0)
	for taskID, degree := range inDegree {
		if degree == 0 {
			queue = append(queue, taskID)
		}
	}

	sort.Strings(queue) // Deterministic ordering

	result := make([]string, 0, len(tg.Tasks))

	for len(queue) > 0 {
		// Dequeue
		current := queue[0]
		queue = queue[1:]
		result = append(result, current)

		// Process outgoing edges
		for _, dependent := range tg.edges[current] {
			inDegree[dependent]--
			if inDegree[dependent] == 0 {
				queue = append(queue, dependent)
				sort.Strings(queue) // Maintain sorted order
			}
		}
	}

	// Check if all tasks were processed
	if len(result) != len(tg.Tasks) {
		return nil, fmt.Errorf("topological sort failed: %d tasks processed, %d total", len(result), len(tg.Tasks))
	}

	return result, nil
}

// GetIndependentTasks returns all tasks with no dependencies (can run in parallel)
func (tg *TaskGraph) GetIndependentTasks() []string {
	independent := make([]string, 0)
	for taskID, degree := range tg.inDegree {
		if degree == 0 {
			independent = append(independent, taskID)
		}
	}
	sort.Strings(independent)
	return independent
}

// GetDependenciesFor returns all direct dependencies of a task
// Note: This relies on the Graph's edge list, not the Task's internal state
func (tg *TaskGraph) GetDependenciesFor(taskID string) ([]string, error) {
	_, exists := tg.Tasks[taskID]
	if !exists {
		return nil, fmt.Errorf("task %s not found", taskID)
	}

	// In the adjacency list, edges are From -> To.
	// So to find dependencies OF taskID, we need to find all nodes X where X -> taskID.
	// The `edges` map stores X -> [Y, Z].
	// This makes "GetDependencies" (parents) slow (O(V+E)) unless we store reverse edges.
	
	// Optimization: Build reverse lookup or iterate.
	// Since original code stored Dependencies in the Task struct, it was fast.
	// Here, we should probably stick to the Graph structure being the truth.
	
	deps := make([]string, 0)
	for from, tos := range tg.edges {
		for _, to := range tos {
			if to == taskID {
				deps = append(deps, from)
			}
		}
	}
	sort.Strings(deps)
	return deps, nil
}

// GetDependentsFor returns all tasks that depend on this task
func (tg *TaskGraph) GetDependentsFor(taskID string) []string {
	return tg.edges[taskID]
}

// Summary returns a string summary of the task graph
func (tg *TaskGraph) Summary() string {
	return fmt.Sprintf("TaskGraph: %d tasks, %d edges",
		len(tg.Tasks),
		tg.EdgeCount(),
	)
}

// EdgeCount returns the total number of edges in the graph
func (tg *TaskGraph) EdgeCount() int {
	count := 0
	for _, dependents := range tg.edges {
		count += len(dependents)
	}
	return count
}