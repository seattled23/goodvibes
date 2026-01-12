# Critical Corrections and Prerequisites

**Date:** 2026-01-11
**Status:** Planning Corrections Complete
**Severity:** BLOCKING - Must resolve before implementation

## Executive Summary

The planning documents (00-05) are **architecturally sound but implementation-incomplete**. This document identifies critical blockers and provides corrective guidance before Phase 1 can begin.

---

## CRITICAL BLOCKERS (Must Resolve First)

### 1. Missing OpenSpec Repository ⚠️ CRITICAL

**Problem:** All guides reference extracting code from `legacy_openspec/` but:
- Repository location is unknown
- Original authors are unidentified
- License terms are unclear
- No baseline code exists to extract

**Resolution Options:**

#### Option A: Locate Original OpenSpec (PREFERRED)
```bash
# Search strategies:
1. GitHub search: "openspec orchestration taskgraph"
2. Check internal repos/archives
3. Contact community members
4. Search commit history for references
```

#### Option B: Implement from Scratch (FALLBACK)
If OpenSpec cannot be found within 48 hours, implement orchestration layer from first principles using the architectural patterns described in Phase 1 guide. **Estimated effort: +2-3 days**.

**Impact:** Phase 1 cannot start without this resolved.

---

### 2. Undefined Core Functions

The following functions are called throughout code examples but never defined:

| Function | Used In | Purpose | Resolution |
|----------|---------|---------|------------|
| `generateID()` | All phases | Generate unique IDs | Implement as `uuid.New().String()` or semantic IDs |
| `setupTestDB()` | Test examples | Create test database | Implement in `internal/testutil/db.go` |
| `UpdateArtifactStateInTx()` | Phase 2, 3 | Transaction-aware state update | Add to `pkg/ssot/artifact.go` |

**Resolution:** Create these functions BEFORE Phase 1:

```go
// pkg/ssot/id.go
package ssot

import "github.com/google/uuid"

func GenerateID(prefix string) string {
    return prefix + "-" + uuid.New().String()[:8]
}

// internal/testutil/db.go
package testutil

import (
    "testing"
    "github.com/seattled23/autocode-real/pkg/ssot"
)

func SetupTestDB(t *testing.T) *ssot.SSOT {
    t.Helper()
    db, err := ssot.New(":memory:")
    if err != nil {
        t.Fatalf("failed to create test DB: %v", err)
    }
    t.Cleanup(func() { db.Close() })
    return db
}
```

---

### 3. Module Path Mismatch

**Problem:**
- `go.mod` declares: `github.com/seattled23/ssot-system`
- Working directory: `/home/swarm/autocode-real/`
- CLAUDE.md references: `github.com/seattled23/autocode-real`

**Resolution:**

```bash
# Option A: Align to parent project (RECOMMENDED)
cd /home/swarm/autocode-real
go mod edit -module github.com/seattled23/autocode-real

# Option B: Keep separate (if this becomes standalone)
# Keep current module path but clarify it's independent
```

**Impact:** Import paths in all code examples must match final decision.

---

### 4. Missing CLI Framework

**Problem:** Code examples reference CLI commands (`./bin/ssot`, `./bin/ssot`) but no CLI framework exists.

**Resolution:** Choose CLI framework and create skeleton:

```bash
# Install cobra (recommended for Go CLIs)
go get github.com/spf13/cobra@latest

# Create cmd structure
mkdir -p cmd/ssot cmd/ssot

# Initialize cobra
cd cmd/ssot && cobra-cli init
```

**Files to create:**
- `cmd/ssot/main.go` - Entry point
- `cmd/ssot/root.go` - Root command
- `cmd/ssot/init.go` - Database initialization
- `cmd/ssot/add_artifact.go` - Artifact management
- `cmd/ssot/validate.go` - Validation runner

---

## ARCHITECTURAL ISSUES

### 5. Database Abstraction Layer Missing

**Problem:** Docs say "SQLite for POC, PostgreSQL for production" but no abstraction layer is defined.

**Resolution:** Define interface BEFORE implementing Phase 2:

