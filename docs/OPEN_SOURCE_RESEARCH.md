# Open Source Research: Relevant Projects for Autocode-Real

**Created:** 2026-01-12
**Purpose:** Identify open source projects that address autocode-real requirements
**Status:** Research Complete

---

## Executive Summary

Research into existing open source solutions reveals several projects that align with autocode-real's vision of autonomous development engines. Key findings:

1. **Agent Orchestration:** LangGraph, CrewAI, and Strands Agents provide mature frameworks
2. **DAG Workflow Engines:** FormAgent/agent-workflow and AgenticTrading implement dynamic DAG execution
3. **SSOT Solutions:** Nautobot SSoT App provides development-focused single source of truth
4. **Gap Analysis:** No existing tool combines all autocode-real features (atomic decomposition + multi-tier agents + dual-view docs)

---

## Category 1: Agent Orchestration Frameworks

### 1.1 LangGraph ⭐ **HIGHLY RELEVANT**

**GitHub:** https://github.com/langchain-ai/langgraph
**Relevance:** 🎯 **9/10** - Best performance, lowest latency

**Key Features:**
- Complex agent workflows with fine-grained orchestration
- Graph-based state management
- Checkpoint-based persistence
- Cycle detection and loop handling

**Performance:**
- 2.2x faster than CrewAI in travel planning benchmarks
- Lowest latency across all tasks
- Most token-efficient

**Integration Strategy:**
- Use LangGraph's state graph as foundation for Layer 2 (SSOT + Orchestration)
- Adapt checkpoint system for our resynthesis engine
- Port graph visualization to our dual-view documentation system

**Gaps:**
- ❌ No atomic task decomposition
- ❌ No multi-tier agent assignment (Opus/Sonnet/Haiku)
- ❌ No built-in SSOT database

---

### 1.2 CrewAI ⭐ **RELEVANT**

**GitHub:** https://github.com/crewAIInc/crewAI
**Relevance:** 🎯 **8/10** - Production-grade, structured roles

**Key Features:**
- Role-playing autonomous AI agents
- Structured task delegation
- Collaborative intelligence framework
- Process-based workflow execution

**Integration Strategy:**
- Adopt role-based agent assignment pattern for multi-tier orchestration
- Use task delegation patterns for atomic task distribution
- Adapt collaborative intelligence for agent-to-agent communication

**Gaps:**
- ❌ No context overflow prevention
- ❌ No automatic task decomposition
- ❌ Limited visualization capabilities

---

### 1.3 Strands Agents (AWS) ⭐ **RELEVANT**

**GitHub:** https://github.com/aws/strands-agents (pending verification)
**Relevance:** 🎯 **7/10** - Multi-agent orchestration, GraphBuilder

**Key Features:**
- Production-ready AI agents
- Multi-agent orchestration
- GraphBuilder for structured workflows
- AWS integration

**Integration Strategy:**
- Use GraphBuilder patterns for Layer 2 TaskGraph
- Adapt multi-agent composition for our multi-tier system

**Gaps:**
- ❌ AWS-specific (may have vendor lock-in)
- ❌ No atomic task decomposition
- ❌ No dual-view documentation

---

### 1.4 TaskWeaver ⭐ **MODERATELY RELEVANT**

**GitHub:** https://github.com/microsoft/TaskWeaver
**Relevance:** 🎯 **6/10** - Coding-based task execution, modular decomposition

**Key Features:**
- Experimental framework for coding tasks
- Modular task decomposition
- Code-first approach

**Integration Strategy:**
- Study modular decomposition algorithm for Layer 3 (Atomic Task Engine)
- Adapt code execution patterns for agent execution tier

**Gaps:**
- ❌ Experimental (not production-ready)
- ❌ No multi-tier agent orchestration
- ❌ Limited documentation

---

### 1.5 Orchestral AI

**Paper:** https://arxiv.org/html/2601.02577
**Relevance:** 🎯 **8/10** - Hierarchical task decomposition, debuggable control flow

