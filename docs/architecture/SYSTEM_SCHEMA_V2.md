# Autocode-Real: System Schema V2 (Autonomous Development Engine)

**Created:** 2026-01-12
**Status:** 🚧 Architecture Design (Scope Expansion)
**Previous Version:** Single SSOT → Agent Task Generation
**Current Version:** Full Lifecycle Autonomous Development Engine

---

## Executive Summary

Autocode-Real V2 transforms from a documentation-as-database tool into a **comprehensive autonomous development engine** that handles the entire software lifecycle from PRD to production, with zero context overflow and 100% documentation accuracy.

### Key Innovations

1. **Atomic Task Decomposition:** Break any feature into single-file, context-safe tasks
2. **Multi-Tier Agent Orchestration:** Claude Opus (planning) → Sonnet (orchestration) → Haiku (execution) → Gemini (debugging)
3. **Dual-View Documentation:** Separate optimized outputs for humans and AI agents
4. **Resynthesis Protocol:** Merge atomic outputs back into master without regression
5. **Visual-First Design:** Auto-generate dependency graphs, dataflows, and architecture diagrams at every state change

---

## System Architecture (5-Layer Model)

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

---

## Layer 1: Foundation (Enhanced SSOT Schema)

### Database Schema (Extended from Phase 2)

```sql
-- Core Artifacts (unchanged from original design)
CREATE TABLE artifacts (
    id TEXT PRIMARY KEY,
    type TEXT NOT NULL,              -- file, spec, test, doc, metadata, visual
    name TEXT NOT NULL,
    path TEXT,
    content_hash TEXT,
    status TEXT NOT NULL,            -- planned → in_progress → completed → validated → synthesized
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- NEW: Atomic Tasks (single-file deliverables)
CREATE TABLE atomic_tasks (
    id TEXT PRIMARY KEY,
    feature_id TEXT NOT NULL,        -- Parent feature this task belongs to
    artifact_id TEXT,                -- Target artifact (single file)
    goal TEXT NOT NULL,
    context_package TEXT,            -- JSON: minimal context (no overflow)
    acceptance_criteria TEXT,        -- JSON: test requirements
    agent_tier TEXT NOT NULL,        -- planning, orchestration, execution, debugging
    model TEXT NOT NULL,             -- opus, sonnet, haiku, gemini
    status TEXT NOT NULL,            -- pending → assigned → executing → completed → validated
    dependencies TEXT,               -- JSON: array of task IDs that must complete first
    placeholders TEXT,               -- JSON: array of PENDING markers in output
    output_path TEXT,                -- Path to generated artifact
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP
);

-- NEW: Features (high-level work items from PRD)
CREATE TABLE features (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT,
    prd_section TEXT,                -- Link to original PRD section
    complexity TEXT,                 -- simple, moderate, complex, very_complex
    status TEXT NOT NULL,            -- planned → decomposed → in_progress → completed → synthesized
    atomic_task_count INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP
);

-- NEW: Resynthesis Log (merge tracking)
CREATE TABLE resynthesis_log (
    id TEXT PRIMARY KEY,
    feature_id TEXT NOT NULL,
    task_ids TEXT,                   -- JSON: array of atomic task IDs merged
    merge_strategy TEXT,             -- sequential, parallel, conditional
    conflicts TEXT,                  -- JSON: any merge conflicts detected
    status TEXT NOT NULL,            -- pending → in_progress → completed → verified
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP
);

-- NEW: Visualizations (auto-generated diagrams)
CREATE TABLE visualizations (
    id TEXT PRIMARY KEY,
    type TEXT NOT NULL,              -- dependency_graph, dataflow, architecture, entity_relation
    view_mode TEXT NOT NULL,         -- human, agent
    format TEXT NOT NULL,            -- nomnoml, mermaid, graphviz, json
    content TEXT NOT NULL,           -- Diagram source code
    artifact_ids TEXT,               -- JSON: array of artifact IDs represented
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- NEW: Context Packages (isolated contexts for agents)
CREATE TABLE context_packages (
    id TEXT PRIMARY KEY,
    task_id TEXT NOT NULL,
    artifact_ids TEXT,               -- JSON: array of artifact IDs in context
    size_bytes INT,                  -- Context size validation
    max_tokens INT,                  -- Token budget for model
    status TEXT NOT NULL,            -- valid, overflow_risk, overflow
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

---

## Layer 2: SSOT + Orchestration

### Task Graph (Enhanced from OpenSpec)

**Original OpenSpec TaskGraph:**
```go
type Task struct {
    ID           string
    Dependencies []string
}
```

**Enhanced for Autocode-Real V2:**
```go
type AtomicTask struct {
    ID           string
    FeatureID    string              // NEW: Parent feature
    ArtifactID   string              // NEW: Single-file target
    Goal         string
    Dependencies []string
    AgentTier    AgentTier           // NEW: planning, orchestration, execution, debugging
    Model        Model               // NEW: opus, sonnet, haiku, gemini
    ContextPkg   *ContextPackage     // NEW: Isolated context
    Placeholders []string            // NEW: PENDING markers in output
    Status       TaskStatus
}