```go
// pkg/ssot/storage/storage.go
package storage

import (
    "context"
    "database/sql"
)

// Storage defines the database interface
type Storage interface {
    Exec(ctx context.Context, query string, args ...interface{}) (sql.Result, error)
    Query(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error)
    QueryRow(ctx context.Context, query string, args ...interface{}) *sql.Row
    Begin() (*sql.Tx, error)
    Close() error
}

// SQLiteStorage implements Storage for SQLite
type SQLiteStorage struct { *sql.DB }

// PostgresStorage implements Storage for PostgreSQL
type PostgresStorage struct { *sql.DB }
```

---

### 6. Error Handling Strategy Undefined

**Problem:** Code examples use `fmt.Errorf` without domain-specific error types.

**Resolution:** Define error types BEFORE Phase 1:

```go
// pkg/ssot/errors.go
package ssot

import "errors"

var (
    ErrArtifactNotFound    = errors.New("artifact not found")
    ErrDependencyCycle     = errors.New("dependency cycle detected")
    ErrInvalidState        = errors.New("invalid state transition")
    ErrValidationFailed    = errors.New("validation failed")
    ErrConstraintViolation = errors.New("constraint violation")
)

// ValidationError wraps validation failures with details
type ValidationError struct {
    Validator string
    Details   map[string]interface{}
    Err       error
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("validation %s failed: %v", e.Validator, e.Err)
}

func (e *ValidationError) Unwrap() error { return e.Err }
```

---

## DOCUMENTATION CORRECTIONS

### 7. Misleading Status Claims

**Current README.md claims:**
- "Status: 🚧 Active Development (Phase 1)"
- "What Works: ✅ Project structure and documentation"
- "Orchestration layer (in progress)"

**Reality:** Zero implementation code exists.

**Correction:**

```markdown
## Project Status

**Current Phase:** Phase 0 - Planning Complete
**Implementation Status:** Not Started
**Code Coverage:** 0% (planning only)

### What Exists
✅ Comprehensive planning documents (Phases 1-5)
✅ Architecture design and diagrams
✅ Success criteria defined
✅ Project structure (empty directories)

### What's Needed Before Implementation
❌ Locate/implement OpenSpec orchestration core
❌ Define CLI command framework
❌ Create bootstrapping utilities (generateID, setupTestDB)
❌ Resolve module path conflicts
❌ Define error handling strategy
```

---

### 8. Incorrect Effort Estimates

**Planning docs claim:**
- Phase 1: 2-4 hours
- Phase 2: 3-5 hours
- Phase 3: 2-3 hours
- Phase 4: 3-4 hours
- Phase 5: 2-3 hours
- **Total: 12-19 hours**

**Realistic estimates** (accounting for missing prerequisites):

| Phase | Original | Realistic | Reason |
|-------|----------|-----------|--------|
| **Phase 0** | N/A | **2-3 days** | Locate OpenSpec OR implement from scratch + bootstrap utilities |
| **Phase 1** | 2-4 hours | **3-5 days** | Orchestration + tests + integration |
| **Phase 2** | 3-5 hours | **4-6 days** | Schema + migrations + CRUD + tests |
| **Phase 3** | 2-3 hours | **2-3 days** | Adapter integration + hooks |
| **Phase 4** | 3-4 hours | **3-4 days** | Query engine + templates + CLI |
| **Phase 5** | 2-3 hours | **2-3 days** | POC execution + validation |
| **Total** | **12-19 hours** | **16-24 days** | **20x underestimate** |

---

## PREREQUISITES CHECKLIST

Before starting Phase 1, complete ALL items:

### Phase 0: Bootstrapping (2-3 days)

- [ ] **Locate OpenSpec** OR decide to implement from scratch
- [ ] **Resolve module path** - Update `go.mod` and all import examples
- [ ] **Install dependencies:**
  ```bash
  go get github.com/google/uuid
  go get github.com/spf13/cobra
  go get github.com/mattn/go-sqlite3
  go get github.com/stretchr/testify
  ```
- [ ] **Create utility functions:**
  - [ ] `pkg/ssot/id.go` - ID generation
  - [ ] `pkg/ssot/errors.go` - Error types
  - [ ] `internal/testutil/db.go` - Test database setup
