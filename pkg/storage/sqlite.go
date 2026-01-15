// Package storage provides SQLite implementation of SSOT storage.
package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/seattled23/goodvibes/pkg/contracts"
	"strings"
	_ "github.com/mattn/go-sqlite3" // SQLite driver
)

// SQLiteStorage implements Storage interface using SQLite.
//
// Contract:
// - All methods are goroutine-safe (SQLite handles locking)
// - Context cancellation stops in-progress operations
// - All write operations are atomic
type SQLiteStorage struct {
	db *sql.DB
}

// NewSQLiteStorage creates a new SQLite storage instance.
//
// Contract:
// - PRE: dbPath must not be empty
// - POST: returns valid storage with open connection
// - POST: schema is applied
func NewSQLiteStorage(dbPath string) (*SQLiteStorage, error) {
	// PRE: dbPath must not be empty
	contracts.Pre(dbPath != "", "database path cannot be empty")

	// Open database
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(1) // SQLite: single writer
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(time.Hour)

	// Verify connection
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	storage := &SQLiteStorage{db: db}

	// Apply schema
	if err := storage.applySchema(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to apply schema: %w", err)
	}

	// POST: storage is valid
	contracts.Post(storage.db != nil, "database is nil after creation")

	return storage, nil
}

// applySchema creates all SSOT tables if they don't exist.
func (s *SQLiteStorage) applySchema() error {
	schema := `
	-- Artifacts table
	CREATE TABLE IF NOT EXISTS artifacts (
		id TEXT PRIMARY KEY,
		type TEXT NOT NULL CHECK(type IN ('requirement', 'feature', 'code', 'test', 'doc', 'validation', 'file', 'spec', 'metadata')),
		name TEXT NOT NULL,
		description TEXT,
		path TEXT,
		content_hash TEXT,
		status TEXT NOT NULL DEFAULT 'pending' CHECK(status IN ('pending', 'in_progress', 'completed', 'failed')),
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	-- Relationships table
	CREATE TABLE IF NOT EXISTS relationships (
		id TEXT PRIMARY KEY,
		from_artifact_id TEXT NOT NULL,
		to_artifact_id TEXT NOT NULL,
		relationship_type TEXT NOT NULL CHECK(relationship_type IN ('depends_on', 'implements', 'tests', 'documents')),
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (from_artifact_id) REFERENCES artifacts(id),
		FOREIGN KEY (to_artifact_id) REFERENCES artifacts(id),
		UNIQUE(from_artifact_id, to_artifact_id, relationship_type)
	);

	-- Validations table
	CREATE TABLE IF NOT EXISTS validations (
		id TEXT PRIMARY KEY,
		artifact_id TEXT NOT NULL,
		validation_type TEXT NOT NULL CHECK(validation_type IN ('type_check', 'test', 'lint', 'contract')),
		status TEXT NOT NULL CHECK(status IN ('passed', 'failed', 'skipped')),
		message TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (artifact_id) REFERENCES artifacts(id)
	);

	-- Atomic tasks table
	CREATE TABLE IF NOT EXISTS atomic_tasks (
		id TEXT PRIMARY KEY,
		feature_id TEXT NOT NULL,
		artifact_id TEXT,
		goal TEXT NOT NULL,
		context_package TEXT,
		acceptance_criteria TEXT,
		agent_tier TEXT NOT NULL CHECK(agent_tier IN ('planning', 'orchestration', 'execution', 'debugging')),
		model TEXT NOT NULL CHECK(model IN ('opus', 'sonnet', 'haiku', 'gemini')),
		status TEXT NOT NULL DEFAULT 'pending' CHECK(status IN ('pending', 'in_progress', 'completed', 'failed')),
		dependencies TEXT,
		placeholders TEXT,
		output_path TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		completed_at TIMESTAMP,
		FOREIGN KEY (feature_id) REFERENCES features(id)
	);

	-- Features table
	CREATE TABLE IF NOT EXISTS features (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		description TEXT,
		prd_section TEXT,
		complexity TEXT CHECK(complexity IS NULL OR complexity = '' OR complexity IN ('simple', 'moderate', 'complex', 'very_complex')),
		status TEXT NOT NULL DEFAULT 'pending' CHECK(status IN ('pending', 'decomposed', 'in_progress', 'synthesized', 'completed', 'failed')),
		atomic_task_count INTEGER DEFAULT 0,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		completed_at TIMESTAMP
	);

	-- Resynthesis log table
	CREATE TABLE IF NOT EXISTS resynthesis_log (
		id TEXT PRIMARY KEY,
		feature_id TEXT NOT NULL,
		task_ids TEXT,
		merge_strategy TEXT,
		conflicts TEXT,
		status TEXT NOT NULL CHECK(status IN ('pending', 'in_progress', 'completed', 'failed')),
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		completed_at TIMESTAMP,
		FOREIGN KEY (feature_id) REFERENCES features(id)
	);

	-- Visualizations table
	CREATE TABLE IF NOT EXISTS visualizations (
		id TEXT PRIMARY KEY,
		type TEXT NOT NULL CHECK(type IN ('dependency_graph', 'architecture', 'dataflow', 'concurrency')),
		view_mode TEXT NOT NULL CHECK(view_mode IN ('human', 'agent')),
		format TEXT NOT NULL CHECK(format IN ('nomnoml', 'json', 'mermaid', 'dot')),
		content TEXT NOT NULL,
		artifact_ids TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	-- Context packages table
	CREATE TABLE IF NOT EXISTS context_packages (
		id TEXT PRIMARY KEY,
		task_id TEXT NOT NULL,
		artifact_ids TEXT,
		size_bytes INTEGER NOT NULL DEFAULT 0,
		max_tokens INTEGER NOT NULL,
		status TEXT NOT NULL CHECK(status IN ('valid', 'overflow', 'pending')),
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (task_id) REFERENCES atomic_tasks(id)
	);

	-- Session logs table
	CREATE TABLE IF NOT EXISTS session_logs (
		id TEXT PRIMARY KEY,
		timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		task_id TEXT,
		agent_id TEXT,
		event TEXT NOT NULL,
		metadata TEXT,
		FOREIGN KEY (task_id) REFERENCES atomic_tasks(id)
	);

	-- Indexes
	CREATE INDEX IF NOT EXISTS idx_artifacts_status ON artifacts(status);
	CREATE INDEX IF NOT EXISTS idx_artifacts_type ON artifacts(type);
	CREATE INDEX IF NOT EXISTS idx_relationships_from ON relationships(from_artifact_id);
	CREATE INDEX IF NOT EXISTS idx_relationships_to ON relationships(to_artifact_id);
	CREATE INDEX IF NOT EXISTS idx_tasks_feature ON atomic_tasks(feature_id);
	CREATE INDEX IF NOT EXISTS idx_tasks_status ON atomic_tasks(status);
	CREATE INDEX IF NOT EXISTS idx_features_status ON features(status);
	CREATE INDEX IF NOT EXISTS idx_session_logs_task ON session_logs(task_id);
	CREATE INDEX IF NOT EXISTS idx_session_logs_timestamp ON session_logs(timestamp);
	`

	_, err := s.db.Exec(schema)
	return err
}

