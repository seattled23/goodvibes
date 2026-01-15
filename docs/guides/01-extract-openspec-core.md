# Phase 1: Extract OpenSpec Orchestration Core

**Status:** Not Started  
**Dependencies:** None  
**Estimated Effort:** 2-4 hours  
**Output:** Generalized task orchestration engine

## Objective

Extract the orchestration and task management patterns from `legacy_openspec/` and generalize them to work with ANY artifact type (not just API specifications).

## Current State Analysis

### What OpenSpec Provides

From `legacy_openspec/orchestration/taskgraph.go`:
- Dependency-based task ordering
- Parallel execution where possible
- State tracking (pending, running, completed, failed)
- Memoization (avoid redundant work)

From `legacy_openspec/review/`:
- Decision engine for determining what to do next
- Aggregation patterns for combining results
- Registry for tracking artifacts
- Caching for performance

### What We Need to Change

**Current:** API spec-specific  
**Target:** Generic artifact orchestration

**Current:** Hardcoded operation types  
**Target:** Pluggable artifact types

**Current:** Single domain (API validation)  
**Target:** Multi-domain (code, docs, tests, validations)

## Implementation Steps

### Step 1: Copy Core Files to New Package

**Create:** `pkg/orchestration/` in goodvibes


**Files to extract:**
```
legacy_openspec/orchestration/taskgraph.go    → pkg/orchestration/graph.go
legacy_openspec/review/registry.go            → pkg/orchestration/registry.go
legacy_openspec/review/decision_phase2.go     → pkg/orchestration/decision.go
legacy_openspec/review/cache_phase2.go        → pkg/orchestration/cache.go
```

### Step 2: Define Generic Artifact Interface

**Create:** `pkg/orchestration/artifact.go`

```go
package orchestration

import (
    "context"
    "time"
)

// Artifact represents any trackable development entity
type Artifact interface {
    ID() string
    Type() ArtifactType
    State() ArtifactState
    Spec() interface{}  // JSON-serializable spec
    Dependencies() []string  // IDs of artifacts this depends on
}

type ArtifactType string

const (
    ArtifactRequirement ArtifactType = "requirement"
    ArtifactFeature     ArtifactType = "feature"
    ArtifactCode        ArtifactType = "code"
    ArtifactTest        ArtifactType = "test"
    ArtifactDoc         ArtifactType = "doc"
    ArtifactValidation  ArtifactType = "validation"
)

type ArtifactState string

const (
    StatePlanned     ArtifactState = "planned"
    StateInProgress  ArtifactState = "in_progress"
    StateCompleted   ArtifactState = "completed"
    StateValidated   ArtifactState = "validated"
    StateFailed      ArtifactState = "failed"
)

// Task represents work to be done on an artifact
type Task interface {
    ID() string
    ArtifactID() string
    Execute(ctx context.Context) error
    Dependencies() []string  // Task IDs this depends on
}
```

### Step 3: Generalize TaskGraph

**Modify:** `pkg/orchestration/graph.go`

**Key changes:**
1. Replace API-specific types with Artifact interface
2. Make execution pluggable (accept task executor functions)
3. Keep dependency resolution logic
4. Preserve parallel execution capabilities

