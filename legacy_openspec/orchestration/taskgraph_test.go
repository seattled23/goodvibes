package orchestration

import (
	"testing"
)

func TestTaskGraphAddTask(t *testing.T) {
	tg := NewTaskGraph()
	
	task := &Task{
		ID:   "task-1",
		Name: "Test Task",
	}
	
	err := tg.AddTask(task)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	if _, exists := tg.Tasks[task.ID]; !exists {
		t.Error("task not added to graph")
	}
}

func TestTaskGraphAddTaskDuplicate(t *testing.T) {
	tg := NewTaskGraph()
	
	task := &Task{ID: "task-1", Name: "Task"}
	tg.AddTask(task)
	
	err := tg.AddTask(task)
	if err == nil {
		t.Error("expected error for duplicate task")
	}
}

func TestTaskGraphAddTaskEmptyID(t *testing.T) {
	tg := NewTaskGraph()
	
	task := &Task{ID: "", Name: "Task"}
	err := tg.AddTask(task)
	
	if err == nil {
		t.Error("expected error for empty ID")
	}
}

func TestTaskGraphAddEdge(t *testing.T) {
	tg := NewTaskGraph()
	
	task1 := &Task{ID: "task-1", Name: "Task 1"}
	task2 := &Task{ID: "task-2", Name: "Task 2"}
	
	tg.AddTask(task1)
	tg.AddTask(task2)
	
	err := tg.AddEdge("task-1", "task-2")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	// Check that task-2 now depends on task-1
	if len(task2.Dependencies) != 1 || task2.Dependencies[0] != "task-1" {
		t.Error("dependency not set correctly")
	}
	
	// Check inDegree
	if tg.inDegree["task-2"] != 1 {
		t.Errorf("expected in-degree 1, got %d", tg.inDegree["task-2"])
	}
}