type AgentTier int
const (
    TierPlanning AgentTier = iota
    TierOrchestration
    TierExecution
    TierDebugging
)

type Model int
const (
    ModelOpus Model = iota
    ModelSonnet
    ModelHaiku
    ModelGemini
)
```

### Resynthesis Engine

**Purpose:** Merge atomic task outputs back into master branch without breaking tests.

**Algorithm:**
```go
type ResynthesisEngine struct {
    ssot *SSOT
}

func (re *ResynthesisEngine) Synthesize(featureID string) error {
    // 1. Query all completed atomic tasks for feature
    tasks, err := re.ssot.GetCompletedTasks(featureID)

    // 2. Build dependency order (topological sort)
    sortedTasks := re.ssot.SortTasks(tasks)

    // 3. Merge outputs sequentially
    for _, task := range sortedTasks {
        // 3a. Load task output
        output := loadArtifact(task.OutputPath)

        // 3b. Detect placeholders (PENDING markers)
        placeholders := extractPlaceholders(output)
        if len(placeholders) > 0 {
            return fmt.Errorf("task %s has unresolved placeholders: %v", task.ID, placeholders)
        }

        // 3c. Merge into target file
        err := mergeIntoArtifact(task.ArtifactID, output)

        // 3d. Run validation
        result := re.runValidation(task.ArtifactID)
        if !result.Passed {
            return fmt.Errorf("validation failed after merging task %s", task.ID)
        }

        // 3e. Log merge
        re.ssot.LogResynthesis(featureID, task.ID, result)
    }

    // 4. Update feature status
    re.ssot.UpdateFeatureStatus(featureID, "synthesized")

    return nil
}
```

---

## Layer 3: Atomic Task Engine

### Core Principle: Context Overflow Prevention

**Problem:** AI agents fail when context exceeds token limits.

**Solution:** Decompose features into single-file atomic tasks with minimal context.

### Atomic Task Decomposer

```go
type AtomicDecomposer struct {
    ssot *SSOT
}

func (ad *AtomicDecomposer) Decompose(feature *Feature) ([]*AtomicTask, error) {
    // 1. Analyze feature complexity
    complexity := ad.analyzeComplexity(feature)

    // 2. Generate file-level task breakdown
    var tasks []*AtomicTask

    switch complexity {
    case ComplexitySimple:
        // Single file, single task
        tasks = append(tasks, ad.createTask(feature, "implement_all", nil))

    case ComplexityModerate:
        // 2-5 files, sequential tasks
        files := ad.identifyTargetFiles(feature)
        for i, file := range files {
            deps := []string{}
            if i > 0 {
                deps = append(deps, tasks[i-1].ID)
            }
            tasks = append(tasks, ad.createTask(feature, "implement_"+file, deps))
        }

    case ComplexityComplex:
        // 5-20 files, parallel + sequential tasks
        fileGroups := ad.groupFilesByDependency(feature)
        for _, group := range fileGroups {
            parallelTasks := []*AtomicTask{}
            for _, file := range group.Files {
                task := ad.createTask(feature, "implement_"+file, group.Dependencies)
                parallelTasks = append(parallelTasks, task)
            }
            tasks = append(tasks, parallelTasks...)
        }

    case ComplexityVeryComplex:
        // 20+ files, recursive decomposition
        subFeatures := ad.decomposeIntoSubFeatures(feature)
        for _, subFeature := range subFeatures {
            subTasks, err := ad.Decompose(subFeature)
            if err != nil {
                return nil, err
            }
            tasks = append(tasks, subTasks...)
        }
    }

    // 3. Validate context size for each task
    for _, task := range tasks {
        ctx := ad.buildContextPackage(task)
        if ctx.SizeBytes > getTokenLimit(task.Model) {
            return nil, fmt.Errorf("task %s exceeds token limit", task.ID)
        }
    }

    return tasks, nil
}

