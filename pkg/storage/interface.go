// Package storage provides abstraction over persistence layers.
//
// This package defines interfaces for SSOT (Single Source of Truth) storage
// and provides implementations for different backends (SQLite, PostgreSQL, etc.).
//
// Design principles:
// - Interface-first: Storage backends are pluggable
// - Transaction support: ACID guarantees for multi-step operations
// - Type safety: Strongly typed queries and results
// - Testability: In-memory implementation for tests
package storage

import (
	"context"
	"database/sql"
	"time"
	"fmt"

	"github.com/seattled23/goodvibes/pkg/contracts"
)

// Sentinel errors
var (
	// ErrAlreadyExists indicates that the entity already exists in the storage.
	ErrAlreadyExists = fmt.Errorf("entity already exists")
	// ErrNotFound indicates that the entity was not found in the storage.
	ErrNotFound = fmt.Errorf("entity not found")
)

// Storage provides persistence for SSOT entities.
//
// All methods accept context for cancellation and timeout control.
// All write operations should be atomic (use transactions internally).
//
// Contract:
// - All methods are goroutine-safe
// - Context cancellation stops in-progress operations
// - Errors are wrapped with context for debugging
type Storage interface {
	// Lifecycle
	Close() error
	Ping(ctx context.Context) error

	// Artifacts
	CreateArtifact(ctx context.Context, artifact *Artifact) error
	GetArtifact(ctx context.Context, id string) (*Artifact, error)
	UpdateArtifact(ctx context.Context, artifact *Artifact) error
	DeleteArtifact(ctx context.Context, id string) error
	ListArtifacts(ctx context.Context, filter *ArtifactFilter) ([]*Artifact, error)

	// Relationships
	CreateRelationship(ctx context.Context, rel *Relationship) error
	GetRelationships(ctx context.Context, artifactID string) ([]*Relationship, error)
	DeleteRelationship(ctx context.Context, id string) error

	// Atomic Tasks
	CreateTask(ctx context.Context, task *AtomicTask) error
	GetTask(ctx context.Context, id string) (*AtomicTask, error)
	UpdateTask(ctx context.Context, task *AtomicTask) error
	ListTasks(ctx context.Context, filter *TaskFilter) ([]*AtomicTask, error)

	// Features
	CreateFeature(ctx context.Context, feature *Feature) error
	GetFeature(ctx context.Context, id string) (*Feature, error)
	UpdateFeature(ctx context.Context, feature *Feature) error
	ListFeatures(ctx context.Context, filter *FeatureFilter) ([]*Feature, error)

	// Session Logs (audit trail)
	LogEvent(ctx context.Context, event *SessionLog) error
	GetSessionLogs(ctx context.Context, filter *SessionLogFilter) ([]*SessionLog, error)

	// Validations
	CreateValidation(ctx context.Context, validation *Validation) error
	GetValidations(ctx context.Context, artifactID string) ([]*Validation, error)

	// Context Packages
	CreateContextPackage(ctx context.Context, pkg *ContextPackage) error
	GetContextPackage(ctx context.Context, id string) (*ContextPackage, error)

	// Visualizations
	CreateVisualization(ctx context.Context, viz *Visualization) error
	GetVisualization(ctx context.Context, id string) (*Visualization, error)

	// Resynthesis
	CreateResynthesisLog(ctx context.Context, log *ResynthesisLog) error
	GetResynthesisLog(ctx context.Context, id string) (*ResynthesisLog, error)

	// Transactions
	BeginTx(ctx context.Context) (Transaction, error)
}

// Transaction represents a database transaction.
//
// Usage:
//
//	tx, err := storage.BeginTx(ctx)
//	if err != nil { return err }
//	defer tx.Rollback() // Safe to call even after Commit
//
//	// Perform operations
//	if err := tx.CreateArtifact(ctx, artifact); err != nil {
//	    return err // Rollback via defer
//	}
//
//	return tx.Commit() // Success
type Transaction interface {
	Commit() error
	Rollback() error

	// Same operations as Storage, but within transaction
	CreateArtifact(ctx context.Context, artifact *Artifact) error
	CreateTask(ctx context.Context, task *AtomicTask) error
	UpdateTask(ctx context.Context, task *AtomicTask) error
	// ... (subset of Storage methods)
}

// Entity Types

// ArtifactType represents the type of artifact
type ArtifactType string

const (
	ArtifactTypeRequirement ArtifactType = "requirement"
	ArtifactTypeFeature     ArtifactType = "feature"
	ArtifactTypeCode        ArtifactType = "code"
	ArtifactTypeTest        ArtifactType = "test"
	ArtifactTypeDoc         ArtifactType = "doc"
	ArtifactTypeValidation  ArtifactType = "validation"
	ArtifactTypeFile        ArtifactType = "file"
	ArtifactTypeSpec        ArtifactType = "spec"
	ArtifactTypeMetadata    ArtifactType = "metadata"
)

