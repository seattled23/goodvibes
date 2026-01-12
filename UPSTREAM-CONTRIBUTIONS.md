# Upstream Contributions Tracking

This file tracks improvements we've made to AutoCode-Real that should be contributed back to upstream projects once they are mature and tested.

## Purpose

We believe in open source reciprocity. When we benefit from excellent projects like OpenSpec and Outline-Driven Development, we should give back. This document tracks features we've developed that would benefit the broader community.

---

## OpenSpec (github.com/openspec/openspec)

### 1. Generic Artifact Interface

**Status:** Planned (Post Phase 1)
**Priority:** HIGH
**Files:** `pkg/orchestration/artifact.go` (to be created)

**Description:**
Generalize the Task concept to work with any artifact type, not just API specifications. This makes OpenSpec useful for orchestrating any dependency graph (build systems, data pipelines, deployment workflows, etc.).

**Interface Design:**
```go
type Artifact interface {
    ID() string
    Type() string
    Dependencies() []string
    Status() ArtifactStatus
    Validate() error
}
```

**Benefit to OpenSpec:**
- Broader applicability beyond API tooling
- Same orchestration engine works for multiple domains
- Community contributions from non-API use cases

**Contribution Timeline:** Q2 2026 (after Phase 1-2 implementation and testing)

---

### 2. Content-Addressable Caching

**Status:** Planned (Post Phase 1)
**Priority:** MEDIUM
**Files:** `pkg/orchestration/cache.go` (to be created)

**Description:**
SHA256-based memoization to avoid redundant work when processing identical artifacts. If an artifact's content hasn't changed (verified by hash), skip reprocessing.

**Implementation:**
```go
type Cache struct {
    store map[string]interface{} // SHA256 -> result
}

func (c *Cache) Get(artifact Artifact) (interface{}, bool) {
    hash := sha256.Sum256([]byte(artifact.Content()))
    result, exists := c.store[hex.EncodeToString(hash[:])]
    return result, exists
}
```

**Benefit to OpenSpec:**
- Significant performance improvement for large graphs
- Especially valuable for CI/CD where many artifacts are unchanged
- Reduces redundant API validation calls

**Contribution Timeline:** Q3 2026 (after performance benchmarking)

---

### 3. Enhanced Error Handling

**Status:** Planned (Post Phase 0)
**Priority:** HIGH
**Files:** `pkg/ssot/errors.go` (to be created)

**Description:**
Domain-specific error types with wrapping for better debugging and error recovery. Replaces generic `fmt.Errorf` with structured errors.

**Error Types:**
```go
var (
    ErrArtifactNotFound    = errors.New("artifact not found")
    ErrDependencyCycle     = errors.New("dependency cycle detected")
    ErrInvalidState        = errors.New("invalid state transition")
    ErrValidationFailed    = errors.New("validation failed")
)

type ValidationError struct {
    Validator string
    Details   map[string]interface{}
    Err       error
}
```

**Benefit to OpenSpec:**
- Better error messages for users
- Easier debugging in complex dependency graphs
- Programmatic error handling (not just string matching)

**Contribution Timeline:** Q2 2026 (after Phase 0 completion)

---

### 4. Parallel Task Execution

**Status:** Future Research
**Priority:** LOW
**Files:** `pkg/orchestration/executor.go` (conceptual)

**Description:**
Execute independent tasks in parallel using goroutine pools. Requires careful design to preserve determinism and avoid race conditions.

**Challenges:**
- Must preserve topological ordering guarantees
- Need mechanism to limit concurrency (worker pools)
- Error handling becomes more complex

**Benefit to OpenSpec:**
- Massive performance improvement for large graphs
- Especially valuable for I/O-bound tasks (API calls)

**Contribution Timeline:** 2027 or later (significant design work required)

---

## Outline-Driven Development (github.com/seattled23/outline-driven-development)

### 1. Generic Validation Adapter Pattern

**Status:** Planned (Post Phase 3)
**Priority:** HIGH
**Files:** `pkg/ssot/adapters/validators.go` (to be created)

