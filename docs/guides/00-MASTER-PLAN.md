# AutoCode-Real: Master Implementation Plan

**Created:** 2026-01-11  
**Goal:** Build a unified Single Source of Truth (SSOT) system that integrates OpenSpec orchestration, ODD/ODIN validation, and agent task generation

## Vision

A development framework where:
- Documentation IS the database
- Roadmaps are always accurate (auto-synced with reality)
- AI agents receive perfect-sized context for each task
- Validations auto-log when they pass
- Progress is tracked without manual updates
- Tasks can be auto-generated from the database

## Architecture Overview

```
┌─────────────────────────────────────────────────────────────┐
│                  Layer 3: Agent Task Generator              │
│  (Queries SSOT → Generates agent tasks with exact context)  │
└────────────────────────┬────────────────────────────────────┘
                         │
┌────────────────────────▼────────────────────────────────────┐
│        Layer 2: OpenSpec-Inspired Orchestration Engine      │
│  (TaskGraph, Decision Engine, Caching, Registry - Generic)  │
└────────────────────────┬────────────────────────────────────┘
                         │
┌────────────────────────▼────────────────────────────────────┐
│              Layer 1: Universal Graph Database              │
│  (Artifacts, Relationships, State, Validations, Provenance) │
└─────────────────────────────────────────────────────────────┘
```

## Core Components

### 1. Universal Graph Database (SSOT)
- **Purpose:** Single source of truth for ALL development artifacts
- **Technology:** SQLite for simplicity, PostgreSQL for production scale
- **Entities:** Requirements, Features, Code, Tests, Docs, Validations
- **Relationships:** implements, depends_on, validates, documents
- **State Tracking:** planned → in_progress → completed → validated

### 2. Generalized Orchestration Engine
- **Source:** Adapted from `legacy_openspec/orchestration/taskgraph.go`
- **Purpose:** Order and execute tasks based on dependency graph
- **Key Feature:** Artifact-agnostic (works with any entity type)

### 3. Agent Task Generator
- **Purpose:** Auto-generate AI agent tasks from SSOT
- **Input:** Artifact ID + state query
- **Output:** Task with minimal context, clear acceptance criteria, validation hooks

### 4. ODD/ODIN Integration
- **Purpose:** Validation results auto-log to SSOT
- **Benefit:** No manual status updates required

## Implementation Phases

### Phase 1: Extract OpenSpec Orchestration Core
**File:** `01-extract-openspec-core.md`
- Extract and generalize taskgraph from OpenSpec
- Make it work with generic artifact types
- Preserve registry and caching patterns

### Phase 2: Build SSOT Schema
**File:** `02-build-ssot-schema.md`
- Design database schema (artifacts, relationships, validations, tasks)
- Implement basic CRUD operations
- Add query helpers for graph traversal

### Phase 3: Wire ODD/ODIN Into SSOT
**File:** `03-wire-odd-odin.md`
- Create validation logging interface
- Auto-update artifact states on validation pass
- Hook existing validators into SSOT

### Phase 4: Agent Task Auto-Generation
**File:** `04-agent-task-generation.md`
- Build context package builder
- Implement task generator
- Add validation hooks for agent completion

### Phase 5: Proof of Concept
**File:** `05-proof-of-concept.md`
- Pick ONE feature (Email Notification Service from AGENTS.md)
- Model it completely in SSOT
- Generate agent task and execute
- Prove the full loop works

## Success Criteria

✅ Database schema supports all artifact types  
✅ OpenSpec orchestration works with new artifacts  
✅ Validations auto-log without manual steps  
✅ Agent tasks can be generated from SSOT  
✅ One complete feature built using this system  
✅ Roadmap accuracy maintained automatically  

## Key Design Principles

1. **Incremental:** Build and validate each phase before proceeding
2. **Minimal:** Start with simplest possible implementation
3. **Flexible:** JSON specs allow schema evolution
4. **Traceable:** Full provenance of every change
5. **Deterministic:** Same state → same output every time

## Risk Mitigation

- **Over-engineering:** Start minimal, expand only when proven
- **Schema rigidity:** Use JSON for flexibility
- **Performance:** Index graph queries aggressively
- **Adoption:** Ensure agents can parse SSOT context

## Next Steps

1. Read `01-extract-openspec-core.md`
2. Implement Phase 1
3. Validate Phase 1 works
4. Proceed to Phase 2

## File Structure

```
autocode-real/
├── 00-MASTER-PLAN.md          (this file)
├── 01-extract-openspec-core.md (Phase 1 implementation)
├── 02-build-ssot-schema.md     (Phase 2 implementation)
├── 03-wire-odd-odin.md         (Phase 3 implementation)
├── 04-agent-task-generation.md (Phase 4 implementation)
└── 05-proof-of-concept.md      (POC guide)
```

## Integration with Existing Systems

### Example Usage: API Observability Platform
- Use SSOT to track agent development specifications
- Wire validations into compliance checks
- Generate agent implementation tasks

### OpenSpec (legacy_openspec/)
- Extract orchestration patterns
- Preserve decision engine logic
- Adapt for generic artifacts

### ODD/ODIN
- Hook validation results into SSOT
- Auto-update artifact states
- Track validation history

---

**Status:** Planning Complete - Bootstrap Phase Required
**Next Action:** Complete `00-CORRECTIONS-AND-PREREQUISITES.md` Phase 0 before starting Phase 1

## CRITICAL: Read This First

**⚠️ IMPLEMENTATION NOT STARTED ⚠️**

This master plan and all phase guides (01-05) are **architecturally sound planning documents**. However, **zero production code exists**. Before starting Phase 1, you MUST complete Phase 0 (Bootstrapping) as defined in `00-CORRECTIONS-AND-PREREQUISITES.md`.

**Blocking Issues:**
1. OpenSpec repository location unknown (cannot extract code)
2. Core utility functions undefined (`generateID()`, `setupTestDB()`)
3. CLI framework not implemented
4. Error handling strategy not defined
5. Storage abstraction layer missing

**Estimated Time to Phase 1 Readiness:** 2-3 days (Phase 0)
**Estimated Total Project Time:** 16-24 days (not 12-19 hours as originally estimated)