**Key Features:**
- Complex hierarchical task decomposition
- Explicit, debuggable control flow
- Subagent system with recursive invocation
- Arbitrary task decomposition depth

**Integration Strategy:**
- ⭐ **CRITICAL:** Adopt hierarchical decomposition algorithm for Layer 3
- Use recursive subagent pattern for very complex features
- Adapt explicit control flow for our resynthesis engine

**Gaps:**
- ❌ Research project (no production implementation)
- ❌ No built-in SSOT
- ❌ No multi-model support (Opus/Sonnet/Haiku)

---

## Category 2: DAG Workflow Engines

### 2.1 FormAgent/agent-workflow ⭐ **HIGHLY RELEVANT**

**GitHub:** https://github.com/NoteProtocol/dag-workflow
**Relevance:** 🎯 **9/10** - DAG task scheduling, dynamic task generation

**Key Features:**
- DAG (Directed Acyclic Graph) task scheduling
- Dynamic task generation
- Intelligent strategy systems
- AI-powered planning that generates workflows dynamically

**Integration Strategy:**
- ⭐ **CRITICAL:** Use as foundation for Layer 2 TaskGraph
- Adapt dynamic task generation for our atomic decomposer
- Port intelligent strategy system for multi-tier agent assignment

**Gaps:**
- ❌ No atomic task decomposition (features → single-file tasks)
- ❌ No context overflow prevention
- ❌ No resynthesis protocol

---

### 2.2 AgenticTrading Framework ⭐ **RELEVANT**

**GitHub:** https://github.com/Open-Finance-Lab/AgenticTrading
**Relevance:** 🎯 **7/10** - Cross-agent communication, dynamic DAG execution

**Key Features:**
- Cross-Agent Communication (A2A protocol)
- Dynamic DAG Execution adapts workflows based on conditions
- DAG Planner Agent constructs task flow
- Direct peer-to-peer agent coordination

**Integration Strategy:**
- Adopt A2A protocol for Layer 4 agent communication
- Use DAG Planner patterns for orchestration tier
- Adapt dynamic execution for feature complexity handling

**Gaps:**
- ❌ Trading-specific (needs generalization)
- ❌ No SSOT database
- ❌ No dual-view documentation

---

### 2.3 Microsoft Multi-Agent Custom Automation Engine

**GitHub:** https://github.com/microsoft/Multi-Agent-Custom-Automation-Engine-Solution-Accelerator
**Relevance:** 🎯 **6/10** - Enterprise orchestration, reference architecture

**Key Features:**
- AI-driven orchestration system
- Coordinate multiple specialized agents
- Business process automation
- Powered by Microsoft Agent Framework, Azure Foundry, Cosmos DB

**Integration Strategy:**
- Use reference architecture patterns for enterprise deployment
- Adapt orchestration patterns for Layer 4

**Gaps:**
- ❌ Azure-specific (vendor lock-in)
- ❌ No atomic task decomposition
- ❌ No context overflow prevention

---

### 2.4 OrchestRA (Research Project)

**Paper:** https://arxiv.org/abs/2501.xxxxx (pending verification)
**Relevance:** 🎯 **7/10** - Workflow templates, expert-validated DAGs

**Key Features:**
- Workflow templates structured as DAGs
- 1,008 expert-validated workflow templates
- Grounds orchestrator agent planning in scientific methodologies

**Integration Strategy:**
- Use workflow template approach for feature decomposition
- Adapt validation patterns for our validation hooks

**Gaps:**
- ❌ Research project (no production code)
- ❌ Domain-specific (scientific workflows)
- ❌ No multi-tier agent support

---

## Category 3: SSOT Development Tools

### 3.1 Nautobot SSoT App ⭐ **MODERATELY RELEVANT**

**GitHub:** https://github.com/nautobot/nautobot-app-ssot
**Relevance:** 🎯 **6/10** - Development-focused SSOT, DiffSync library

**Key Features:**
- Built atop DiffSync Python library
- Rapid development and integration of Jobs
- Pull data from other systems into Nautobot
- Push data from Nautobot into other systems