// Close closes the database connection.
func (s *SQLiteStorage) Close() error {
	if s.db == nil {
		return nil
	}
	return s.db.Close()
}

// Ping verifies database connectivity.
func (s *SQLiteStorage) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

// CreateArtifact inserts a new artifact.
//
// Contract:
// - PRE: artifact must not be nil
// - PRE: artifact.ID must not be empty
// - POST: artifact exists in database
func (s *SQLiteStorage) CreateArtifact(ctx context.Context, artifact *Artifact) error {
	// PRE: validate input
	contracts.Pre(artifact != nil, "artifact cannot be nil")
	contracts.Pre(artifact.ID != "", "artifact ID cannot be empty")
	contracts.Pre(artifact.Type != "", "artifact type cannot be empty")
	contracts.Pre(artifact.Name != "", "artifact name cannot be empty")

	query := `
		INSERT INTO artifacts (id, type, name, description, path, content_hash, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := s.db.ExecContext(ctx, query,
		artifact.ID,
		artifact.Type,
		artifact.Name,
		artifact.Description,
		artifact.Path,
		artifact.ContentHash,
		artifact.Status,
		artifact.CreatedAt,
		artifact.UpdatedAt,
	)

	if err != nil {
		// Check for unique constraint violation (SQLITE_CONSTRAINT_UNIQUE = 2067)
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return ErrAlreadyExists
		}
		return fmt.Errorf("failed to create artifact: %w", err)
	}

	// POST: verify artifact exists
	var count int
	checkQuery := "SELECT COUNT(*) FROM artifacts WHERE id = ?"
	if err := s.db.QueryRowContext(ctx, checkQuery, artifact.ID).Scan(&count); err == nil {
		contracts.Post(count == 1, "artifact not created in database")
	}

	return nil
}

// GetArtifact retrieves an artifact by ID.
//
// Contract:
// - PRE: id must not be empty
// - POST: returns non-nil artifact or ErrNotFound
func (s *SQLiteStorage) GetArtifact(ctx context.Context, id string) (*Artifact, error) {
	// PRE: validate input
	contracts.Pre(id != "", "artifact ID cannot be empty")

	query := `
		SELECT id, type, name, description, path, content_hash, status, created_at, updated_at
		FROM artifacts
		WHERE id = ?
	`

	artifact := &Artifact{}
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&artifact.ID,
		&artifact.Type,
		&artifact.Name,
		&artifact.Description,
		&artifact.Path,
		&artifact.ContentHash,
		&artifact.Status,
		&artifact.CreatedAt,
		&artifact.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("artifact not found: %s", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get artifact: %w", err)
	}

	// POST: artifact is valid
	contracts.Post(artifact.ID == id, "returned artifact has wrong ID")

	return artifact, nil
}

// UpdateArtifact updates an existing artifact.
//
// Contract:
// - PRE: artifact must not be nil
// - PRE: artifact.ID must exist in database
func (s *SQLiteStorage) UpdateArtifact(ctx context.Context, artifact *Artifact) error {
	// PRE: validate input
	contracts.Pre(artifact != nil, "artifact cannot be nil")
	contracts.Pre(artifact.ID != "", "artifact ID cannot be empty")

	artifact.UpdatedAt = time.Now()

	query := `
		UPDATE artifacts
		SET type = ?, name = ?, description = ?, path = ?, content_hash = ?, status = ?, updated_at = ?
		WHERE id = ?
	`

	result, err := s.db.ExecContext(ctx, query,
		artifact.Type,
		artifact.Name,
		artifact.Description,
		artifact.Path,
		artifact.ContentHash,
		artifact.Status,
		artifact.UpdatedAt,
		artifact.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update artifact: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("artifact not found: %s", artifact.ID)
	}

	return nil
}

// DeleteArtifact removes an artifact.
//
// Contract:
// - PRE: id must not be empty
func (s *SQLiteStorage) DeleteArtifact(ctx context.Context, id string) error {
	// PRE: validate input
	contracts.Pre(id != "", "artifact ID cannot be empty")

	query := "DELETE FROM artifacts WHERE id = ?"

	_, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete artifact: %w", err)
	}

	return nil
}

// ListArtifacts returns artifacts matching the filter.
func (s *SQLiteStorage) ListArtifacts(ctx context.Context, filter *ArtifactFilter) ([]*Artifact, error) {
	query := "SELECT id, type, name, description, path, content_hash, status, created_at, updated_at FROM artifacts WHERE 1=1"
	args := []interface{}{}

	if filter != nil {
		if filter.Type != nil {
			query += " AND type = ?"
			args = append(args, *filter.Type)
		}
		if filter.Status != nil {
			query += " AND status = ?"
			args = append(args, *filter.Status)
		}
		if filter.Limit > 0 {
			query += " LIMIT ?"
			args = append(args, filter.Limit)
		}
		if filter.Offset > 0 {
			query += " OFFSET ?"
			args = append(args, filter.Offset)
		}
	}

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list artifacts: %w", err)
	}
	defer rows.Close()

	artifacts := []*Artifact{}
	for rows.Next() {
		artifact := &Artifact{}
		if err := rows.Scan(
			&artifact.ID,
			&artifact.Type,
			&artifact.Name,
			&artifact.Description,
			&artifact.Path,
			&artifact.ContentHash,
			&artifact.Status,
			&artifact.CreatedAt,
			&artifact.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan artifact: %w", err)
		}
		artifacts = append(artifacts, artifact)
	}

	return artifacts, nil
}

// CreateRelationship inserts a new relationship.
func (s *SQLiteStorage) CreateRelationship(ctx context.Context, rel *Relationship) error {
	contracts.Pre(rel != nil, "relationship cannot be nil")
	contracts.Pre(rel.ID != "", "relationship ID cannot be empty")

	query := `
		INSERT INTO relationships (id, from_artifact_id, to_artifact_id, relationship_type, created_at)
		VALUES (?, ?, ?, ?, ?)
	`

	_, err := s.db.ExecContext(ctx, query,
		rel.ID,
		rel.FromArtifactID,
		rel.ToArtifactID,
		rel.Type,
		rel.CreatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create relationship: %w", err)
	}

	return nil
}

// GetRelationships returns all relationships for an artifact.
func (s *SQLiteStorage) GetRelationships(ctx context.Context, artifactID string) ([]*Relationship, error) {
	contracts.Pre(artifactID != "", "artifact ID cannot be empty")

	query := `
		SELECT id, from_artifact_id, to_artifact_id, relationship_type, created_at
		FROM relationships
		WHERE from_artifact_id = ? OR to_artifact_id = ?
	`

	rows, err := s.db.QueryContext(ctx, query, artifactID, artifactID)
	if err != nil {
		return nil, fmt.Errorf("failed to get relationships: %w", err)
	}
	defer rows.Close()

	relationships := []*Relationship{}
	for rows.Next() {
		rel := &Relationship{}
		if err := rows.Scan(
			&rel.ID,
			&rel.FromArtifactID,
			&rel.ToArtifactID,
			&rel.Type,
			&rel.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan relationship: %w", err)
		}
		relationships = append(relationships, rel)
	}

	return relationships, nil
}

// DeleteRelationship removes a relationship.
func (s *SQLiteStorage) DeleteRelationship(ctx context.Context, id string) error {
	contracts.Pre(id != "", "relationship ID cannot be empty")

	query := "DELETE FROM relationships WHERE id = ?"

	_, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete relationship: %w", err)
	}

	return nil
}

// CreateTask inserts a new task.
func (s *SQLiteStorage) CreateTask(ctx context.Context, task *AtomicTask) error {
	contracts.Pre(task != nil, "task cannot be nil")
	contracts.Pre(task.ID != "", "task ID cannot be empty")

	// Convert arrays to JSON
	depsJSON, err := json.Marshal(task.Dependencies)
	if err != nil {
		return fmt.Errorf("failed to marshal dependencies: %w", err)
	}

	placeholdersJSON, err := json.Marshal(task.Placeholders)
	if err != nil {
		return fmt.Errorf("failed to marshal placeholders: %w", err)
	}

	query := `
		INSERT INTO atomic_tasks (
			id, feature_id, artifact_id, goal, context_package, acceptance_criteria,
			agent_tier, model, status, dependencies, placeholders, output_path,
			created_at, completed_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err = s.db.ExecContext(ctx, query,
		task.ID,
		task.FeatureID,
		NullString(task.ArtifactID),
		task.Goal,
		NullString(task.ContextPackage),
		NullString(task.AcceptanceCriteria),
		task.AgentTier,
		task.Model,
		task.Status,
		string(depsJSON),
		string(placeholdersJSON),
		NullString(task.OutputPath),
		task.CreatedAt,
		NullTime(task.CompletedAt),
	)

	if err != nil {
		return fmt.Errorf("failed to create task: %w", err)
	}

	return nil
}

// GetTask retrieves a task by ID.
func (s *SQLiteStorage) GetTask(ctx context.Context, id string) (*AtomicTask, error) {
	contracts.Pre(id != "", "task ID cannot be empty")

	query := `
		SELECT id, feature_id, artifact_id, goal, context_package, acceptance_criteria,
			   agent_tier, model, status, dependencies, placeholders, output_path,
			   created_at, completed_at
		FROM atomic_tasks
		WHERE id = ?
	`

	task := &AtomicTask{}
	var depsJSON, placeholdersJSON string
	var artifactID, contextPackage, acceptanceCriteria, outputPath sql.NullString
	var completedAt sql.NullTime

	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&task.ID,
		&task.FeatureID,
		&artifactID,
		&task.Goal,
		&contextPackage,
		&acceptanceCriteria,
		&task.AgentTier,
		&task.Model,
		&task.Status,
		&depsJSON,
		&placeholdersJSON,
		&outputPath,
		&task.CreatedAt,
		&completedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("task not found: %s", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get task: %w", err)
	}

	// Convert nullable fields
	if artifactID.Valid {
		task.ArtifactID = artifactID.String
	}
	if contextPackage.Valid {
		task.ContextPackage = contextPackage.String
	}
	if acceptanceCriteria.Valid {
		task.AcceptanceCriteria = acceptanceCriteria.String
	}
	if outputPath.Valid {
		task.OutputPath = outputPath.String
	}
	if completedAt.Valid {
		task.CompletedAt = &completedAt.Time
	}

	// Unmarshal JSON arrays
	if err := json.Unmarshal([]byte(depsJSON), &task.Dependencies); err != nil {
		return nil, fmt.Errorf("failed to unmarshal dependencies: %w", err)
	}
	if err := json.Unmarshal([]byte(placeholdersJSON), &task.Placeholders); err != nil {
		return nil, fmt.Errorf("failed to unmarshal placeholders: %w", err)
	}

	return task, nil
}

// UpdateTask updates an existing task.
func (s *SQLiteStorage) UpdateTask(ctx context.Context, task *AtomicTask) error {
	contracts.Pre(task != nil, "task cannot be nil")
	contracts.Pre(task.ID != "", "task ID cannot be empty")

	depsJSON, err := json.Marshal(task.Dependencies)
	if err != nil {
		return fmt.Errorf("failed to marshal dependencies: %w", err)
	}

	placeholdersJSON, err := json.Marshal(task.Placeholders)
	if err != nil {
		return fmt.Errorf("failed to marshal placeholders: %w", err)
	}

	query := `
		UPDATE atomic_tasks
		SET feature_id = ?, artifact_id = ?, goal = ?, context_package = ?,
		    acceptance_criteria = ?, agent_tier = ?, model = ?, status = ?,
		    dependencies = ?, placeholders = ?, output_path = ?, completed_at = ?
		WHERE id = ?
	`

	result, err := s.db.ExecContext(ctx, query,
		task.FeatureID,
		NullString(task.ArtifactID),
		task.Goal,
		NullString(task.ContextPackage),
		NullString(task.AcceptanceCriteria),
		task.AgentTier,
		task.Model,
		task.Status,
		string(depsJSON),
		string(placeholdersJSON),
		NullString(task.OutputPath),
		NullTime(task.CompletedAt),
		task.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update task: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("task not found: %s", task.ID)
	}

	return nil
}

// ListTasks returns tasks matching the filter.
func (s *SQLiteStorage) ListTasks(ctx context.Context, filter *TaskFilter) ([]*AtomicTask, error) {
	query := `
		SELECT id, feature_id, artifact_id, goal, context_package, acceptance_criteria,
			   agent_tier, model, status, dependencies, placeholders, output_path,
			   created_at, completed_at
		FROM atomic_tasks
		WHERE 1=1
	`
	args := []interface{}{}

	if filter != nil {
		if filter.FeatureID != nil {
			query += " AND feature_id = ?"
			args = append(args, *filter.FeatureID)
		}
		if filter.Status != nil {
			query += " AND status = ?"
			args = append(args, *filter.Status)
		}
		if filter.AgentTier != nil {
			query += " AND agent_tier = ?"
			args = append(args, *filter.AgentTier)
		}
		if filter.Limit > 0 {
			query += " LIMIT ?"
			args = append(args, filter.Limit)
		}
		if filter.Offset > 0 {
			query += " OFFSET ?"
			args = append(args, filter.Offset)
		}
	}

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list tasks: %w", err)
	}
	defer rows.Close()

	tasks := []*AtomicTask{}
	for rows.Next() {
		task := &AtomicTask{}
		var depsJSON, placeholdersJSON string
		var artifactID, contextPackage, acceptanceCriteria, outputPath sql.NullString
		var completedAt sql.NullTime

		if err := rows.Scan(
			&task.ID,
			&task.FeatureID,
			&artifactID,
			&task.Goal,
			&contextPackage,
			&acceptanceCriteria,
			&task.AgentTier,
			&task.Model,
			&task.Status,
			&depsJSON,
			&placeholdersJSON,
			&outputPath,
			&task.CreatedAt,
			&completedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan task: %w", err)
		}

		// Convert nullable fields
		if artifactID.Valid {
			task.ArtifactID = artifactID.String
		}
		if contextPackage.Valid {
			task.ContextPackage = contextPackage.String
		}
		if acceptanceCriteria.Valid {
			task.AcceptanceCriteria = acceptanceCriteria.String
		}
		if outputPath.Valid {
			task.OutputPath = outputPath.String
		}
		if completedAt.Valid {
			task.CompletedAt = &completedAt.Time
		}

		// Unmarshal JSON arrays
		if err := json.Unmarshal([]byte(depsJSON), &task.Dependencies); err != nil {
			return nil, fmt.Errorf("failed to unmarshal dependencies: %w", err)
		}
		if err := json.Unmarshal([]byte(placeholdersJSON), &task.Placeholders); err != nil {
			return nil, fmt.Errorf("failed to unmarshal placeholders: %w", err)
		}

		tasks = append(tasks, task)
	}

	return tasks, nil
}

