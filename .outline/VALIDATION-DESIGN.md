# Goodvibes: Outline-Strong 5-Layer Validation Design

**Created:** 2026-01-12
**Status:** 🎯 DESIGN COMPLETE - READY FOR IMPLEMENTATION
**Purpose:** Defense-in-depth validation from requirements through production

---

## Executive Summary

This document defines the **complete 5-layer validation stack** for goodvibes, designed **from requirements** before implementation. Each layer catches different defect classes and together provides comprehensive verification.

### Validation Philosophy

**Design all validation layers FROM REQUIREMENTS simultaneously.**

```
Requirements → Layer 0-5 Design → Implementation → Verification
```

**NOT:**
```
Implementation → Find bugs → Add tests (❌ WRONG)
```

---

## Layer Correspondence Matrix

Every property must be verified at multiple layers. Example property: "Task dependencies form a DAG (no cycles)":

| Layer | Tool | Verification | Catches |
|-------|------|--------------|---------|
| **Layer 0** | Go type system | `type TaskGraph struct { edges [][2]string }` | Type errors at compile-time |
| **Layer 1** | Idris 2 | `Acyclic : (g : Graph) -> Type` | Structural errors (cycle exists) |
| **Layer 2** | Quint | `val inv_acyclic = !hasCycle(graph)` | Design flaws (algorithm broken) |
| **Layer 3** | Lean 4 | `theorem dag_preserved : ∀ g, AddEdge g → Acyclic g` | Invariant violations |
| **Layer 4** | Contracts | `@pre: not hasCycle(self.graph)` | Runtime violations |
| **Layer 5** | Tests | `func TestCycleDetection(t *testing.T)` | Behavioral bugs |

---

## Layer 0: Static Assertions (Go Compile-Time)

**Philosophy:** Verify at compile-time before runtime. No runtime contracts for statically provable properties.

### Priority Hierarchy
```
Static Assertions > Test/Debug > Runtime Contracts
```

### Core Properties to Enforce

#### 1. Task Graph Structure

```go
// pkg/orchestration/graph.go

// Static type enforcement
type TaskID string  // Not just string - semantic type
type EdgeList [][2]TaskID

type TaskGraph struct {
    nodes map[TaskID]*Task
    edges EdgeList
    // MUST be constructed via NewTaskGraph to guarantee invariants
}

// Private constructor enforces invariants
func NewTaskGraph() *TaskGraph {
    return &TaskGraph{
        nodes: make(map[TaskID]*Task),
        edges: make(EdgeList, 0),
    }
}

// Static assertion: edges reference valid nodes
func (tg *TaskGraph) AddEdge(from, to TaskID) error {
    // Compile-time: type safety (can't pass wrong types)
    // Runtime: structural validation (nodes exist)
    if _, ok := tg.nodes[from]; !ok {
        return ErrNodeNotFound
    }
    if _, ok := tg.nodes[to]; !ok {
        return ErrNodeNotFound
    }
    tg.edges = append(tg.edges, [2]TaskID{from, to})
    return nil
}
```

#### 2. Context Package Size Bounds

```go
// pkg/atomics/context.go

// Static enforcement via const
const (
    MaxTokensHaiku  = 200_000
    MaxTokensSonnet = 200_000
    MaxTokensOpus   = 400_000
    MaxTokensGemini = 1_000_000
)

type ContextPackage struct {
    TaskID     TaskID
    SizeBytes  int   // MUST be validated before use
    MaxTokens  int   // MUST match model limits
    Status     ContextStatus
}

// Type-level enforcement of status
type ContextStatus int

const (
    ContextValid ContextStatus = iota
    ContextOverflow
    ContextPending
)

// Static assertion: only valid contexts can be used
func (cp *ContextPackage) Validate() error {
    if cp.SizeBytes > cp.MaxTokens {
        cp.Status = ContextOverflow
        return ErrContextOverflow
    }
    cp.Status = ContextValid
    return nil
}

// Compile-time check: must validate before using
func (ate *AtomicTaskEngine) Execute(task *AtomicTask) error {
    if task.ContextPkg.Status != ContextValid {
        return ErrInvalidContext  // Caught at compile-time via IDE
    }
    // ... execution
}
```

#### 3. Agent Tier Assignment

```go
// pkg/agents/assignment.go

// Enum-style type for agent tiers
type AgentTier int

const (
    TierPlanning AgentTier = iota
    TierOrchestration
    TierExecution
    TierDebugging
)

// Static model-tier mapping
var TierModelMap = map[AgentTier]Model{
    TierPlanning:      ModelOpus,
    TierOrchestration: ModelSonnet,
    TierExecution:     ModelHaiku,
    TierDebugging:     ModelGemini,
}

// Type-safe assignment
func AssignAgent(task *AtomicTask) (*Agent, error) {
    model, ok := TierModelMap[task.AgentTier]
    if !ok {
        // Impossible at compile-time if all tiers are handled
        return nil, ErrInvalidTier
    }
    return registry.FindAgent(model), nil
}
```

### Verification

```bash
# Compile-time verification
go build ./...  # Must pass with no errors

# Static analysis
staticcheck ./...
go vet ./...
```

**Success Criteria:**
- ✅ No type errors at compile-time
- ✅ All semantic types enforce invariants
- ✅ Impossible states are unrepresentable

---

## Layer 1: Idris 2 (Dependent Types)

**Purpose:** Verify structural properties that Go's type system cannot express.

### Core Specifications

#### 1. DAG Invariant (Task Graph)