// ArtifactStatus represents the status of an artifact
type ArtifactStatus string

const (
	ArtifactStatusPending    ArtifactStatus = "pending"
	ArtifactStatusInProgress ArtifactStatus = "in_progress"
	ArtifactStatusCompleted  ArtifactStatus = "completed"
	ArtifactStatusFailed     ArtifactStatus = "failed"
)

// Artifact represents a file, spec, test, doc, or metadata entity
type Artifact struct {
	ID          string         `json:"id"`
	Type        ArtifactType   `json:"type"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Path        string         `json:"path"`
	ContentHash string         `json:"content_hash"`
	Status      ArtifactStatus `json:"status"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

// Validate checks artifact invariants
func (a *Artifact) Validate() error {
	contracts.Pre(a.ID != "", "artifact ID cannot be empty")
	contracts.Pre(a.Type != "", "artifact type cannot be empty")
	contracts.Pre(a.Name != "", "artifact name cannot be empty")
	return nil
}

// RelationshipType represents the type of relationship
type RelationshipType string

const (
	RelationDependsOn  RelationshipType = "depends_on"
	RelationImplements RelationshipType = "implements"
	RelationTests      RelationshipType = "tests"
	RelationDocuments  RelationshipType = "documents"
)

// Relationship represents a dependency between artifacts
type Relationship struct {
	ID             string           `json:"id"`
	FromArtifactID string           `json:"from_artifact_id"`
	ToArtifactID   string           `json:"to_artifact_id"`
	Type           RelationshipType `json:"relationship_type"`
	CreatedAt      time.Time        `json:"created_at"`
}

// AgentTier represents the tier of agent assignment
type AgentTier string

const (
	TierPlanning      AgentTier = "planning"
	TierOrchestration AgentTier = "orchestration"
	TierExecution     AgentTier = "execution"
	TierDebugging     AgentTier = "debugging"
)

// Model represents the AI model to use
type Model string

const (
	ModelOpus   Model = "opus"
	ModelSonnet Model = "sonnet"
	ModelHaiku  Model = "haiku"
	ModelGemini Model = "gemini"
)

// TaskStatus represents the status of a task
type TaskStatus string

const (
	TaskStatusPending    TaskStatus = "pending"
	TaskStatusInProgress TaskStatus = "in_progress"
	TaskStatusCompleted  TaskStatus = "completed"
	TaskStatusFailed     TaskStatus = "failed"
)

// AtomicTask represents an individual unit of work
type AtomicTask struct {
	ID                 string     `json:"id"`
	FeatureID          string     `json:"feature_id"`
	ArtifactID         string     `json:"artifact_id,omitempty"`
	Goal               string     `json:"goal"`
	ContextPackage     string     `json:"context_package,omitempty"`
	AcceptanceCriteria string     `json:"acceptance_criteria,omitempty"`
	AgentTier          AgentTier  `json:"agent_tier"`
	Model              Model      `json:"model"`
	Status             TaskStatus `json:"status"`
	Dependencies       []string   `json:"dependencies,omitempty"`
	Placeholders       []string   `json:"placeholders,omitempty"`
	OutputPath         string     `json:"output_path,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	CompletedAt        *time.Time `json:"completed_at,omitempty"`
}

// FeatureComplexity represents the complexity of a feature
type FeatureComplexity string

const (
	ComplexitySimple      FeatureComplexity = "simple"
	ComplexityModerate    FeatureComplexity = "moderate"
	ComplexityComplex     FeatureComplexity = "complex"
	ComplexityVeryComplex FeatureComplexity = "very_complex"
)

// FeatureStatus represents the status of a feature
type FeatureStatus string

const (
	FeatureStatusPending    FeatureStatus = "pending"
	FeatureStatusDecomposed FeatureStatus = "decomposed"
	FeatureStatusInProgress FeatureStatus = "in_progress"
	FeatureStatusSynthesized FeatureStatus = "synthesized"
	FeatureStatusCompleted  FeatureStatus = "completed"
	FeatureStatusFailed     FeatureStatus = "failed"
)

// Feature represents a high-level feature definition
type Feature struct {
	ID              string            `json:"id"`
	Name            string            `json:"name"`
	Description     string            `json:"description,omitempty"`
	PRDSection      string            `json:"prd_section,omitempty"`
	Complexity      FeatureComplexity `json:"complexity,omitempty"`
	Status          FeatureStatus     `json:"status"`
	AtomicTaskCount int               `json:"atomic_task_count"`
	CreatedAt       time.Time         `json:"created_at"`
	CompletedAt     *time.Time        `json:"completed_at,omitempty"`
}

// ValidationStatus represents validation result
type ValidationStatus string

const (
	ValidationPassed  ValidationStatus = "passed"
	ValidationFailed  ValidationStatus = "failed"
	ValidationSkipped ValidationStatus = "skipped"
)

// ValidationType represents the type of validation
type ValidationType string

const (
	ValidationTypeCheck    ValidationType = "type_check"
	ValidationTest         ValidationType = "test"
	ValidationLint         ValidationType = "lint"
	ValidationContract     ValidationType = "contract"
)

// Validation represents a validation result
type Validation struct {
	ID         string           `json:"id"`
	ArtifactID string           `json:"artifact_id"`
	Type       ValidationType   `json:"validation_type"`
	Status     ValidationStatus `json:"status"`
	Message    string           `json:"message,omitempty"`
	CreatedAt  time.Time        `json:"created_at"`
}

// ContextStatus represents context package validation status
type ContextStatus string

const (
	ContextValid    ContextStatus = "valid"
	ContextOverflow ContextStatus = "overflow"
	ContextPending  ContextStatus = "pending"
)

// ContextPackage represents isolated context for a task
type ContextPackage struct {
	ID          string        `json:"id"`
	TaskID      string        `json:"task_id"`
	ArtifactIDs []string      `json:"artifact_ids"`
	SizeBytes   int           `json:"size_bytes"`
	MaxTokens   int           `json:"max_tokens"`
	Status      ContextStatus `json:"status"`
	CreatedAt   time.Time     `json:"created_at"`
}

// VisualizationType represents the type of visualization
type VisualizationType string

const (
	VizDependencyGraph VisualizationType = "dependency_graph"
	VizArchitecture    VisualizationType = "architecture"
	VizDataflow        VisualizationType = "dataflow"
	VizConcurrency     VisualizationType = "concurrency"
)

// ViewMode represents the target audience
type ViewMode string

const (
	ViewModeHuman ViewMode = "human"
	ViewModeAgent ViewMode = "agent"
)

// VisualizationFormat represents the output format
type VisualizationFormat string

const (
	FormatNomnoml VisualizationFormat = "nomnoml"
	FormatJSON    VisualizationFormat = "json"
	FormatMermaid VisualizationFormat = "mermaid"
	FormatDot     VisualizationFormat = "dot"
)

// Visualization represents a generated diagram
type Visualization struct {
	ID          string              `json:"id"`
	Type        VisualizationType   `json:"type"`
	ViewMode    ViewMode            `json:"view_mode"`
	Format      VisualizationFormat `json:"format"`
	Content     string              `json:"content"`
	ArtifactIDs []string            `json:"artifact_ids,omitempty"`
	CreatedAt   time.Time           `json:"created_at"`
}

// ResynthesisStatus represents resynthesis operation status
type ResynthesisStatus string

const (
	ResynthesisPending    ResynthesisStatus = "pending"
	ResynthesisInProgress ResynthesisStatus = "in_progress"
	ResynthesisCompleted  ResynthesisStatus = "completed"
	ResynthesisFailed     ResynthesisStatus = "failed"
)

// ResynthesisLog represents a merge operation
type ResynthesisLog struct {
	ID            string            `json:"id"`
	FeatureID     string            `json:"feature_id"`
	TaskIDs       []string          `json:"task_ids"`
	MergeStrategy string            `json:"merge_strategy,omitempty"`
	Conflicts     []string          `json:"conflicts,omitempty"`
	Status        ResynthesisStatus `json:"status"`
	CreatedAt     time.Time         `json:"created_at"`
	CompletedAt   *time.Time        `json:"completed_at,omitempty"`
}

// SessionLog represents an audit trail entry
type SessionLog struct {
	ID        string                 `json:"id"`
	Timestamp time.Time              `json:"timestamp"`
	TaskID    string                 `json:"task_id,omitempty"`
	AgentID   string                 `json:"agent_id,omitempty"`
	Event     string                 `json:"event"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// Filters for queries

// ArtifactFilter filters artifacts
type ArtifactFilter struct {
	Type   *ArtifactType
	Status *ArtifactStatus
	Limit  int
	Offset int
}

// TaskFilter filters tasks
type TaskFilter struct {
	FeatureID *string
	Status    *TaskStatus
	AgentTier *AgentTier
	Limit     int
	Offset    int
}

// FeatureFilter filters features
type FeatureFilter struct {
	Status *FeatureStatus
	Limit  int
	Offset int
}

// SessionLogFilter filters session logs
type SessionLogFilter struct {
	TaskID    *string
	AgentID   *string
	StartTime *time.Time
	EndTime   *time.Time
	Limit     int
	Offset    int
}

// Helper functions

// NullString converts string to sql.NullString
func NullString(s string) sql.NullString {
	return sql.NullString{String: s, Valid: s != ""}
}

// NullTime converts time to sql.NullTime
func NullTime(t *time.Time) sql.NullTime {
	if t == nil {
		return sql.NullTime{Valid: false}
	}
	return sql.NullTime{Time: *t, Valid: true}
}