**Core structure:**
```go
type Graph struct {
    artifacts map[string]Artifact
    tasks     map[string]Task
    edges     map[string][]string  // taskID -> dependent taskIDs
    states    map[string]TaskState
    cache     *Cache
}

type TaskState string

const (
    TaskPending   TaskState = "pending"
    TaskRunning   TaskState = "running"
    TaskCompleted TaskState = "completed"
    TaskFailed    TaskState = "failed"
)

func NewGraph() *Graph {
    return &Graph{
        artifacts: make(map[string]Artifact),
        tasks:     make(map[string]Task),
        edges:     make(map[string][]string),
        states:    make(map[string]TaskState),
        cache:     NewCache(),
    }
}

func (g *Graph) AddArtifact(a Artifact) {
    g.artifacts[a.ID()] = a
}

func (g *Graph) AddTask(t Task) error {
    g.tasks[t.ID()] = t
    g.states[t.ID()] = TaskPending
    
    // Build dependency edges
    for _, depID := range t.Dependencies() {
        g.edges[depID] = append(g.edges[depID], t.ID())
    }
    
    return nil
}

func (g *Graph) Execute(ctx context.Context) error {
    // Topological sort for execution order
    order, err := g.topologicalSort()
    if err != nil {
        return fmt.Errorf("dependency cycle detected: %w", err)
    }
    
    // Execute tasks in order, parallelizing where possible
    return g.executeOrdered(ctx, order)
}

func (g *Graph) topologicalSort() ([]string, error) {
    // Standard topological sort algorithm
    // (implementation details omitted for brevity)
    return nil, nil
}

func (g *Graph) executeOrdered(ctx context.Context, order []string) error {
    // Execute tasks respecting dependencies
    // Parallelize independent tasks
    // (implementation details omitted for brevity)
    return nil
}
```

### Step 4: Adapt Decision Engine

**Modify:** `pkg/orchestration/decision.go`

**Purpose:** Determine what to do next based on artifact state

```go
package orchestration

type Decision struct {
    Action      ActionType
    ArtifactID  string
    Reason      string
    NextSteps   []string
}

type ActionType string

const (
    ActionValidate  ActionType = "validate"
    ActionImplement ActionType = "implement"
    ActionTest      ActionType = "test"
    ActionDocument  ActionType = "document"
    ActionSkip      ActionType = "skip"
    ActionWait      ActionType = "wait"
)

type DecisionEngine struct {
    registry *Registry
}

func NewDecisionEngine(reg *Registry) *DecisionEngine {
    return &DecisionEngine{registry: reg}
}

func (d *DecisionEngine) Decide(ctx context.Context, artifactID string) (*Decision, error) {
    artifact := d.registry.Get(artifactID)
    if artifact == nil {
        return nil, fmt.Errorf("artifact not found: %s", artifactID)
    }
    
    // Check dependencies
    deps := artifact.Dependencies()
    for _, depID := range deps {
        dep := d.registry.Get(depID)
        if dep == nil || dep.State() != StateCompleted {
            return &Decision{
                Action:     ActionWait,
                ArtifactID: artifactID,
                Reason:     fmt.Sprintf("waiting for dependency: %s", depID),
            }, nil
        }
    }
    
    // Determine action based on current state
    switch artifact.State() {
    case StatePlanned:
        return &Decision{
            Action:     ActionImplement,
            ArtifactID: artifactID,
            Reason:     "artifact is planned, ready to implement",
        }, nil
        
    case StateCompleted:
        return &Decision{
            Action:     ActionValidate,
            ArtifactID: artifactID,
            Reason:     "artifact completed, needs validation",
        }, nil
        
    case StateValidated:
        return &Decision{
            Action:     ActionSkip,
            ArtifactID: artifactID,
            Reason:     "artifact already validated",
        }, nil
        
    default:
        return &Decision{
            Action:     ActionWait,
            ArtifactID: artifactID,
            Reason:     "artifact in unknown state",
        }, nil
    }
}
```

### Step 5: Create Registry

**Modify:** `pkg/orchestration/registry.go`

**Purpose:** Track all artifacts and their states