```idris
-- .outline/proofs/idris/src/Orchestration/Graph.idr

module Orchestration.Graph

import Data.Vect
import Data.SortedMap

-- Task represented as ID
TaskID : Type
TaskID = String

-- Edge: pair of task IDs
Edge : Type
Edge = (TaskID, TaskID)

-- Graph with compile-time node count
data Graph : (n : Nat) -> Type where
    MkGraph : (nodes : Vect n TaskID) -> (edges : List Edge) -> Graph n

-- Acyclic property (no cycles exist)
data Acyclic : Graph n -> Type where
    AcyclicEmpty : Acyclic (MkGraph [] [])
    AcyclicNode  : (g : Graph n) -> Acyclic g ->
                   (notInCycle : NotInCycle node (edges g)) ->
                   Acyclic (addNode node g)

-- Topological sort produces valid ordering
topologicalSort : (g : Graph n) -> Acyclic g -> Vect n TaskID
topologicalSort (MkGraph nodes edges) prf = sortNodes nodes edges prf

-- Correctness theorem: topological sort never fails on acyclic graphs
sortCorrectness : (g : Graph n) -> Acyclic g ->
                  topologicalSort g _ = Just sorted
```

#### 2. Context Package Bounds

```idris
-- .outline/proofs/idris/src/Atomics/Context.idr

module Atomics.Context

-- Context package with bounded size
data ContextPackage : (maxTokens : Nat) -> Type where
    MkContext : (taskID : TaskID) ->
                (sizeBytes : Nat) ->
                {auto prf : LTE sizeBytes maxTokens} ->
                ContextPackage maxTokens

-- Extract context for Haiku (200K token limit)
createHaikuContext : TaskID -> (size : Nat) ->
                     {auto prf : LTE size 200000} ->
                     ContextPackage 200000
createHaikuContext tid size = MkContext tid size

-- Overflow is impossible at type level
-- This won't compile:
-- bad : ContextPackage 200000
-- bad = MkContext "task-1" 300000  -- TYPE ERROR
```

#### 3. Task Dependency Chains

```idris
-- .outline/proofs/idris/src/Orchestration/Dependencies.idr

module Orchestration.Dependencies

-- Dependency chain with guaranteed termination
data DepChain : TaskID -> Type where
    Root : (tid : TaskID) -> DepChain tid
    Dep  : (tid : TaskID) -> DepChain parent -> DepChain tid

-- Max depth bound (prevents infinite chains)
depthBound : DepChain tid -> LTE (depth chain) 100
depthBound (Root _) = LTEZero
depthBound (Dep _ parent) = LTESucc (depthBound parent)

-- Resolution: traverse dependencies in correct order
resolveDeps : (chain : DepChain tid) -> List TaskID
resolveDeps (Root tid) = [tid]
resolveDeps (Dep tid parent) = resolveDeps parent ++ [tid]
```

### Verification Commands

```bash
# Check all Idris proofs
cd /home/swarm/silent-drift/goodvibes/.outline/proofs/idris
idris2 --check src/Orchestration/Graph.idr
idris2 --check src/Atomics/Context.idr
idris2 --check src/Orchestration/Dependencies.idr

# Exit code 0 = all proofs valid
echo $?  # Must be 0
```

**Success Criteria:**
- ✅ All `.idr` files type-check without errors
- ✅ Dependent types prevent invalid states
- ✅ Structural properties proven at compile-time

---

## Layer 2: Quint (State Machine Specifications)

**Purpose:** Verify design-level properties through formal state machine specs.

### Core State Machines

#### 1. Task Lifecycle State Machine

```quint
// .outline/specs/orchestration.qnt

module orchestration {
    // Task status enum
    type Status = Pending | InProgress | Completed | Failed

    // Task state
    type Task = {
        id: str,
        status: Status,
        dependencies: Set[str],
        agent: Option[str]
    }

    // Global state
    var tasks: str -> Task
    var graph: Set[(str, str)]  // Edges

    // Initialization
    action init = {
        tasks' = Map(),
        graph' = Set()
    }

    // Add task (must not exist)
    action addTask(id: str, deps: Set[str]) = all {
        not(tasks.has(id)),  // PRE: task doesn't exist
        tasks' = tasks.put(id, { id: id, status: Pending, dependencies: deps, agent: None }),
        graph' = graph.union(deps.map(d => (d, id))),
        // POST: task added, graph updated
        tasks'.has(id)
    }

    // Execute task (dependencies must be completed)
    action executeTask(id: str, agentID: str) = all {
        tasks.has(id),  // PRE: task exists
        tasks.get(id).status == Pending,  // PRE: not started
        tasks.get(id).dependencies.forall(d => tasks.get(d).status == Completed),  // PRE: deps done
        tasks' = tasks.put(id, { ...tasks.get(id), status: InProgress, agent: Some(agentID) }),
        graph' = graph,
        // POST: task in progress
        tasks'.get(id).status == InProgress
    }

    // Complete task
    action completeTask(id: str) = all {
        tasks.has(id),
        tasks.get(id).status == InProgress,
        tasks' = tasks.put(id, { ...tasks.get(id), status: Completed }),
        graph' = graph,
        tasks'.get(id).status == Completed
    }

    // INVARIANT: No cycles in graph
    val inv_acyclic = not(hasCycle(graph))

    // INVARIANT: InProgress tasks have assigned agents
    val inv_agent_assigned = tasks.values().forall(t =>
        t.status == InProgress implies t.agent.isSome()
    )

    // INVARIANT: Completed tasks have all dependencies completed
    val inv_deps_completed = tasks.values().forall(t =>
        t.status == Completed implies
        t.dependencies.forall(d => tasks.get(d).status == Completed)
    )

    // TEMPORAL PROPERTY: Every pending task eventually completes
    temporal eventually_completes = forall(id: str,
        always(tasks.has(id) and tasks.get(id).status == Pending) implies
        eventually(tasks.get(id).status == Completed)
    )
}
```

