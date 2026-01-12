# AutoCode-Real: Source Code Mapping & Integration Plan

**Created:** 2026-01-11
**Purpose:** Map available source code from legacy projects to autocode-real requirements
**Status:** Analysis Complete - Ready for Extraction

---

## Executive Summary

This document maps components from **legacy_openspec** and **GigaSwarm** to the requirements of **autocode-real**. Both codebases contain highly relevant, reusable components that can significantly accelerate implementation.

**Key Findings:**
1. ✅ **legacy_openspec** has the exact TaskGraph orchestration we need (Phase 1)
2. ✅ **GigaSwarm** has agent orchestration, task tracking, and workflow systems (Phase 3-4)
3. ❌ **openspec-improved** is empty (ignore)
4. ⚠️ Need to implement: SSOT database schema (Phase 2)

---

## Available Source Code Inventory

### 1. legacy_openspec (`/home/swarm/legacy_openspec/`)

**Language:** Go
**Status:** Production-quality, well-tested
**License:** [To be verified]

#### Key Components:

##### A. Orchestration Layer (`orchestration/taskgraph.go`)
**Relevance:** 🎯 **CRITICAL - Exact match for Phase 1**

```go
// Core structures:
- TaskGraph: DAG representation with topological sort
- Task: ID, Name, Description, Dependencies, Status, Complexity
- TaskStatus: NOT_STARTED, IN_PROGRESS, COMPLETED, BLOCKED
- Complexity: SIMPLE, MODERATE, COMPLEX, VERY_COMPLEX

// Key methods:
- NewTaskGraph() *TaskGraph
- AddTask(task *Task) error
- AddEdge(from, to string) error
- Sort() ([]string, error)  // Topological sort (Kahn's algorithm)
- Validate() error           // Cyclic dependency detection
```

**What we need to adapt:**
- Make artifact-agnostic (currently task-focused)
- Add registry/caching patterns
- Add decision engine hooks

**Extraction Strategy:**
1. Copy `orchestration/taskgraph.go` → `autocode-real/pkg/orchestration/graph.go`
2. Copy `orchestration/taskgraph_test.go` → `autocode-real/pkg/orchestration/graph_test.go`
3. Generalize Task → Artifact (add Type field)
4. Preserve all core logic (topological sort, validation)

##### B. CLI Framework (`cli/`)
**Relevance:** ⚠️ Partially relevant for Phase 0

```
cli/
├── main.go              - Cobra CLI setup
├── review.go            - Review command logic
└── slash_commands.go    - Command registry pattern
```

**What we can reuse:**
- Cobra framework setup
- Command registration pattern
- Flag handling patterns

**What we need to replace:**
- Review-specific logic → Generic SSOT operations
- Slash commands → SSOT query/task commands

##### C. Build Artifacts & Reports (`build_artifacts/`)
**Relevance:** 📚 Reference only

Contains completion reports, audit logs, and test results. Useful as reference for:
- Documentation structure
- Testing strategies
- Audit trail patterns

---

### 2. GigaSwarm (`/home/swarm/GigaSwarm/a_shiny_umbrella/`)

**Language:** Python
**Status:** Experimental/POC quality
**Architecture:** Microservices-based agent orchestration

#### Key Components:

##### A. Task Tracking System (`task_tracking_system.py`)
**Relevance:** 🎯 **HIGH - Inspiration for Phase 2-3**

```python
# Features:
- log_completed_task(task_id, task_title, agent)
- mark_task_complete_in_file(task_title, file_path)
- complete_task(task_id, task_title, agent)

# Data storage:
- UNIFIED_BACKLOG.md        (Markdown-based task list)
- progress_tracker.md       (Progress tracking)
- tasks_completed_session_log.md  (Audit trail)
```

**Key Insight:** Uses markdown files as lightweight database. We need SQL for autocode-real, but the **pattern** is valuable:
- Unified backlog concept
- Session logging for audit trails
- Agent attribution

##### B. Agent Automation Orchestrator (`agent_automation_orchestrator.py`)
**Relevance:** 🎯 **HIGH - Blueprint for Phase 4**

```python
# Self-correcting automation loop:
1. AgentMonitor: Task execution monitoring
2. RootCauseAnalyzer: Failure analysis
3. BacklogIntegrator: Corrective task generation
4. ReviewWorkflow: Human-in-the-loop review
```

**Architecture Pattern:**
```
Monitor → Analyze → Generate Tasks → Review → Execute
   ↓                                            ↑
   └────────────────── Feedback Loop ──────────┘
```

**What we can adapt:**
- Self-correcting feedback loop concept
- Root cause analysis hooks
- Review workflow integration
- Agent monitoring patterns

##### C. Temporal Orchestrator (`giga_swarm_phase4/temporal_orchestrator/`)
**Relevance:** 🎯 **CRITICAL - Advanced workflow patterns**