- [ ] **Create CLI skeleton:**
  - [ ] `cmd/ssot/main.go` - Entry point
  - [ ] `cmd/ssot/root.go` - Cobra root command
  - [ ] `cmd/ssot/init.go` - Database init command
- [ ] **Define storage interface:**
  - [ ] `pkg/ssot/storage/storage.go` - Database abstraction
  - [ ] `pkg/ssot/storage/sqlite.go` - SQLite implementation
- [ ] **Write bootstrap test:**
  - [ ] `pkg/ssot/ssot_test.go` - Verify DB creation works
  - [ ] `internal/testutil/db_test.go` - Verify test helpers work

### Phase 0 Validation

```bash
# All must pass:
go mod tidy
go build ./cmd/ssot
go test ./...
./bin/ssot init --db=test.db
sqlite3 test.db ".tables"  # Should show schema_migrations table
```

---

## CORRECTED DEPENDENCY GRAPH

```
Phase 0: Bootstrap (NEW - BLOCKING)
    ├── Locate/implement OpenSpec
    ├── Create utility functions
    ├── Define error types
    ├── Create CLI framework
    └── Define storage abstraction
         ↓
Phase 1: Orchestration
    ├── Extract/implement TaskGraph
    ├── Implement Registry
    ├── Implement Cache
    └── Implement DecisionEngine
         ↓
Phase 2: SSOT Schema
    ├── Define tables
    ├── Implement migrations
    ├── Implement CRUD operations
    └── Write query helpers
         ↓
Phase 3: Validation Integration
    ├── Create validation adapters
    ├── Wire existing validators
    └── Implement auto-logging
         ↓
Phase 4: Task Generation
    ├── Implement query engine
    ├── Build context packager
    ├── Create task templates
    └── Add CLI commands
         ↓
Phase 5: Proof of Concept
    ├── Model Auto-Rollback feature
    ├── Generate first task
    ├── Validate workflow
    └── Measure success metrics
```

---

## RESOLUTION PATH

### Week 1: Bootstrap (Phase 0)
- Day 1-2: Search for OpenSpec OR decide to implement from scratch
- Day 3: Create utility functions and error types
- Day 4: Build CLI skeleton and storage abstraction
- Day 5: Write and validate bootstrap tests

### Week 2-3: Core Implementation (Phase 1-2)
- Week 2: Implement orchestration layer
- Week 3: Implement SSOT schema and CRUD

### Week 4: Integration (Phase 3-4)
- Days 1-2: Wire validation adapters
- Days 3-5: Build task generation engine

### Week 5: Validation (Phase 5)
- Days 1-2: Execute POC
- Days 3-5: Measure success, document findings

---

## REVISED SUCCESS CRITERIA

### Phase 0 Complete When:
- ✅ OpenSpec located OR implementation path decided
- ✅ All utility functions implemented and tested
- ✅ CLI framework operational (`./bin/ssot --help` works)
- ✅ Storage abstraction defined
- ✅ Bootstrap test suite passes

### Overall Project Complete When:
- ✅ All 5 phases implemented and tested
- ✅ POC demonstrates end-to-end workflow
- ✅ Documentation reflects actual implementation
- ✅ Code coverage >80%
- ✅ Integration tests pass

---

## IMMEDIATE NEXT STEPS

1. **Within 24 hours:** Locate OpenSpec repository OR commit to from-scratch implementation
2. **Within 48 hours:** Complete Phase 0 bootstrapping
3. **Within 1 week:** Complete Phase 1 (orchestration)
4. **Within 3 weeks:** Complete Phases 2-3 (SSOT + validation)
5. **Within 5 weeks:** Complete Phases 4-5 (tasks + POC)

---

## CONTACT POINTS FOR HELP

**If stuck on:**
- **OpenSpec location:** Open issue titled "OpenSpec Attribution Information" in GitHub discussions
- **Architecture questions:** Review `00-MASTER-PLAN.md` and phase-specific guides
- **Implementation blockers:** Refer back to this document's resolution strategies

---

**Key Insight:** The planning is excellent. The gap is execution readiness. Completing Phase 0 (bootstrap) unblocks everything else.