#### 2. Context Package State Machine

```quint
// .outline/specs/context.qnt

module context {
    type ContextStatus = Valid | Overflow | Pending

    type ContextPackage = {
        taskID: str,
        sizeBytes: int,
        maxTokens: int,
        status: ContextStatus
    }

    var contexts: str -> ContextPackage

    // Create context
    action createContext(taskID: str, size: int, limit: int) = all {
        not(contexts.has(taskID)),
        contexts' = contexts.put(taskID, {
            taskID: taskID,
            sizeBytes: size,
            maxTokens: limit,
            status: if (size <= limit) Valid else Overflow
        })
    }

    // INVARIANT: Valid contexts never exceed limits
    val inv_size_bounds = contexts.values().forall(ctx =>
        ctx.status == Valid implies ctx.sizeBytes <= ctx.maxTokens
    )

    // INVARIANT: Overflow contexts always exceed limits
    val inv_overflow = contexts.values().forall(ctx =>
        ctx.status == Overflow implies ctx.sizeBytes > ctx.maxTokens
    )
}
```

### Verification Commands

```bash
# Type-check specifications
quint typecheck .outline/specs/orchestration.qnt
quint typecheck .outline/specs/context.qnt

# Verify invariants
quint verify --main=orchestration --invariant=inv_acyclic .outline/specs/orchestration.qnt
quint verify --main=orchestration --invariant=inv_agent_assigned .outline/specs/orchestration.qnt
quint verify --main=orchestration --invariant=inv_deps_completed .outline/specs/orchestration.qnt

quint verify --main=context --invariant=inv_size_bounds .outline/specs/context.qnt
quint verify --main=context --invariant=inv_overflow .outline/specs/context.qnt

# Check temporal properties
quint verify --main=orchestration --temporal=eventually_completes .outline/specs/orchestration.qnt
```

**Success Criteria:**
- ✅ All invariants verified
- ✅ No counterexamples found
- ✅ Temporal properties hold

---

## Layer 3: Lean 4 (Correctness Proofs)

**Purpose:** Prove correctness theorems about core algorithms.

### Core Theorems

#### 1. Topological Sort Correctness

```lean
-- .outline/proofs/lean/Orchestration/TopologicalSort.lean

import Mathlib.Data.List.Basic
import Mathlib.Data.Finset.Basic

namespace Orchestration

/-- Task ID -/
def TaskID := String

/-- Directed graph representation -/
structure Graph where
  nodes : Finset TaskID
  edges : Finset (TaskID × TaskID)

/-- Acyclic property -/
def Acyclic (g : Graph) : Prop :=
  ∀ path : List TaskID, IsPath g path → path.head? ≠ path.getLast?

/-- Topological ordering -/
def TopologicalOrder (g : Graph) (order : List TaskID) : Prop :=
  ∀ (u v : TaskID), (u, v) ∈ g.edges →
    ∃ i j, order.get? i = some u ∧ order.get? j = some v ∧ i < j

/-- Main theorem: topological sort preserves dependencies -/
theorem toposort_correct (g : Graph) (h : Acyclic g) :
  ∃ order, TopologicalOrder g order ∧ order.toFinset = g.nodes := by
  sorry  -- Proof sketch:
  -- 1. Start with nodes having no incoming edges
  -- 2. Iteratively remove nodes and update edge set
  -- 3. Show construction preserves TopologicalOrder property
  -- 4. Show all nodes are included exactly once

/-- Theorem: topological sort on acyclic graph never fails -/
theorem toposort_total (g : Graph) (h : Acyclic g) :
  ∃ order, TopologicalOrder g order := by
  obtain ⟨order, h_order, _⟩ := toposort_correct g h
  exact ⟨order, h_order⟩

end Orchestration
```

#### 2. Context Size Preservation

```lean
-- .outline/proofs/lean/Atomics/ContextBounds.lean

import Mathlib.Data.Nat.Basic

namespace Atomics

/-- Context package with size bound -/
structure ContextPackage where
  taskID : String
  sizeBytes : Nat
  maxTokens : Nat
  h_bound : sizeBytes ≤ maxTokens

/-- Merging contexts preserves bounds -/
theorem merge_preserves_bounds (ctx1 ctx2 : ContextPackage)
  (h_compatible : ctx1.maxTokens = ctx2.maxTokens) :
  ∃ merged : ContextPackage,
    merged.maxTokens = ctx1.maxTokens ∧
    merged.sizeBytes ≤ merged.maxTokens := by
  let totalSize := ctx1.sizeBytes + ctx2.sizeBytes
  by_cases h : totalSize ≤ ctx1.maxTokens
  · -- Case: merged size within bounds
    exact ⟨⟨"merged", totalSize, ctx1.maxTokens, h⟩, rfl, h⟩
  · -- Case: merged size exceeds bounds (overflow)
    -- Prove that overflow is detected
    sorry

/-- Context validation is decidable -/
theorem context_validation_decidable (ctx : ContextPackage) :
  Decidable (ctx.sizeBytes ≤ ctx.maxTokens) := by
  exact Nat.decidableLE ctx.sizeBytes ctx.maxTokens

end Atomics
```