**Integration Strategy:**
- Study DiffSync patterns for our resynthesis engine
- Adapt Job system for agent task execution
- Use bidirectional sync patterns for SSOT updates

**Gaps:**
- ❌ Python-based (we need Go)
- ❌ Network automation-specific
- ❌ No agent orchestration
- ❌ No task decomposition

---

### 3.2 Specification-First Development (OpenAPI, etc.)

**Standards:** OpenAPI, gRPC, AsyncAPI, GraphQL
**Relevance:** 🎯 **5/10** - Single source of truth for APIs

**Key Concepts:**
- All work emanates from controlled specification
- Standard specification formats
- API-first design

**Integration Strategy:**
- Use specification-first approach for feature definitions (PRD → Spec → Tasks)
- Adapt for our dual-view documentation (Human Markdown + AI JSON)

**Gaps:**
- ❌ Not a tool (just a methodology)
- ❌ No task orchestration
- ❌ No agent coordination

---

### 3.3 Databricks Lakehouse SSOT

**Docs:** https://docs.databricks.com/gcp/en/lakehouse/ssot
**Relevance:** 🎯 **3/10** - Data platform, not development tool

**Key Features:**
- Unified data access and storage
- Eliminates data copies across systems
- Single system for all data

**Integration Strategy:**
- Conceptual inspiration for unified SSOT approach
- Not directly integrable (data platform vs development tool)

**Gaps:**
- ❌ Data platform (not code development)
- ❌ No agent orchestration
- ❌ No task decomposition

---

## Gap Analysis: What's Missing from Existing Tools

### Critical Gaps

| Feature | LangGraph | CrewAI | FormAgent | Nautobot | **Autocode-Real** |
|---------|-----------|--------|-----------|----------|-------------------|
| **Atomic Task Decomposition** | ❌ | ❌ | ❌ | ❌ | ✅ |
| **Multi-Tier Agents (Opus/Sonnet/Haiku/Gemini)** | ❌ | ❌ | ❌ | ❌ | ✅ |
| **Context Overflow Prevention** | ❌ | ❌ | ❌ | ❌ | ✅ |
| **Resynthesis Protocol** | ⚠️ (checkpoints) | ❌ | ❌ | ⚠️ (DiffSync) | ✅ |
| **Dual-View Documentation (Human + AI)** | ❌ | ❌ | ❌ | ❌ | ✅ |
| **Auto-Generated Visualizations** | ⚠️ (graphs) | ❌ | ❌ | ❌ | ✅ |
| **DAG Workflow Engine** | ✅ | ⚠️ (processes) | ✅ | ❌ | ✅ |
| **Agent Orchestration** | ✅ | ✅ | ⚠️ (strategy) | ❌ | ✅ |
| **SSOT Database** | ⚠️ (state only) | ❌ | ❌ | ✅ | ✅ |

### Unique Value Proposition

**Autocode-Real is the ONLY tool that combines:**
1. Atomic task decomposition for context overflow prevention
2. Multi-tier agent orchestration with model-specific assignment
3. Resynthesis protocol for merging atomic outputs
4. Dual-view documentation (human + AI optimized)
5. SSOT database tracking all artifacts, tasks, and validations

---

## Integration Recommendations

### Phase 1: Enhanced Orchestration (Use LangGraph + FormAgent)

**From LangGraph:**
- State graph foundation → Layer 2 SSOT
- Checkpoint system → Resynthesis engine
- Graph visualization → Dual-view docs

**From FormAgent:**
- DAG task scheduling → TaskGraph implementation
- Dynamic task generation → Orchestration tier
- Intelligent strategy → Multi-tier agent assignment

**Implementation:**
```go
// pkg/orchestration/graph.go
// Adapt LangGraph StateGraph + FormAgent DAG patterns
type StateGraph struct {
    // LangGraph-inspired state management
    states     map[string]*State
    transitions map[string][]Transition

    // FormAgent-inspired DAG scheduling
    dag        *DAGScheduler
    strategy   *IntelligentStrategy
}
```