// CreateFeature inserts a new feature.
func (s *SQLiteStorage) CreateFeature(ctx context.Context, feature *Feature) error {
	contracts.Pre(feature != nil, "feature cannot be nil")
	contracts.Pre(feature.ID != "", "feature ID cannot be empty")

	query := `
		INSERT INTO features (
			id, name, description, prd_section, complexity, status,
			atomic_task_count, created_at, completed_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := s.db.ExecContext(ctx, query,
		feature.ID,
		feature.Name,
		NullString(feature.Description),
		NullString(feature.PRDSection),
		feature.Complexity,
		feature.Status,
		feature.AtomicTaskCount,
		feature.CreatedAt,
		NullTime(feature.CompletedAt),
	)

	if err != nil {
		return fmt.Errorf("failed to create feature: %w", err)
	}

	return nil
}

// GetFeature retrieves a feature by ID.
func (s *SQLiteStorage) GetFeature(ctx context.Context, id string) (*Feature, error) {
	contracts.Pre(id != "", "feature ID cannot be empty")

	query := `
		SELECT id, name, description, prd_section, complexity, status,
			   atomic_task_count, created_at, completed_at
		FROM features
		WHERE id = ?
	`

	feature := &Feature{}
	var description, prdSection sql.NullString
	var completedAt sql.NullTime

	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&feature.ID,
		&feature.Name,
		&description,
		&prdSection,
		&feature.Complexity,
		&feature.Status,
		&feature.AtomicTaskCount,
		&feature.CreatedAt,
		&completedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("feature not found: %s", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get feature: %w", err)
	}

	if description.Valid {
		feature.Description = description.String
	}
	if prdSection.Valid {
		feature.PRDSection = prdSection.String
	}
	if completedAt.Valid {
		feature.CompletedAt = &completedAt.Time
	}

	return feature, nil
}

// UpdateFeature updates an existing feature.
func (s *SQLiteStorage) UpdateFeature(ctx context.Context, feature *Feature) error {
	contracts.Pre(feature != nil, "feature cannot be nil")
	contracts.Pre(feature.ID != "", "feature ID cannot be empty")

	query := `
		UPDATE features
		SET name = ?, description = ?, prd_section = ?, complexity = ?,
		    status = ?, atomic_task_count = ?, completed_at = ?
		WHERE id = ?
	`

	result, err := s.db.ExecContext(ctx, query,
		feature.Name,
		NullString(feature.Description),
		NullString(feature.PRDSection),
		feature.Complexity,
		feature.Status,
		feature.AtomicTaskCount,
		NullTime(feature.CompletedAt),
		feature.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update feature: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("feature not found: %s", feature.ID)
	}

	return nil
}

// ListFeatures returns features matching the filter.
func (s *SQLiteStorage) ListFeatures(ctx context.Context, filter *FeatureFilter) ([]*Feature, error) {
	query := `
		SELECT id, name, description, prd_section, complexity, status,
			   atomic_task_count, created_at, completed_at
		FROM features
		WHERE 1=1
	`
	args := []interface{}{}

	if filter != nil {
		if filter.Status != nil {
			query += " AND status = ?"
			args = append(args, *filter.Status)
		}
		if filter.Limit > 0 {
			query += " LIMIT ?"
			args = append(args, filter.Limit)
		}
		if filter.Offset > 0 {
			query += " OFFSET ?"
			args = append(args, filter.Offset)
		}
	}

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list features: %w", err)
	}
	defer rows.Close()

	features := []*Feature{}
	for rows.Next() {
		feature := &Feature{}
		var description, prdSection sql.NullString
		var completedAt sql.NullTime

		if err := rows.Scan(
			&feature.ID,
			&feature.Name,
			&description,
			&prdSection,
			&feature.Complexity,
			&feature.Status,
			&feature.AtomicTaskCount,
			&feature.CreatedAt,
			&completedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan feature: %w", err)
		}

		if description.Valid {
			feature.Description = description.String
		}
		if prdSection.Valid {
			feature.PRDSection = prdSection.String
		}
		if completedAt.Valid {
			feature.CompletedAt = &completedAt.Time
		}

		features = append(features, feature)
	}

	return features, nil
}

// LogEvent inserts a session log entry.
func (s *SQLiteStorage) LogEvent(ctx context.Context, event *SessionLog) error {
	contracts.Pre(event != nil, "event cannot be nil")
	contracts.Pre(event.ID != "", "event ID cannot be empty")

	metadataJSON, err := json.Marshal(event.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	query := `
		INSERT INTO session_logs (id, timestamp, task_id, agent_id, event, metadata)
		VALUES (?, ?, ?, ?, ?, ?)
	`

	_, err = s.db.ExecContext(ctx, query,
		event.ID,
		event.Timestamp,
		NullString(event.TaskID),
		NullString(event.AgentID),
		event.Event,
		string(metadataJSON),
	)

	if err != nil {
		return fmt.Errorf("failed to log event: %w", err)
	}

	return nil
}

// GetSessionLogs returns session logs matching the filter.
func (s *SQLiteStorage) GetSessionLogs(ctx context.Context, filter *SessionLogFilter) ([]*SessionLog, error) {
	query := "SELECT id, timestamp, task_id, agent_id, event, metadata FROM session_logs WHERE 1=1"
	args := []interface{}{}

	if filter != nil {
		if filter.TaskID != nil {
			query += " AND task_id = ?"
			args = append(args, *filter.TaskID)
		}
		if filter.AgentID != nil {
			query += " AND agent_id = ?"
			args = append(args, *filter.AgentID)
		}
		if filter.StartTime != nil {
			query += " AND timestamp >= ?"
			args = append(args, *filter.StartTime)
		}
		if filter.EndTime != nil {
			query += " AND timestamp <= ?"
			args = append(args, *filter.EndTime)
		}
	}

	// Always sort by timestamp DESC
	query += " ORDER BY timestamp DESC"

	if filter != nil {
		if filter.Limit > 0 {
			query += " LIMIT ?"
			args = append(args, filter.Limit)
		}
		if filter.Offset > 0 {
			query += " OFFSET ?"
			args = append(args, filter.Offset)
		}
	}

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get session logs: %w", err)
	}
	defer rows.Close()

	logs := []*SessionLog{}
	for rows.Next() {
		log := &SessionLog{}
		var taskID, agentID sql.NullString
		var metadataJSON string

		if err := rows.Scan(
			&log.ID,
			&log.Timestamp,
			&taskID,
			&agentID,
			&log.Event,
			&metadataJSON,
		); err != nil {
			return nil, fmt.Errorf("failed to scan session log: %w", err)
		}

		if taskID.Valid {
			log.TaskID = taskID.String
		}
		if agentID.Valid {
			log.AgentID = agentID.String
		}

		if err := json.Unmarshal([]byte(metadataJSON), &log.Metadata); err != nil {
			return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
		}

		logs = append(logs, log)
	}

	return logs, nil
}

// CreateValidation inserts a validation result.
func (s *SQLiteStorage) CreateValidation(ctx context.Context, validation *Validation) error {
	contracts.Pre(validation != nil, "validation cannot be nil")
	contracts.Pre(validation.ID != "", "validation ID cannot be empty")

	query := `
		INSERT INTO validations (id, artifact_id, validation_type, status, message, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`

	_, err := s.db.ExecContext(ctx, query,
		validation.ID,
		validation.ArtifactID,
		validation.Type,
		validation.Status,
		NullString(validation.Message),
		validation.CreatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create validation: %w", err)
	}

	return nil
}

// GetValidations returns all validations for an artifact.
func (s *SQLiteStorage) GetValidations(ctx context.Context, artifactID string) ([]*Validation, error) {
	contracts.Pre(artifactID != "", "artifact ID cannot be empty")

	query := `
		SELECT id, artifact_id, validation_type, status, message, created_at
		FROM validations
		WHERE artifact_id = ?
		ORDER BY created_at DESC
	`

	rows, err := s.db.QueryContext(ctx, query, artifactID)
	if err != nil {
		return nil, fmt.Errorf("failed to get validations: %w", err)
	}
	defer rows.Close()

	validations := []*Validation{}
	for rows.Next() {
		validation := &Validation{}
		var message sql.NullString

		if err := rows.Scan(
			&validation.ID,
			&validation.ArtifactID,
			&validation.Type,
			&validation.Status,
			&message,
			&validation.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan validation: %w", err)
		}

		if message.Valid {
			validation.Message = message.String
		}

		validations = append(validations, validation)
	}

	return validations, nil
}

// CreateContextPackage inserts a context package.
func (s *SQLiteStorage) CreateContextPackage(ctx context.Context, pkg *ContextPackage) error {
	contracts.Pre(pkg != nil, "context package cannot be nil")
	contracts.Pre(pkg.ID != "", "context package ID cannot be empty")

	artifactIDsJSON, err := json.Marshal(pkg.ArtifactIDs)
	if err != nil {
		return fmt.Errorf("failed to marshal artifact IDs: %w", err)
	}

	query := `
		INSERT INTO context_packages (id, task_id, artifact_ids, size_bytes, max_tokens, status, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	_, err = s.db.ExecContext(ctx, query,
		pkg.ID,
		pkg.TaskID,
		string(artifactIDsJSON),
		pkg.SizeBytes,
		pkg.MaxTokens,
		pkg.Status,
		pkg.CreatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create context package: %w", err)
	}

	return nil
}

// GetContextPackage retrieves a context package by ID.
func (s *SQLiteStorage) GetContextPackage(ctx context.Context, id string) (*ContextPackage, error) {
	contracts.Pre(id != "", "context package ID cannot be empty")

	query := `
		SELECT id, task_id, artifact_ids, size_bytes, max_tokens, status, created_at
		FROM context_packages
		WHERE id = ?
	`

	pkg := &ContextPackage{}
	var artifactIDsJSON string

	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&pkg.ID,
		&pkg.TaskID,
		&artifactIDsJSON,
		&pkg.SizeBytes,
		&pkg.MaxTokens,
		&pkg.Status,
		&pkg.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("context package not found: %s", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get context package: %w", err)
	}

	if err := json.Unmarshal([]byte(artifactIDsJSON), &pkg.ArtifactIDs); err != nil {
		return nil, fmt.Errorf("failed to unmarshal artifact IDs: %w", err)
	}

	return pkg, nil
}

// CreateVisualization inserts a visualization.
func (s *SQLiteStorage) CreateVisualization(ctx context.Context, viz *Visualization) error {
	contracts.Pre(viz != nil, "visualization cannot be nil")
	contracts.Pre(viz.ID != "", "visualization ID cannot be empty")

	artifactIDsJSON, err := json.Marshal(viz.ArtifactIDs)
	if err != nil {
		return fmt.Errorf("failed to marshal artifact IDs: %w", err)
	}

	query := `
		INSERT INTO visualizations (id, type, view_mode, format, content, artifact_ids, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	_, err = s.db.ExecContext(ctx, query,
		viz.ID,
		viz.Type,
		viz.ViewMode,
		viz.Format,
		viz.Content,
		string(artifactIDsJSON),
		viz.CreatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create visualization: %w", err)
	}

	return nil
}

// GetVisualization retrieves a visualization by ID.
func (s *SQLiteStorage) GetVisualization(ctx context.Context, id string) (*Visualization, error) {
	contracts.Pre(id != "", "visualization ID cannot be empty")

	query := `
		SELECT id, type, view_mode, format, content, artifact_ids, created_at
		FROM visualizations
		WHERE id = ?
	`

	viz := &Visualization{}
	var artifactIDsJSON string

	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&viz.ID,
		&viz.Type,
		&viz.ViewMode,
		&viz.Format,
		&viz.Content,
		&artifactIDsJSON,
		&viz.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("visualization not found: %s", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get visualization: %w", err)
	}

	if err := json.Unmarshal([]byte(artifactIDsJSON), &viz.ArtifactIDs); err != nil {
		return nil, fmt.Errorf("failed to unmarshal artifact IDs: %w", err)
	}

	return viz, nil
}

// CreateResynthesisLog inserts a resynthesis log.
func (s *SQLiteStorage) CreateResynthesisLog(ctx context.Context, log *ResynthesisLog) error {
	contracts.Pre(log != nil, "resynthesis log cannot be nil")
	contracts.Pre(log.ID != "", "resynthesis log ID cannot be empty")

	taskIDsJSON, err := json.Marshal(log.TaskIDs)
	if err != nil {
		return fmt.Errorf("failed to marshal task IDs: %w", err)
	}

	conflictsJSON, err := json.Marshal(log.Conflicts)
	if err != nil {
		return fmt.Errorf("failed to marshal conflicts: %w", err)
	}

	query := `
		INSERT INTO resynthesis_log (
			id, feature_id, task_ids, merge_strategy, conflicts, status,
			created_at, completed_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err = s.db.ExecContext(ctx, query,
		log.ID,
		log.FeatureID,
		string(taskIDsJSON),
		NullString(log.MergeStrategy),
		string(conflictsJSON),
		log.Status,
		log.CreatedAt,
		NullTime(log.CompletedAt),
	)

	if err != nil {
		return fmt.Errorf("failed to create resynthesis log: %w", err)
	}

	return nil
}

// GetResynthesisLog retrieves a resynthesis log by ID.
func (s *SQLiteStorage) GetResynthesisLog(ctx context.Context, id string) (*ResynthesisLog, error) {
	contracts.Pre(id != "", "resynthesis log ID cannot be empty")

	query := `
		SELECT id, feature_id, task_ids, merge_strategy, conflicts, status, created_at, completed_at
		FROM resynthesis_log
		WHERE id = ?
	`

	log := &ResynthesisLog{}
	var taskIDsJSON, conflictsJSON string
	var mergeStrategy sql.NullString
	var completedAt sql.NullTime

	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&log.ID,
		&log.FeatureID,
		&taskIDsJSON,
		&mergeStrategy,
		&conflictsJSON,
		&log.Status,
		&log.CreatedAt,
		&completedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("resynthesis log not found: %s", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get resynthesis log: %w", err)
	}

	if mergeStrategy.Valid {
		log.MergeStrategy = mergeStrategy.String
	}
	if completedAt.Valid {
		log.CompletedAt = &completedAt.Time
	}

	if err := json.Unmarshal([]byte(taskIDsJSON), &log.TaskIDs); err != nil {
		return nil, fmt.Errorf("failed to unmarshal task IDs: %w", err)
	}
	if err := json.Unmarshal([]byte(conflictsJSON), &log.Conflicts); err != nil {
		return nil, fmt.Errorf("failed to unmarshal conflicts: %w", err)
	}

	return log, nil
}

// BeginTx starts a new transaction.
func (s *SQLiteStorage) BeginTx(ctx context.Context) (Transaction, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}

	return &sqliteTx{tx: tx, storage: s}, nil
}

// sqliteTx implements Transaction interface.
type sqliteTx struct {
	tx      *sql.Tx
	storage *SQLiteStorage
}

func (t *sqliteTx) Commit() error {
	return t.tx.Commit()
}

func (t *sqliteTx) Rollback() error {
	return t.tx.Rollback()
}

func (t *sqliteTx) CreateArtifact(ctx context.Context, artifact *Artifact) error {
	contracts.Pre(artifact != nil, "artifact cannot be nil")

	query := `
		INSERT INTO artifacts (id, type, name, description, path, content_hash, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := t.tx.ExecContext(ctx, query,
		artifact.ID,
		artifact.Type,
		artifact.Name,
		artifact.Description,
		artifact.Path,
		artifact.ContentHash,
		artifact.Status,
		artifact.CreatedAt,
		artifact.UpdatedAt,
	)

	return err
}

func (t *sqliteTx) CreateTask(ctx context.Context, task *AtomicTask) error {
	contracts.Pre(task != nil, "task cannot be nil")

	depsJSON, _ := json.Marshal(task.Dependencies)
	placeholdersJSON, _ := json.Marshal(task.Placeholders)

	query := `
		INSERT INTO atomic_tasks (
			id, feature_id, artifact_id, goal, context_package, acceptance_criteria,
			agent_tier, model, status, dependencies, placeholders, output_path,
			created_at, completed_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := t.tx.ExecContext(ctx, query,
		task.ID,
		task.FeatureID,
		NullString(task.ArtifactID),
		task.Goal,
		NullString(task.ContextPackage),
		NullString(task.AcceptanceCriteria),
		task.AgentTier,
		task.Model,
		task.Status,
		string(depsJSON),
		string(placeholdersJSON),
		NullString(task.OutputPath),
		task.CreatedAt,
		NullTime(task.CompletedAt),
	)

	return err
}

func (t *sqliteTx) UpdateTask(ctx context.Context, task *AtomicTask) error {
	contracts.Pre(task != nil, "task cannot be nil")

	depsJSON, _ := json.Marshal(task.Dependencies)
	placeholdersJSON, _ := json.Marshal(task.Placeholders)

	query := `
		UPDATE atomic_tasks
		SET feature_id = ?, artifact_id = ?, goal = ?, context_package = ?,
		    acceptance_criteria = ?, agent_tier = ?, model = ?, status = ?,
		    dependencies = ?, placeholders = ?, output_path = ?, completed_at = ?
		WHERE id = ?
	`

	_, err := t.tx.ExecContext(ctx, query,
		task.FeatureID,
		NullString(task.ArtifactID),
		task.Goal,
		NullString(task.ContextPackage),
		NullString(task.AcceptanceCriteria),
		task.AgentTier,
		task.Model,
		task.Status,
		string(depsJSON),
		string(placeholdersJSON),
		NullString(task.OutputPath),
		NullTime(task.CompletedAt),
		task.ID,
	)

	return err
}