func (ad *AtomicDecomposer) buildContextPackage(task *AtomicTask) *ContextPackage {
    // Minimal context: only files directly related to this task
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

    return pkg
}
```

### Placeholder System

**Purpose:** Signal incomplete work without breaking builds.

**Syntax:**
```go
// AUTOCODE_PENDING: task-002 - Implement error handling
// Reason: Depends on task-001 (database schema) to complete first
func ProcessRequest(req Request) error {
    panic("AUTOCODE_PENDING: task-002")
}
```

**Placeholder Detection:**
```go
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

---

## Layer 4: Multi-Tier Agent Orchestration

### Agent Tier Assignment Strategy

```go
type AgentOrchestrator struct {
    ssot *SSOT
}

func (ao *AgentOrchestrator) AssignAgent(task *AtomicTask) (AgentTier, Model) {
    // Tier 1: Planning (Claude Opus)
    if task.Type == "feature_breakdown" || task.Type == "architecture_design" {
        return TierPlanning, ModelOpus
    }

    // Tier 2: Orchestration (Claude Sonnet)
    if task.Type == "task_decomposition" || task.Type == "dependency_analysis" {
        return TierOrchestration, ModelSonnet
    }

    // Tier 3: Execution (Claude Sonnet or Haiku)
    if task.Type == "implement_file" {
        if task.Complexity == ComplexitySimple {
            return TierExecution, ModelHaiku
        }
        return TierExecution, ModelSonnet
    }

    // Tier 4: Debugging (Gemini with 1M+ context)
    if task.Type == "debug_failure" || task.Type == "cross_reference_validation" {
        return TierDebugging, ModelGemini
    }

    return TierExecution, ModelSonnet // Default
}
```

### Agent Communication Protocol

**Bi-directional hooks between agents and SSOT:**

```go
type AgentHook interface {
    OnTaskStart(taskID string) error
    OnTaskProgress(taskID string, progress float64) error
    OnTaskComplete(taskID string, output *TaskOutput) error
    OnTaskFailed(taskID string, err error) error
}

type SSOTAgentHook struct {
    ssot *SSOT
}

func (h *SSOTAgentHook) OnTaskStart(taskID string) error {
    return h.ssot.UpdateTaskStatus(taskID, "executing")
}

func (h *SSOTAgentHook) OnTaskComplete(taskID string, output *TaskOutput) error {
    // 1. Store output artifact
    h.ssot.StoreArtifact(output.ArtifactID, output.Content)

    // 2. Update task status
    h.ssot.UpdateTaskStatus(taskID, "completed")

    // 3. Detect placeholders
    placeholders := extractPlaceholders(output.Content)
    if len(placeholders) > 0 {
        h.ssot.UpdateTaskPlaceholders(taskID, placeholders)
    }

    // 4. Trigger downstream tasks
    h.ssot.TriggerDependentTasks(taskID)

    return nil
}
```

---

## Layer 5: Visualization Engine

### Dual-View Documentation System

**Human-Optimized View:**
- Rich formatting (Markdown, HTML)
- Prose descriptions
- High-level abstractions
- Visual diagrams (SVG, PNG)

**AI-Optimized View:**
- Structured JSON
- No ambiguity (explicit types, IDs)
- Machine-readable relationships
- Flat hierarchies (no deep nesting)

### Visualization Generator