```python
# Core models:
- WorkflowDefinition: Complete workflow spec
- WorkflowStep: Individual step with action/retry/error handling
- StepExecution: Execution result tracking
- WorkflowSettings: Concurrency, timeouts, checkpointing

# Features:
- workflow_definitions.py: Data models + repository
- execution_engine.py: Step executor
- state_management.py: Workflow state tracking
- triggers.py: Event-based workflow triggering
```

**Key Patterns to Extract:**
1. **Checkpointing:** `enable_checkpointing`, `checkpoint_interval_steps`
2. **Retry Logic:** `retry_policy`, `max_retries`
3. **Error Handling:** `error_handler` step references
4. **Concurrency Control:** `max_concurrent_steps`
5. **Status Tracking:** PENDING → RUNNING → SUCCEEDED/FAILED

**Translation Strategy (Python → Go):**
- WorkflowDefinition → `pkg/orchestration/workflow.go`
- WorkflowStep → Embedded in Task structure
- StepExecution → `pkg/ssot/execution_log.go`
- State management → PostgreSQL schema

##### D. Agent Registry (`giga_swarm_phase4/agent_registry/`)
**Relevance:** 🎯 **HIGH - Agent management for Phase 4**

```
agent_registry/
├── __init__.py
└── service.py      - Agent registration, capability tracking
```

**Concepts to Port:**
- Agent capability tracking
- Agent availability status
- Task-to-agent matching logic

##### E. Event Bus & Health Monitor
**Relevance:** ⚠️ Nice-to-have (Phase 5+)

```
event_bus/          - Event-driven architecture
health_monitor/     - System health tracking
monitoring/         - Metrics and observability
result_aggregator/  - Result collection
```

These are advanced features for later phases.

---

## Component Mapping to AutoCode-Real Phases

### Phase 0: Bootstrap (Prerequisites)

**From legacy_openspec:**
- ✅ CLI framework patterns (`cli/main.go`)
- ✅ Test setup patterns (`*_test.go` files)

**From GigaSwarm:**
- ⚠️ None directly (Python vs Go)

**Still Need to Implement:**
- `pkg/ssot/id.go` - ID generation utilities
- `internal/testutil/db.go` - Test database helpers
- Storage abstraction layer

---

### Phase 1: Extract OpenSpec Orchestration Core

**Primary Source:** `legacy_openspec/orchestration/taskgraph.go`

**Extraction Plan:**

```bash
# 1. Copy core files
cp /home/swarm/legacy_openspec/orchestration/taskgraph.go \
   autocode-real/pkg/orchestration/graph.go

cp /home/swarm/legacy_openspec/orchestration/taskgraph_test.go \
   autocode-real/pkg/orchestration/graph_test.go

# 2. Generalize Task struct
# Before (legacy_openspec):
type Task struct {
    ID           string
    Name         string
    Description  string
    Dependencies []string
}

# After (autocode-real):
type Artifact struct {
    ID           string
    Type         ArtifactType  // NEW: file, spec, test, doc, metadata
    Name         string
    Description  string
    Dependencies []string
    Path         string        // NEW: File system path
    ContentHash  string        // NEW: Content-addressable storage
}

# 3. Preserve all orchestration logic
# - Topological sort (Kahn's algorithm)
# - Cyclic dependency detection
# - In-degree tracking
# - Edge validation
```

**Tests to Preserve:**
- ✅ TestAddTask
- ✅ TestAddEdge
- ✅ TestTopologicalSort
- ✅ TestCyclicDependencyDetection
- ✅ TestComplexGraph

**Success Criteria:**
- [ ] All existing tests pass with Artifact instead of Task
- [ ] Can add artifacts of any type
- [ ] Topological sort works identically
- [ ] No cyclic dependency regressions

---

### Phase 2: Build SSOT Schema

**Primary Source:** Design from scratch (no direct code)

**Inspiration from GigaSwarm:**
- Task tracking patterns (`task_tracking_system.py`)
- Execution logging (`tasks_completed_session_log.md`)
- Backlog management (`UNIFIED_BACKLOG.md`)

**Schema Design:**