func TestTaskGraphValidateDAGNoErrors(t *testing.T) {
	tg := NewTaskGraph()
	
	task1 := &Task{ID: "task-1"}
	task2 := &Task{ID: "task-2"}
	task3 := &Task{ID: "task-3"}
	
	tg.AddTask(task1)
	tg.AddTask(task2)
	tg.AddTask(task3)
	
	tg.AddEdge("task-1", "task-2")
	tg.AddEdge("task-2", "task-3")
	
	err := tg.ValidateDAG()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestTaskGraphValidateDAGCycle(t *testing.T) {
	tg := NewTaskGraph()
	
	task1 := &Task{ID: "task-1"}
	task2 := &Task{ID: "task-2"}
	task3 := &Task{ID: "task-3"}
	
	tg.AddTask(task1)
	tg.AddTask(task2)
	tg.AddTask(task3)
	
	tg.AddEdge("task-1", "task-2")
	tg.AddEdge("task-2", "task-3")
	tg.AddEdge("task-3", "task-1") // Create cycle
	
	err := tg.ValidateDAG()
	if err == nil {
		t.Error("expected error for cycle detection")
	}
}

func TestTaskGraphTopologicalSort(t *testing.T) {
	tg := NewTaskGraph()
	
	// Create diamond graph: 1 -> 2,3 -> 4
	for i := 1; i <= 4; i++ {
		task := &Task{ID: string(rune('0' + i))}
		tg.AddTask(task)
	}
	
	tg.AddEdge("1", "2")
	tg.AddEdge("1", "3")
	tg.AddEdge("2", "4")
	tg.AddEdge("3", "4")
	
	sorted, err := tg.TopologicalSort()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	// Verify dependencies come before dependents
	pos := make(map[string]int)
	for i, id := range sorted {
		pos[id] = i
	}
	
	if pos["1"] >= pos["2"] || pos["1"] >= pos["3"] {
		t.Error("task 1 should come before 2 and 3")
	}
	
	if pos["2"] >= pos["4"] || pos["3"] >= pos["4"] {
		t.Error("tasks 2 and 3 should come before 4")
	}
}

func TestTaskGraphGetIndependentTasks(t *testing.T) {
	tg := NewTaskGraph()
	
	for i := 1; i <= 3; i++ {
		task := &Task{ID: string(rune('0' + i))}
		tg.AddTask(task)
	}
	
	tg.AddEdge("1", "2")
	
	independent := tg.GetIndependentTasks()
	
	// Should be 1 and 3 (no dependencies)
	if len(independent) != 2 {
		t.Errorf("expected 2 independent tasks, got %d", len(independent))
	}
	
	expected := map[string]bool{"1": true, "3": true}
	for _, id := range independent {
		if !expected[id] {
			t.Errorf("unexpected independent task: %s", id)
		}
	}
}

func TestTaskGraphGetDependenciesFor(t *testing.T) {
	tg := NewTaskGraph()
	
	task1 := &Task{ID: "task-1"}
	task2 := &Task{ID: "task-2"}
	task3 := &Task{ID: "task-3"}
	
	tg.AddTask(task1)
	tg.AddTask(task2)
	tg.AddTask(task3)
	
	tg.AddEdge("task-1", "task-3")
	tg.AddEdge("task-2", "task-3")
	
	deps, err := tg.GetDependenciesFor("task-3")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	if len(deps) != 2 {
		t.Errorf("expected 2 dependencies, got %d", len(deps))
	}
}

func TestTaskGraphGetDependentsFor(t *testing.T) {
	tg := NewTaskGraph()
	
	task1 := &Task{ID: "task-1"}
	task2 := &Task{ID: "task-2"}
	task3 := &Task{ID: "task-3"}
	
	tg.AddTask(task1)
	tg.AddTask(task2)
	tg.AddTask(task3)
	
	tg.AddEdge("task-1", "task-2")
	tg.AddEdge("task-1", "task-3")
	
	dependents := tg.GetDependentsFor("task-1")
	
	if len(dependents) != 2 {
		t.Errorf("expected 2 dependents, got %d", len(dependents))
	}
}

func TestTaskGraphMarkCompleted(t *testing.T) {
	tg := NewTaskGraph()
	
	task := &Task{ID: "task-1", Status: StatusNotStarted}
	tg.AddTask(task)
	
	err := tg.MarkCompleted("task-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	if task.Status != StatusCompleted {
		t.Errorf("expected status COMPLETED, got %s", task.Status)
	}
}

func TestTaskGraphGetReadyTasks(t *testing.T) {
	tg := NewTaskGraph()
	
	task1 := &Task{ID: "task-1", Status: StatusNotStarted}
	task2 := &Task{ID: "task-2", Status: StatusNotStarted}
	task3 := &Task{ID: "task-3", Status: StatusNotStarted}
	
	tg.AddTask(task1)
	tg.AddTask(task2)
	tg.AddTask(task3)
	
	// task-1 has no deps, task-2 depends on task-1
	tg.AddEdge("task-1", "task-2")
	
	// Initially, only task-1 and task-3 are ready
	ready := tg.GetReadyTasks()
	if len(ready) != 2 {
		t.Errorf("expected 2 ready tasks, got %d", len(ready))
	}
	
	// Complete task-1, now task-2 should be ready
	tg.MarkCompleted("task-1")
	ready = tg.GetReadyTasks()
	if len(ready) != 2 {
		t.Errorf("after completing task-1, expected 2 ready tasks, got %d", len(ready))
	}
}

func TestTaskGraphGetBlockedTasks(t *testing.T) {
	tg := NewTaskGraph()
	
	task1 := &Task{ID: "task-1", Status: StatusNotStarted}
	task2 := &Task{ID: "task-2", Status: StatusNotStarted}
	
	tg.AddTask(task1)
	tg.AddTask(task2)
	
	tg.AddEdge("task-1", "task-2")
	
	blocked := tg.GetBlockedTasks()
	
	if len(blocked) != 1 || blocked[0] != "task-2" {
		t.Errorf("expected task-2 to be blocked, got %v", blocked)
	}
	
	// Complete task-1
	tg.MarkCompleted("task-1")
	blocked = tg.GetBlockedTasks()
	
	if len(blocked) != 0 {
		t.Errorf("expected no blocked tasks after completion, got %v", blocked)
	}
}

func TestTaskGraphSummary(t *testing.T) {
	tg := NewTaskGraph()
	
	task1 := &Task{ID: "task-1"}
	task2 := &Task{ID: "task-2"}
	
	tg.AddTask(task1)
	tg.AddTask(task2)
	tg.AddEdge("task-1", "task-2")
	
	summary := tg.Summary()
	
	if summary == "" {
		t.Error("expected non-empty summary")
	}
	
	if tg.EdgeCount() != 1 {
		t.Errorf("expected 1 edge, got %d", tg.EdgeCount())
	}
}

func TestTaskGraphComplexDAG(t *testing.T) {
	// Build a complex graph
	//     1
	//    / \
	//   2   3
	//  /|   |\
	// 4 5   6 7
	//  \ \ / /
	//   \ X /
	//    8 9
	
	tg := NewTaskGraph()
	
	for i := 1; i <= 9; i++ {
		task := &Task{ID: string(rune('0' + i))}
		tg.AddTask(task)
	}
	
	// Chain 1: 1 -> 2 -> 4 -> 8, 1 -> 2 -> 5 -> 9
	tg.AddEdge("1", "2")
	tg.AddEdge("2", "4")
	tg.AddEdge("4", "8")
	tg.AddEdge("2", "5")
	tg.AddEdge("5", "9")
	
	// Chain 2: 1 -> 3 -> 6 -> 8, 1 -> 3 -> 7 -> 9
	tg.AddEdge("1", "3")
	tg.AddEdge("3", "6")
	tg.AddEdge("6", "8")
	tg.AddEdge("3", "7")
	tg.AddEdge("7", "9")
	
	// Should have no cycles
	err := tg.ValidateDAG()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	// Should be able to topologically sort
	sorted, err := tg.TopologicalSort()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	if len(sorted) != 9 {
		t.Errorf("expected 9 tasks in sort, got %d", len(sorted))
	}
}