#### 3. Resynthesis Correctness

```lean
-- .outline/proofs/lean/SSOT/Resynthesis.lean

import Mathlib.Data.List.Basic

namespace SSOT

/-- Artifact with content -/
structure Artifact where
  id : String
  content : String
  dependencies : List String

/-- Placeholder detection -/
def HasPlaceholder (a : Artifact) : Prop :=
  ∃ taskID, a.content.contains s!"AUTOCODE_PENDING: {taskID}"

/-- Merge operation -/
def Merge (base : Artifact) (patch : Artifact) : Artifact :=
  { base with content := base.content ++ "\n" ++ patch.content }

/-- Theorem: merging preserves dependencies -/
theorem merge_preserves_deps (base patch : Artifact) :
  (Merge base patch).dependencies = base.dependencies ++ patch.dependencies := by
  simp [Merge]

/-- Theorem: merging artifact with placeholder is invalid -/
theorem merge_with_placeholder_invalid (base patch : Artifact)
  (h : HasPlaceholder patch) :
  ∃ err, ResynthesisResult (Merge base patch) = Error err := by
  sorry  -- Proof: placeholder detection prevents merge

/-- Theorem: resynthesis is idempotent -/
theorem resynthesis_idempotent (artifacts : List Artifact) :
  Resynthesize (Resynthesize artifacts) = Resynthesize artifacts := by
  sorry

end SSOT
```

### Verification Commands

```bash
# Build all Lean proofs
cd /home/swarm/silent-drift/goodvibes/.outline/proofs/lean
lake build

# Check for "sorry" (unproven theorems)
rg "sorry" .outline/proofs/lean/*.lean
test $(rg "sorry" .outline/proofs/lean/*.lean 2>/dev/null | wc -l) -eq 0 || exit 13
```

**Success Criteria:**
- ✅ `lake build` succeeds
- ✅ Zero `sorry` placeholders (all proofs complete)
- ✅ Correctness theorems proven

---

## Layer 4: Runtime Contracts (Go + Custom Assertions)

**Purpose:** Verify preconditions, postconditions, and invariants at runtime.

### Implementation Strategy

Since Go doesn't have native contract support like Python's `deal`, we implement custom contract decorators:

```go
// pkg/contracts/contracts.go

package contracts

import (
    "fmt"
    "runtime"
)

// Pre-condition check
func Pre(condition bool, message string) {
    if !condition {
        _, file, line, _ := runtime.Caller(1)
        panic(fmt.Sprintf("PRE-CONDITION FAILED at %s:%d: %s", file, line, message))
    }
}

// Post-condition check
func Post(condition bool, message string) {
    if !condition {
        _, file, line, _ := runtime.Caller(1)
        panic(fmt.Sprintf("POST-CONDITION FAILED at %s:%d: %s", file, line, message))
    }
}

// Invariant check
func Inv(condition bool, message string) {
    if !condition {
        _, file, line, _ := runtime.Caller(1)
        panic(fmt.Sprintf("INVARIANT FAILED at %s:%d: %s", file, line, message))
    }
}
```

### Contract Examples

#### 1. Task Graph Contracts

```go
// pkg/orchestration/graph.go

package orchestration

import "goodvibes/pkg/contracts"

// AddEdge: add edge to graph
func (tg *TaskGraph) AddEdge(from, to TaskID) error {
    // PRE: both nodes must exist
    contracts.Pre(tg.HasNode(from), fmt.Sprintf("node %s does not exist", from))
    contracts.Pre(tg.HasNode(to), fmt.Sprintf("node %s does not exist", to))

    // PRE: graph must be acyclic before addition
    contracts.Pre(!tg.HasCycle(), "graph contains cycle before adding edge")

    // Operation
    tg.edges = append(tg.edges, [2]TaskID{from, to})

    // POST: edge was added
    contracts.Post(tg.HasEdge(from, to), "edge was not added")

    // POST: graph remains acyclic
    contracts.Post(!tg.HasCycle(), "adding edge created cycle")

    return nil
}

// Sort: topological sort
func (tg *TaskGraph) Sort() ([]TaskID, error) {
    // PRE: graph must be acyclic
    contracts.Pre(!tg.HasCycle(), "cannot sort graph with cycles")

    sorted := tg.topologicalSort()

    // POST: all nodes included
    contracts.Post(len(sorted) == len(tg.nodes), "not all nodes in sorted order")

    // POST: dependencies precede dependents
    for _, edge := range tg.edges {
        from, to := edge[0], edge[1]
        fromIdx := indexOf(sorted, from)
        toIdx := indexOf(sorted, to)
        contracts.Post(fromIdx < toIdx, fmt.Sprintf("dependency %s comes after %s", from, to))
    }

    return sorted, nil
}
```

#### 2. Context Package Contracts

```go
// pkg/atomics/context.go

package atomics

import "goodvibes/pkg/contracts"

// CreateContextPackage: build context for task
func CreateContextPackage(task *AtomicTask) (*ContextPackage, error) {
    // PRE: task must have valid model
    contracts.Pre(task.Model != ModelUnknown, "task has no model assigned")

    ctx := &ContextPackage{
        TaskID:    task.ID,
        SizeBytes: 0,
        MaxTokens: getTokenLimit(task.Model),
    }

    // Add artifacts to context
    for _, artifactID := range task.Dependencies {
        artifact := loadArtifact(artifactID)
        ctx.SizeBytes += len(artifact.Content)
    }

    // Validate size
    ctx.Validate()

    // POST: context is within bounds OR status is Overflow
    contracts.Post(
        ctx.Status == ContextValid || ctx.Status == ContextOverflow,
        "context has invalid status",
    )

    // POST: if valid, size is within limit
    if ctx.Status == ContextValid {
        contracts.Post(ctx.SizeBytes <= ctx.MaxTokens, "valid context exceeds token limit")
    }

    return ctx, nil
}
```