```sql
-- Artifacts table (core SSOT)
CREATE TABLE artifacts (
    id TEXT PRIMARY KEY,
    type TEXT NOT NULL,              -- file, spec, test, doc, metadata
    name TEXT NOT NULL,
    description TEXT,
    path TEXT,
    content_hash TEXT,
    status TEXT NOT NULL,            -- planned, in_progress, completed, validated
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Relationships (directed graph edges)
CREATE TABLE relationships (
    from_artifact_id TEXT NOT NULL,
    to_artifact_id TEXT NOT NULL,
    relationship_type TEXT NOT NULL,  -- depends_on, references, impacts
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (from_artifact_id, to_artifact_id, relationship_type)
);

-- Validations (audit trail)
CREATE TABLE validations (
    id TEXT PRIMARY KEY,
    artifact_id TEXT NOT NULL,
    validator_type TEXT NOT NULL,     -- type, integration, compliance
    status TEXT NOT NULL,             -- passed, failed, skipped
    result TEXT,                      -- JSON result data
    executed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Agent tasks (generated from SSOT)
CREATE TABLE agent_tasks (
    id TEXT PRIMARY KEY,
    artifact_id TEXT NOT NULL,
    goal TEXT NOT NULL,
    context TEXT,                     -- JSON context package
    status TEXT NOT NULL,             -- pending, in_progress, completed, failed
    agent_id TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP
);
```

**Implementation Files:**
- `pkg/ssot/artifact.go` - Artifact CRUD
- `pkg/ssot/relationship.go` - Relationship CRUD
- `pkg/ssot/validation.go` - Validation CRUD
- `pkg/ssot/task.go` - Task CRUD
- `pkg/ssot/query.go` - Graph traversal queries

---

### Phase 3: Wire ODD/ODIN Validation

**Primary Source:** Design from scratch + GigaSwarm patterns

**Inspiration from GigaSwarm:**
- Root cause analysis (`agent_root_cause.py`)
- Backlog integration (`agent_backlog_integration.py`)
- Review workflow (`agent_review_workflow.py`)

**Validation Hook Pattern (from GigaSwarm):**

```python
# GigaSwarm pattern:
def monitor_task(task_id, agent_id, func, *args):
    try:
        result = func(*args)
        log_success(task_id, result)
    except Exception as e:
        log_failure(task_id, str(e))
        analyze_root_cause(task_id, e)
        add_corrective_task(task_id, e)
```

**Port to Go for autocode-real:**

```go
// pkg/validation/hook.go
type ValidationHook interface {
    OnValidationComplete(artifactID string, result ValidationResult) error
}

type SSOTHook struct {
    db *ssot.SSOT
}

func (h *SSOTHook) OnValidationComplete(artifactID string, result ValidationResult) error {
    // 1. Log validation result to SSOT
    err := h.db.RecordValidation(artifactID, result)

    // 2. Update artifact state if validation passed
    if result.Status == "passed" {
        err = h.db.UpdateArtifactState(artifactID, "validated")
    }

    // 3. Generate corrective task if validation failed
    if result.Status == "failed" {
        task := generateCorrectiveTask(artifactID, result.Error)
        err = h.db.CreateTask(task)
    }

    return err
}
```

**Integration Points:**
- ODD Lean 4 proofs → `ValidationHook`
- Quint specs → `ValidationHook`
- Design-by-contract → `ValidationHook`
- Property tests → `ValidationHook`

---

### Phase 4: Agent Task Auto-Generation

**Primary Source:** GigaSwarm temporal orchestrator + custom design

**Architecture Pattern (from GigaSwarm):**

```python
# GigaSwarm workflow pattern:
WorkflowDefinition(
    steps=[
        WorkflowStep(
            name="Query SSOT",
            action={"query": "SELECT * FROM artifacts WHERE status = 'in_progress'"}
        ),
        WorkflowStep(
            name="Build Context",
            action={"dependencies": "fetch_related_artifacts"}
        ),
        WorkflowStep(
            name="Generate Task",
            action={"template": "task_template.json"}
        )
    ]
)
```

**Port to autocode-real:**

```go
// pkg/taskgen/generator.go
type TaskGenerator struct {
    ssot *ssot.SSOT
}

func (tg *TaskGenerator) GenerateTask(goal string) (*Task, error) {
    // 1. Query SSOT for relevant artifacts
    artifacts, err := tg.ssot.QueryArtifacts(goal)

    // 2. Build minimal context package
    context := tg.buildContext(artifacts)

    // 3. Generate acceptance criteria from validations
    criteria := tg.generateCriteria(artifacts)

    // 4. Create task with execution hooks
    task := &Task{
        ID:                 generateID("task"),
        Goal:               goal,
        Context:            context,
        AcceptanceCriteria: criteria,
    }

    return task, nil
}

func (tg *TaskGenerator) buildContext(artifacts []*Artifact) *Context {
    // Minimal context: only related files, dependencies, validation errors
    return &Context{
        RelatedFiles:     extractPaths(artifacts),
        Dependencies:     extractDependencies(artifacts),
        ValidationErrors: extractErrors(artifacts),
    }
}
```

**Context Isolation (inspired by GigaSwarm agent registry):**
- Agent receives ONLY files related to task
- No full codebase dump
- Explicit dependency tree
- Clear acceptance criteria

---

### Phase 5: Proof of Concept

