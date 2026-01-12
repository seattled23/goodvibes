# SSOT System: Documentation-as-Database for AI Agents

> **Status**: 🚧 Active Development (Phase 1: Foundation)  
> **License**: MIT  
> **Go Version**: 1.21+

## The Problem This Solves

**For humans**: Documentation gets out of sync with reality. Roadmaps lie. Task lists are stale.

**For AI agents**: Context windows overflow. Agents get contradictory information. Tasks are vague. Acceptance criteria don't match requirements.

**The root cause**: Documentation is treated as an artifact, not as truth.

## The Solution: Documentation-as-Database

This system makes **documentation the single source of truth** for:
- ✅ What exists (artifacts, code, tests, docs)
- ✅ What's valid (validation results, compliance status)
- ✅ What's related (dependencies, references, impacts)
- ✅ What's happening (task status, state transitions)
- ✅ What's next (auto-generated tasks with perfect context)

### Key Innovation: Auto-Generated Agent Tasks

Instead of writing tasks manually, **agents query the SSOT database** for:
- Minimal, perfect-sized context (only what's needed for one task)
- Auto-generated acceptance criteria (derived from validation requirements)
- Deterministic execution (results flow back to SSOT, updating truth)

**Result**: Documentation stays accurate without manual updates. Roadmaps reflect reality. Agents become deterministic.

---

## Architecture

Three-layer system inspired by [OpenSpec](https://github.com/[original-repo]) but generalized for universal use:

```
┌─────────────────────────────────────────────────────────────┐
│ Layer 3: Agent Task Generator                               │
│ ┌─────────────────┐  ┌──────────────┐  ┌────────────────┐ │
│ │ Task Query      │→ │ Context      │→ │ Execution      │ │
│ │ Engine          │  │ Builder      │  │ Logger         │ │
│ └─────────────────┘  └──────────────┘  └────────────────┘ │
└─────────────────────────────────────────────────────────────┘
                              ↓
┌─────────────────────────────────────────────────────────────┐
│ Layer 2: Orchestration (OpenSpec-Inspired)                  │
│ ┌─────────────┐  ┌──────────────┐  ┌──────────────────┐   │
│ │ TaskGraph   │→ │ Decision     │→ │ Registry/Cache   │   │
│ │ (topo sort) │  │ Engine       │  │ (content-hash)   │   │
│ └─────────────┘  └──────────────┘  └──────────────────┘   │
└─────────────────────────────────────────────────────────────┘
                              ↓
┌─────────────────────────────────────────────────────────────┐
│ Layer 1: Universal Graph Database (SQLite → PostgreSQL)     │
│ ┌──────────────┐  ┌──────────────┐  ┌──────────────────┐  │
│ │ Artifacts    │  │ Relationships│  │ Validations      │  │
│ │ (5 types)    │  │ (3 types)    │  │ (3 types)        │  │
│ └──────────────┘  └──────────────┘  └──────────────────┘  │
│ ┌──────────────┐  ┌──────────────┐                        │
│ │ Agent Tasks  │  │ State        │                        │
│ │ (generated)  │  │ Transitions  │                        │
│ └──────────────┘  └──────────────┘                        │
└─────────────────────────────────────────────────────────────┘
```

### Artifact Types (5)
- **Files**: Source code, configs, scripts
- **Specs**: OpenAPI, GraphQL, Protobuf
- **Tests**: Unit, integration, compliance
- **Docs**: Markdown, diagrams, runbooks
- **Metadata**: Dependencies, versions, provenance

### Relationship Types (3)
- **Dependencies**: X requires Y (code imports, test validates file)
- **References**: X mentions Y (docs reference code)
- **Impacts**: X affects Y (change to X invalidates Y)

### Validation Types (3)
- **Type Validators**: Syntax, schema, format
- **Integration Validators**: Cross-artifact consistency
- **Compliance Validators**: Business rules, security policies

---

## Quick Start

### Prerequisites
- Go 1.21+
- SQLite3 (development)
- PostgreSQL 14+ (production)

### Installation

```bash
# Clone repository
git clone https://github.com/seattled23/ssot-system.git
cd ssot-system

# Install dependencies
go mod download

# Build CLI
make build

# Run proof-of-concept
make poc
```

### Your First SSOT Session

```bash
# 1. Initialize database
./bin/ssot init

# 2. Register artifacts (example: Go project)
./bin/ssot register --type file --path "pkg/**/*.go"
./bin/ssot register --type test --path "*_test.go"
./bin/ssot register --type doc --path "README.md"

# 3. Auto-detect relationships
./bin/ssot discover-deps

# 4. Validate artifacts
./bin/ssot validate --type syntax
./bin/ssot validate --type integration

# 5. Generate agent task
./bin/ssot task generate --goal "Fix failing integration tests"

# Task output (example):
# {
#   "id": "task-001",
#   "goal": "Fix failing integration tests",
#   "context": {
#     "failed_test": "pkg/orchestration/task_test.go:45",
#     "validation_error": "TaskGraph.Sort() panic on cyclic dependency",
#     "related_files": ["pkg/orchestration/task.go", "pkg/orchestration/graph.go"]
#   },
#   "acceptance_criteria": [
#     "Test pkg/orchestration/task_test.go passes",
#     "Validation result recorded with status=passed"
#   ]
# }

# 6. Execute task (agent or human)
# ... implement fix ...

# 7. Log completion
./bin/ssot task complete --id task-001 --result success

# 8. Verify SSOT updated
./bin/ssot status
```

---

## Implementation Roadmap

**Phase 1**: Extract OpenSpec Core (orchestration layer) ✅ In Progress  
**Phase 2**: Build SSOT Schema (database layer)  
**Phase 3**: Wire Validation Adapters (integration layer)  
**Phase 4**: Agent Task Generation (AI agent interface)  
**Phase 5**: Proof of Concept (end-to-end validation)

See `/docs/` directory for detailed implementation guides:
- `00-MASTER-PLAN.md` - Overall architecture and vision
- `01-extract-openspec-core.md` - Phase 1 guide
- `02-build-ssot-schema.md` - Phase 2 guide
- `03-wire-odd-odin.md` - Phase 3 guide
- `04-agent-task-generation.md` - Phase 4 guide
- `05-proof-of-concept.md` - Phase 5 validation

---

## Attribution & Credits

### OpenSpec
This project is inspired by and builds upon concepts from the original **OpenSpec** project:
- Repository: [URL to be added]
- Original Authors: [To be credited]
- License: [Original license]

Key adaptations:
- **TaskGraph**: Generalized from API specs to universal artifacts
- **DecisionEngine**: Extended for SSOT state transitions
- **Registry/Cache**: Enhanced for content-addressable storage

Improvements made to OpenSpec concepts will be contributed back to the upstream project (see LICENSE for details).

### Origin Story
Some patterns originated in a private API observability project and have been generalized and extracted for universal use.

---

## Contributing

We welcome contributions! This is an open source project built by the community.

### How to Contribute
1. **Find OpenSpec repo**: Help us identify the original OpenSpec repository and authors
2. **Report Issues**: Found a bug? Open an issue with reproduction steps
3. **Suggest Features**: Have an idea? Start a discussion
4. **Submit PRs**: See `CONTRIBUTING.md` for guidelines
5. **Documentation**: Help improve guides and examples
6. **Attribution**: Know who contributed to OpenSpec? Let us know!

### Development Setup
```bash
# Fork and clone your fork
git clone https://github.com/YOUR_USERNAME/ssot-system.git

# Create feature branch
git checkout -b feature/my-improvement

# Install dependencies
go mod download

# Run tests
make test

# Submit PR
git push origin feature/my-improvement
```

---

## Project Status

**Current Phase**: Phase 0 - Bootstrap (Prerequisites)
**Implementation Status**: Not Started
**Code Coverage**: 0% (planning documents only)
**Production Ready**: No (pre-implementation)

**What Exists**:
- ✅ Comprehensive planning documents (Phases 1-5)
- ✅ Architecture design and success criteria
- ✅ Project structure (empty directories)
- ✅ Detailed implementation guides

**What's Needed Before Phase 1**:
- ❌ Locate OpenSpec repository OR implement orchestration from scratch
- ❌ Create utility functions (`generateID()`, `setupTestDB()`)
- ❌ Build CLI framework skeleton
- ❌ Define error handling strategy
- ❌ Implement storage abstraction layer

**Estimated Time to Implementation Start**: 2-3 days (Phase 0 bootstrap)
**Estimated Total Project Time**: 16-24 days

See [docs/guides/00-CORRECTIONS-AND-PREREQUISITES.md](docs/guides/00-CORRECTIONS-AND-PREREQUISITES.md) for detailed blockers and resolution steps.

---

## License

MIT License - see [LICENSE](LICENSE) file for full text and attribution details.

**TL;DR**: Use it, modify it, share it. Credit appreciated but not required. Contributions welcome!

---

## Vision

> "What if documentation was never stale? What if roadmaps always reflected reality? What if AI agents got exactly the context they needed, every time?"

This project explores that vision. If it works, we want everyone to benefit.

**Philosophy**: Documentation isn't an artifact. It's the truth. Everything else derives from it.

---

## Contact

- **Issues**: [GitHub Issues](https://github.com/seattled23/ssot-system/issues)
- **Discussions**: [GitHub Discussions](https://github.com/seattled23/ssot-system/discussions)
- **Author**: seattled23

---

**Built with** ❤️ **by the community, for the community.**