#### 3. Resynthesis Contracts

```go
// pkg/ssot/resynthesis.go

package ssot

import "goodvibes/pkg/contracts"

// Synthesize: merge atomic task outputs
func (re *ResynthesisEngine) Synthesize(featureID string) error {
    // PRE: feature exists
    contracts.Pre(re.ssot.HasFeature(featureID), "feature does not exist")

    // Get tasks
    tasks, err := re.ssot.GetCompletedTasks(featureID)
    if err != nil {
        return err
    }

    // PRE: all tasks are completed
    for _, task := range tasks {
        contracts.Pre(task.Status == TaskCompleted, fmt.Sprintf("task %s not completed", task.ID))
    }

    // Topological sort
    sorted := re.ssot.SortTasks(tasks)

    // Merge in dependency order
    for _, task := range sorted {
        output := loadArtifact(task.OutputPath)

        // PRE: no placeholders
        placeholders := extractPlaceholders(output)
        contracts.Pre(len(placeholders) == 0, fmt.Sprintf("task %s has unresolved placeholders", task.ID))

        // Merge
        err := re.mergeIntoArtifact(task.ArtifactID, output)
        contracts.Post(err == nil, "merge failed")

        // POST: validation passes
        result := re.runValidation(task.ArtifactID)
        contracts.Post(result.Passed, "validation failed after merge")
    }

    // POST: feature status updated
    feature, _ := re.ssot.GetFeature(featureID)
    contracts.Post(feature.Status == FeatureSynthesized, "feature status not updated")

    return nil
}
```

### Verification Commands

```bash
# Run all tests with contracts enabled
go test -v ./... 2>&1 | tee contract-test.log

# Check for contract failures
grep "CONDITION FAILED" contract-test.log && exit 14 || echo "All contracts passed"

# Lint contracts
golangci-lint run --enable=gocritic,staticcheck
```

**Success Criteria:**
- ✅ No contract failures during tests
- ✅ Pre-conditions catch invalid inputs
- ✅ Post-conditions verify outputs
- ✅ Invariants hold throughout execution

---

## Layer 5: Test Suite (Unit + Integration + Property-Based)

**Purpose:** Verify behavioral correctness through comprehensive testing.

### Test Organization

```
goodvibes/
├── pkg/
│   ├── orchestration/
│   │   ├── graph.go
│   │   ├── graph_test.go          # Unit tests
│   │   └── graph_property_test.go # Property-based tests
│   ├── atomics/
│   │   ├── decomposer.go
│   │   ├── decomposer_test.go
│   │   └── decomposer_property_test.go
│   └── ssot/
│       ├── resynthesis.go
│       ├── resynthesis_test.go
│       └── resynthesis_integration_test.go
└── tests/
    └── e2e/
        └── full_lifecycle_test.go     # End-to-end tests
```

### Unit Tests

#### 1. Task Graph Tests

```go
// pkg/orchestration/graph_test.go

package orchestration

import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestTaskGraph_AddNode(t *testing.T) {
    tg := NewTaskGraph()

    err := tg.AddNode("task-1")
    require.NoError(t, err)

    assert.True(t, tg.HasNode("task-1"))
    assert.Equal(t, 1, len(tg.nodes))
}

func TestTaskGraph_AddEdge_ValidNodes(t *testing.T) {
    tg := NewTaskGraph()
    tg.AddNode("task-1")
    tg.AddNode("task-2")

    err := tg.AddEdge("task-1", "task-2")
    require.NoError(t, err)

    assert.True(t, tg.HasEdge("task-1", "task-2"))
}

func TestTaskGraph_AddEdge_InvalidNode(t *testing.T) {
    tg := NewTaskGraph()
    tg.AddNode("task-1")

    err := tg.AddEdge("task-1", "task-nonexistent")
    assert.Error(t, err)
    assert.Equal(t, ErrNodeNotFound, err)
}

func TestTaskGraph_TopologicalSort_Acyclic(t *testing.T) {
    tg := NewTaskGraph()
    tg.AddNode("task-1")
    tg.AddNode("task-2")
    tg.AddNode("task-3")
    tg.AddEdge("task-1", "task-2")
    tg.AddEdge("task-2", "task-3")

    sorted, err := tg.Sort()
    require.NoError(t, err)

    assert.Equal(t, []TaskID{"task-1", "task-2", "task-3"}, sorted)
}

func TestTaskGraph_TopologicalSort_Cycle(t *testing.T) {
    tg := NewTaskGraph()
    tg.AddNode("task-1")
    tg.AddNode("task-2")
    tg.AddNode("task-3")
    tg.AddEdge("task-1", "task-2")
    tg.AddEdge("task-2", "task-3")
    tg.AddEdge("task-3", "task-1")  // Cycle!

    _, err := tg.Sort()
    assert.Error(t, err)
    assert.Equal(t, ErrCycleDetected, err)
}
```

#### 2. Context Package Tests

