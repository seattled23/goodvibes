# Known Issues & Technical Debt

**Last Updated:** 2026-01-12

This document tracks known limitations, technical debt, and areas requiring hardening. It serves as a transparent record of "what isn't perfect yet" to guide future refactoring.

## High Priority

### 1. Schema Source-of-Truth Divergence
*   **Location:** `pkg/storage/sqlite.go` vs `migrations/001_initial_schema.sql`
*   **Description:** The database schema is defined in two places. `sqlite.go` contains a string literal used for `init`, while `migrations/` contains the SQL file for reference/external tools.
*   **Risk:** Divergence. If a developer updates one and forgets the other, the application behavior will not match documentation.
*   **Planned Fix:** Implement a proper migration runner in Phase 4 that reads from the `migrations/` directory.

### 2. Shallow Dependency Traversal
*   **Location:** `pkg/ssot/types.go`
*   **Description:** `ArtifactWrapper.Dependencies()` returns `[]string{}` (empty list).
*   **Impact:** The Orchestration engine relies on this method to build the DAG. Currently, it cannot see persistent dependencies.
*   **Workaround:** Use `storage.GetRelationships()` directly.
*   **Planned Fix:** Implement lazy loading or eager fetching of relationships in the `SQLRegistryAdapter`.

## Medium Priority

### 3. Unbounded List Queries
*   **Location:** `pkg/storage/sqlite.go` (`ListArtifacts`, `ListTasks`)
*   **Description:** Methods support pagination (`Limit`, `Offset` in filter) but do not enforce a default limit.
*   **Risk:** Performance degradation or OOM on large datasets if called without filters.
*   **Planned Fix:** Enforce a hard cap (e.g., 1000 items) at the Storage or Adapter level.

### 4. CLI Disconnection
*   **Location:** `cmd/autocode`
*   **Description:** The CLI commands are currently "hollow shells" or contain legacy logic not connected to the new `pkg/orchestration` engine.
*   **Impact:** The binary is not yet usable for end-users.
*   **Planned Fix:** Phase 4 (Task Generation & CLI Wiring).

## Low Priority

### 5. Mock Artifacts in Tests
*   **Location:** `pkg/orchestration/integration_test.go`
*   **Description:** Tests rely on `MockArtifact` structs rather than the real `ssot.ArtifactEntity`.
*   **Impact:** Lower confidence that the real entities satisfy interfaces correctly (though `types_test.go` mitigates this).
*   **Planned Fix:** Refactor integration tests to use the `SQLRegistryAdapter` and real storage.

---

**Note:** All items above are tracked and scheduled. They do not block Phase 3 (Validation Logic).
