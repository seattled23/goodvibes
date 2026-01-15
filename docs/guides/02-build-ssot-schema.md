# Phase 2: Build SSOT Schema

**Status:** Not Started  
**Dependencies:** Phase 1 (Orchestration Core)  
**Estimated Effort:** 3-5 hours  
**Output:** Universal graph database for all artifacts

## Objective

Create a database schema and Go interface that serves as the Single Source of Truth (SSOT) for all development artifacts, their relationships, state, and validation history.

## Database Technology Decision

**For POC:** SQLite (simple, embedded, no infrastructure)  
**For Production:** PostgreSQL (scalability, performance, JSON support)

**Implementation:** Use SQL interface that works with both

## Schema Design

### Core Tables

#### 1. artifacts

The central table for ALL trackable entities.

```sql
CREATE TABLE artifacts (
    id TEXT PRIMARY KEY,                    -- UUID or semantic ID (e.g., "feat-email-notifications")
    type TEXT NOT NULL,                     -- 'requirement', 'feature', 'code', 'test', 'doc', 'validation'
    name TEXT NOT NULL,                     -- Human-readable name
    location TEXT,                          -- File path, URL, or DB location
    state TEXT NOT NULL,                    -- 'planned', 'in_progress', 'completed', 'validated', 'failed'
    spec TEXT NOT NULL,                     -- JSON specification (flexible schema)
    content_hash TEXT,                      -- SHA-256 of actual content (for change detection)
    metadata TEXT,                          -- Additional JSON metadata
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by TEXT,                        -- User or agent that created it
    updated_by TEXT                         -- User or agent that last updated it
);

CREATE INDEX idx_artifacts_type ON artifacts(type);
CREATE INDEX idx_artifacts_state ON artifacts(state);
CREATE INDEX idx_artifacts_hash ON artifacts(content_hash);
CREATE INDEX idx_artifacts_location ON artifacts(location);
```

**Example artifact:**
```json
{
    "id": "feat-email-notifications-agent",
    "type": "feature",
    "name": "Email Notification Service",
    "location": "docs/business/AGENTS.md#email-notifications-agent",
    "state": "planned",
    "spec": {
        "description": "Automatic traffic rollback on breaking changes",
        "tier": "enterprise",
        "acceptance_criteria": [
            "Detects breaking change drift",
            "Queries K8s deployment history",
            "Calculates rollback blast radius",
            "Executes rollback if safe"
        ],
        "dependencies": ["feat-drift-detection", "feat-k8s-integration"]
    },
    "content_hash": null,
    "created_at": "2026-01-11T10:00:00Z",
    "created_by": "system"
}
```

#### 2. relationships

Directed edges in the artifact graph.

```sql
CREATE TABLE relationships (
    id TEXT PRIMARY KEY,
    source_id TEXT NOT NULL,                -- Artifact ID (source)
    target_id TEXT NOT NULL,                -- Artifact ID (target)
    rel_type TEXT NOT NULL,                 -- Relationship type
    metadata TEXT,                          -- JSON metadata about the relationship
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by TEXT,
    FOREIGN KEY (source_id) REFERENCES artifacts(id) ON DELETE CASCADE,
    FOREIGN KEY (target_id) REFERENCES artifacts(id) ON DELETE CASCADE,
    UNIQUE(source_id, target_id, rel_type)  -- Prevent duplicate relationships
);

CREATE INDEX idx_relationships_source ON relationships(source_id);
CREATE INDEX idx_relationships_target ON relationships(target_id);
CREATE INDEX idx_relationships_type ON relationships(rel_type);
```

**Relationship types:**
- `implements` - A code artifact implements a feature
- `depends_on` - A feature depends on another feature
- `validates` - A test validates a code artifact
- `documents` - A doc documents a feature
- `blocks` - One task blocks another
- `child_of` - Hierarchical parent-child relationship

**Example relationship:**
```json
{
    "id": "rel-001",
    "source_id": "code-rollback-agent-go",
    "target_id": "feat-email-notifications-agent",
    "rel_type": "implements",
    "metadata": {
        "completion_percentage": 60,
        "files": ["pkg/remediation/rollback/agent.go"]
    }
}
```

#### 3. validations

Log of all validation executions and results.