**Description:**
A generic adapter pattern that makes it trivial to integrate any validation tool (linters, formatters, test runners, proof checkers) into a validation pipeline.

**Interface:**
```go
type Validator interface {
    Name() string
    Validate(ctx context.Context, artifact Artifact) (*ValidationResult, error)
}

type ValidationResult struct {
    Passed    bool
    Timestamp time.Time
    Duration  time.Duration
    Output    string
    Metadata  map[string]interface{}
}
```

**Benefit to ODD:**
- Reduces boilerplate for integrating new validators
- Consistent validation result format
- Easy to compose multiple validators

**Contribution Timeline:** Q3 2026 (after Phase 3 completion)

---

### 2. State Auto-Transition Based on Validation

**Status:** Planned (Post Phase 3)
**Priority:** HIGH
**Files:** `pkg/ssot/validation.go` (to be created)

**Description:**
Automatically update artifact states based on validation results. Eliminates manual status tracking and ensures states are always accurate.

**State Machine:**
```
planned → in_progress (on work start)
in_progress → completed (on code done)
completed → validated (on all validations pass)
validated → failed (on any validation fails)
failed → in_progress (on fixes applied)
```

**Benefit to ODD:**
- Eliminates manual status updates (source of errors)
- Roadmaps stay accurate automatically
- Clear audit trail of state transitions

**Contribution Timeline:** Q3 2026 (after Phase 3 completion)

---

### 3. Validation History and Provenance

**Status:** Planned (Post Phase 3)
**Priority:** MEDIUM
**Files:** `pkg/ssot/history.go` (to be created)

**Description:**
Track full history of validation runs with timestamps, results, and metadata. Enables debugging ("when did this test start failing?") and compliance auditing.

**Schema:**
```sql
CREATE TABLE validation_history (
    id UUID PRIMARY KEY,
    artifact_id UUID NOT NULL,
    validator_name TEXT NOT NULL,
    result BOOLEAN NOT NULL,
    timestamp TIMESTAMPTZ NOT NULL,
    duration_ms INTEGER,
    output TEXT,
    metadata JSONB
);
```

**Benefit to ODD:**
- Historical analysis of validation trends
- Debugging flaky tests
- Compliance auditing (prove all validations were run)

**Contribution Timeline:** Q4 2026 (after Phase 3 + production usage)

---

## Contribution Process

### For OpenSpec Contributions

1. **Isolate Feature:** Create clean branch with only the feature code
2. **Write Tests:** Comprehensive unit + integration tests
3. **Document Benefits:** Show performance improvements or new use cases
4. **Create PR:** Open PR to https://github.com/openspec/openspec
5. **Reference Use Case:** Link to AutoCode-Real as real-world usage example

### For ODD Contributions

1. **Extract Pattern:** Generalize the pattern from our implementation
2. **Write Examples:** Show multiple use cases beyond our project
3. **Document Integration:** Clear guide for adopting the pattern
4. **Create PR:** Open PR to outline-driven-development repo
5. **Coordinate:** Work with @seattled23 on integration

---

## Community Engagement

### OpenSpec Community

- **Forum:** (To be determined - check OpenSpec README)
- **Chat:** (To be determined - check OpenSpec README)
- **Approach:** Share AutoCode-Real as a successful OpenSpec extension

### ODD Community

- **Author Contact:** @seattled23 on GitHub
- **Coordination:** Direct communication before major contributions

---

## Notes on Timing

We will NOT contribute code back until:
1. ✅ Feature is fully implemented in AutoCode-Real
2. ✅ Feature is tested in production (or POC)
3. ✅ Feature provides clear benefit to upstream project
4. ✅ Code is clean, documented, and tested
5. ✅ We've verified the contribution aligns with upstream roadmap

**No premature contributions.** We respect maintainers' time.

---

## License Compatibility Check

Before contributing:
- ✅ Verify upstream license (MIT, Apache 2.0, etc.)
- ✅ Ensure our MIT license is compatible
- ✅ Add proper copyright headers
- ✅ Sign CLA if required by upstream project

---

**Last Updated:** 2026-01-11
**Next Review:** After Phase 1 completion (Q2 2026)