```go
package orchestration

import "sync"

type Registry struct {
    mu        sync.RWMutex
    artifacts map[string]Artifact
    index     map[ArtifactType][]string  // type -> artifact IDs
}

func NewRegistry() *Registry {
    return &Registry{
        artifacts: make(map[string]Artifact),
        index:     make(map[ArtifactType][]string),
    }
}

func (r *Registry) Register(a Artifact) {
    r.mu.Lock()
    defer r.mu.Unlock()
    
    r.artifacts[a.ID()] = a
    r.index[a.Type()] = append(r.index[a.Type()], a.ID())
}

func (r *Registry) Get(id string) Artifact {
    r.mu.RLock()
    defer r.mu.RUnlock()
    return r.artifacts[id]
}

func (r *Registry) GetByType(t ArtifactType) []Artifact {
    r.mu.RLock()
    defer r.mu.RUnlock()
    
    ids := r.index[t]
    artifacts := make([]Artifact, len(ids))
    for i, id := range ids {
        artifacts[i] = r.artifacts[id]
    }
    return artifacts
}

func (r *Registry) UpdateState(id string, state ArtifactState) error {
    r.mu.Lock()
    defer r.mu.Unlock()
    
    artifact := r.artifacts[id]
    if artifact == nil {
        return fmt.Errorf("artifact not found: %s", id)
    }
    
    return nil
}
```

### Step 6: Implement Caching

**Modify:** `pkg/orchestration/cache.go`

**Purpose:** Avoid redundant work

```go
package orchestration

import (
    "crypto/sha256"
    "encoding/json"
    "sync"
)

type Cache struct {
    mu      sync.RWMutex
    entries map[string]*CacheEntry
}

type CacheEntry struct {
    Key       string
    Value     interface{}
    Hash      string
    Timestamp time.Time
}

func NewCache() *Cache {
    return &Cache{
        entries: make(map[string]*CacheEntry),
    }
}

func (c *Cache) Get(key string) (interface{}, bool) {
    c.mu.RLock()
    defer c.mu.RUnlock()
    
    entry, exists := c.entries[key]
    if !exists {
        return nil, false
    }
    
    return entry.Value, true
}

func (c *Cache) Set(key string, value interface{}) error {
    c.mu.Lock()
    defer c.mu.Unlock()
    
    // Compute hash for cache invalidation
    data, err := json.Marshal(value)
    if err != nil {
        return err
    }
    
    hash := sha256.Sum256(data)
    
    c.entries[key] = &CacheEntry{
        Key:       key,
        Value:     value,
        Hash:      fmt.Sprintf("%x", hash),
        Timestamp: time.Now(),
    }
    
    return nil
}

func (c *Cache) Invalidate(key string) {
    c.mu.Lock()
    defer c.mu.Unlock()
    delete(c.entries, key)
}
```

## Testing Strategy

### Unit Tests

**Create:** `pkg/orchestration/graph_test.go`

Test cases:
- ✅ Adding artifacts and tasks
- ✅ Detecting dependency cycles
- ✅ Topological sort correctness
- ✅ Parallel execution of independent tasks
- ✅ Cache hit/miss behavior
- ✅ Registry operations

### Integration Tests

**Create:** `pkg/orchestration/integration_test.go`

Test scenarios:
- ✅ Complete workflow: add artifacts → create tasks → execute → validate
- ✅ Failure handling and rollback
- ✅ State transitions

## Validation Checklist

- [ ] All files extracted to `pkg/orchestration/`
- [ ] Generic Artifact interface defined
- [ ] TaskGraph works with multiple artifact types
- [ ] Decision engine is pluggable
- [ ] Registry tracks all artifacts
- [ ] Cache prevents redundant work
- [ ] Unit tests pass (>90% coverage)
- [ ] Integration tests pass
- [ ] No OpenSpec-specific code remains
- [ ] Documentation written

## Success Criteria

When complete, you should be able to:
1. Create artifacts of ANY type
2. Define tasks with dependencies
3. Execute tasks in correct order
4. Cache results to avoid redundancy
5. Query artifact states from registry

## Next Phase

Once Phase 1 is complete and validated:
→ Proceed to `02-build-ssot-schema.md`

---

**Implementation Notes:**
- Keep it simple - don't over-engineer
- Preserve OpenSpec's proven patterns
- Make everything testable
- Document as you go
- **Audit Requirement:** Consult [KNOWN_ISSUES.md](../KNOWN_ISSUES.md) for recognized orchestration bottlenecks before refactoring core logic.