```sql
CREATE TABLE validations (
    id TEXT PRIMARY KEY,
    artifact_id TEXT NOT NULL,
    validator TEXT NOT NULL,                -- Which validation system ran (e.g., "odd-type-check", "unit-tests", "integration-tests")
    result TEXT NOT NULL,                   -- 'pass', 'fail', 'warn', 'skip'
    details TEXT,                           -- JSON details (errors, metrics, etc.)
    auto_logged BOOLEAN NOT NULL DEFAULT true,
    executed_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    executed_by TEXT,                       -- User or agent that ran validation
    FOREIGN KEY (artifact_id) REFERENCES artifacts(id) ON DELETE CASCADE
);

CREATE INDEX idx_validations_artifact ON validations(artifact_id);
CREATE INDEX idx_validations_result ON validations(result);
CREATE INDEX idx_validations_validator ON validations(validator);
CREATE INDEX idx_validations_executed_at ON validations(executed_at);
```

**Example validation:**
```json
{
    "id": "val-001",
    "artifact_id": "code-rollback-agent-go",
    "validator": "go-test",
    "result": "pass",
    "details": {
        "coverage": "87%",
        "tests_run": 23,
        "tests_passed": 23,
        "duration_ms": 1250
    },
    "auto_logged": true,
    "executed_at": "2026-01-11T15:30:00Z",
    "executed_by": "ci-pipeline"
}
```

#### 4. agent_tasks

Queue of agent tasks to be executed.

```sql
CREATE TABLE agent_tasks (
    id TEXT PRIMARY KEY,
    artifact_id TEXT NOT NULL,
    task_type TEXT NOT NULL,                -- 'implement', 'test', 'document', 'refactor'
    context TEXT NOT NULL,                  -- JSON context package for agent
    acceptance_criteria TEXT,               -- JSON list of success criteria
    status TEXT NOT NULL,                   -- 'queued', 'running', 'completed', 'failed', 'cancelled'
    result TEXT,                            -- JSON result produced by agent
    error TEXT,                             -- Error message if failed
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    started_at TIMESTAMP,
    completed_at TIMESTAMP,
    assigned_to TEXT,                       -- Which agent is handling this
    FOREIGN KEY (artifact_id) REFERENCES artifacts(id) ON DELETE CASCADE
);

CREATE INDEX idx_agent_tasks_artifact ON agent_tasks(artifact_id);
CREATE INDEX idx_agent_tasks_status ON agent_tasks(status);
CREATE INDEX idx_agent_tasks_created_at ON agent_tasks(created_at);
```

**Example agent task:**
```json
{
    "id": "task-001",
    "artifact_id": "feat-email-notifications-agent",
    "task_type": "implement",
    "context": {
        "spec": { /* feature spec */ },
        "dependencies": { /* resolved dependencies */ },
        "files_to_modify": ["pkg/remediation/rollback/agent.go"],
        "related_docs": ["docs/business/AGENTS.md"],
        "constraints": ["must follow project guidelines", "must use K8s API"]
    },
    "acceptance_criteria": [
        "Code compiles",
        "Unit tests pass",
        "Integration test passes",
        "Handles errors gracefully"
    ],
    "status": "queued"
}
```

#### 5. state_transitions

Audit log of all state changes (for rollback and debugging).

```sql
CREATE TABLE state_transitions (
    id TEXT PRIMARY KEY,
    artifact_id TEXT NOT NULL,
    from_state TEXT NOT NULL,
    to_state TEXT NOT NULL,
    reason TEXT,                            -- Why the transition happened
    triggered_by TEXT,                      -- User, agent, or system component
    metadata TEXT,                          -- JSON metadata
    transitioned_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (artifact_id) REFERENCES artifacts(id) ON DELETE CASCADE
);

CREATE INDEX idx_state_transitions_artifact ON state_transitions(artifact_id);
CREATE INDEX idx_state_transitions_at ON state_transitions(transitioned_at);
```

## Go Implementation

### Package Structure

```
pkg/ssot/
├── schema.go           # Database schema and migrations
├── artifact.go         # Artifact CRUD operations
├── relationship.go     # Relationship operations
├── validation.go       # Validation logging
├── task.go            # Agent task management
├── query.go           # Complex graph queries
├── migrate.go         # Database migration logic
└── ssot_test.go       # Tests
```

### Core Interface

**Create:** `pkg/ssot/ssot.go`