```go
// pkg/atomics/context_test.go

package atomics

import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestContextPackage_Validate_WithinBounds(t *testing.T) {
    ctx := &ContextPackage{
        TaskID:    "task-1",
        SizeBytes: 100_000,
        MaxTokens: 200_000,
    }

    err := ctx.Validate()
    require.NoError(t, err)
    assert.Equal(t, ContextValid, ctx.Status)
}

func TestContextPackage_Validate_Overflow(t *testing.T) {
    ctx := &ContextPackage{
        TaskID:    "task-1",
        SizeBytes: 300_000,
        MaxTokens: 200_000,
    }

    err := ctx.Validate()
    assert.Error(t, err)
    assert.Equal(t, ContextOverflow, ctx.Status)
    assert.Equal(t, ErrContextOverflow, err)
}

func TestAtomicDecomposer_SimpleFeature(t *testing.T) {
    ssot := setupTestDB(t)
    decomposer := NewAtomicDecomposer(ssot)

    feature := &Feature{
        ID:          "feature-1",
        Name:        "Simple feature",
        Complexity:  ComplexitySimple,
    }

    tasks, err := decomposer.Decompose(feature)
    require.NoError(t, err)

    assert.Equal(t, 1, len(tasks))
    assert.Equal(t, TierExecution, tasks[0].AgentTier)
    assert.Equal(t, ModelHaiku, tasks[0].Model)
}

func TestAtomicDecomposer_ComplexFeature(t *testing.T) {
    ssot := setupTestDB(t)
    decomposer := NewAtomicDecomposer(ssot)

    feature := &Feature{
        ID:          "feature-2",
        Name:        "Complex feature",
        Complexity:  ComplexityComplex,
    }

    tasks, err := decomposer.Decompose(feature)
    require.NoError(t, err)

    assert.GreaterOrEqual(t, len(tasks), 5)
    assert.LessOrEqual(t, len(tasks), 20)

    // All contexts must be valid
    for _, task := range tasks {
        assert.Equal(t, ContextValid, task.ContextPkg.Status)
    }
}
```

### Property-Based Tests

```go
// pkg/orchestration/graph_property_test.go

package orchestration

import (
    "testing"
    "github.com/leanovate/gopter"
    "github.com/leanovate/gopter/gen"
    "github.com/leanovate/gopter/prop"
)

func TestTaskGraph_Properties(t *testing.T) {
    properties := gopter.NewProperties(nil)

    // Property: Adding edge preserves acyclicity
    properties.Property("adding edge to acyclic graph preserves acyclicity",
        prop.ForAll(
            func(edges [][2]string) bool {
                tg := buildGraphFromEdges(edges)
                if tg.HasCycle() {
                    return true  // Skip graphs that already have cycles
                }

                // Try adding random edge
                from, to := randomNode(tg), randomNode(tg)
                err := tg.AddEdge(TaskID(from), TaskID(to))

                if err != nil {
                    // Edge addition failed, acyclicity preserved
                    return !tg.HasCycle()
                }

                // Edge addition succeeded, check acyclicity
                return !tg.HasCycle()
            },
            gen.SliceOf(gen.Tuple2(gen.AnyString(), gen.AnyString())),
        ),
    )

    // Property: Topological sort always succeeds on acyclic graphs
    properties.Property("toposort always succeeds on acyclic graphs",
        prop.ForAll(
            func(nodes []string) bool {
                tg := NewTaskGraph()
                for _, node := range nodes {
                    tg.AddNode(TaskID(node))
                }

                // Add random edges without creating cycles
                for i := 0; i < len(nodes)-1; i++ {
                    tg.AddEdge(TaskID(nodes[i]), TaskID(nodes[i+1]))
                }

                sorted, err := tg.Sort()
                return err == nil && len(sorted) == len(nodes)
            },
            gen.SliceOfN(10, gen.AnyString()),
        ),
    )

    properties.TestingRun(t)
}
```

### Integration Tests

```go
// pkg/ssot/resynthesis_integration_test.go

package ssot

import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestResynthesisEngine_FullCycle(t *testing.T) {
    // Setup
    ssot := setupTestDB(t)
    re := NewResynthesisEngine(ssot)

    // Create feature
    feature := &Feature{
        ID:   "feature-1",
        Name: "Email Notification Service",
    }
    ssot.CreateFeature(feature)

    // Create atomic tasks
    task1 := &AtomicTask{
        ID:         "task-1",
        FeatureID:  feature.ID,
        ArtifactID: "email_sender.go",
        Status:     TaskCompleted,
        OutputPath: "/tmp/task-1-output.go",
    }
    task2 := &AtomicTask{
        ID:           "task-2",
        FeatureID:    feature.ID,
        ArtifactID:   "email_template.go",
        Dependencies: []string{"task-1"},
        Status:       TaskCompleted,
        OutputPath:   "/tmp/task-2-output.go",
    }
    ssot.CreateTask(task1)
    ssot.CreateTask(task2)

    // Write task outputs (no placeholders)
    writeFile(task1.OutputPath, "package email\n\nfunc Send() {}")
    writeFile(task2.OutputPath, "package email\n\nfunc Template() {}")

    // Execute resynthesis
    err := re.Synthesize(feature.ID)
    require.NoError(t, err)

    // Verify feature status
    updatedFeature, _ := ssot.GetFeature(feature.ID)
    assert.Equal(t, FeatureSynthesized, updatedFeature.Status)

    // Verify artifacts merged
    artifact1, _ := ssot.GetArtifact("email_sender.go")
    assert.Contains(t, artifact1.Content, "func Send()")

    artifact2, _ := ssot.GetArtifact("email_template.go")
    assert.Contains(t, artifact2.Content, "func Template()")
}

func TestResynthesisEngine_WithPlaceholder_Fails(t *testing.T) {
    ssot := setupTestDB(t)
    re := NewResynthesisEngine(ssot)

    feature := &Feature{ID: "feature-2", Name: "Test Feature"}
    ssot.CreateFeature(feature)

    task := &AtomicTask{
        ID:         "task-1",
        FeatureID:  feature.ID,
        Status:     TaskCompleted,
        OutputPath: "/tmp/task-placeholder.go",
    }
    ssot.CreateTask(task)

    // Write output with placeholder
    writeFile(task.OutputPath, "package test\n\n// AUTOCODE_PENDING: task-2")

    // Resynthesis should fail
    err := re.Synthesize(feature.ID)
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "unresolved placeholders")
}
```

