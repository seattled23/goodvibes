# Goodvibes: Comprehensive Master Plan

**Created:** 2026-01-12
**Version:** 2.0 (Autonomous Development Engine)
**Status:** 🎯 **READY FOR IMPLEMENTATION**

---

## Table of Contents

1. [Executive Summary](#executive-summary)
2. [System Architecture](#system-architecture)
3. [Source Code Integration Strategy](#source-code-integration-strategy)
4. [Implementation Roadmap](#implementation-roadmap)
5. [Phase-by-Phase Implementation Guide](#phase-by-phase-implementation-guide)
6. [Success Criteria](#success-criteria)
7. [Risk Mitigation](#risk-mitigation)
8. [Context Management Strategy](#context-management-strategy)
9. [Next Steps](#next-steps)

---

## Executive Summary

### Vision

**Goodvibes V2** is an **autonomous development engine** that handles the entire software lifecycle from PRD to production code, with zero context overflow and 100% documentation accuracy.

### Core Innovations

1. **Atomic Task Decomposition:** Break any feature into single-file, context-safe tasks
2. **Multi-Tier Agent Orchestration:** Claude Opus (planning) → Sonnet (orchestration) → Haiku (execution) → Gemini (debugging)
3. **Dual-View Documentation:** Separate optimized outputs for humans and AI agents
4. **Resynthesis Protocol:** Merge atomic outputs back into master without regression
5. **Visual-First Design:** Auto-generate dependency graphs, dataflows, and architecture diagrams at every state change
6. **Self-Correcting Loop:** Monitor → Analyze → Fix → Review cycle for autonomous error correction

### Unique Value Proposition

**Goodvibes is the ONLY tool that combines:**
- Atomic task decomposition for context overflow prevention
- Multi-tier agent orchestration with model-specific assignment (Opus/Sonnet/Haiku/Gemini)
- Resynthesis protocol for merging atomic outputs
- Dual-view documentation (human + AI optimized)
- SSOT database tracking all artifacts, tasks, and validations
- Self-correcting automation loop

**No existing open source tool (LangGraph, CrewAI, FormAgent, GigaSwarm) provides all these features.**

---

## System Architecture

### 5-Layer Model

```
┌─────────────────────────────────────────────────────────────────────┐
│ Layer 1: Foundation (Storage, Validation, Provenance)               │
│ ┌──────────────┐   ┌──────────────┐    ┌──────────────────────────┐ │
│ │ SQLite/PG    │   │ Validation   │    │ Audit Logs               │ │
│ │ Database     │   │ Hooks        │    │ (Every state change)     │ │
│ └──────────────┘   └──────────────┘    └──────────────────────────┘ │
└─────────────────────────────────────────────────────────────────────┘
                              ↓
┌─────────────────────────────────────────────────────────────────────┐
│ Layer 2: SSOT Database + Orchestration (OpenSpec-Inspired)          │
│ ┌──────────────┐  ┌──────────────┐  ┌──────────────────────────┐    │
│ │ Artifacts    │  │ Task Graph   │  │ Resynthesis Engine       │    │
│ │ (State)      │  │ (DAG)        │  │ (Merge atomic outputs)   │    │
│ └──────────────┘  └──────────────┘  └──────────────────────────┘    │
└─────────────────────────────────────────────────────────────────────┘
                              ↓
┌─────────────────────────────────────────────────────────────────────┐
│ Layer 3: Atomic Task Engine                                         │
│ ┌─────────────────┐  ┌──────────────┐  ┌────────────────────────┐   │
│ │ Decomposer      │→ │ Context      │→ │ Placeholder System     │   │
│ │ (Feature→Tasks) │  │ Isolation    │  │(PENDING + Ref markers) │   │
│ └─────────────────┘  └──────────────┘  └────────────────────────┘   │
└─────────────────────────────────────────────────────────────────────┘
                              ↓
┌─────────────────────────────────────────────────────────────────────┐
│ Layer 4: Multi-Tier Agent Orchestration                             │
│ ┌─────────────┐  ┌──────────────┐  ┌────────────┐  ┌───────────┐    │
│ │ Planning    │→ │ Atomic Task  │→ │ Execution  │→ │ Debugging │    │
│ │ (Opus)      │  │ (Sonnet)     │  │ (Haiku)    │  │ (Gemini)  │    │
│ └─────────────┘  └──────────────┘  └────────────┘  └───────────┘    │
└─────────────────────────────────────────────────────────────────────┘
                              ↓
┌─────────────────────────────────────────────────────────────────────┐
│ Layer 5: Visualization Engine                                       │
│ ┌─────────────────┐  ┌──────────────┐  ┌────────────────────────┐   │
│ │ Dependency      │  │ Architecture │  │ Dual-View Generator    │   │
│ │ Graph Generator │  │ Diagrams     │  │ (Human ↔ AI)           │   │
│ └─────────────────┘  └──────────────┘  └────────────────────────┘   │
└─────────────────────────────────────────────────────────────────────┘
```

### Data Flow

```
PRD → Feature Definition → Atomic Decomposition → Agent Assignment → Execution → Validation → Resynthesis → Documentation → Visualization
  ↑                                                                                                                              ↓
  └──────────────────────────────────────── Self-Correcting Feedback Loop ────────────────────────────────────────────────────┘
```

---

## Source Code Integration Strategy

### External Projects to Integrate

| Project | Component | Integration Phase | Priority | Effort |
|---------|-----------|-------------------|----------|--------|
| **LangGraph** | StateGraph, Checkpoints | Phase 1 | P0 | Medium |
| **FormAgent** | DAG Scheduler, Dynamic Task Gen | Phase 1 | P0 | Medium |
| **legacy_openspec** | TaskGraph, Topological Sort | Phase 1 | P0 | Low |
| **Orchestral AI** | Hierarchical Decomposition | Phase 3 | P1 | High |
| **GigaSwarm** | WorkflowExecution, Agent Registry | Phase 1, 4 | P1 | Medium |
| **CrewAI** | Role-based Assignment | Phase 4 | P1 | Low |
| **AgenticTrading** | A2A Protocol | Phase 4 | P1 | Medium |
| **Nautobot SSoT** | DiffSync Patterns | Phase 2 | P2 | High |
| **TaskWeaver** | Modular Decomposition | Phase 3 | P2 | Medium |

### Integration Approach

**Phase 1:** Adapt LangGraph StateGraph + FormAgent DAG Scheduler + legacy_openspec TaskGraph → `pkg/orchestration/`

**Phase 2:** Port Nautobot DiffSync + GigaSwarm session logging → `pkg/ssot/`

**Phase 3:** Implement Orchestral AI hierarchical decomposition + TaskWeaver modular patterns → `pkg/atomics/`

**Phase 4:** Integrate CrewAI role-based assignment + AgenticTrading A2A + GigaSwarm Agent Registry → `pkg/agents/`

**Phase 5:** Build custom visualization engine → `pkg/visualization/`

---

## Implementation Roadmap

### Timeline: 6 Phases, 20-28 Days

```
Phase 0: Bootstrap (1-2 days)
Phase 1: Enhanced Orchestration (2-3 days)
Phase 2: Extended SSOT Schema (3-4 days)
Phase 3: Atomic Task Engine (4-5 days)
Phase 4: Multi-Tier Agents (3-4 days)
Phase 5: Visualization (3-4 days)
Phase 6: POC + Integration (3-5 days)
```

### Critical Path

```
Phase 0 → Phase 1 → Phase 2 → Phase 3 → Phase 4 → Phase 5 → Phase 6
         ↓         ↓         ↓         ↓         ↓         ↓
         Tests     Tests     Tests     Tests     Tests     E2E Test
```

---

## Phase-by-Phase Implementation Guide

### Phase 0: Bootstrap (1-2 days)

**Goal:** Foundation utilities and CLI framework

**Tasks:**
1. ✅ Setup Go module structure
2. ✅ Implement utility functions (`generateID`, `setupTestDB`)
3. ✅ Create CLI framework skeleton (Cobra)
4. ✅ Define error handling strategy
5. ✅ Implement storage abstraction layer

**Files to Create:**
```
pkg/ssot/id.go              - ID generation utilities
internal/testutil/db.go     - Test database helpers
cmd/autocode/main.go        - CLI entry point
cmd/autocode/init.go        - Init command
cmd/autocode/register.go    - Register artifacts command
pkg/storage/interface.go    - Storage abstraction
pkg/storage/sqlite.go       - SQLite implementation
```

**Success Criteria:**
- [ ] `autocode init` creates SSOT database
- [ ] `autocode register` adds artifacts to SSOT
- [ ] All utility tests pass

---

### Phase 1: Enhanced Orchestration (2-3 days)

**Goal:** Extract and enhance TaskGraph with multi-tier agent support

**Sources:**
- **legacy_openspec:** TaskGraph + topological sort
- **LangGraph:** StateGraph + checkpoint system
- **FormAgent:** DAG scheduler + dynamic task generation
- **GigaSwarm:** WorkflowExecutionEngine

**Tasks:**
1. Extract TaskGraph from legacy_openspec → `pkg/orchestration/graph.go`
2. Enhance Task → Artifact with AgentTier, Model, ContextPackage fields
3. Port LangGraph checkpoint system → `pkg/orchestration/checkpoint.go`
4. Port FormAgent DAG scheduler → `pkg/orchestration/scheduler.go`
5. Port GigaSwarm execution engine → `pkg/orchestration/engine.go`
6. Implement topological sort with cycle detection
7. Add multi-tier agent assignment logic

**Files to Create:**
```
pkg/orchestration/graph.go          - Enhanced TaskGraph
pkg/orchestration/artifact.go       - Artifact struct (Task → Artifact)
pkg/orchestration/checkpoint.go     - Checkpoint/restore system
pkg/orchestration/scheduler.go      - DAG scheduler
pkg/orchestration/engine.go         - Execution engine
pkg/orchestration/graph_test.go     - All tests from legacy_openspec
```

**Key Code:**
```go
type Artifact struct {
    ID           string
    Type         ArtifactType  // file, spec, test, doc, metadata
    Name         string
    Description  string
    Dependencies []string
    Path         string
    ContentHash  string
    AgentTier    AgentTier     // NEW: planning, orchestration, execution, debugging
    Model        Model         // NEW: opus, sonnet, haiku, gemini
    ContextPkg   *ContextPackage  // NEW: isolated context
    Status       TaskStatus
}

type ExecutionEngine struct {
    ssot         *ssot.SSOT
    graph        *TaskGraph
    checkpoints  *CheckpointManager
    scheduler    *DAGScheduler
}

func (e *ExecutionEngine) Execute(artifactID string) error {
    // 1. Load artifact from SSOT
    artifact := e.ssot.GetArtifact(artifactID)

    // 2. Check dependencies (topological sort)
    sorted, err := e.graph.Sort()

    // 3. Execute in order with checkpoints
    for _, id := range sorted {
        checkpoint := e.checkpoints.Save(id)
        result := e.executeArtifact(id)
        if !result.Success {
            e.checkpoints.Restore(checkpoint)
            return fmt.Errorf("execution failed: %s", result.Error)
        }
    }

    return nil
}
```

**Success Criteria:**
- [ ] All legacy_openspec tests pass with Artifact struct
- [ ] Topological sort works identically
- [ ] Checkpoint/restore works
- [ ] DAG scheduler executes tasks in correct order
- [ ] Multi-tier agent assignment assigns correct model

---

### Phase 2: Extended SSOT Schema (3-4 days)

**Goal:** Implement comprehensive SSOT database with all tables

**Sources:**
- **Nautobot SSoT:** DiffSync patterns
- **GigaSwarm:** Session logging, progress tracking

**Tasks:**
1. Implement extended database schema (7 tables)
2. Implement CRUD operations for all tables
3. Port Nautobot DiffSync patterns → Resynthesis Engine
4. Implement session logging (GigaSwarm pattern)
5. Implement progress calculation
6. Add graph traversal queries
7. Add placeholder detection

**Files to Create:**
```
pkg/ssot/schema.go              - Database schema definition
pkg/ssot/artifact.go            - Artifact CRUD
pkg/ssot/task.go                - Atomic task CRUD
pkg/ssot/feature.go             - Feature CRUD
pkg/ssot/resynthesis.go         - Resynthesis log CRUD
pkg/ssot/visualization.go       - Visualization CRUD
pkg/ssot/context.go             - Context package CRUD
pkg/ssot/session_log.go         - Session logging
pkg/ssot/diffsync.go            - DiffSync patterns (Nautobot)
pkg/ssot/query.go               - Graph traversal queries
```

**Database Schema:**
```sql
-- Original tables (Phase 2 design)
CREATE TABLE artifacts (...);
CREATE TABLE relationships (...);
CREATE TABLE validations (...);

-- New tables (V2 expansion)
CREATE TABLE atomic_tasks (
    id TEXT PRIMARY KEY,
    feature_id TEXT NOT NULL,
    artifact_id TEXT,
    goal TEXT NOT NULL,
    context_package TEXT,
    acceptance_criteria TEXT,
    agent_tier TEXT NOT NULL,
    model TEXT NOT NULL,
    status TEXT NOT NULL,
    dependencies TEXT,
    placeholders TEXT,
    output_path TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP
);

CREATE TABLE features (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT,
    prd_section TEXT,
    complexity TEXT,
    status TEXT NOT NULL,
    atomic_task_count INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP
);

CREATE TABLE resynthesis_log (
    id TEXT PRIMARY KEY,
    feature_id TEXT NOT NULL,
    task_ids TEXT,
    merge_strategy TEXT,
    conflicts TEXT,
    status TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP
);

CREATE TABLE visualizations (
    id TEXT PRIMARY KEY,
    type TEXT NOT NULL,
    view_mode TEXT NOT NULL,
    format TEXT NOT NULL,
    content TEXT NOT NULL,
    artifact_ids TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE context_packages (
    id TEXT PRIMARY KEY,
    task_id TEXT NOT NULL,
    artifact_ids TEXT,
    size_bytes INT,
    max_tokens INT,
    status TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE session_logs (
    id TEXT PRIMARY KEY,
    timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    task_id TEXT NOT NULL,
    agent_id TEXT,
    event TEXT NOT NULL,
    metadata TEXT
);
```

**Key Code:**
```go
// Resynthesis Engine (DiffSync pattern from Nautobot)
type ResynthesisEngine struct {
    ssot *SSOT
}

func (re *ResynthesisEngine) Synthesize(featureID string) error {
    // 1. Query all completed atomic tasks
    tasks, err := re.ssot.GetCompletedTasks(featureID)

    // 2. Topological sort (dependency order)
    sorted := re.ssot.SortTasks(tasks)

    // 3. Merge outputs sequentially
    for _, task := range sorted {
        // 3a. Load output
        output := loadArtifact(task.OutputPath)

        // 3b. Detect placeholders
        placeholders := extractPlaceholders(output)
        if len(placeholders) > 0 {
            return fmt.Errorf("task %s has unresolved placeholders", task.ID)
        }

        // 3c. Merge (DiffSync)
        err := re.mergeIntoArtifact(task.ArtifactID, output)

        // 3d. Validate
        result := re.runValidation(task.ArtifactID)
        if !result.Passed {
            return fmt.Errorf("validation failed after merge")
        }

        // 3e. Log
        re.ssot.LogResynthesis(featureID, task.ID, result)
    }

    // 4. Update feature status
    re.ssot.UpdateFeatureStatus(featureID, "synthesized")

    return nil
}
```

**Success Criteria:**
- [ ] All 7 tables created successfully
- [ ] CRUD operations work for all tables
- [ ] Resynthesis engine merges atomic outputs correctly
- [ ] Session logs track all task completions
- [ ] Progress calculation works
- [ ] Placeholder detection works

---

### Phase 3: Atomic Task Engine (4-5 days)

**Goal:** Implement feature → atomic task decomposition with context isolation

**Sources:**
- **Orchestral AI:** Hierarchical decomposition algorithm
- **TaskWeaver:** Modular decomposition patterns

**Tasks:**
1. Implement hierarchical decomposition (Orchestral AI)
2. Implement modular decomposition (TaskWeaver)
3. Build context package builder
4. Add context size validation
5. Implement placeholder system (PENDING + Ref markers)
6. Add complexity analysis algorithm

**Files to Create:**
```
pkg/atomics/decomposer.go           - Main decomposer
pkg/atomics/hierarchical.go         - Hierarchical decomposition (Orchestral AI)
pkg/atomics/modular.go              - Modular decomposition (TaskWeaver)
pkg/atomics/context.go              - Context package builder
pkg/atomics/complexity.go           - Complexity analysis
pkg/atomics/placeholder.go          - Placeholder system
pkg/atomics/decomposer_test.go      - Tests for all decomposition strategies
```

**Key Code:**
```go
type AtomicDecomposer struct {
    ssot *ssot.SSOT
}

// Hierarchical decomposition (Orchestral AI pattern)
func (ad *AtomicDecomposer) DecomposeHierarchical(feature *Feature) []*AtomicTask {
    if feature.Complexity == ComplexityVeryComplex {
        // Recursive decomposition for very complex features
        subFeatures := ad.breakIntoSubFeatures(feature)
        tasks := []*AtomicTask{}
        for _, sub := range subFeatures {
            subTasks := ad.DecomposeHierarchical(sub)
            tasks = append(tasks, subTasks...)
        }
        return tasks
    }

    // Base case: modular decomposition (TaskWeaver pattern)
    return ad.decomposeModular(feature)
}

// Modular decomposition (TaskWeaver pattern)
func (ad *AtomicDecomposer) decomposeModular(feature *Feature) []*AtomicTask {
    files := ad.identifyTargetFiles(feature)
    tasks := []*AtomicTask{}

    for i, file := range files {
        deps := []string{}
        if i > 0 {
            deps = append(deps, tasks[i-1].ID)
        }

        task := &AtomicTask{
            ID:          generateID("task"),
            FeatureID:   feature.ID,
            ArtifactID:  file,
            Goal:        fmt.Sprintf("Implement %s", file),
            Dependencies: deps,
            AgentTier:   TierExecution,
            Model:       ModelSonnet,
        }

        // Build context package
        ctx := ad.buildContextPackage(task)
        if ctx.SizeBytes > getTokenLimit(task.Model) {
            return nil, fmt.Errorf("task %s exceeds token limit", task.ID)
        }
        task.ContextPkg = ctx

        tasks = append(tasks, task)
    }

    return tasks
}

// Context package builder
func (ad *AtomicDecomposer) buildContextPackage(task *AtomicTask) *ContextPackage {
    pkg := &ContextPackage{
        TaskID: task.ID,
    }

    // Include target file (if exists)
    if task.ArtifactID != "" {
        pkg.ArtifactIDs = append(pkg.ArtifactIDs, task.ArtifactID)
    }

    // Include direct dependencies only (not transitive)
    deps := ad.ssot.GetDirectDependencies(task.ArtifactID)
    pkg.ArtifactIDs = append(pkg.ArtifactIDs, deps...)

    // Calculate size
    pkg.SizeBytes = ad.calculateContextSize(pkg.ArtifactIDs)
    pkg.MaxTokens = getTokenLimit(task.Model)
    pkg.Status = "valid"
    if pkg.SizeBytes > pkg.MaxTokens {
        pkg.Status = "overflow"
    }

    return pkg
}

// Placeholder system
func extractPlaceholders(content string) []string {
    re := regexp.MustCompile(`AUTOCODE_PENDING: (task-\d+)`)
    matches := re.FindAllStringSubmatch(content, -1)
    placeholders := []string{}
    for _, match := range matches {
        placeholders = append(placeholders, match[1])
    }
    return placeholders
}
```

**Success Criteria:**
- [ ] Simple features decompose into 1 atomic task
- [ ] Moderate features decompose into 2-5 atomic tasks
- [ ] Complex features decompose into 5-20 atomic tasks
- [ ] Very complex features recursively decompose
- [ ] Context packages never exceed token limits
- [ ] Placeholder detection works

---

### Phase 4: Multi-Tier Agents (3-4 days)

**Goal:** Implement multi-tier agent orchestration with self-correcting loop

**Sources:**
- **CrewAI:** Role-based agent assignment
- **AgenticTrading:** A2A protocol for agent communication
- **GigaSwarm:** Agent Registry + Self-Correcting Loop

**Tasks:**
1. Implement agent registry (GigaSwarm pattern)
2. Implement role-based assignment (CrewAI pattern)
3. Implement A2A protocol (AgenticTrading pattern)
4. Implement task monitor
5. Implement root cause analyzer
6. Implement self-correcting loop
7. Add agent performance tracking

**Files to Create:**
```
pkg/agents/registry.go              - Agent registry (GigaSwarm)
pkg/agents/orchestrator.go          - Agent orchestrator
pkg/agents/assignment.go            - Role-based assignment (CrewAI)
pkg/agents/a2a.go                   - A2A protocol (AgenticTrading)
pkg/agents/monitor.go               - Task monitor
pkg/agents/analyzer.go              - Root cause analyzer
pkg/agents/selfcorrecting.go        - Self-correcting loop
pkg/agents/registry_test.go         - Tests
```

**Key Code:**
```go
// Agent Registry (GigaSwarm pattern)
type Agent struct {
    ID              string
    Model           Model
    Tier            AgentTier
    Capabilities    []string
    Status          AgentStatus
    TasksCompleted  int
    SuccessRate     float64
}

type AgentRegistry struct {
    agents map[string]*Agent
    mu     sync.RWMutex
}

func (r *AgentRegistry) FindAgent(capability string, tier AgentTier) (*Agent, error) {
    r.mu.RLock()
    defer r.mu.RUnlock()

    for _, agent := range r.agents {
        if agent.Status == AgentStatusAvailable &&
           agent.Tier == tier &&
           contains(agent.Capabilities, capability) {
            return agent, nil
        }
    }

    return nil, fmt.Errorf("no available agent")
}

// Self-Correcting Loop (GigaSwarm pattern)
type SelfCorrectingLoop struct {
    monitor    *TaskMonitor
    analyzer   *RootCauseAnalyzer
    ssot       *ssot.SSOT
    decomposer *AtomicDecomposer
}

func (sc *SelfCorrectingLoop) Run() error {
    // Step 1: Monitor failures
    failures := sc.monitor.GetFailures()

    // Step 2: Analyze root causes
    analyses := sc.analyzer.AnalyzeFailures(failures)

    // Step 3: Generate corrective tasks
    for _, analysis := range analyses {
        task := &AtomicTask{
            ID:          generateID("corrective"),
            FeatureID:   analysis.OriginalTask.FeatureID,
            Goal:        fmt.Sprintf("Fix: %s", analysis.RootCause),
            AgentTier:   TierDebugging,  // Use Gemini for debugging
            Model:       ModelGemini,    // 1M+ context
        }
        sc.ssot.CreateTask(task)
    }

    return nil
}
```

**Success Criteria:**
- [ ] Agents can be registered with capabilities
- [ ] Agent assignment works based on capability + tier
- [ ] A2A protocol enables agent-to-agent communication
- [ ] Task monitor detects failures
- [ ] Root cause analyzer identifies issues
- [ ] Self-correcting loop generates corrective tasks
- [ ] Agent success rates are tracked

---

### Phase 5: Visualization (3-4 days)

**Goal:** Auto-generate dependency graphs and dual-view documentation

**Sources:**
- **LangGraph:** Graph visualization API
- **Custom:** Dual-view generator, Nomnoml + JSON

**Tasks:**
1. Build dependency graph generator (Nomnoml)
2. Build AI-view generator (JSON)
3. Build architecture diagram generator
4. Implement dual-view system
5. Add auto-generation triggers (state change hooks)

**Files to Create:**
```
pkg/visualization/engine.go         - Main visualization engine
pkg/visualization/dependency.go     - Dependency graph generator
pkg/visualization/architecture.go   - Architecture diagram generator
pkg/visualization/dualview.go       - Dual-view system
pkg/visualization/nomnoml.go        - Nomnoml generator
pkg/visualization/json.go           - JSON generator
pkg/visualization/triggers.go       - Auto-generation triggers
```

**Key Code:**
```go
type VisualizationEngine struct {
    ssot *ssot.SSOT
}

func (ve *VisualizationEngine) GenerateDependencyGraph(featureID string) (*DualView, error) {
    // 1. Query tasks for feature
    tasks := ve.ssot.GetTasks(featureID)

    // 2. Generate human view (Nomnoml)
    humanView := ve.generateNomnoml(tasks)

    // 3. Generate AI view (JSON)
    aiView := ve.generateJSON(tasks)

    // 4. Store both views
    ve.ssot.StoreVisualization(&Visualization{
        Type:     "dependency_graph",
        ViewMode: "human",
        Format:   "nomnoml",
        Content:  humanView,
    })
    ve.ssot.StoreVisualization(&Visualization{
        Type:     "dependency_graph",
        ViewMode: "agent",
        Format:   "json",
        Content:  aiView,
    })

    return &DualView{Human: humanView, AI: aiView}, nil
}
```

**Success Criteria:**
- [ ] Dependency graphs generate for all features
- [ ] Architecture diagrams generate for complex features
- [ ] Dual-view system creates both human and AI versions
- [ ] Auto-generation triggers on state changes
- [ ] Nomnoml output is valid
- [ ] JSON output is valid

---

### Phase 6: POC + Integration (3-5 days)

**Goal:** Full lifecycle POC (PRD → Email Notification Service → Production)

**Tasks:**
1. Create PRD for Email Notification Service
2. Run full lifecycle automation:
   - Planning (Opus): Feature breakdown
   - Orchestration (Sonnet): Atomic task decomposition
   - Execution (Haiku/Sonnet): Implement tasks
   - Debugging (Gemini): Fix failures
   - Resynthesis: Merge outputs
   - Visualization: Generate diagrams
3. Integrate with silent-drift validation layers
4. Verify zero context overflows
5. Validate documentation accuracy
6. Measure performance

**Success Criteria:**
- [ ] PRD → Production works end-to-end
- [ ] Zero context overflows occur
- [ ] Resynthesis merges without regression
- [ ] All tests pass
- [ ] Documentation is 100% accurate
- [ ] Dependency graphs auto-generate
- [ ] Self-correcting loop fixes failures

---

## Success Criteria

### Phase-Level Criteria

**Phase 0:**
- [ ] CLI framework works
- [ ] SSOT database initializes

**Phase 1:**
- [ ] TaskGraph extracted and enhanced
- [ ] Topological sort works
- [ ] Checkpoint/restore works

**Phase 2:**
- [ ] All 7 tables created
- [ ] Resynthesis engine works

**Phase 3:**
- [ ] Features decompose into atomic tasks
- [ ] Context packages never overflow

**Phase 4:**
- [ ] Agents can be assigned tasks
- [ ] Self-correcting loop works

**Phase 5:**
- [ ] Visualizations auto-generate

**Phase 6:**
- [ ] Full lifecycle POC works

### Overall Success Criteria

- ✅ Features decompose into atomic tasks automatically
- ✅ No context overflows occur during execution
- ✅ Resynthesis merges atomic outputs without regression
- ✅ Dependency graphs auto-generate at every state change
- ✅ Dual-view documentation maintains 100% accuracy
- ✅ Multi-tier agents execute tasks in parallel
- ✅ Full lifecycle (PRD → Production) executes autonomously
- ✅ Self-correcting loop fixes failures automatically

---

## Risk Mitigation

### Risk 1: Context Overflow

**Mitigation:**
- Atomic task decomposition ensures single-file tasks
- Context package builder validates size before execution
- Placeholder system allows incremental development

### Risk 2: Merge Conflicts

**Mitigation:**
- Resynthesis engine uses topological sort (dependency order)
- Placeholder detection prevents premature merges
- Validation runs after every merge

### Risk 3: Agent Failures

**Mitigation:**
- Self-correcting loop detects and fixes failures
- Root cause analyzer identifies issues
- Gemini (1M+ context) used for debugging

### Risk 4: Performance

**Mitigation:**
- Checkpoint/restore enables resumption after crashes
- Parallel execution of independent tasks
- Agent registry prevents over-allocation

### Risk 5: Documentation Drift

**Mitigation:**
- SSOT database is single source of truth
- Auto-generation triggers update visualizations on state changes
- Session logs provide audit trail

---

## Next Steps

### Immediate (This Week)

1. ✅ **Complete Phase 0 Bootstrap:**
   - [ ] Implement utility functions
   - [ ] Create CLI framework
   - [ ] Setup storage abstraction

2. ✅ **Begin Phase 1 Extraction:**
   - [ ] Extract TaskGraph from legacy_openspec
   - [ ] Port LangGraph checkpoint system
   - [ ] Port FormAgent DAG scheduler

3. ✅ **Study External Projects:**
   - [ ] Read Orchestral AI paper (hierarchical decomposition)
   - [ ] Study GigaSwarm WorkflowExecutionEngine
   - [ ] Review CrewAI role-based assignment

### Short-term (Next 2 Weeks)

1. ⬜ **Complete Phase 1:**
   - [ ] Enhanced orchestration working
   - [ ] All tests passing

2. ⬜ **Complete Phase 2:**
   - [ ] SSOT schema implemented
   - [ ] Resynthesis engine working

3. ⬜ **Begin Phase 3:**
   - [ ] Atomic decomposer implemented
   - [ ] Context package builder working

### Medium-term (Next Month)

1. ⬜ **Complete Phase 3-5:**
   - [ ] Atomic task engine working
   - [ ] Multi-tier agents implemented
   - [ ] Visualization engine working

2. ⬜ **Complete Phase 6:**
   - [ ] Full lifecycle POC validated
   - [ ] Integration with silent-drift complete

3. ⬜ **Document Upstream Contributions:**
   - [ ] Improvements to OpenSpec identified
   - [ ] Improvements to GigaSwarm identified
   - [ ] Contribution PRs prepared

---

## Context Management Strategy

### Overview

Goodvibes must handle long-running development sessions without context overflow. We integrate multiple Anthropic context management techniques:

### 1. Claude Agent SDK Integration

**Core Features** (from [Claude Agent SDK](https://www.anthropic.com/engineering/building-agents-with-the-claude-agent-sdk)):

- **Compact Feature**: Automatic summarization when context limit approaches
- **Context Editing**: Automatic removal of stale tool calls/results
- **Memory Tool**: File-based persistent storage across sessions

**Integration Points**:
```go
type ContextManager struct {
    ssot          *SSOT
    compactThreshold int     // Trigger at 80% context capacity
    memoryDir        string   // Persistent storage directory
}

func (cm *ContextManager) CheckCompaction(currentTokens, maxTokens int) bool {
    return currentTokens > (maxTokens * cm.compactThreshold / 100)
}

func (cm *ContextManager) CompactContext(sessionID string) error {
    // 1. Summarize completed tasks
    completed := cm.ssot.GetCompletedTasks(sessionID)
    summary := cm.summarizeTasks(completed)

    // 2. Clear stale tool results
    cm.ssot.ClearStaleToolResults(sessionID)

    // 3. Store detailed history in memory files
    cm.writeMemoryFile(sessionID, completed)

    // 4. Update context with compact summary
    return cm.ssot.UpdateContextSummary(sessionID, summary)
}
```

### 2. Prompt Caching Strategy

**Benefits** (from [Prompt Caching docs](https://www.anthropic.com/news/prompt-caching)):

- **90% cost reduction** for cached tokens
- **85% latency reduction** for long prompts
- **5-minute TTL** (default) or 1-hour cache (premium)

**Implementation Strategy**:

```go
type CacheStrategy struct {
    // Cache breakpoints at strategic locations
    breakpoints []CacheBreakpoint
}

type CacheBreakpoint struct {
    Location string // "system_prompt", "feature_spec", "conversation_history"
    Priority int    // Higher = more stable, cache first
}

// Cache structure for API calls
func (ac *AutocodeClient) BuildCachedPrompt(feature Feature) []Message {
    return []Message{
        // 1. System prompt (most stable, always cached)
        {Role: "system", Content: ac.systemPrompt, CacheControl: "ephemeral"},

        // 2. Feature specification (stable per feature)
        {Role: "user", Content: feature.PRD, CacheControl: "ephemeral"},

        // 3. Architecture context (stable per feature)
        {Role: "assistant", Content: feature.ArchitecturePlan},

        // 4. Conversation turns (incremental cache growth)
        // ... conversation messages without cache control

        // 5. Latest user message
        {Role: "user", Content: feature.CurrentTask},
    }
}
```

**Multi-Turn Conversation Optimization**:
- Turn 1: Cache system prompt + feature spec (~5K tokens)
- Turn 5: Cache grows to include architecture plan (~15K tokens)
- Turn 10: Cache includes completed task summaries (~20K tokens at 10% cost)

### 3. Atomic Task Decomposition (Context Overflow Prevention)

**Primary Strategy**: Break features into single-file tasks to prevent any single agent interaction from exceeding context limits.

```go
type AtomicTask struct {
    ID             string
    TargetFile     string      // Single file = bounded context
    ContextPackage *ContextPkg // Isolated, minimal context
    MaxTokens      int         // Enforcement: reject if context > limit
}

// Context package is strictly bounded
type ContextPkg struct {
    SystemPrompt   string   // ~2K tokens
    TaskGoal       string   // ~500 tokens
    FileContent    string   // ~5K tokens (single file)
    Dependencies   []string // ~1K tokens (interface contracts only)
    Examples       []string // ~2K tokens (max 3 examples)
    // Total: ~10.5K tokens << 200K limit
}

func (ate *AtomicTaskEngine) ValidateContextSize(task AtomicTask) error {
    estimatedTokens := ate.estimateTokens(task.ContextPackage)
    if estimatedTokens > task.MaxTokens {
        return fmt.Errorf("context too large: %d > %d tokens", estimatedTokens, task.MaxTokens)
    }
    return nil
}
```

### 4. Memory Tool Integration

**File-Based Persistent Storage** (across sessions):

```go
type MemoryStore struct {
    baseDir string // e.g., ".autocode/memory"
}

func (ms *MemoryStore) StoreFeatureContext(featureID string, data FeatureMemory) error {
    // Store completed task summaries
    path := filepath.Join(ms.baseDir, featureID, "completed_tasks.json")
    return ms.writeJSON(path, data.CompletedTasks)
}

func (ms *MemoryStore) RetrieveContext(featureID string) (FeatureMemory, error) {
    // Retrieve on session resume
    path := filepath.Join(ms.baseDir, featureID, "completed_tasks.json")
    return ms.readJSON(path)
}

// Example usage in resynthesis
func (re *ResynthesisEngine) ResumeFeature(featureID string) error {
    // 1. Load memory from persistent storage
    memory, err := re.memoryStore.RetrieveContext(featureID)
    if err != nil {
        return err
    }

    // 2. Restore SSOT state
    re.ssot.RestoreFeatureState(featureID, memory)

    // 3. Continue from last checkpoint
    return re.Synthesize(featureID)
}
```

### 5. Advanced Tool Use (Context-Free Tool Access)

**Integration Strategy** (from [Advanced Tool Use](https://www.anthropic.com/engineering/advanced-tool-use)):

- **Tool Search Tool**: Access validation tools without consuming context
- **Programmatic Tool Calling**: Read/modify files with thousands of lines without context overhead

```go
// Example: Validation tool registry doesn't consume context
type ValidationToolRegistry struct {
    tools map[string]ValidationTool // Thousands of tools registered
}

// Claude can search and use tools without loading all into context
func (vtr *ValidationToolRegistry) SearchTools(query string) []ValidationTool {
    // Return matching tools dynamically
    // Only selected tool descriptions enter context
    return vtr.fuzzySearch(query)
}
```

### 6. Context Window Expansion

**Leverage Extended Context** (from [Context Windows docs](https://platform.claude.com/docs/en/build-with-claude/context-windows)):

- **Planning Agent (Opus)**: Use 200K-400K context for full PRD + architecture review
- **Atomic Task Agent (Sonnet/Haiku)**: Use 10-20K context (single file + interfaces)
- **Debugging Agent (Gemini)**: Use 1M+ context for full codebase analysis

```go
type AgentTierConfig struct {
    Tier         AgentTier
    Model        Model
    ContextLimit int
}

var AgentConfigs = []AgentTierConfig{
    {Tier: Planning, Model: Opus, ContextLimit: 400_000},
    {Tier: Orchestration, Model: Sonnet, ContextLimit: 200_000},
    {Tier: Execution, Model: Haiku, ContextLimit: 200_000},
    {Tier: Debugging, Model: Gemini, ContextLimit: 1_000_000},
}
```

### Implementation Priority

**Phase 1 (MVP)**:
1. ✅ Atomic task decomposition (context overflow prevention)
2. ✅ Prompt caching for system prompts and feature specs
3. ✅ Memory tool for persistent storage

**Phase 2 (Optimization)**:
4. ⬜ Compact feature integration (automatic summarization)
5. ⬜ Context editing (stale tool result removal)
6. ⬜ Advanced tool use (Tool Search Tool)

**Phase 3 (Enterprise)**:
7. ⬜ 1-hour cache TTL (premium feature)
8. ⬜ Multi-session context sharing (team collaboration)

### Success Metrics

- **Context overflow rate**: <0.1% of tasks
- **Cache hit rate**: >90% for system prompts
- **Token cost reduction**: >80% via caching
- **Latency reduction**: >70% for cached prompts
- **Session resume success**: >99% of interrupted sessions

### References

- [Prompt Caching with Claude](https://www.anthropic.com/news/prompt-caching)
- [Claude Agent SDK](https://www.anthropic.com/engineering/building-agents-with-the-claude-agent-sdk)
- [Context Windows Documentation](https://platform.claude.com/docs/en/build-with-claude/context-windows)
- [Advanced Tool Use](https://www.anthropic.com/engineering/advanced-tool-use)
- [Managing Context on Claude Developer Platform](https://www.anthropic.com/news/context-management)

---

## Appendix: Related Documents

### Core Planning Documents
- [SYSTEM_SCHEMA_V2.md](architecture/SYSTEM_SCHEMA_V2.md) - Detailed architecture
- [SOURCE_CODE_MAPPING.md](SOURCE_CODE_MAPPING.md) - Component source mapping
- [OPEN_SOURCE_RESEARCH.md](OPEN_SOURCE_RESEARCH.md) - External project analysis
- [GIGASWARM_ANALYSIS.md](GIGASWARM_ANALYSIS.md) - GigaSwarm integration strategy
- [ANTHROPIC_CONTEXT_TOOLS.md](ANTHROPIC_CONTEXT_TOOLS.md) - Context management reference
- [KNOWN_ISSUES.md](KNOWN_ISSUES.md) - Active technical debt and hardening roadmap

### Implementation Guides
- [guides/00-PHASE-0-BOOTSTRAP.md](guides/00-PHASE-0-BOOTSTRAP.md) - Phase 0 guide
- [guides/01-extract-openspec-core.md](guides/01-extract-openspec-core.md) - Phase 1 guide
- [guides/02-build-ssot-schema.md](guides/02-build-ssot-schema.md) - Phase 2 guide

### Archived Guides (Superseded by V2)
- [archive/00-MASTER-PLAN.md.old](archive/00-MASTER-PLAN.md.old) - Original master plan
- [archive/03-wire-odd-odin.md.old](archive/03-wire-odd-odin.md.old) - Phase 3 guide (outdated)
- [archive/04-agent-task-generation.md.old](archive/04-agent-task-generation.md.old) - Phase 4 guide (outdated)
- [archive/05-proof-of-concept.md.old](archive/05-proof-of-concept.md.old) - Phase 6 guide (outdated)

**Note:** Guides for Phases 3-6 need creation based on V2 scope expansion.

---

**Status:** 🎯 **READY FOR IMPLEMENTATION**
**Next Action:** Begin Phase 0 Bootstrap
**Updated:** 2026-01-12