```go
package ssot

import (
    "context"
    "database/sql"
)

// SSOT provides the Single Source of Truth interface
type SSOT struct {
    db *sql.DB
}

// New creates a new SSOT instance
func New(dbPath string) (*SSOT, error) {
    db, err := sql.Open("sqlite3", dbPath)
    if err != nil {
        return nil, err
    }
    
    ssot := &SSOT{db: db}
    
    // Run migrations
    if err := ssot.migrate(); err != nil {
        return nil, err
    }
    
    return ssot, nil
}

// Close closes the database connection
func (s *SSOT) Close() error {
    return s.db.Close()
}

// Begin starts a transaction
func (s *SSOT) Begin() (*Tx, error) {
    tx, err := s.db.Begin()
    if err != nil {
        return nil, err
    }
    return &Tx{tx: tx}, nil
}

// Tx wraps a database transaction
type Tx struct {
    tx *sql.Tx
}

func (t *Tx) Commit() error {
    return t.tx.Commit()
}

func (t *Tx) Rollback() error {
    return t.tx.Rollback()
}
```

### Artifact Operations

**Create:** `pkg/ssot/artifact.go`

```go
package ssot

import (
    "context"
    "encoding/json"
    "time"
)

type Artifact struct {
    ID          string                 `json:"id"`
    Type        string                 `json:"type"`
    Name        string                 `json:"name"`
    Location    string                 `json:"location,omitempty"`
    State       string                 `json:"state"`
    Spec        map[string]interface{} `json:"spec"`
    ContentHash string                 `json:"content_hash,omitempty"`
    Metadata    map[string]interface{} `json:"metadata,omitempty"`
    CreatedAt   time.Time              `json:"created_at"`
    UpdatedAt   time.Time              `json:"updated_at"`
    CreatedBy   string                 `json:"created_by,omitempty"`
    UpdatedBy   string                 `json:"updated_by,omitempty"`
}

// CreateArtifact inserts a new artifact
func (s *SSOT) CreateArtifact(ctx context.Context, a *Artifact) error {
    specJSON, err := json.Marshal(a.Spec)
    if err != nil {
        return err
    }
    
    metaJSON, err := json.Marshal(a.Metadata)
    if err != nil {
        return err
    }
    
    _, err = s.db.ExecContext(ctx, `
        INSERT INTO artifacts (id, type, name, location, state, spec, content_hash, metadata, created_by, updated_by)
        VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
    `, a.ID, a.Type, a.Name, a.Location, a.State, specJSON, a.ContentHash, metaJSON, a.CreatedBy, a.UpdatedBy)
    
    return err
}

// GetArtifact retrieves an artifact by ID
func (s *SSOT) GetArtifact(ctx context.Context, id string) (*Artifact, error) {
    var a Artifact
    var specJSON, metaJSON string
    
    err := s.db.QueryRowContext(ctx, `
        SELECT id, type, name, location, state, spec, content_hash, metadata, 
               created_at, updated_at, created_by, updated_by
        FROM artifacts
        WHERE id = ?
    `, id).Scan(
        &a.ID, &a.Type, &a.Name, &a.Location, &a.State, &specJSON, &a.ContentHash,
        &metaJSON, &a.CreatedAt, &a.UpdatedAt, &a.CreatedBy, &a.UpdatedBy,
    )
    
    if err != nil {
        return nil, err
    }
    
    if err := json.Unmarshal([]byte(specJSON), &a.Spec); err != nil {
        return nil, err
    }
    
    if metaJSON != "" {
        if err := json.Unmarshal([]byte(metaJSON), &a.Metadata); err != nil {
            return nil, err
        }
    }
    
    return &a, nil
}

// UpdateArtifactState updates an artifact's state and logs the transition
func (s *SSOT) UpdateArtifactState(ctx context.Context, id, newState, reason, triggeredBy string) error {
    tx, err := s.db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()
    
    // Get current state
    var oldState string
    err = tx.QueryRowContext(ctx, "SELECT state FROM artifacts WHERE id = ?", id).Scan(&oldState)
    if err != nil {
        return err
    }
    
    // Update state
    _, err = tx.ExecContext(ctx, `
        UPDATE artifacts 
        SET state = ?, updated_at = CURRENT_TIMESTAMP, updated_by = ?
        WHERE id = ?
    `, newState, triggeredBy, id)
    if err != nil {
        return err
    }
    
    // Log transition
    _, err = tx.ExecContext(ctx, `
        INSERT INTO state_transitions (id, artifact_id, from_state, to_state, reason, triggered_by)
        VALUES (?, ?, ?, ?, ?, ?)
    `, generateID(), id, oldState, newState, reason, triggeredBy)
    if err != nil {
        return err
    }
    
    return tx.Commit()
}

// ListArtifactsByType retrieves all artifacts of a given type
func (s *SSOT) ListArtifactsByType(ctx context.Context, artifactType string) ([]*Artifact, error) {
    rows, err := s.db.QueryContext(ctx, `
        SELECT id, type, name, location, state, spec, content_hash, metadata,
               created_at, updated_at, created_by, updated_by
        FROM artifacts
        WHERE type = ?
        ORDER BY created_at DESC
    `, artifactType)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var artifacts []*Artifact
    for rows.Next() {
        var a Artifact
        var specJSON, metaJSON string
        
        err := rows.Scan(
            &a.ID, &a.Type, &a.Name, &a.Location, &a.State, &specJSON, &a.ContentHash,
            &metaJSON, &a.CreatedAt, &a.UpdatedAt, &a.CreatedBy, &a.UpdatedBy,
        )
        if err != nil {
            return nil, err
        }
        
        json.Unmarshal([]byte(specJSON), &a.Spec)
        if metaJSON != "" {
            json.Unmarshal([]byte(metaJSON), &a.Metadata)
        }
        
        artifacts = append(artifacts, &a)
    }
    
    return artifacts, rows.Err()
}
```