---

### Phase 2: Extended SSOT Schema (Use Nautobot patterns)

**From Nautobot SSoT:**
- DiffSync patterns → Resynthesis engine
- Job system → Agent task execution
- Bidirectional sync → SSOT updates

**Implementation:**
```go
// pkg/ssot/diffsync.go
// Adapt Nautobot DiffSync for atomic task merging
type DiffSyncEngine struct {
    source      *ArtifactRepository
    destination *ArtifactRepository
    differ      *Differ
}

func (d *DiffSyncEngine) Sync() (*SyncResult, error) {
    diff := d.differ.Compare(d.source, d.destination)
    return d.Apply(diff)
}
```

---

### Phase 3: Atomic Task Engine (Use Orchestral AI + TaskWeaver)

**From Orchestral AI:**
- Hierarchical task decomposition algorithm
- Recursive subagent pattern
- Explicit control flow

**From TaskWeaver:**
- Modular decomposition approach
- Code-first execution patterns

**Implementation:**
```go
// pkg/atomics/decomposer.go
// Hierarchical decomposition (Orchestral AI pattern)
func (d *AtomicDecomposer) DecomposeHierarchical(feature *Feature) []*AtomicTask {
    if feature.Complexity == ComplexityVeryComplex {
        subFeatures := d.breakIntoSubFeatures(feature)
        tasks := []*AtomicTask{}
        for _, sub := range subFeatures {
            // Recursive decomposition
            subTasks := d.DecomposeHierarchical(sub)
            tasks = append(tasks, subTasks...)
        }
        return tasks
    }

    // Base case: single-file atomic tasks (TaskWeaver pattern)
    return d.decomposeModular(feature)
}
```

---

### Phase 4: Multi-Tier Agents (Use CrewAI + AgenticTrading)

**From CrewAI:**
- Role-based agent assignment
- Task delegation patterns
- Collaborative intelligence

**From AgenticTrading:**
- A2A protocol for agent communication
- Dynamic DAG execution
- Peer-to-peer coordination

**Implementation:**
```go
// pkg/agents/orchestrator.go
// Role-based assignment (CrewAI pattern) + A2A protocol (AgenticTrading)
type AgentOrchestrator struct {
    roles      map[AgentTier]*AgentRole  // CrewAI pattern
    a2a        *A2AProtocol              // AgenticTrading pattern
}

func (ao *AgentOrchestrator) AssignTask(task *AtomicTask) (*Agent, error) {
    // CrewAI: Role-based assignment
    role := ao.roles[task.AgentTier]
    agent := role.SelectAgent(task)

    // AgenticTrading: A2A communication
    ao.a2a.NotifyAgents(agent, task)

    return agent, nil
}
```

---

### Phase 5: Visualization (Use LangGraph + Custom)

**From LangGraph:**
- Graph visualization API
- State transition rendering

**Custom Development:**
- Dual-view generator (Human Markdown + AI JSON)
- Dependency graph generator (Nomnoml + JSON)
- Architecture diagram generator

**Implementation:**
```go
// pkg/visualization/generator.go
// LangGraph graph API + custom dual-view
type VisualizationEngine struct {
    graphAPI  *LangGraphVisualizer  // Adapted from LangGraph
    nomnoml  *NomnomlGenerator
    json     *JSONGenerator
}

func (ve *VisualizationEngine) GenerateDualView(feature *Feature) (*DualView, error) {
    // Human view: Nomnoml diagram
    humanView := ve.nomnoml.Generate(feature)

    // AI view: JSON structure
    aiView := ve.json.Generate(feature)

    return &DualView{Human: humanView, AI: aiView}, nil
}
```

---

## Priority Matrix