```go
type VisualizationEngine struct {
    ssot *SSOT
}

func (ve *VisualizationEngine) GenerateDependencyGraph(featureID string) (*Visualization, error) {
    // 1. Query tasks for feature
    tasks := ve.ssot.GetTasks(featureID)

    // 2. Generate human view (Nomnoml)
    humanView := ve.generateNomnoml(tasks)

    // 3. Generate AI view (JSON)
    aiView := ve.generateJSON(tasks)

    // 4. Store both views
    humanViz := &Visualization{
        Type:    "dependency_graph",
        ViewMode: "human",
        Format:  "nomnoml",
        Content: humanView,
    }
    ve.ssot.StoreVisualization(humanViz)

    aiViz := &Visualization{
        Type:    "dependency_graph",
        ViewMode: "agent",
        Format:  "json",
        Content: aiView,
    }
    ve.ssot.StoreVisualization(aiViz)

    return humanViz, nil
}

func (ve *VisualizationEngine) generateNomnoml(tasks []*AtomicTask) string {
    var nomnoml strings.Builder
    nomnoml.WriteString("[<frame>Feature Dependency Graph|\n")

    for _, task := range tasks {
        nomnoml.WriteString(fmt.Sprintf("  [%s]", task.ID))
        for _, dep := range task.Dependencies {
            nomnoml.WriteString(fmt.Sprintf("->[%s]\n", dep))
        }
    }

    nomnoml.WriteString("]\n")
    return nomnoml.String()
}

func (ve *VisualizationEngine) generateJSON(tasks []*AtomicTask) string {
    type Node struct {
        ID           string   `json:"id"`
        Dependencies []string `json:"dependencies"`
    }

    nodes := []Node{}
    for _, task := range tasks {
        nodes = append(nodes, Node{
            ID:           task.ID,
            Dependencies: task.Dependencies,
        })
    }

    json, _ := json.MarshalIndent(nodes, "", "  ")
    return string(json)
}
```

### Auto-Generation Triggers

**Every state change triggers visualization updates:**
- Task status change → Update dependency graph
- Feature completion → Generate architecture diagram
- Validation failure → Generate impact map

---

## Workflow: End-to-End Execution

### Example: Implement Email Notification Service

**Phase 1: Planning (Claude Opus)**

Input: PRD section for email notifications

```
Feature: Email Notification Service
- Send email on user registration
- Support HTML templates
- Queue for rate limiting
```

Output: High-level breakdown

```json
{
  "feature_id": "feat-001",
  "name": "Email Notification Service",
  "complexity": "moderate",
  "sub_features": [
    {
      "name": "Email Sender Core",
      "files": ["pkg/email/sender.go", "pkg/email/sender_test.go"]
    },
    {
      "name": "Template Engine",
      "files": ["pkg/email/template.go", "pkg/email/template_test.go"]
    },
    {
      "name": "Queue Integration",
      "files": ["pkg/email/queue.go", "pkg/email/queue_test.go"]
    }
  ]
}
```

**Phase 2: Orchestration (Claude Sonnet)**

Input: High-level breakdown

Output: Atomic tasks with dependencies

```json
{
  "tasks": [
    {
      "id": "task-001",
      "goal": "Implement email sender core (pkg/email/sender.go)",
      "dependencies": [],
      "agent_tier": "execution",
      "model": "sonnet",
      "context_package": {
        "files": ["pkg/config/smtp.go"]
      }
    },
    {
      "id": "task-002",
      "goal": "Write tests for email sender (pkg/email/sender_test.go)",
      "dependencies": ["task-001"],
      "agent_tier": "execution",
      "model": "haiku"
    },
    {
      "id": "task-003",
      "goal": "Implement template engine (pkg/email/template.go)",
      "dependencies": ["task-001"],
      "agent_tier": "execution",
      "model": "sonnet",
      "context_package": {
        "files": ["pkg/email/sender.go"]
      }
    }
  ]
}
```

**Phase 3: Execution (Haiku/Sonnet)**

- Task-001 assigned to Sonnet → Generates `sender.go`
- Task-002 assigned to Haiku → Generates `sender_test.go`
- Task-003 assigned to Sonnet → Generates `template.go` with PLACEHOLDER for Task-001

**Phase 4: Debugging (Gemini)**

If Task-002 tests fail:
- Gemini analyzes full project context (1M+ tokens)
- Identifies root cause: SMTP config missing
- Generates corrective task: "Add SMTP config validation"

**Phase 5: Resynthesis**

- Merge all completed tasks into `main` branch
- Run full test suite
- Generate dependency graph (human + AI views)
- Update documentation

---

## Integration with Existing Components

### From legacy_openspec
- ✅ TaskGraph → Enhanced with AgentTier, Model, ContextPackage
- ✅ Topological sort → Used in Resynthesis Engine
- ✅ Cyclic dependency detection → Prevents deadlocks