### Relationship Operations

**Create:** `pkg/ssot/relationship.go`

```go
package ssot

import "context"

type Relationship struct {
    ID        string                 `json:"id"`
    SourceID  string                 `json:"source_id"`
    TargetID  string                 `json:"target_id"`
    RelType   string                 `json:"rel_type"`
    Metadata  map[string]interface{} `json:"metadata,omitempty"`
    CreatedAt time.Time              `json:"created_at"`
    CreatedBy string                 `json:"created_by,omitempty"`
}

// CreateRelationship creates a new relationship
func (s *SSOT) CreateRelationship(ctx context.Context, r *Relationship) error {
    metaJSON, err := json.Marshal(r.Metadata)
    if err != nil {
        return err
    }
    
    _, err = s.db.ExecContext(ctx, `
        INSERT INTO relationships (id, source_id, target_id, rel_type, metadata, created_by)
        VALUES (?, ?, ?, ?, ?, ?)
    `, r.ID, r.SourceID, r.TargetID, r.RelType, metaJSON, r.CreatedBy)
    
    return err
}

// GetDependencies returns all artifacts that the given artifact depends on
func (s *SSOT) GetDependencies(ctx context.Context, artifactID string) ([]*Artifact, error) {
    rows, err := s.db.QueryContext(ctx, `
        SELECT a.id, a.type, a.name, a.location, a.state, a.spec, a.content_hash, a.metadata,
               a.created_at, a.updated_at, a.created_by, a.updated_by
        FROM artifacts a
        JOIN relationships r ON a.id = r.target_id
        WHERE r.source_id = ? AND r.rel_type = 'depends_on'
    `, artifactID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var artifacts []*Artifact
    for rows.Next() {
        var a Artifact
        var specJSON, metaJSON string
        
        err := rows.Scan(
            &a.ID, &a.Type, &a.Name, &a.Location, &a.State, &specJSON, &a.ContentHash,
            &metaJSON, &a.CreatedAt, &a.UpdatedAt, &a.CreatedBy, &a.UpdatedBy,
        )
        if err != nil {
            return nil, err
        }
        
        json.Unmarshal([]byte(specJSON), &a.Spec)
        if metaJSON != "" {
            json.Unmarshal([]byte(metaJSON), &a.Metadata)
        }
        
        artifacts = append(artifacts, &a)
    }
    
    return artifacts, rows.Err()
}

// GetDependents returns all artifacts that depend on the given artifact
func (s *SSOT) GetDependents(ctx context.Context, artifactID string) ([]*Artifact, error) {
    rows, err := s.db.QueryContext(ctx, `
        SELECT a.id, a.type, a.name, a.location, a.state, a.spec, a.content_hash, a.metadata,
               a.created_at, a.updated_at, a.created_by, a.updated_by
        FROM artifacts a
        JOIN relationships r ON a.id = r.source_id
        WHERE r.target_id = ? AND r.rel_type = 'depends_on'
    `, artifactID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    // (Similar scanning logic as GetDependencies)
    return nil, nil
}
```

### Query Helpers

**Create:** `pkg/ssot/query.go`

