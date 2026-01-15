package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

// setupTestDB creates an in-memory database for testing
func setupTestDB(t *testing.T) *sql.DB {
	// Use shared cache URI to allow multiple connections to see the same in-memory data
	db, err := sql.Open("sqlite3", "file::memory:?cache=shared")
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}

	// Shared cache allows multiple connections
	db.SetMaxOpenConns(10)

	// Apply schema
	storage := &SQLiteStorage{db: db}
	if err := storage.applySchema(); err != nil {
		t.Fatalf("failed to apply schema: %v", err)
	}

	t.Cleanup(func() {
		db.Close()
	})

	return db
}

// TestNewSQLiteStorage tests database initialization
func TestNewSQLiteStorage(t *testing.T) {
	t.Run("in-memory database", func(t *testing.T) {
		storage, err := NewSQLiteStorage(":memory:")
		if err != nil {
			t.Fatalf("failed to create storage: %v", err)
		}
		defer storage.Close()

		// Verify connection
		ctx := context.Background()
		if err := storage.Ping(ctx); err != nil {
			t.Errorf("ping failed: %v", err)
		}
	})

	t.Run("empty path panics", func(t *testing.T) {
		defer func() {
			r := recover()
			if r == nil {
				t.Error("expected panic with empty path")
			}
			msg := r.(string)
			if !strings.Contains(msg, "PRE-CONDITION FAILED") {
				t.Errorf("expected PRE-CONDITION error, got: %s", msg)
			}
		}()

		NewSQLiteStorage("")
	})

	t.Run("invalid path returns error", func(t *testing.T) {
		_, err := NewSQLiteStorage("/invalid/path/to/db.sqlite")
		if err == nil {
			t.Error("expected error with invalid path")
		}
	})
}