### From GigaSwarm
- ✅ Temporal orchestrator patterns → Multi-tier agent system
- ✅ Agent monitoring → Task progress tracking
- ✅ Root cause analysis → Debugging tier integration
- ✅ Workflow definitions → Feature breakdown templates

### New Components
- ❌ Atomic Task Decomposer → Phase 3 implementation
- ❌ Context Package Builder → Phase 3 implementation
- ❌ Resynthesis Engine → Phase 2 extension
- ❌ Visualization Engine → Phase 5 implementation
- ❌ Dual-View Generator → Phase 5 implementation

---

## Revised Phase Plan

### Phase 0: Bootstrap (1-2 days)
- Foundation utilities (unchanged)
- CLI framework (unchanged)

### Phase 1: Enhanced Orchestration (2-3 days)
- Extract TaskGraph from legacy_openspec
- Add AgentTier, Model, ContextPackage fields
- Implement multi-tier assignment logic

### Phase 2: Extended SSOT Schema (3-4 days)
- Original schema + atomic_tasks, features, resynthesis_log, visualizations, context_packages
- Implement Resynthesis Engine
- Add placeholder detection

### Phase 3: Atomic Task Engine (4-5 days)
- Implement AtomicDecomposer
- Build Context Package Builder
- Add context size validation
- Implement placeholder system

### Phase 4: Multi-Tier Agents (3-4 days)
- Agent tier assignment strategy
- Bi-directional hooks (Agent ↔ SSOT)
- Task progress tracking
- Debugging tier integration

### Phase 5: Visualization (3-4 days)
- Dependency graph generator
- Dual-view documentation system
- Auto-generation triggers
- Architecture diagram generation

### Phase 6: POC (3-5 days)
- Full lifecycle test: PRD → Email Notification Service
- Verify context overflow prevention
- Validate resynthesis protocol
- Document full workflow

---

## Success Criteria (Updated)

**Original Criteria:**
- ✅ Database schema supports all artifact types
- ✅ OpenSpec orchestration works with new artifacts
- ✅ Validations auto-log without manual steps
- ✅ Agent tasks can be generated from SSOT

**NEW Criteria:**
- ✅ Features decompose into atomic tasks automatically
- ✅ No context overflows occur during execution
- ✅ Resynthesis merges atomic outputs without regression
- ✅ Dependency graphs auto-generate at every state change
- ✅ Dual-view documentation maintains 100% accuracy
- ✅ Multi-tier agents execute tasks in parallel
- ✅ Full lifecycle (PRD → Production) executes autonomously

---

## Open Questions

1. **Context Size Limits:**
   - Opus: 200K tokens
   - Sonnet: 200K tokens
   - Haiku: 200K tokens
   - Gemini: 1M+ tokens
   - How to measure actual context size before sending?

2. **Merge Conflict Resolution:**
   - How to handle conflicts during resynthesis?
   - Human-in-the-loop or automated resolution?

3. **Visualization Formats:**
   - Nomnoml for human view?
   - JSON for AI view?
   - Support other formats (Mermaid, Graphviz)?

4. **Agent Communication:**
   - Real-time streaming or batch updates?
   - How to handle long-running tasks (>30 minutes)?

5. **Testing Strategy:**
   - How to test atomic tasks before resynthesis?
   - Isolated test environments or shared?

---

## Next Steps

1. **Immediate:**
   - [ ] Review and approve this schema
   - [ ] Update phase guides (01-05) to reflect new scope
   - [ ] Design atomic task decomposition algorithm in detail

2. **Short-term:**
   - [ ] Implement extended SSOT schema
   - [ ] Extract TaskGraph and enhance with new fields
   - [ ] Build POC of atomic task decomposer

3. **Medium-term:**
   - [ ] Implement resynthesis engine
   - [ ] Build visualization engine
   - [ ] Wire multi-tier agent orchestration

4. **Long-term:**
   - [ ] Full lifecycle POC (Email Notification Service)
   - [ ] Integrate with silent-drift validation layers
   - [ ] Document upstream contributions

---

**Status:** Architecture Design Complete - Awaiting Approval
**Next Action:** Review schema, approve, proceed with implementation
