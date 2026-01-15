package orchestration

import (
	"fmt"
	"sort"
)

// Task represents a work item that can have dependencies
type Task struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Description  string   `json:"description"`
	Effort       string   `json:"effort"`
	Dependencies []string `json:"dependencies,omitempty"`
	Status       TaskStatus `json:"status"`
	Complexity   Complexity `json:"complexity,omitempty"`
}

// TaskStatus represents the execution state of a task
type TaskStatus string

const (
	StatusNotStarted TaskStatus = "NOT_STARTED"
	StatusInProgress TaskStatus = "IN_PROGRESS"
	StatusCompleted  TaskStatus = "COMPLETED"
	StatusBlocked    TaskStatus = "BLOCKED"
)

// Complexity represents the estimated complexity of a task
type Complexity string

const (
	ComplexitySimple      Complexity = "SIMPLE"      // < 2 hours, single agent
	ComplexityModerate    Complexity = "MODERATE"    // 2-8 hours, single agent with planning
	ComplexityComplex     Complexity = "COMPLEX"     // 8-20 hours, multi-agent, recursive decomposition
	ComplexityVeryComplex Complexity = "VERY_COMPLEX" // > 20 hours, multi-phase orchestration
)

// TaskGraph represents a directed acyclic graph of tasks with dependencies
type TaskGraph struct {
	Tasks map[string]*Task
	// edges is an adjacency list: task -> list of dependent task IDs
	edges map[string][]string
	// inDegree tracks the number of incoming edges for each task
	inDegree map[string]int
}

// NewTaskGraph creates an empty task graph
func NewTaskGraph() *TaskGraph {
	return &TaskGraph{
		Tasks:    make(map[string]*Task),
		edges:    make(map[string][]string),
		inDegree: make(map[string]int),
	}
}

// AddTask adds a task to the graph
func (tg *TaskGraph) AddTask(task *Task) error {
	if task.ID == "" {
		return fmt.Errorf("task ID cannot be empty")
	}
	if _, exists := tg.Tasks[task.ID]; exists {
		return fmt.Errorf("task %s already exists", task.ID)
	}

	tg.Tasks[task.ID] = task
	tg.inDegree[task.ID] = 0
	tg.edges[task.ID] = make([]string, 0)

	return nil
}

// AddEdge adds a dependency edge: from (dependency) -> to (dependent task)
func (tg *TaskGraph) AddEdge(from, to string) error {
	_, exists := tg.Tasks[from]
	if !exists {
		return fmt.Errorf("task %s not found", from)
	}

	toTask, exists := tg.Tasks[to]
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

	// Update dependent list in task
	toTask.Dependencies = append(toTask.Dependencies, from)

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
func (tg *TaskGraph) GetDependenciesFor(taskID string) ([]string, error) {
	task, exists := tg.Tasks[taskID]
	if !exists {
		return nil, fmt.Errorf("task %s not found", taskID)
	}

	deps := make([]string, len(task.Dependencies))
	copy(deps, task.Dependencies)
	sort.Strings(deps)
	return deps, nil
}

// GetDependentsFor returns all tasks that depend on this task
func (tg *TaskGraph) GetDependentsFor(taskID string) []string {
	return tg.edges[taskID]
}

// GetCompletedTasks returns all completed tasks
func (tg *TaskGraph) GetCompletedTasks() []string {
	completed := make([]string, 0)
	for taskID, task := range tg.Tasks {
		if task.Status == StatusCompleted {
			completed = append(completed, taskID)
		}
	}
	sort.Strings(completed)
	return completed
}

// GetBlockedTasks returns all tasks that cannot run yet (have incomplete dependencies)
func (tg *TaskGraph) GetBlockedTasks() []string {
	blocked := make([]string, 0)
	completed := make(map[string]bool)
	for _, taskID := range tg.GetCompletedTasks() {
		completed[taskID] = true
	}

	for taskID, task := range tg.Tasks {
		if task.Status == StatusNotStarted || task.Status == StatusBlocked {
			for _, dep := range task.Dependencies {
				if !completed[dep] {
					blocked = append(blocked, taskID)
					break
				}
			}
		}
	}
	sort.Strings(blocked)
	return blocked
}

// GetReadyTasks returns all tasks that can be executed now
func (tg *TaskGraph) GetReadyTasks() []string {
	ready := make([]string, 0)
	completed := make(map[string]bool)
	for _, taskID := range tg.GetCompletedTasks() {
		completed[taskID] = true
	}

	for taskID, task := range tg.Tasks {
		if task.Status != StatusNotStarted {
			continue
		}

		canRun := true
		for _, dep := range task.Dependencies {
			if !completed[dep] {
				canRun = false
				break
			}
		}

		if canRun {
			ready = append(ready, taskID)
		}
	}
	sort.Strings(ready)
	return ready
}

// MarkCompleted marks a task as completed
func (tg *TaskGraph) MarkCompleted(taskID string) error {
	task, exists := tg.Tasks[taskID]
	if !exists {
		return fmt.Errorf("task %s not found", taskID)
	}

	task.Status = StatusCompleted
	return nil
}

// MarkInProgress marks a task as in progress
func (tg *TaskGraph) MarkInProgress(taskID string) error {
	task, exists := tg.Tasks[taskID]
	if !exists {
		return fmt.Errorf("task %s not found", taskID)
	}

	task.Status = StatusInProgress
	return nil
}

// GetCriticalPath returns the longest path through the graph (for project scheduling)
func (tg *TaskGraph) GetCriticalPath() ([]string, error) {
	if err := tg.ValidateDAG(); err != nil {
		return nil, err
	}

	sorted, err := tg.TopologicalSort()
	if err != nil {
		return nil, err
	}

	// For now, return the full sorted path
	// In a real implementation, we would compute estimated durations and find longest path
	return sorted, nil
}

// Summary returns a string summary of the task graph
func (tg *TaskGraph) Summary() string {
	return fmt.Sprintf("TaskGraph: %d tasks, %d edges, Ready: %d, Completed: %d, Blocked: %d",
		len(tg.Tasks),
		tg.EdgeCount(),
		len(tg.GetReadyTasks()),
		len(tg.GetCompletedTasks()),
		len(tg.GetBlockedTasks()),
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