**Test Case:** Email Notification Service (from Phase 5 guide)

**GigaSwarm Self-Correcting Loop Applied:**

```
1. Generate task: "Implement email notification service"
   ↓
2. SSOT provides context:
   - Related files: []
   - Dependencies: [smtp-lib, template-engine]
   - Validation: [Must pass email delivery test]
   ↓
3. Agent executes task
   ↓
4. Validation runs → Result logged to SSOT
   ↓
5. If failed:
   - Root cause analysis (GigaSwarm pattern)
   - Generate corrective task
   - Add to SSOT
   - Trigger review workflow
```

---

## Extraction Priority Matrix

| Component | Source | Priority | Effort | Blocker For |
|-----------|--------|----------|--------|-------------|
| TaskGraph | legacy_openspec | **P0** | 2-4h | Phase 1 |
| CLI Framework | legacy_openspec | **P0** | 1-2h | Phase 0 |
| SSOT Schema | Custom | **P0** | 4-6h | Phase 2 |
| Validation Hooks | Custom + GigaSwarm | **P1** | 3-5h | Phase 3 |
| Task Generator | GigaSwarm + Custom | **P1** | 4-8h | Phase 4 |
| Workflow Engine | GigaSwarm | **P2** | 8-12h | Phase 5+ |
| Agent Registry | GigaSwarm | **P2** | 3-5h | Phase 5+ |
| Event Bus | GigaSwarm | **P3** | 6-10h | Phase 6+ |

---

## Recommended Extraction Order

### Week 1: Foundation (Phase 0-1)

**Day 1-2: Bootstrap**
1. ✅ Copy CLI framework from legacy_openspec
2. ✅ Implement utility functions (ID generation, test helpers)
3. ✅ Setup Go module structure

**Day 3-4: Orchestration**
1. ✅ Copy TaskGraph from legacy_openspec
2. ✅ Generalize Task → Artifact
3. ✅ Run all existing tests
4. ✅ Verify topological sort works

**Day 5: Validation**
1. ✅ Integration tests pass
2. ✅ Phase 1 success criteria met
3. ✅ Document extraction process

### Week 2: SSOT + Validation (Phase 2-3)

**Day 6-8: Database**
1. ⬜ Implement SSOT schema (SQLite)
2. ⬜ Implement CRUD operations
3. ⬜ Graph traversal queries
4. ⬜ Test with POC data

**Day 9-10: Validation Hooks**
1. ⬜ Design ValidationHook interface
2. ⬜ Implement SSOTHook
3. ⬜ Wire existing validators (from silent-drift)
4. ⬜ Test validation auto-logging

### Week 3: Task Generation (Phase 4)

**Day 11-13: Context Builder**
1. ⬜ Query engine for SSOT
2. ⬜ Context package builder
3. ⬜ Acceptance criteria generator

**Day 14-15: Task Generator**
1. ⬜ Implement TaskGenerator
2. ⬜ Test with POC feature
3. ⬜ Verify minimal context isolation

### Week 4: Proof of Concept (Phase 5)

**Day 16-19: Full Loop**
1. ⬜ Implement email notification service via auto-generated task
2. ⬜ Verify SSOT updates automatically
3. ⬜ Test self-correcting loop (failure → corrective task)
4. ⬜ Validate roadmap accuracy

**Day 20: Documentation + Upstream Contribution**
1. ⬜ Document all extracted components
2. ⬜ Identify improvements made to OpenSpec patterns
3. ⬜ Prepare upstream contribution PR (if applicable)

---

## Upstream Contribution Strategy

### To Original OpenSpec (if found)

**Improvements to Contribute Back:**
1. ✅ Generalized TaskGraph (artifact-agnostic)
2. ✅ Content-addressable storage integration
3. ✅ Validation hook system
4. ✅ Agent task generation patterns

### To GigaSwarm (if desired)

**Improvements to Contribute Back:**
1. ✅ Go implementation of temporal orchestrator
2. ✅ SSOT-based workflow system
3. ✅ Formalized validation hook architecture

---

## Next Steps

1. **Immediate:**
   - [ ] Verify legacy_openspec license permits extraction
   - [ ] Copy TaskGraph to autocode-real
   - [ ] Run Phase 1 implementation

2. **Short-term:**
   - [ ] Design SSOT schema
   - [ ] Implement core CRUD operations
   - [ ] Wire validation hooks

3. **Medium-term:**
   - [ ] Extract GigaSwarm workflow patterns
   - [ ] Implement task generator
   - [ ] Run proof of concept

4. **Long-term:**
   - [ ] Identify upstream contributions
   - [ ] Publish autocode-real as standalone project
   - [ ] Integrate with silent-drift validation

---

**Status:** Analysis Complete - Ready for Phase 1 Implementation
**Updated:** 2026-01-11