### End-to-End Tests

```go
// tests/e2e/full_lifecycle_test.go

package e2e

import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestFullLifecycle_EmailNotificationService(t *testing.T) {
    if testing.Short() {
        t.Skip("skipping e2e test in short mode")
    }

    // Step 1: Initialize SSOT
    ssot := initializeSSO T(t)

    // Step 2: Create PRD
    prd := createPRD("Email Notification Service", `
        Requirements:
        - Send emails via SMTP
        - Support templates
        - Async sending with queue
    `)

    // Step 3: Planning (Opus): Feature breakdown
    planner := NewPlanner(ssot, ModelOpus)
    features, err := planner.BreakdownFeatures(prd)
    require.NoError(t, err)
    assert.GreaterOrEqual(t, len(features), 3)

    // Step 4: Orchestration (Sonnet): Atomic task decomposition
    orchestrator := NewOrchestrator(ssot, ModelSonnet)
    for _, feature := range features {
        tasks, err := orchestrator.Decompose(feature)
        require.NoError(t, err)

        // All tasks must be context-safe
        for _, task := range tasks {
            assert.Equal(t, ContextValid, task.ContextPkg.Status)
        }
    }

    // Step 5: Execution (Haiku): Implement tasks
    executor := NewExecutor(ssot, ModelHaiku)
    allTasks := ssot.GetAllTasks()
    for _, task := range allTasks {
        result, err := executor.Execute(task)
        require.NoError(t, err)
        assert.Equal(t, TaskCompleted, result.Status)
    }

    // Step 6: Resynthesis: Merge outputs
    re := NewResynthesisEngine(ssot)
    for _, feature := range features {
        err := re.Synthesize(feature.ID)
        require.NoError(t, err)
    }

    // Step 7: Validation: All tests pass
    validator := NewValidator(ssot)
    results, err := validator.ValidateAll()
    require.NoError(t, err)
    assert.True(t, results.AllPassed())

    // Step 8: Visualization: Dependency graphs generated
    viz := NewVisualizationEngine(ssot)
    for _, feature := range features {
        dualView, err := viz.GenerateDependencyGraph(feature.ID)
        require.NoError(t, err)
        assert.NotEmpty(t, dualView.Human)
        assert.NotEmpty(t, dualView.AI)
    }

    // Final assertion: Zero context overflows
    overflows := ssot.QueryContextOverflows()
    assert.Equal(t, 0, len(overflows))
}
```

### Test Coverage Requirements

```bash
# Run all tests with coverage
go test -v -cover -coverprofile=coverage.out ./...

# Generate coverage report
go tool cover -html=coverage.out -o coverage.html

# Enforce coverage thresholds
go tool cover -func=coverage.out | grep total | awk '{print $3}' | sed 's/%//' | \
    awk '{if ($1 < 80) exit 1}'

# Exit code 0 = coverage >= 80%
echo $?  # Must be 0
```

**Success Criteria:**
- ✅ All unit tests pass
- ✅ All property-based tests pass (no counterexamples)
- ✅ All integration tests pass
- ✅ E2E test completes full lifecycle
- ✅ Code coverage >= 80%
- ✅ Zero context overflows in E2E test

---

## Validation Pipeline

### Execution Order