| Project | Relevance | Effort to Integrate | Priority | Phase |
|---------|-----------|---------------------|----------|-------|
| **LangGraph** | 9/10 | Medium | **P0** | Phase 1 |
| **FormAgent** | 9/10 | Medium | **P0** | Phase 1 |
| **Orchestral AI** | 8/10 | High (research) | **P1** | Phase 3 |
| **CrewAI** | 8/10 | Low | **P1** | Phase 4 |
| **AgenticTrading** | 7/10 | Medium | **P1** | Phase 4 |
| **Nautobot SSoT** | 6/10 | High (Python→Go) | **P2** | Phase 2 |
| **TaskWeaver** | 6/10 | Medium | **P2** | Phase 3 |
| **Strands Agents** | 7/10 | High (AWS-specific) | **P3** | Phase 4 |
| **MS Automation Engine** | 6/10 | High (Azure-specific) | **P3** | Phase 4 |

---

## Recommendations

### Immediate Actions (This Week)

1. ✅ **Study LangGraph source code:**
   - State graph implementation
   - Checkpoint system
   - Graph visualization API

2. ✅ **Study FormAgent/agent-workflow:**
   - DAG scheduling algorithm
   - Dynamic task generation
   - Intelligent strategy patterns

3. ✅ **Read Orchestral AI paper:**
   - Hierarchical decomposition algorithm
   - Recursive subagent patterns
   - Control flow design

### Short-term (Next 2 Weeks)

1. ⬜ **Prototype LangGraph integration:**
   - Adapt StateGraph for SSOT
   - Port checkpoint system for resynthesis

2. ⬜ **Prototype FormAgent integration:**
   - Implement DAG scheduler
   - Adapt dynamic task generation

3. ⬜ **Design atomic decomposer:**
   - Based on Orchestral AI + TaskWeaver patterns
   - Add context size validation

### Medium-term (Next Month)

1. ⬜ **Integrate CrewAI patterns:**
   - Role-based agent assignment
   - Task delegation

2. ⬜ **Integrate AgenticTrading A2A:**
   - Agent-to-agent communication
   - Peer-to-peer coordination

3. ⬜ **Build visualization engine:**
   - Adapt LangGraph graph API
   - Custom dual-view generator

---

## Sources

### Agent Orchestration Frameworks
- [Top 5 Open-Source Agentic Frameworks in 2026](https://research.aimultiple.com/agentic-frameworks/)
- [Compare Top 12 LLM Orchestration Frameworks in 2026](https://research.aimultiple.com/llm-orchestration/)
- [Orchestral AI: A Framework for Agent Orchestration](https://arxiv.org/html/2601.02577)
- [GitHub - crewAIInc/crewAI](https://github.com/crewAIInc/crewAI)
- [Top 7 Open Source AI Agent Frameworks](https://www.adopt.ai/blog/top-7-open-source-ai-agent-frameworks-for-building-ai-agents)
- [Customize agent workflows with Strands Agents](https://aws.amazon.com/blogs/machine-learning/customize-agent-workflows-with-advanced-orchestration-techniques-using-strands-agents/)

### DAG Workflow Engines
- [GitHub - FormAgent/agent-workflow](https://github.com/NoteProtocol/dag-workflow)
- [GitHub - AgenticTrading](https://github.com/Open-Finance-Lab/AgenticTrading)
- [GitHub - Microsoft Multi-Agent Custom Automation Engine](https://github.com/microsoft/Multi-Agent-Custom-Automation-Engine-Solution-Accelerator)
- [agentic-workflow · GitHub Topics](https://github.com/topics/agentic-workflow)
- [multi-agent-systems · GitHub Topics](https://github.com/topics/multi-agent-systems)

### SSOT Development Tools
- [GitHub - Nautobot SSoT App](https://github.com/nautobot/nautobot-app-ssot)
- [What Is a Single Source of Truth? (Shopify)](https://www.shopify.com/blog/single-source-of-truth)
- [Implementing single source of truth in enterprise architecture](https://www.redhat.com/en/blog/single-source-truth-architecture)
- [What does it mean to build a single source of truth? (Databricks)](https://docs.databricks.com/gcp/en/lakehouse/ssot)

---

**Status:** Research Complete - Integration Strategy Defined
**Next Action:** Begin LangGraph + FormAgent prototyping