```go
package ssot

import "context"

// GetArtifactGraph returns a complete subgraph starting from the given artifact
func (s *SSOT) GetArtifactGraph(ctx context.Context, rootID string, maxDepth int) (*Graph, error) {
    // Recursive graph traversal
    // Returns all connected artifacts up to maxDepth
    return nil, nil
}

// GetArtifactsByState returns all artifacts in a given state
func (s *SSOT) GetArtifactsByState(ctx context.Context, state string) ([]*Artifact, error) {
    // Simple query by state
    return nil, nil
}

// GetValidationHistory returns all validations for an artifact
func (s *SSOT) GetValidationHistory(ctx context.Context, artifactID string) ([]*Validation, error) {
    // Query validations table
    return nil, nil
}
```

## Migration System

**Create:** `pkg/ssot/migrate.go`

```go
package ssot

import (
    "database/sql"
    "fmt"
)

var migrations = []string{
    // Migration 0: Create artifacts table
    `CREATE TABLE IF NOT EXISTS artifacts (...)`,
    
    // Migration 1: Create relationships table
    `CREATE TABLE IF NOT EXISTS relationships (...)`,
    
    // Migration 2: Create validations table
    `CREATE TABLE IF NOT EXISTS validations (...)`,
    
    // Migration 3: Create agent_tasks table
    `CREATE TABLE IF NOT EXISTS agent_tasks (...)`,
    
    // Migration 4: Create state_transitions table
    `CREATE TABLE IF NOT EXISTS state_transitions (...)`,
}

func (s *SSOT) migrate() error {
    // Create migrations table if not exists
    _, err := s.db.Exec(`
        CREATE TABLE IF NOT EXISTS schema_migrations (
            version INTEGER PRIMARY KEY,
            applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
        )
    `)
    if err != nil {
        return err
    }
    
    // Get current version
    var currentVersion int
    err = s.db.QueryRow("SELECT COALESCE(MAX(version), -1) FROM schema_migrations").Scan(&currentVersion)
    if err != nil {
        return err
    }
    
    // Apply pending migrations
    for i := currentVersion + 1; i < len(migrations); i++ {
        tx, err := s.db.Begin()
        if err != nil {
            return err
        }
        
        if _, err := tx.Exec(migrations[i]); err != nil {
            tx.Rollback()
            return fmt.Errorf("migration %d failed: %w", i, err)
        }
        
        if _, err := tx.Exec("INSERT INTO schema_migrations (version) VALUES (?)", i); err != nil {
            tx.Rollback()
            return err
        }
        
        if err := tx.Commit(); err != nil {
            return err
        }
    }
    
    return nil
}
```

## Testing Strategy

### Unit Tests

**Create:** `pkg/ssot/artifact_test.go`

```go
func TestCreateArtifact(t *testing.T) {
    ssot := setupTestDB(t)
    defer ssot.Close()
    
    artifact := &Artifact{
        ID:    "test-artifact-1",
        Type:  "feature",
        Name:  "Test Feature",
        State: "planned",
        Spec: map[string]interface{}{
            "description": "Test feature description",
        },
    }
    
    err := ssot.CreateArtifact(context.Background(), artifact)
    assert.NoError(t, err)
    
    // Verify retrieval
    retrieved, err := ssot.GetArtifact(context.Background(), "test-artifact-1")
    assert.NoError(t, err)
    assert.Equal(t, artifact.Name, retrieved.Name)
}
```

## Validation Checklist

- [ ] Schema created with all tables
- [ ] Indexes created for performance
- [ ] Migration system works
- [ ] Artifact CRUD operations work
- [ ] Relationship operations work
- [ ] Graph queries work (dependencies, dependents)
- [ ] State transitions logged
- [ ] Unit tests pass (>85% coverage)
- [ ] Works with both SQLite and PostgreSQL
- [ ] Documentation written

## Success Criteria

When complete, you should be able to:
1. Create artifacts of any type
2. Define relationships between artifacts
3. Query dependency graphs
4. Update artifact states with audit trail
5. Track validation history
6. Store agent tasks

## Next Phase

Once Phase 2 is complete and validated:
→ Proceed to `03-wire-odd-odin.md`

---

**Implementation Notes:**
- Start with SQLite for simplicity
- Use transactions for consistency
- Index heavily for query performance
- Keep JSON flexible for schema evolution
- **Audit Requirement:** Check [KNOWN_ISSUES.md](../KNOWN_ISSUES.md) for active schema divergence or technical debt before modifying tables.