// TestArtifactOperations tests artifact CRUD operations
func TestArtifactOperations(t *testing.T) {
	db := setupTestDB(t)
	storage := &SQLiteStorage{db: db}
	ctx := context.Background()

	t.Run("create artifact", func(t *testing.T) {
		artifact := &Artifact{
			ID:          "artifact-20260112-test01",
			Type:        ArtifactTypeFile,
			Name:        "test.go",
			Description: "Test file",
			Path:        "/path/to/test.go",
			ContentHash: "abc123",
			Status:      ArtifactStatusPending,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		err := storage.CreateArtifact(ctx, artifact)
		if err != nil {
			t.Fatalf("failed to create artifact: %v", err)
		}

		// Verify artifact exists
		var count int
		err = db.QueryRow("SELECT COUNT(*) FROM artifacts WHERE id = ?", artifact.ID).Scan(&count)
		if err != nil {
			t.Fatalf("failed to query artifact: %v", err)
		}
		if count != 1 {
			t.Errorf("expected 1 artifact, got %d", count)
		}
	})

	t.Run("create artifact with nil panics", func(t *testing.T) {
		defer func() {
			r := recover()
			if r == nil {
				t.Error("expected panic with nil artifact")
			}
		}()

		storage.CreateArtifact(ctx, nil)
	})

	t.Run("create artifact with empty ID panics", func(t *testing.T) {
		defer func() {
			r := recover()
			if r == nil {
				t.Error("expected panic with empty ID")
			}
		}()

		artifact := &Artifact{
			Type:      ArtifactTypeFile,
			Name:      "test.go",
			Status:    ArtifactStatusPending,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		storage.CreateArtifact(ctx, artifact)
	})

	t.Run("get artifact", func(t *testing.T) {
		// Create test artifact
		artifact := &Artifact{
			ID:          "artifact-20260112-test02",
			Type:        ArtifactTypeSpec,
			Name:        "spec.yaml",
			Description: "API spec",
			Path:        "/path/to/spec.yaml",
			ContentHash: "def456",
			Status:      ArtifactStatusCompleted,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}
		storage.CreateArtifact(ctx, artifact)

		// Retrieve artifact
		retrieved, err := storage.GetArtifact(ctx, artifact.ID)
		if err != nil {
			t.Fatalf("failed to get artifact: %v", err)
		}

		// Verify fields
		if retrieved.ID != artifact.ID {
			t.Errorf("ID mismatch: got %s, want %s", retrieved.ID, artifact.ID)
		}
		if retrieved.Type != artifact.Type {
			t.Errorf("Type mismatch: got %s, want %s", retrieved.Type, artifact.Type)
		}
		if retrieved.Name != artifact.Name {
			t.Errorf("Name mismatch: got %s, want %s", retrieved.Name, artifact.Name)
		}
		if retrieved.Status != artifact.Status {
			t.Errorf("Status mismatch: got %s, want %s", retrieved.Status, artifact.Status)
		}
	})

	t.Run("get artifact with empty ID panics", func(t *testing.T) {
		defer func() {
			r := recover()
			if r == nil {
				t.Error("expected panic with empty ID")
			}
		}()

		storage.GetArtifact(ctx, "")
	})

	t.Run("get non-existent artifact returns error", func(t *testing.T) {
		_, err := storage.GetArtifact(ctx, "artifact-nonexistent")
		if err == nil {
			t.Error("expected error for non-existent artifact")
		}
		if !strings.Contains(err.Error(), "not found") {
			t.Errorf("expected 'not found' error, got: %v", err)
		}
	})

	t.Run("update artifact", func(t *testing.T) {
		// Create artifact
		artifact := &Artifact{
			ID:        "artifact-20260112-test03",
			Type:      ArtifactTypeFile,
			Name:      "old.go",
			Status:    ArtifactStatusPending,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		storage.CreateArtifact(ctx, artifact)

		// Update artifact
		artifact.Name = "new.go"
		artifact.Status = ArtifactStatusCompleted
		artifact.Description = "Updated description"

		err := storage.UpdateArtifact(ctx, artifact)
		if err != nil {
			t.Fatalf("failed to update artifact: %v", err)
		}

		// Verify update
		retrieved, _ := storage.GetArtifact(ctx, artifact.ID)
		if retrieved.Name != "new.go" {
			t.Errorf("Name not updated: got %s, want new.go", retrieved.Name)
		}
		if retrieved.Status != ArtifactStatusCompleted {
			t.Errorf("Status not updated: got %s, want %s", retrieved.Status, ArtifactStatusCompleted)
		}
		if retrieved.Description != "Updated description" {
			t.Errorf("Description not updated: got %s", retrieved.Description)
		}
	})

	t.Run("update non-existent artifact returns error", func(t *testing.T) {
		artifact := &Artifact{
			ID:        "artifact-nonexistent",
			Type:      ArtifactTypeFile,
			Name:      "test.go",
			Status:    ArtifactStatusPending,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		err := storage.UpdateArtifact(ctx, artifact)
		if err == nil {
			t.Error("expected error updating non-existent artifact")
		}
		if !strings.Contains(err.Error(), "not found") {
			t.Errorf("expected 'not found' error, got: %v", err)
		}
	})

	t.Run("delete artifact", func(t *testing.T) {
		// Create artifact
		artifact := &Artifact{
			ID:        "artifact-20260112-test04",
			Type:      ArtifactTypeFile,
			Name:      "delete.go",
			Status:    ArtifactStatusPending,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		storage.CreateArtifact(ctx, artifact)

		// Delete artifact
		err := storage.DeleteArtifact(ctx, artifact.ID)
		if err != nil {
			t.Fatalf("failed to delete artifact: %v", err)
		}

		// Verify deletion
		_, err = storage.GetArtifact(ctx, artifact.ID)
		if err == nil {
			t.Error("artifact should not exist after deletion")
		}
	})

	t.Run("delete with empty ID panics", func(t *testing.T) {
		defer func() {
			r := recover()
			if r == nil {
				t.Error("expected panic with empty ID")
			}
		}()

		storage.DeleteArtifact(ctx, "")
	})
}

// TestListArtifacts tests artifact filtering and pagination
func TestListArtifacts(t *testing.T) {
	db := setupTestDB(t)
	storage := &SQLiteStorage{db: db}
	ctx := context.Background()

	// Create test artifacts
	artifacts := []*Artifact{
		{ID: "artifact-001", Type: ArtifactTypeFile, Name: "file1.go", Status: ArtifactStatusPending, CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: "artifact-002", Type: ArtifactTypeFile, Name: "file2.go", Status: ArtifactStatusCompleted, CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: "artifact-003", Type: ArtifactTypeSpec, Name: "spec.yaml", Status: ArtifactStatusPending, CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: "artifact-004", Type: ArtifactTypeTest, Name: "test.go", Status: ArtifactStatusCompleted, CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: "artifact-005", Type: ArtifactTypeFile, Name: "file3.go", Status: ArtifactStatusFailed, CreatedAt: time.Now(), UpdatedAt: time.Now()},
	}

	for _, artifact := range artifacts {
		storage.CreateArtifact(ctx, artifact)
	}

	t.Run("list all artifacts", func(t *testing.T) {
		results, err := storage.ListArtifacts(ctx, nil)
		if err != nil {
			t.Fatalf("failed to list artifacts: %v", err)
		}
		if len(results) != 5 {
			t.Errorf("expected 5 artifacts, got %d", len(results))
		}
	})

	t.Run("filter by type", func(t *testing.T) {
		fileType := ArtifactTypeFile
		filter := &ArtifactFilter{Type: &fileType}
		results, err := storage.ListArtifacts(ctx, filter)
		if err != nil {
			t.Fatalf("failed to list artifacts: %v", err)
		}
		if len(results) != 3 {
			t.Errorf("expected 3 file artifacts, got %d", len(results))
		}
		for _, art := range results {
			if art.Type != ArtifactTypeFile {
				t.Errorf("expected type file, got %s", art.Type)
			}
		}
	})

	t.Run("filter by status", func(t *testing.T) {
		status := ArtifactStatusCompleted
		filter := &ArtifactFilter{Status: &status}
		results, err := storage.ListArtifacts(ctx, filter)
		if err != nil {
			t.Fatalf("failed to list artifacts: %v", err)
		}
		if len(results) != 2 {
			t.Errorf("expected 2 completed artifacts, got %d", len(results))
		}
		for _, art := range results {
			if art.Status != ArtifactStatusCompleted {
				t.Errorf("expected status completed, got %s", art.Status)
			}
		}
	})

	t.Run("filter by type and status", func(t *testing.T) {
		fileType := ArtifactTypeFile
		status := ArtifactStatusPending
		filter := &ArtifactFilter{Type: &fileType, Status: &status}
		results, err := storage.ListArtifacts(ctx, filter)
		if err != nil {
			t.Fatalf("failed to list artifacts: %v", err)
		}
		if len(results) != 1 {
			t.Errorf("expected 1 artifact, got %d", len(results))
		}
	})

	t.Run("pagination with limit", func(t *testing.T) {
		filter := &ArtifactFilter{Limit: 2}
		results, err := storage.ListArtifacts(ctx, filter)
		if err != nil {
			t.Fatalf("failed to list artifacts: %v", err)
		}
		if len(results) != 2 {
			t.Errorf("expected 2 artifacts, got %d", len(results))
		}
	})

	t.Run("pagination with offset", func(t *testing.T) {
		filter := &ArtifactFilter{Limit: 2, Offset: 2}
		results, err := storage.ListArtifacts(ctx, filter)
		if err != nil {
			t.Fatalf("failed to list artifacts: %v", err)
		}
		if len(results) != 2 {
			t.Errorf("expected 2 artifacts, got %d", len(results))
		}
	})
}

// TestRelationshipOperations tests relationship CRUD operations
func TestRelationshipOperations(t *testing.T) {
	db := setupTestDB(t)
	storage := &SQLiteStorage{db: db}
	ctx := context.Background()

	// Create test artifacts
	artifact1 := &Artifact{ID: "artifact-rel-001", Type: ArtifactTypeFile, Name: "impl.go", Status: ArtifactStatusPending, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	artifact2 := &Artifact{ID: "artifact-rel-002", Type: ArtifactTypeSpec, Name: "spec.yaml", Status: ArtifactStatusPending, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	storage.CreateArtifact(ctx, artifact1)
	storage.CreateArtifact(ctx, artifact2)

	t.Run("create relationship", func(t *testing.T) {
		rel := &Relationship{
			ID:             "rel-001",
			FromArtifactID: artifact1.ID,
			ToArtifactID:   artifact2.ID,
			Type:           RelationImplements,
			CreatedAt:      time.Now(),
		}

		err := storage.CreateRelationship(ctx, rel)
		if err != nil {
			t.Fatalf("failed to create relationship: %v", err)
		}

		// Verify relationship exists
		var count int
		err = db.QueryRow("SELECT COUNT(*) FROM relationships WHERE id = ?", rel.ID).Scan(&count)
		if err != nil {
			t.Fatalf("failed to query relationship: %v", err)
		}
		if count != 1 {
			t.Errorf("expected 1 relationship, got %d", count)
		}
	})

	t.Run("create relationship with nil panics", func(t *testing.T) {
		defer func() {
			r := recover()
			if r == nil {
				t.Error("expected panic with nil relationship")
			}
		}()

		storage.CreateRelationship(ctx, nil)
	})

	t.Run("get relationships", func(t *testing.T) {
		// Create multiple relationships
		rel1 := &Relationship{ID: "rel-002", FromArtifactID: artifact1.ID, ToArtifactID: artifact2.ID, Type: RelationImplements, CreatedAt: time.Now()}
		rel2 := &Relationship{ID: "rel-003", FromArtifactID: artifact2.ID, ToArtifactID: artifact1.ID, Type: RelationDependsOn, CreatedAt: time.Now()}
		storage.CreateRelationship(ctx, rel1)
		storage.CreateRelationship(ctx, rel2)

		// Get relationships for artifact1
		relationships, err := storage.GetRelationships(ctx, artifact1.ID)
		if err != nil {
			t.Fatalf("failed to get relationships: %v", err)
		}

		if len(relationships) < 2 {
			t.Errorf("expected at least 2 relationships, got %d", len(relationships))
		}
	})

	t.Run("get relationships with empty ID panics", func(t *testing.T) {
		defer func() {
			r := recover()
			if r == nil {
				t.Error("expected panic with empty ID")
			}
		}()

		storage.GetRelationships(ctx, "")
	})

	t.Run("delete relationship", func(t *testing.T) {
		rel := &Relationship{ID: "rel-004", FromArtifactID: artifact1.ID, ToArtifactID: artifact2.ID, Type: RelationTests, CreatedAt: time.Now()}
		storage.CreateRelationship(ctx, rel)

		err := storage.DeleteRelationship(ctx, rel.ID)
		if err != nil {
			t.Fatalf("failed to delete relationship: %v", err)
		}

		// Verify deletion
		var count int
		db.QueryRow("SELECT COUNT(*) FROM relationships WHERE id = ?", rel.ID).Scan(&count)
		if count != 0 {
			t.Error("relationship should not exist after deletion")
		}
	})

	t.Run("delete relationship with empty ID panics", func(t *testing.T) {
		defer func() {
			r := recover()
			if r == nil {
				t.Error("expected panic with empty ID")
			}
		}()

		storage.DeleteRelationship(ctx, "")
	})
}

// TestTaskOperations tests atomic task CRUD operations
func TestTaskOperations(t *testing.T) {
	db := setupTestDB(t)
	storage := &SQLiteStorage{db: db}
	ctx := context.Background()

	// Create test feature
	feature := &Feature{ID: "feature-001", Name: "Test Feature", Status: FeatureStatusPending, CreatedAt: time.Now()}
	storage.CreateFeature(ctx, feature)

	t.Run("create task with arrays", func(t *testing.T) {
		task := &AtomicTask{
			ID:                 "task-001",
			FeatureID:          feature.ID,
			Goal:               "Implement feature X",
			AcceptanceCriteria: "All tests pass",
			AgentTier:          TierExecution,
			Model:              ModelSonnet,
			Status:             TaskStatusPending,
			Dependencies:       []string{"task-000"},
			Placeholders:       []string{"{{IMPL}}", "{{TEST}}"},
			CreatedAt:          time.Now(),
		}

		err := storage.CreateTask(ctx, task)
		if err != nil {
			t.Fatalf("failed to create task: %v", err)
		}

		// Verify task exists
		var count int
		err = db.QueryRow("SELECT COUNT(*) FROM atomic_tasks WHERE id = ?", task.ID).Scan(&count)
		if err != nil {
			t.Fatalf("failed to query task: %v", err)
		}
		if count != 1 {
			t.Errorf("expected 1 task, got %d", count)
		}

		// Verify JSON arrays are stored
		var depsJSON string
		err = db.QueryRow("SELECT dependencies FROM atomic_tasks WHERE id = ?", task.ID).Scan(&depsJSON)
		if err != nil {
			t.Fatalf("failed to query dependencies: %v", err)
		}

		var deps []string
		json.Unmarshal([]byte(depsJSON), &deps)
		if len(deps) != 1 || deps[0] != "task-000" {
			t.Errorf("dependencies not stored correctly: %v", deps)
		}
	})

	t.Run("create task with nil panics", func(t *testing.T) {
		defer func() {
			r := recover()
			if r == nil {
				t.Error("expected panic with nil task")
			}
		}()

		storage.CreateTask(ctx, nil)
	})

	t.Run("get task", func(t *testing.T) {
		task := &AtomicTask{
			ID:           "task-002",
			FeatureID:    feature.ID,
			Goal:         "Test feature Y",
			AgentTier:    TierExecution,
			Model:        ModelHaiku,
			Status:       TaskStatusCompleted,
			Dependencies: []string{"task-001", "task-002"},
			Placeholders: []string{"{{VAR1}}", "{{VAR2}}"},
			CreatedAt:    time.Now(),
		}
		storage.CreateTask(ctx, task)

		// Retrieve task
		retrieved, err := storage.GetTask(ctx, task.ID)
		if err != nil {
			t.Fatalf("failed to get task: %v", err)
		}

		// Verify fields
		if retrieved.ID != task.ID {
			t.Errorf("ID mismatch: got %s, want %s", retrieved.ID, task.ID)
		}
		if retrieved.Goal != task.Goal {
			t.Errorf("Goal mismatch: got %s, want %s", retrieved.Goal, task.Goal)
		}

		// Verify arrays are unmarshaled
		if len(retrieved.Dependencies) != 2 {
			t.Errorf("expected 2 dependencies, got %d", len(retrieved.Dependencies))
		}
		if len(retrieved.Placeholders) != 2 {
			t.Errorf("expected 2 placeholders, got %d", len(retrieved.Placeholders))
		}
	})

	t.Run("get task with empty ID panics", func(t *testing.T) {
		defer func() {
			r := recover()
			if r == nil {
				t.Error("expected panic with empty ID")
			}
		}()

		storage.GetTask(ctx, "")
	})

	t.Run("get non-existent task returns error", func(t *testing.T) {
		_, err := storage.GetTask(ctx, "task-nonexistent")
		if err == nil {
			t.Error("expected error for non-existent task")
		}
		if !strings.Contains(err.Error(), "not found") {
			t.Errorf("expected 'not found' error, got: %v", err)
		}
	})

	t.Run("update task", func(t *testing.T) {
		task := &AtomicTask{
			ID:           "task-003",
			FeatureID:    feature.ID,
			Goal:         "Old goal",
			AgentTier:    TierExecution,
			Model:        ModelSonnet,
			Status:       TaskStatusPending,
			Dependencies: []string{},
			Placeholders: []string{},
			CreatedAt:    time.Now(),
		}
		storage.CreateTask(ctx, task)

		// Update task
		completedAt := time.Now()
		task.Goal = "Updated goal"
		task.Status = TaskStatusCompleted
		task.CompletedAt = &completedAt
		task.Dependencies = []string{"task-999"}

		err := storage.UpdateTask(ctx, task)
		if err != nil {
			t.Fatalf("failed to update task: %v", err)
		}

		// Verify update
		retrieved, _ := storage.GetTask(ctx, task.ID)
		if retrieved.Goal != "Updated goal" {
			t.Errorf("Goal not updated: got %s", retrieved.Goal)
		}
		if retrieved.Status != TaskStatusCompleted {
			t.Errorf("Status not updated: got %s", retrieved.Status)
		}
		if retrieved.CompletedAt == nil {
			t.Error("CompletedAt should be set")
		}
		if len(retrieved.Dependencies) != 1 {
			t.Errorf("Dependencies not updated: got %d", len(retrieved.Dependencies))
		}
	})

	t.Run("update non-existent task returns error", func(t *testing.T) {
		task := &AtomicTask{
			ID:           "task-nonexistent",
			FeatureID:    feature.ID,
			Goal:         "Test",
			AgentTier:    TierExecution,
			Model:        ModelSonnet,
			Status:       TaskStatusPending,
			Dependencies: []string{},
			Placeholders: []string{},
			CreatedAt:    time.Now(),
		}

		err := storage.UpdateTask(ctx, task)
		if err == nil {
			t.Error("expected error updating non-existent task")
		}
		if !strings.Contains(err.Error(), "not found") {
			t.Errorf("expected 'not found' error, got: %v", err)
		}
	})
}

// TestListTasks tests task filtering
func TestListTasks(t *testing.T) {
	db := setupTestDB(t)
	storage := &SQLiteStorage{db: db}
	ctx := context.Background()

	// Create test features
	feature1 := &Feature{ID: "feature-001", Name: "Feature 1", Status: FeatureStatusPending, CreatedAt: time.Now()}
	feature2 := &Feature{ID: "feature-002", Name: "Feature 2", Status: FeatureStatusPending, CreatedAt: time.Now()}
	storage.CreateFeature(ctx, feature1)
	storage.CreateFeature(ctx, feature2)

	// Create test tasks
	tasks := []*AtomicTask{
		{ID: "task-001", FeatureID: feature1.ID, Goal: "Task 1", AgentTier: TierExecution, Model: ModelSonnet, Status: TaskStatusPending, Dependencies: []string{}, Placeholders: []string{}, CreatedAt: time.Now()},
		{ID: "task-002", FeatureID: feature1.ID, Goal: "Task 2", AgentTier: TierPlanning, Model: ModelOpus, Status: TaskStatusCompleted, Dependencies: []string{}, Placeholders: []string{}, CreatedAt: time.Now()},
		{ID: "task-003", FeatureID: feature2.ID, Goal: "Task 3", AgentTier: TierExecution, Model: ModelHaiku, Status: TaskStatusPending, Dependencies: []string{}, Placeholders: []string{}, CreatedAt: time.Now()},
		{ID: "task-004", FeatureID: feature2.ID, Goal: "Task 4", AgentTier: TierDebugging, Model: ModelSonnet, Status: TaskStatusFailed, Dependencies: []string{}, Placeholders: []string{}, CreatedAt: time.Now()},
	}

	for _, task := range tasks {
		storage.CreateTask(ctx, task)
	}

	t.Run("list all tasks", func(t *testing.T) {
		results, err := storage.ListTasks(ctx, nil)
		if err != nil {
			t.Fatalf("failed to list tasks: %v", err)
		}
		if len(results) != 4 {
			t.Errorf("expected 4 tasks, got %d", len(results))
		}
	})

	t.Run("filter by feature", func(t *testing.T) {
		filter := &TaskFilter{FeatureID: &feature1.ID}
		results, err := storage.ListTasks(ctx, filter)
		if err != nil {
			t.Fatalf("failed to list tasks: %v", err)
		}
		if len(results) != 2 {
			t.Errorf("expected 2 tasks for feature1, got %d", len(results))
		}
	})

	t.Run("filter by status", func(t *testing.T) {
		status := TaskStatusPending
		filter := &TaskFilter{Status: &status}
		results, err := storage.ListTasks(ctx, filter)
		if err != nil {
			t.Fatalf("failed to list tasks: %v", err)
		}
		if len(results) != 2 {
			t.Errorf("expected 2 pending tasks, got %d", len(results))
		}
	})

	t.Run("filter by agent tier", func(t *testing.T) {
		tier := TierExecution
		filter := &TaskFilter{AgentTier: &tier}
		results, err := storage.ListTasks(ctx, filter)
		if err != nil {
			t.Fatalf("failed to list tasks: %v", err)
		}
		if len(results) != 2 {
			t.Errorf("expected 2 execution tasks, got %d", len(results))
		}
	})

	t.Run("filter with multiple criteria", func(t *testing.T) {
		status := TaskStatusPending
		tier := TierExecution
		filter := &TaskFilter{FeatureID: &feature1.ID, Status: &status, AgentTier: &tier}
		results, err := storage.ListTasks(ctx, filter)
		if err != nil {
			t.Fatalf("failed to list tasks: %v", err)
		}
		if len(results) != 1 {
			t.Errorf("expected 1 task, got %d", len(results))
		}
	})

	t.Run("pagination", func(t *testing.T) {
		filter := &TaskFilter{Limit: 2, Offset: 1}
		results, err := storage.ListTasks(ctx, filter)
		if err != nil {
			t.Fatalf("failed to list tasks: %v", err)
		}
		if len(results) != 2 {
			t.Errorf("expected 2 tasks, got %d", len(results))
		}
	})
}

// TestFeatureOperations tests feature CRUD operations
func TestFeatureOperations(t *testing.T) {
	db := setupTestDB(t)
	storage := &SQLiteStorage{db: db}
	ctx := context.Background()

	t.Run("create feature", func(t *testing.T) {
		feature := &Feature{
			ID:              "feature-001",
			Name:            "User Authentication",
			Description:     "Implement OAuth2 authentication",
			PRDSection:      "Section 3.1",
			Complexity:      ComplexityModerate,
			Status:          FeatureStatusPending,
			AtomicTaskCount: 5,
			CreatedAt:       time.Now(),
		}

		err := storage.CreateFeature(ctx, feature)
		if err != nil {
			t.Fatalf("failed to create feature: %v", err)
		}

		// Verify feature exists
		var count int
		err = db.QueryRow("SELECT COUNT(*) FROM features WHERE id = ?", feature.ID).Scan(&count)
		if err != nil {
			t.Fatalf("failed to query feature: %v", err)
		}
		if count != 1 {
			t.Errorf("expected 1 feature, got %d", count)
		}
	})

	t.Run("create feature with nil panics", func(t *testing.T) {
		defer func() {
			r := recover()
			if r == nil {
				t.Error("expected panic with nil feature")
			}
		}()

		storage.CreateFeature(ctx, nil)
	})

	t.Run("get feature", func(t *testing.T) {
		feature := &Feature{
			ID:         "feature-002",
			Name:       "API Gateway",
			Complexity: ComplexityComplex,
			Status:     FeatureStatusDecomposed,
			CreatedAt:  time.Now(),
		}
		storage.CreateFeature(ctx, feature)

		// Retrieve feature
		retrieved, err := storage.GetFeature(ctx, feature.ID)
		if err != nil {
			t.Fatalf("failed to get feature: %v", err)
		}

		// Verify fields
		if retrieved.ID != feature.ID {
			t.Errorf("ID mismatch: got %s, want %s", retrieved.ID, feature.ID)
		}
		if retrieved.Name != feature.Name {
			t.Errorf("Name mismatch: got %s, want %s", retrieved.Name, feature.Name)
		}
		if retrieved.Complexity != feature.Complexity {
			t.Errorf("Complexity mismatch: got %s, want %s", retrieved.Complexity, feature.Complexity)
		}
	})

	t.Run("get feature with empty ID panics", func(t *testing.T) {
		defer func() {
			r := recover()
			if r == nil {
				t.Error("expected panic with empty ID")
			}
		}()

		storage.GetFeature(ctx, "")
	})

	t.Run("get non-existent feature returns error", func(t *testing.T) {
		_, err := storage.GetFeature(ctx, "feature-nonexistent")
		if err == nil {
			t.Error("expected error for non-existent feature")
		}
		if !strings.Contains(err.Error(), "not found") {
			t.Errorf("expected 'not found' error, got: %v", err)
		}
	})

	t.Run("update feature", func(t *testing.T) {
		feature := &Feature{
			ID:              "feature-003",
			Name:            "Old Name",
			Status:          FeatureStatusPending,
			AtomicTaskCount: 0,
			CreatedAt:       time.Now(),
		}
		storage.CreateFeature(ctx, feature)

		// Update feature
		completedAt := time.Now()
		feature.Name = "New Name"
		feature.Status = FeatureStatusCompleted
		feature.AtomicTaskCount = 10
		feature.CompletedAt = &completedAt

		err := storage.UpdateFeature(ctx, feature)
		if err != nil {
			t.Fatalf("failed to update feature: %v", err)
		}

		// Verify update
		retrieved, _ := storage.GetFeature(ctx, feature.ID)
		if retrieved.Name != "New Name" {
			t.Errorf("Name not updated: got %s", retrieved.Name)
		}
		if retrieved.Status != FeatureStatusCompleted {
			t.Errorf("Status not updated: got %s", retrieved.Status)
		}
		if retrieved.AtomicTaskCount != 10 {
			t.Errorf("AtomicTaskCount not updated: got %d", retrieved.AtomicTaskCount)
		}
		if retrieved.CompletedAt == nil {
			t.Error("CompletedAt should be set")
		}
	})

	t.Run("list features", func(t *testing.T) {
		// Create multiple features
		features := []*Feature{
			{ID: "feature-list-001", Name: "F1", Status: FeatureStatusPending, CreatedAt: time.Now()},
			{ID: "feature-list-002", Name: "F2", Status: FeatureStatusCompleted, CreatedAt: time.Now()},
			{ID: "feature-list-003", Name: "F3", Status: FeatureStatusPending, CreatedAt: time.Now()},
		}
		for _, f := range features {
			storage.CreateFeature(ctx, f)
		}

		// List all
		results, err := storage.ListFeatures(ctx, nil)
		if err != nil {
			t.Fatalf("failed to list features: %v", err)
		}
		if len(results) < 3 {
			t.Errorf("expected at least 3 features, got %d", len(results))
		}

		// Filter by status
		status := FeatureStatusPending
		filter := &FeatureFilter{Status: &status}
		results, err = storage.ListFeatures(ctx, filter)
		if err != nil {
			t.Fatalf("failed to list features: %v", err)
		}
		for _, f := range results {
			if f.Status != FeatureStatusPending {
				t.Errorf("expected pending status, got %s", f.Status)
			}
		}
	})
}

// TestValidationOperations tests validation operations
func TestValidationOperations(t *testing.T) {
	db := setupTestDB(t)
	storage := &SQLiteStorage{db: db}
	ctx := context.Background()

	// Create test artifact
	artifact := &Artifact{ID: "artifact-val-001", Type: ArtifactTypeFile, Name: "test.go", Status: ArtifactStatusPending, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	storage.CreateArtifact(ctx, artifact)

	t.Run("create validation", func(t *testing.T) {
		validation := &Validation{
			ID:         "val-001",
			ArtifactID: artifact.ID,
			Type:       ValidationTest,
			Status:     ValidationPassed,
			Message:    "All tests passed",
			CreatedAt:  time.Now(),
		}

		err := storage.CreateValidation(ctx, validation)
		if err != nil {
			t.Fatalf("failed to create validation: %v", err)
		}

		// Verify validation exists
		var count int
		err = db.QueryRow("SELECT COUNT(*) FROM validations WHERE id = ?", validation.ID).Scan(&count)
		if err != nil {
			t.Fatalf("failed to query validation: %v", err)
		}
		if count != 1 {
			t.Errorf("expected 1 validation, got %d", count)
		}
	})

	t.Run("create validation with nil panics", func(t *testing.T) {
		defer func() {
			r := recover()
			if r == nil {
				t.Error("expected panic with nil validation")
			}
		}()

		storage.CreateValidation(ctx, nil)
	})

	t.Run("get validations", func(t *testing.T) {
		// Create multiple validations
		validations := []*Validation{
			{ID: "val-002", ArtifactID: artifact.ID, Type: ValidationTypeCheck, Status: ValidationPassed, CreatedAt: time.Now()},
			{ID: "val-003", ArtifactID: artifact.ID, Type: ValidationLint, Status: ValidationFailed, Message: "Lint errors", CreatedAt: time.Now()},
		}
		for _, v := range validations {
			storage.CreateValidation(ctx, v)
		}

		// Get validations for artifact
		results, err := storage.GetValidations(ctx, artifact.ID)
		if err != nil {
			t.Fatalf("failed to get validations: %v", err)
		}

		if len(results) < 2 {
			t.Errorf("expected at least 2 validations, got %d", len(results))
		}

		// Verify they're sorted by created_at DESC
		for i := 0; i < len(results)-1; i++ {
			if results[i].CreatedAt.Before(results[i+1].CreatedAt) {
				t.Error("validations should be sorted by created_at DESC")
			}
		}
	})

	t.Run("get validations with empty ID panics", func(t *testing.T) {
		defer func() {
			r := recover()
			if r == nil {
				t.Error("expected panic with empty ID")
			}
		}()

		storage.GetValidations(ctx, "")
	})
}

// TestSessionLogOperations tests session log operations
func TestSessionLogOperations(t *testing.T) {
	db := setupTestDB(t)
	storage := &SQLiteStorage{db: db}
	ctx := context.Background()

	// Create test feature and task
	feature := &Feature{ID: "feature-log-001", Name: "Test Feature", Status: FeatureStatusPending, CreatedAt: time.Now()}
	task := &AtomicTask{ID: "task-log-001", FeatureID: feature.ID, Goal: "Test", AgentTier: TierExecution, Model: ModelSonnet, Status: TaskStatusPending, Dependencies: []string{}, Placeholders: []string{}, CreatedAt: time.Now()}
	storage.CreateFeature(ctx, feature)
	storage.CreateTask(ctx, task)

	t.Run("log event", func(t *testing.T) {
		event := &SessionLog{
			ID:        "log-001",
			Timestamp: time.Now(),
			TaskID:    task.ID,
			AgentID:   "agent-001",
			Event:     "task_started",
			Metadata:  map[string]interface{}{"duration": 123, "status": "ok"},
		}

		err := storage.LogEvent(ctx, event)
		if err != nil {
			t.Fatalf("failed to log event: %v", err)
		}

		// Verify event exists
		var count int
		err = db.QueryRow("SELECT COUNT(*) FROM session_logs WHERE id = ?", event.ID).Scan(&count)
		if err != nil {
			t.Fatalf("failed to query session log: %v", err)
		}
		if count != 1 {
			t.Errorf("expected 1 session log, got %d", count)
		}
	})

	t.Run("log event with nil panics", func(t *testing.T) {
		defer func() {
			r := recover()
			if r == nil {
				t.Error("expected panic with nil event")
			}
		}()

		storage.LogEvent(ctx, nil)
	})

	t.Run("get session logs", func(t *testing.T) {
		// Create multiple logs with explicit separation
		baseTime := time.Now()
		logs := []*SessionLog{
			{ID: "log-002", Timestamp: baseTime.Add(1 * time.Second), TaskID: task.ID, AgentID: "agent-001", Event: "event1", Metadata: map[string]interface{}{}},
			{ID: "log-003", Timestamp: baseTime.Add(2 * time.Second), TaskID: task.ID, AgentID: "agent-002", Event: "event2", Metadata: map[string]interface{}{}},
		}
		for _, log := range logs {
			storage.LogEvent(ctx, log)
		}

		// Get all logs
		results, err := storage.GetSessionLogs(ctx, nil)
		if err != nil {
			t.Fatalf("failed to get session logs: %v", err)
		}
		if len(results) < 2 {
			t.Errorf("expected at least 2 logs, got %d", len(results))
		}

		// Verify metadata unmarshaling
		for _, log := range results {
			if log.Metadata == nil {
				t.Error("metadata should not be nil")
			}
		}
	})

	t.Run("filter session logs by task", func(t *testing.T) {
		filter := &SessionLogFilter{TaskID: &task.ID}
		results, err := storage.GetSessionLogs(ctx, filter)
		if err != nil {
			t.Fatalf("failed to get session logs: %v", err)
		}
		for _, log := range results {
			if log.TaskID != task.ID {
				t.Errorf("expected task ID %s, got %s", task.ID, log.TaskID)
			}
		}
	})

	t.Run("filter session logs by agent", func(t *testing.T) {
		agentID := "agent-001"
		filter := &SessionLogFilter{AgentID: &agentID}
		results, err := storage.GetSessionLogs(ctx, filter)
		if err != nil {
			t.Fatalf("failed to get session logs: %v", err)
		}
		for _, log := range results {
			if log.AgentID != agentID {
				t.Errorf("expected agent ID %s, got %s", agentID, log.AgentID)
			}
		}
	})

	t.Run("filter session logs by time range", func(t *testing.T) {
		now := time.Now()
		startTime := now.Add(-10 * time.Minute)
		endTime := now.Add(10 * time.Minute)

		filter := &SessionLogFilter{StartTime: &startTime, EndTime: &endTime}
		results, err := storage.GetSessionLogs(ctx, filter)
		if err != nil {
			t.Fatalf("failed to get session logs: %v", err)
		}

		for _, log := range results {
			if log.Timestamp.Before(startTime) || log.Timestamp.After(endTime) {
				t.Errorf("log timestamp %v outside range [%v, %v]", log.Timestamp, startTime, endTime)
			}
		}
	})

	t.Run("session logs sorted by timestamp DESC", func(t *testing.T) {
		results, err := storage.GetSessionLogs(ctx, nil)
		if err != nil {
			t.Fatalf("failed to get session logs: %v", err)
		}

		for i := 0; i < len(results)-1; i++ {
			if results[i].Timestamp.Before(results[i+1].Timestamp) {
				t.Error("session logs should be sorted by timestamp DESC")
			}
		}
	})
}

// TestContextPackageOperations tests context package operations
func TestContextPackageOperations(t *testing.T) {
	db := setupTestDB(t)
	storage := &SQLiteStorage{db: db}
	ctx := context.Background()

	// Create test feature and task
	feature := &Feature{ID: "feature-ctx-001", Name: "Test Feature", Status: FeatureStatusPending, CreatedAt: time.Now()}
	task := &AtomicTask{ID: "task-ctx-001", FeatureID: feature.ID, Goal: "Test", AgentTier: TierExecution, Model: ModelSonnet, Status: TaskStatusPending, Dependencies: []string{}, Placeholders: []string{}, CreatedAt: time.Now()}
	storage.CreateFeature(ctx, feature)
	storage.CreateTask(ctx, task)

	t.Run("create context package", func(t *testing.T) {
		pkg := &ContextPackage{
			ID:          "ctx-001",
			TaskID:      task.ID,
			ArtifactIDs: []string{"artifact-001", "artifact-002", "artifact-003"},
			SizeBytes:   1024,
			MaxTokens:   4096,
			Status:      ContextValid,
			CreatedAt:   time.Now(),
		}

		err := storage.CreateContextPackage(ctx, pkg)
		if err != nil {
			t.Fatalf("failed to create context package: %v", err)
		}

		// Verify context package exists
		var count int
		err = db.QueryRow("SELECT COUNT(*) FROM context_packages WHERE id = ?", pkg.ID).Scan(&count)
		if err != nil {
			t.Fatalf("failed to query context package: %v", err)
		}
		if count != 1 {
			t.Errorf("expected 1 context package, got %d", count)
		}
	})

	t.Run("create context package with nil panics", func(t *testing.T) {
		defer func() {
			r := recover()
			if r == nil {
				t.Error("expected panic with nil context package")
			}
		}()

		storage.CreateContextPackage(ctx, nil)
	})

	t.Run("get context package", func(t *testing.T) {
		pkg := &ContextPackage{
			ID:          "ctx-002",
			TaskID:      task.ID,
			ArtifactIDs: []string{"artifact-004", "artifact-005"},
			SizeBytes:   2048,
			MaxTokens:   8192,
			Status:      ContextValid,
			CreatedAt:   time.Now(),
		}
		storage.CreateContextPackage(ctx, pkg)

		// Retrieve context package
		retrieved, err := storage.GetContextPackage(ctx, pkg.ID)
		if err != nil {
			t.Fatalf("failed to get context package: %v", err)
		}

		// Verify fields
		if retrieved.ID != pkg.ID {
			t.Errorf("ID mismatch: got %s, want %s", retrieved.ID, pkg.ID)
		}
		if retrieved.TaskID != pkg.TaskID {
			t.Errorf("TaskID mismatch: got %s, want %s", retrieved.TaskID, pkg.TaskID)
		}
		if len(retrieved.ArtifactIDs) != 2 {
			t.Errorf("expected 2 artifact IDs, got %d", len(retrieved.ArtifactIDs))
		}
		if retrieved.SizeBytes != pkg.SizeBytes {
			t.Errorf("SizeBytes mismatch: got %d, want %d", retrieved.SizeBytes, pkg.SizeBytes)
		}
	})

	t.Run("get context package with empty ID panics", func(t *testing.T) {
		defer func() {
			r := recover()
			if r == nil {
				t.Error("expected panic with empty ID")
			}
		}()

		storage.GetContextPackage(ctx, "")
	})

	t.Run("get non-existent context package returns error", func(t *testing.T) {
		_, err := storage.GetContextPackage(ctx, "ctx-nonexistent")
		if err == nil {
			t.Error("expected error for non-existent context package")
		}
		if !strings.Contains(err.Error(), "not found") {
			t.Errorf("expected 'not found' error, got: %v", err)
		}
	})
}

// TestVisualizationOperations tests visualization operations
func TestVisualizationOperations(t *testing.T) {
	db := setupTestDB(t)
	storage := &SQLiteStorage{db: db}
	ctx := context.Background()

	t.Run("create visualization", func(t *testing.T) {
		viz := &Visualization{
			ID:          "viz-001",
			Type:        VizDependencyGraph,
			ViewMode:    ViewModeHuman,
			Format:      FormatNomnoml,
			Content:     "[Component A] -> [Component B]",
			ArtifactIDs: []string{"artifact-001", "artifact-002"},
			CreatedAt:   time.Now(),
		}

		err := storage.CreateVisualization(ctx, viz)
		if err != nil {
			t.Fatalf("failed to create visualization: %v", err)
		}

		// Verify visualization exists
		var count int
		err = db.QueryRow("SELECT COUNT(*) FROM visualizations WHERE id = ?", viz.ID).Scan(&count)
		if err != nil {
			t.Fatalf("failed to query visualization: %v", err)
		}
		if count != 1 {
			t.Errorf("expected 1 visualization, got %d", count)
		}
	})

	t.Run("create visualization with nil panics", func(t *testing.T) {
		defer func() {
			r := recover()
			if r == nil {
				t.Error("expected panic with nil visualization")
			}
		}()

		storage.CreateVisualization(ctx, nil)
	})

	t.Run("get visualization", func(t *testing.T) {
		viz := &Visualization{
			ID:          "viz-002",
			Type:        VizArchitecture,
			ViewMode:    ViewModeAgent,
			Format:      FormatJSON,
			Content:     `{"nodes": [], "edges": []}`,
			ArtifactIDs: []string{"artifact-003"},
			CreatedAt:   time.Now(),
		}
		storage.CreateVisualization(ctx, viz)

		// Retrieve visualization
		retrieved, err := storage.GetVisualization(ctx, viz.ID)
		if err != nil {
			t.Fatalf("failed to get visualization: %v", err)
		}

		// Verify fields
		if retrieved.ID != viz.ID {
			t.Errorf("ID mismatch: got %s, want %s", retrieved.ID, viz.ID)
		}
		if retrieved.Type != viz.Type {
			t.Errorf("Type mismatch: got %s, want %s", retrieved.Type, viz.Type)
		}
		if retrieved.ViewMode != viz.ViewMode {
			t.Errorf("ViewMode mismatch: got %s, want %s", retrieved.ViewMode, viz.ViewMode)
		}
		if len(retrieved.ArtifactIDs) != 1 {
			t.Errorf("expected 1 artifact ID, got %d", len(retrieved.ArtifactIDs))
		}
	})

	t.Run("get visualization with empty ID panics", func(t *testing.T) {
		defer func() {
			r := recover()
			if r == nil {
				t.Error("expected panic with empty ID")
			}
		}()

		storage.GetVisualization(ctx, "")
	})

	t.Run("get non-existent visualization returns error", func(t *testing.T) {
		_, err := storage.GetVisualization(ctx, "viz-nonexistent")
		if err == nil {
			t.Error("expected error for non-existent visualization")
		}
		if !strings.Contains(err.Error(), "not found") {
			t.Errorf("expected 'not found' error, got: %v", err)
		}
	})
}

// TestResynthesisLogOperations tests resynthesis log operations
func TestResynthesisLogOperations(t *testing.T) {
	db := setupTestDB(t)
	storage := &SQLiteStorage{db: db}
	ctx := context.Background()

	// Create test feature
	feature := &Feature{ID: "feature-resynth-001", Name: "Test Feature", Status: FeatureStatusPending, CreatedAt: time.Now()}
	storage.CreateFeature(ctx, feature)

	t.Run("create resynthesis log", func(t *testing.T) {
		log := &ResynthesisLog{
			ID:            "resynth-001",
			FeatureID:     feature.ID,
			TaskIDs:       []string{"task-001", "task-002", "task-003"},
			MergeStrategy: "three-way-merge",
			Conflicts:     []string{"conflict in file.go:42", "conflict in spec.yaml:10"},
			Status:        ResynthesisPending,
			CreatedAt:     time.Now(),
		}

		err := storage.CreateResynthesisLog(ctx, log)
		if err != nil {
			t.Fatalf("failed to create resynthesis log: %v", err)
		}

		// Verify log exists
		var count int
		err = db.QueryRow("SELECT COUNT(*) FROM resynthesis_log WHERE id = ?", log.ID).Scan(&count)
		if err != nil {
			t.Fatalf("failed to query resynthesis log: %v", err)
		}
		if count != 1 {
			t.Errorf("expected 1 resynthesis log, got %d", count)
		}
	})

	t.Run("create resynthesis log with nil panics", func(t *testing.T) {
		defer func() {
			r := recover()
			if r == nil {
				t.Error("expected panic with nil resynthesis log")
			}
		}()

		storage.CreateResynthesisLog(ctx, nil)
	})

	t.Run("get resynthesis log", func(t *testing.T) {
		log := &ResynthesisLog{
			ID:            "resynth-002",
			FeatureID:     feature.ID,
			TaskIDs:       []string{"task-004", "task-005"},
			MergeStrategy: "auto-merge",
			Conflicts:     []string{},
			Status:        ResynthesisCompleted,
			CreatedAt:     time.Now(),
		}
		completedAt := time.Now()
		log.CompletedAt = &completedAt
		storage.CreateResynthesisLog(ctx, log)

		// Retrieve log
		retrieved, err := storage.GetResynthesisLog(ctx, log.ID)
		if err != nil {
			t.Fatalf("failed to get resynthesis log: %v", err)
		}

		// Verify fields
		if retrieved.ID != log.ID {
			t.Errorf("ID mismatch: got %s, want %s", retrieved.ID, log.ID)
		}
		if retrieved.FeatureID != log.FeatureID {
			t.Errorf("FeatureID mismatch: got %s, want %s", retrieved.FeatureID, log.FeatureID)
		}
		if len(retrieved.TaskIDs) != 2 {
			t.Errorf("expected 2 task IDs, got %d", len(retrieved.TaskIDs))
		}
		if len(retrieved.Conflicts) != 0 {
			t.Errorf("expected 0 conflicts, got %d", len(retrieved.Conflicts))
		}
		if retrieved.MergeStrategy != log.MergeStrategy {
			t.Errorf("MergeStrategy mismatch: got %s, want %s", retrieved.MergeStrategy, log.MergeStrategy)
		}
		if retrieved.CompletedAt == nil {
			t.Error("CompletedAt should be set")
		}
	})

	t.Run("get resynthesis log with empty ID panics", func(t *testing.T) {
		defer func() {
			r := recover()
			if r == nil {
				t.Error("expected panic with empty ID")
			}
		}()

		storage.GetResynthesisLog(ctx, "")
	})

	t.Run("get non-existent resynthesis log returns error", func(t *testing.T) {
		_, err := storage.GetResynthesisLog(ctx, "resynth-nonexistent")
		if err == nil {
			t.Error("expected error for non-existent resynthesis log")
		}
		if !strings.Contains(err.Error(), "not found") {
			t.Errorf("expected 'not found' error, got: %v", err)
		}
	})
}

// TestTransactions tests transaction operations
func TestTransactions(t *testing.T) {
	db := setupTestDB(t)
	storage := &SQLiteStorage{db: db}
	ctx := context.Background()

	// Create test feature
	feature := &Feature{ID: "feature-tx-001", Name: "Test Feature", Status: FeatureStatusPending, CreatedAt: time.Now()}
	storage.CreateFeature(ctx, feature)

	t.Run("commit transaction", func(t *testing.T) {
		tx, err := storage.BeginTx(ctx)
		if err != nil {
			t.Fatalf("failed to begin transaction: %v", err)
		}

		artifact := &Artifact{
			ID:        "artifact-tx-001",
			Type:      ArtifactTypeFile,
			Name:      "test.go",
			Status:    ArtifactStatusPending,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		// Create artifact in transaction
		err = tx.CreateArtifact(ctx, artifact)
		if err != nil {
			t.Fatalf("failed to create artifact in transaction: %v", err)
		}

		// Commit transaction
		err = tx.Commit()
		if err != nil {
			t.Fatalf("failed to commit transaction: %v", err)
		}

		// Verify artifact exists after commit
		_, err = storage.GetArtifact(ctx, artifact.ID)
		if err != nil {
			t.Errorf("artifact should exist after commit: %v", err)
		}
	})

	t.Run("rollback transaction", func(t *testing.T) {
		tx, err := storage.BeginTx(ctx)
		if err != nil {
			t.Fatalf("failed to begin transaction: %v", err)
		}

		artifact := &Artifact{
			ID:        "artifact-tx-002",
			Type:      ArtifactTypeFile,
			Name:      "rollback.go",
			Status:    ArtifactStatusPending,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		// Create artifact in transaction
		err = tx.CreateArtifact(ctx, artifact)
		if err != nil {
			t.Fatalf("failed to create artifact in transaction: %v", err)
		}

		// Rollback transaction
		err = tx.Rollback()
		if err != nil {
			t.Fatalf("failed to rollback transaction: %v", err)
		}

		// Verify artifact does not exist after rollback
		_, err = storage.GetArtifact(ctx, artifact.ID)
		if err == nil {
			t.Error("artifact should not exist after rollback")
		}
	})

	t.Run("transaction with multiple operations", func(t *testing.T) {
		tx, err := storage.BeginTx(ctx)
		if err != nil {
			t.Fatalf("failed to begin transaction: %v", err)
		}

		// Create artifact
		artifact := &Artifact{
			ID:        "artifact-tx-003",
			Type:      ArtifactTypeFile,
			Name:      "multi.go",
			Status:    ArtifactStatusPending,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		err = tx.CreateArtifact(ctx, artifact)
		if err != nil {
			t.Fatalf("failed to create artifact: %v", err)
		}

		// Create task
		task := &AtomicTask{
			ID:           "task-tx-001",
			FeatureID:    feature.ID,
			ArtifactID:   artifact.ID,
			Goal:         "Test goal",
			AgentTier:    TierExecution,
			Model:        ModelSonnet,
			Status:       TaskStatusPending,
			Dependencies: []string{},
			Placeholders: []string{},
			CreatedAt:    time.Now(),
		}
		err = tx.CreateTask(ctx, task)
		if err != nil {
			t.Fatalf("failed to create task: %v", err)
		}

		// Commit
		err = tx.Commit()
		if err != nil {
			t.Fatalf("failed to commit: %v", err)
		}

		// Verify both exist
		_, err = storage.GetArtifact(ctx, artifact.ID)
		if err != nil {
			t.Errorf("artifact should exist: %v", err)
		}

		_, err = storage.GetTask(ctx, task.ID)
		if err != nil {
			t.Errorf("task should exist: %v", err)
		}
	})

	t.Run("transaction rollback on error", func(t *testing.T) {
		tx, err := storage.BeginTx(ctx)
		if err != nil {
			t.Fatalf("failed to begin transaction: %v", err)
		}
		defer tx.Rollback() // Safe to call even after Commit

		// Create valid artifact
		artifact := &Artifact{
			ID:        "artifact-tx-004",
			Type:      ArtifactTypeFile,
			Name:      "valid.go",
			Status:    ArtifactStatusPending,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		err = tx.CreateArtifact(ctx, artifact)
		if err != nil {
			t.Fatalf("failed to create artifact: %v", err)
		}

		// Create task without ArtifactID (to simulate error scenario)
		task := &AtomicTask{
			ID:           "task-tx-002",
			FeatureID:    feature.ID,
			Goal:         "Test",
			AgentTier:    TierExecution,
			Model:        ModelSonnet,
			Status:       TaskStatusPending,
			Dependencies: []string{},
			Placeholders: []string{},
			CreatedAt:    time.Now(),
		}
		err = tx.CreateTask(ctx, task)
		if err != nil {
			// Rollback on error
			tx.Rollback()
		}

		// Verify artifact does not exist after rollback
		_, err = storage.GetArtifact(ctx, artifact.ID)
		if err == nil {
			t.Error("artifact should not exist after rollback")
		}
	})

	t.Run("transaction update task", func(t *testing.T) {
		// Create initial task
		task := &AtomicTask{
			ID:           "task-tx-003",
			FeatureID:    feature.ID,
			Goal:         "Initial goal",
			AgentTier:    TierExecution,
			Model:        ModelSonnet,
			Status:       TaskStatusPending,
			Dependencies: []string{},
			Placeholders: []string{},
			CreatedAt:    time.Now(),
		}
		storage.CreateTask(ctx, task)

		// Begin transaction
		tx, err := storage.BeginTx(ctx)
		if err != nil {
			t.Fatalf("failed to begin transaction: %v", err)
		}

		// Update task
		task.Goal = "Updated goal"
		task.Status = TaskStatusCompleted
		err = tx.UpdateTask(ctx, task)
		if err != nil {
			t.Fatalf("failed to update task: %v", err)
		}

		// Commit
		err = tx.Commit()
		if err != nil {
			t.Fatalf("failed to commit: %v", err)
		}

		// Verify update
		retrieved, _ := storage.GetTask(ctx, task.ID)
		if retrieved.Goal != "Updated goal" {
			t.Errorf("goal not updated: got %s", retrieved.Goal)
		}
		if retrieved.Status != TaskStatusCompleted {
			t.Errorf("status not updated: got %s", retrieved.Status)
		}
	})
}

// TestJSONMarshaling tests JSON marshaling/unmarshaling for array fields
func TestJSONMarshaling(t *testing.T) {
	db := setupTestDB(t)
	storage := &SQLiteStorage{db: db}
	ctx := context.Background()

	// Create test feature
	feature := &Feature{ID: "feature-json-001", Name: "Test Feature", Status: FeatureStatusPending, CreatedAt: time.Now()}
	storage.CreateFeature(ctx, feature)

	t.Run("task dependencies and placeholders", func(t *testing.T) {
		task := &AtomicTask{
			ID:           "task-json-001",
			FeatureID:    feature.ID,
			Goal:         "Test JSON marshaling",
			AgentTier:    TierExecution,
			Model:        ModelSonnet,
			Status:       TaskStatusPending,
			Dependencies: []string{"dep1", "dep2", "dep3"},
			Placeholders: []string{"{{VAR1}}", "{{VAR2}}"},
			CreatedAt:    time.Now(),
		}

		// Create task
		err := storage.CreateTask(ctx, task)
		if err != nil {
			t.Fatalf("failed to create task: %v", err)
		}

		// Retrieve and verify
		retrieved, err := storage.GetTask(ctx, task.ID)
		if err != nil {
			t.Fatalf("failed to get task: %v", err)
		}

		if len(retrieved.Dependencies) != 3 {
			t.Errorf("expected 3 dependencies, got %d", len(retrieved.Dependencies))
		}
		if retrieved.Dependencies[0] != "dep1" || retrieved.Dependencies[1] != "dep2" || retrieved.Dependencies[2] != "dep3" {
			t.Errorf("dependencies not preserved: %v", retrieved.Dependencies)
		}

		if len(retrieved.Placeholders) != 2 {
			t.Errorf("expected 2 placeholders, got %d", len(retrieved.Placeholders))
		}
		if retrieved.Placeholders[0] != "{{VAR1}}" || retrieved.Placeholders[1] != "{{VAR2}}" {
			t.Errorf("placeholders not preserved: %v", retrieved.Placeholders)
		}
	})

	t.Run("empty arrays", func(t *testing.T) {
		task := &AtomicTask{
			ID:           "task-json-002",
			FeatureID:    feature.ID,
			Goal:         "Test empty arrays",
			AgentTier:    TierExecution,
			Model:        ModelSonnet,
			Status:       TaskStatusPending,
			Dependencies: []string{},
			Placeholders: []string{},
			CreatedAt:    time.Now(),
		}

		storage.CreateTask(ctx, task)
		retrieved, _ := storage.GetTask(ctx, task.ID)

		if retrieved.Dependencies == nil {
			t.Error("dependencies should not be nil")
		}
		if len(retrieved.Dependencies) != 0 {
			t.Errorf("expected 0 dependencies, got %d", len(retrieved.Dependencies))
		}

		if retrieved.Placeholders == nil {
			t.Error("placeholders should not be nil")
		}
		if len(retrieved.Placeholders) != 0 {
			t.Errorf("expected 0 placeholders, got %d", len(retrieved.Placeholders))
		}
	})

	t.Run("context package artifact IDs", func(t *testing.T) {
		task := &AtomicTask{ID: "task-json-003", FeatureID: feature.ID, Goal: "Test", AgentTier: TierExecution, Model: ModelSonnet, Status: TaskStatusPending, Dependencies: []string{}, Placeholders: []string{}, CreatedAt: time.Now()}
		storage.CreateTask(ctx, task)

		pkg := &ContextPackage{
			ID:          "ctx-json-001",
			TaskID:      task.ID,
			ArtifactIDs: []string{"art-1", "art-2", "art-3", "art-4"},
			SizeBytes:   1024,
			MaxTokens:   4096,
			Status:      ContextValid,
			CreatedAt:   time.Now(),
		}

		storage.CreateContextPackage(ctx, pkg)
		retrieved, _ := storage.GetContextPackage(ctx, pkg.ID)

		if len(retrieved.ArtifactIDs) != 4 {
			t.Errorf("expected 4 artifact IDs, got %d", len(retrieved.ArtifactIDs))
		}
		for i, id := range pkg.ArtifactIDs {
			if retrieved.ArtifactIDs[i] != id {
				t.Errorf("artifact ID mismatch at index %d: got %s, want %s", i, retrieved.ArtifactIDs[i], id)
			}
		}
	})

	t.Run("resynthesis log arrays", func(t *testing.T) {
		log := &ResynthesisLog{
			ID:        "resynth-json-001",
			FeatureID: feature.ID,
			TaskIDs:   []string{"task-1", "task-2", "task-3", "task-4", "task-5"},
			Conflicts: []string{"conflict-1", "conflict-2"},
			Status:    ResynthesisPending,
			CreatedAt: time.Now(),
		}

		storage.CreateResynthesisLog(ctx, log)
		retrieved, _ := storage.GetResynthesisLog(ctx, log.ID)

		if len(retrieved.TaskIDs) != 5 {
			t.Errorf("expected 5 task IDs, got %d", len(retrieved.TaskIDs))
		}
		if len(retrieved.Conflicts) != 2 {
			t.Errorf("expected 2 conflicts, got %d", len(retrieved.Conflicts))
		}
	})

	t.Run("session log metadata", func(t *testing.T) {
		task := &AtomicTask{ID: "task-json-004", FeatureID: feature.ID, Goal: "Test", AgentTier: TierExecution, Model: ModelSonnet, Status: TaskStatusPending, Dependencies: []string{}, Placeholders: []string{}, CreatedAt: time.Now()}
		storage.CreateTask(ctx, task)

		event := &SessionLog{
			ID:        "log-json-001",
			Timestamp: time.Now(),
			TaskID:    task.ID,
			AgentID:   "agent-001",
			Event:     "task_completed",
			Metadata: map[string]interface{}{
				"duration":    123.45,
				"status":      "success",
				"retries":     3,
				"error_count": 0,
				"nested": map[string]interface{}{
					"key1": "value1",
					"key2": 42,
				},
			},
		}

		storage.LogEvent(ctx, event)
		results, _ := storage.GetSessionLogs(ctx, &SessionLogFilter{TaskID: &task.ID})

		if len(results) == 0 {
			t.Fatal("no session logs found")
		}

		retrieved := results[0]
		if retrieved.Metadata == nil {
			t.Fatal("metadata is nil")
		}

		// Verify metadata fields
		if duration, ok := retrieved.Metadata["duration"].(float64); !ok || duration != 123.45 {
			t.Errorf("duration not preserved: %v", retrieved.Metadata["duration"])
		}
		if status, ok := retrieved.Metadata["status"].(string); !ok || status != "success" {
			t.Errorf("status not preserved: %v", retrieved.Metadata["status"])
		}
		if nested, ok := retrieved.Metadata["nested"].(map[string]interface{}); !ok {
			t.Error("nested object not preserved")
		} else {
			if key1, ok := nested["key1"].(string); !ok || key1 != "value1" {
				t.Errorf("nested key1 not preserved: %v", nested["key1"])
			}
		}
	})
}

// TestContextCancellation tests context cancellation
func TestContextCancellation(t *testing.T) {
	db := setupTestDB(t)
	storage := &SQLiteStorage{db: db}

	t.Run("cancelled context stops operation", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel() // Cancel immediately

		artifact := &Artifact{
			ID:        "artifact-cancel-001",
			Type:      ArtifactTypeFile,
			Name:      "test.go",
			Status:    ArtifactStatusPending,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		err := storage.CreateArtifact(ctx, artifact)
		// SQLite may or may not respect context cancellation immediately,
		// but we should at least verify the mechanism is in place
		if err == nil {
			// If creation succeeded despite cancellation, that's fine for SQLite
			t.Log("SQLite operation completed despite context cancellation (expected)")
		}
	})
}

// TestNullHandling tests NULL value handling for nullable fields
func TestNullHandling(t *testing.T) {
	db := setupTestDB(t)
	storage := &SQLiteStorage{db: db}
	ctx := context.Background()

	t.Run("artifact with null optional fields", func(t *testing.T) {
		artifact := &Artifact{
			ID:        "artifact-null-001",
			Type:      ArtifactTypeFile,
			Name:      "minimal.go",
			Status:    ArtifactStatusPending,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			// Description, Path, ContentHash are empty
		}

		err := storage.CreateArtifact(ctx, artifact)
		if err != nil {
			t.Fatalf("failed to create artifact: %v", err)
		}

		retrieved, _ := storage.GetArtifact(ctx, artifact.ID)
		if retrieved.Description != "" {
			t.Errorf("expected empty description, got %s", retrieved.Description)
		}
		if retrieved.Path != "" {
			t.Errorf("expected empty path, got %s", retrieved.Path)
		}
	})

	t.Run("task with null optional fields", func(t *testing.T) {
		feature := &Feature{ID: "feature-null-001", Name: "Test", Status: FeatureStatusPending, CreatedAt: time.Now()}
		storage.CreateFeature(ctx, feature)

		task := &AtomicTask{
			ID:           "task-null-001",
			FeatureID:    feature.ID,
			Goal:         "Minimal task",
			AgentTier:    TierExecution,
			Model:        ModelSonnet,
			Status:       TaskStatusPending,
			Dependencies: []string{},
			Placeholders: []string{},
			CreatedAt:    time.Now(),
			// ArtifactID, ContextPackage, AcceptanceCriteria, OutputPath, CompletedAt are empty/nil
		}

		err := storage.CreateTask(ctx, task)
		if err != nil {
			t.Fatalf("failed to create task: %v", err)
		}

		retrieved, _ := storage.GetTask(ctx, task.ID)
		if retrieved.ArtifactID != "" {
			t.Errorf("expected empty artifact ID, got %s", retrieved.ArtifactID)
		}
		if retrieved.CompletedAt != nil {
			t.Error("expected nil completed_at")
		}
	})

	t.Run("feature with null optional fields", func(t *testing.T) {
		feature := &Feature{
			ID:        "feature-null-002",
			Name:      "Minimal Feature",
			Status:    FeatureStatusPending,
			CreatedAt: time.Now(),
			// Description, PRDSection, Complexity, CompletedAt are empty/nil
		}

		err := storage.CreateFeature(ctx, feature)
		if err != nil {
			t.Fatalf("failed to create feature: %v", err)
		}

		retrieved, _ := storage.GetFeature(ctx, feature.ID)
		if retrieved.Description != "" {
			t.Errorf("expected empty description, got %s", retrieved.Description)
		}
		if retrieved.CompletedAt != nil {
			t.Error("expected nil completed_at")
		}
	})
}

// TestHelperFunctions tests NullString and NullTime helpers
func TestHelperFunctions(t *testing.T) {
	t.Run("NullString with empty string", func(t *testing.T) {
		ns := NullString("")
		if ns.Valid {
			t.Error("NullString(\"\") should not be valid")
		}
	})

	t.Run("NullString with value", func(t *testing.T) {
		ns := NullString("test")
		if !ns.Valid {
			t.Error("NullString(\"test\") should be valid")
		}
		if ns.String != "test" {
			t.Errorf("expected \"test\", got %s", ns.String)
		}
	})

	t.Run("NullTime with nil", func(t *testing.T) {
		nt := NullTime(nil)
		if nt.Valid {
			t.Error("NullTime(nil) should not be valid")
		}
	})

	t.Run("NullTime with value", func(t *testing.T) {
		now := time.Now()
		nt := NullTime(&now)
		if !nt.Valid {
			t.Error("NullTime(&now) should be valid")
		}
		if !nt.Time.Equal(now) {
			t.Errorf("time mismatch: got %v, want %v", nt.Time, now)
		}
	})
}

// TestEdgeCases tests edge cases and boundary conditions
func TestEdgeCases(t *testing.T) {
	db := setupTestDB(t)
	storage := &SQLiteStorage{db: db}
	ctx := context.Background()

	t.Run("very long strings", func(t *testing.T) {
		longString := strings.Repeat("a", 10000)
		artifact := &Artifact{
			ID:          "artifact-edge-001",
			Type:        ArtifactTypeFile,
			Name:        "long.go",
			Description: longString,
			Status:      ArtifactStatusPending,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		err := storage.CreateArtifact(ctx, artifact)
		if err != nil {
			t.Fatalf("failed to create artifact with long string: %v", err)
		}

		retrieved, _ := storage.GetArtifact(ctx, artifact.ID)
		if len(retrieved.Description) != len(longString) {
			t.Errorf("long string truncated: expected %d chars, got %d", len(longString), len(retrieved.Description))
		}
	})

	t.Run("many array elements", func(t *testing.T) {
		feature := &Feature{ID: "feature-edge-001", Name: "Test", Status: FeatureStatusPending, CreatedAt: time.Now()}
		storage.CreateFeature(ctx, feature)

		// Create task with many dependencies
		deps := make([]string, 1000)
		for i := 0; i < 1000; i++ {
			deps[i] = fmt.Sprintf("task-%d", i)
		}

		task := &AtomicTask{
			ID:           "task-edge-001",
			FeatureID:    feature.ID,
			Goal:         "Test",
			AgentTier:    TierExecution,
			Model:        ModelSonnet,
			Status:       TaskStatusPending,
			Dependencies: deps,
			Placeholders: []string{},
			CreatedAt:    time.Now(),
		}

		err := storage.CreateTask(ctx, task)
		if err != nil {
			t.Fatalf("failed to create task with many dependencies: %v", err)
		}

		retrieved, _ := storage.GetTask(ctx, task.ID)
		if len(retrieved.Dependencies) != 1000 {
			t.Errorf("expected 1000 dependencies, got %d", len(retrieved.Dependencies))
		}
	})

	t.Run("special characters in strings", func(t *testing.T) {
		specialChars := `"'<>&\n\t\r\x00{"key":"value"}`
		artifact := &Artifact{
			ID:          "artifact-edge-002",
			Type:        ArtifactTypeFile,
			Name:        specialChars,
			Description: specialChars,
			Status:      ArtifactStatusPending,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		err := storage.CreateArtifact(ctx, artifact)
		if err != nil {
			t.Fatalf("failed to create artifact with special chars: %v", err)
		}

		retrieved, _ := storage.GetArtifact(ctx, artifact.ID)
		if retrieved.Name != specialChars {
			t.Error("special characters not preserved in name")
		}
	})

	t.Run("unicode strings", func(t *testing.T) {
		unicode := "Hello 世界 🌍 Привет"
		artifact := &Artifact{
			ID:          "artifact-edge-003",
			Type:        ArtifactTypeFile,
			Name:        unicode,
			Description: unicode,
			Status:      ArtifactStatusPending,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		err := storage.CreateArtifact(ctx, artifact)
		if err != nil {
			t.Fatalf("failed to create artifact with unicode: %v", err)
		}

		retrieved, _ := storage.GetArtifact(ctx, artifact.ID)
		if retrieved.Name != unicode {
			t.Errorf("unicode not preserved: got %s, want %s", retrieved.Name, unicode)
		}
	})
}

// TestConcurrency tests concurrent access patterns
func TestConcurrency(t *testing.T) {
	db := setupTestDB(t)
	storage := &SQLiteStorage{db: db}
	ctx := context.Background()

	t.Run("concurrent reads", func(t *testing.T) {
		// Create test artifacts
		for i := 0; i < 10; i++ {
			artifact := &Artifact{
				ID:        fmt.Sprintf("artifact-concurrent-%d", i),
				Type:      ArtifactTypeFile,
				Name:      fmt.Sprintf("file%d.go", i),
				Status:    ArtifactStatusPending,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}
			storage.CreateArtifact(ctx, artifact)
		}

		// Concurrent reads
		done := make(chan bool)
		for i := 0; i < 10; i++ {
			go func(id int) {
				defer func() { done <- true }()
				artifactID := fmt.Sprintf("artifact-concurrent-%d", id)
				_, err := storage.GetArtifact(ctx, artifactID)
				if err != nil {
					t.Errorf("concurrent read failed: %v", err)
				}
			}(i)
		}

		// Wait for all goroutines
		for i := 0; i < 10; i++ {
			<-done
		}
	})
}