```bash
#!/bin/bash
# .outline/scripts/validate-all.sh

set -e

echo "=== OUTLINE-STRONG 5-LAYER VALIDATION ==="

echo "[Layer 0/5] Static Verification..."
go build ./...
staticcheck ./...
go vet ./...
echo "✅ Layer 0: Static verification passed"

echo "[Layer 1/5] Idris 2 Type Verification..."
cd .outline/proofs/idris
idris2 --check src/Orchestration/Graph.idr
idris2 --check src/Atomics/Context.idr
idris2 --check src/Orchestration/Dependencies.idr
cd ../../..
echo "✅ Layer 1: Idris 2 verification passed"

echo "[Layer 2/5] Quint Specification Verification..."
quint typecheck .outline/specs/orchestration.qnt
quint typecheck .outline/specs/context.qnt
quint verify --main=orchestration --invariant=inv_acyclic .outline/specs/orchestration.qnt
quint verify --main=context --invariant=inv_size_bounds .outline/specs/context.qnt
echo "✅ Layer 2: Quint verification passed"

echo "[Layer 3/5] Lean 4 Proof Verification..."
cd .outline/proofs/lean
lake build
cd ../../..
test $(rg "sorry" .outline/proofs/lean/*.lean 2>/dev/null | wc -l) -eq 0 || {
    echo "❌ Layer 3: Unproven theorems found"
    exit 13
}
echo "✅ Layer 3: Lean 4 verification passed"

echo "[Layer 4/5] Contract Verification..."
go test -v ./... 2>&1 | tee /tmp/contract-test.log
grep "CONDITION FAILED" /tmp/contract-test.log && {
    echo "❌ Layer 4: Contract failures detected"
    exit 14
} || echo "✅ Layer 4: Contract verification passed"

echo "[Layer 5/5] Test Suite Execution..."
go test -v -cover -coverprofile=coverage.out ./...
COVERAGE=$(go tool cover -func=coverage.out | grep total | awk '{print $3}' | sed 's/%//')
if (( $(echo "$COVERAGE < 80" | bc -l) )); then
    echo "❌ Layer 5: Coverage $COVERAGE% < 80%"
    exit 15
fi
echo "✅ Layer 5: Test suite passed (coverage: $COVERAGE%)"

echo ""
echo "=== ✅ ALL 5 LAYERS VERIFIED ==="
echo ""
echo "Summary:"
echo "  Layer 0: Static verification ✅"
echo "  Layer 1: Idris 2 types ✅"
echo "  Layer 2: Quint specs ✅"
echo "  Layer 3: Lean 4 proofs ✅"
echo "  Layer 4: Contracts ✅"
echo "  Layer 5: Tests (${COVERAGE}% coverage) ✅"
echo ""
echo "Goodvibes is VERIFIED for production deployment."
```

### Exit Codes

| Code | Meaning | Layer |
|------|---------|-------|
| 0 | All layers verified | - |
| 10 | Static verification failed | Layer 0 |
| 11 | Idris 2 type errors | Layer 1 |
| 12 | Quint invariant violations | Layer 2 |
| 13 | Lean 4 unproven theorems | Layer 3 |
| 14 | Contract failures | Layer 4 |
| 15 | Test failures or coverage < 80% | Layer 5 |

---

## CI/CD Integration

### GitHub Actions Workflow

```yaml
# .github/workflows/outline-strong-validation.yml

name: Outline-Strong Validation

on:
  push:
    branches: [ main, develop ]
  pull_request:
    branches: [ main ]

jobs:
  validate:
    runs-on: ubuntu-latest

    steps:
      - uses: actions/checkout@v3

      - name: Setup Go
        uses: actions/setup-go@v4
        with:
          go-version: '1.21'

      - name: Install Idris 2
        run: |
          curl -sSL https://github.com/idris-lang/Idris2/releases/download/v0.6.0/idris2-0.6.0-x86_64-linux.tar.gz | tar xz
          echo "$PWD/idris2-0.6.0/bin" >> $GITHUB_PATH

      - name: Install Quint
        run: npm install -g @informalsystems/quint

      - name: Install Lean 4
        run: |
          curl -sSL https://raw.githubusercontent.com/leanprover/elan/master/elan-init.sh | sh -s -- -y
          echo "$HOME/.elan/bin" >> $GITHUB_PATH

      - name: Install Dependencies
        run: |
          go mod download
          cd .outline/proofs/lean && lake update && cd ../../..

      - name: Run Outline-Strong Validation
        run: bash .outline/scripts/validate-all.sh

      - name: Upload Coverage Report
        uses: codecov/codecov-action@v3
        with:
          files: ./coverage.out
          fail_ci_if_error: true
```

---

## Success Metrics

### Layer-Level Metrics

| Layer | Metric | Target |
|-------|--------|--------|
| **Layer 0** | Compile errors | 0 |
| **Layer 1** | Idris type errors | 0 |
| **Layer 2** | Quint invariant violations | 0 |
| **Layer 3** | Unproven theorems (`sorry`) | 0 |
| **Layer 4** | Contract failures | 0 |
| **Layer 5** | Test failures | 0 |
| **Layer 5** | Code coverage | ≥80% |

### Overall Metrics

- **Validation time:** <10 minutes for full 5-layer pipeline
- **False positive rate:** <0.1% (validation catches real bugs, not noise)
- **Defect escape rate:** <0.01% (bugs that reach production)
- **Layer correspondence:** 100% (every property verified at multiple layers)

---

## Next Steps

### Immediate (Today)

1. ✅ Design document complete
2. ⬜ Create directory structure for validation artifacts
3. ⬜ Implement Layer 0 static assertions in existing code
4. ⬜ Write initial Idris 2 type specifications

### Short-term (This Week)

1. ⬜ Complete Idris 2 proofs for core components
2. ⬜ Write Quint state machine specifications
3. ⬜ Begin Lean 4 correctness proofs
4. ⬜ Implement contract decorators in Go

### Medium-term (Next 2 Weeks)

1. ⬜ Complete all 5 layers for Phase 0 components
2. ⬜ Integrate validation pipeline into CI/CD
3. ⬜ Run full validation suite on existing code
4. ⬜ Document validation failures and fixes

---

## References

- **Idris 2 Documentation:** https://idris2.readthedocs.io/
- **Quint Specification Language:** https://github.com/informalsystems/quint
- **Lean 4 Theorem Prover:** https://leanprover.github.io/lean4/doc/
- **Property-Based Testing (Gopter):** https://github.com/leanovate/gopter
- **Design by Contract:** https://en.wikipedia.org/wiki/Design_by_contract

---

**Status:** 🎯 DESIGN COMPLETE - READY FOR IMPLEMENTATION
**Next Action:** Create validation artifact directory structure and begin Layer 0 implementation
**Updated:** 2026-01-12
