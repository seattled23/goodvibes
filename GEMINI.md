# Gemini Context: AutoCode-Real

## Project Identity
**Name:** AutoCode-Real  
**Codename:** Guardian Stack (formerly OpenSpec)  
**Mission:** Automate high-integrity software development by fusing precise specification with rigorous validation.

## Philosophy: "Define Exactly, Verify Completely"

This project is a synthesis of two powerful development philosophies:

1.  **OpenSpec (The "What"):**
    *   **Strength:** Deterministic definition of deliverables.
    *   **Role:** Defines the "Master Plan" — specific files, paths, and artifact expectations.
    *   **Mechanism:** `TaskGraph`, `Registry`, and Review Agents ensuring code quality.

2.  **ODIN / Outline-Driven-Development (The "How"):**
    *   **Strength:** Rigorous validation of the planning and implementation process.
    *   **Role:** Enforces the "Defense in Depth" — 5 layers of validation (Types, Specs, Proofs, Contracts, Tests).
    *   **Mechanism:** `validation/` scripts, formal proofs, and state machine models.

## Core Architecture

The system operates in a continuous **Orchestration Loop**:

1.  **Plan:** Define the `TaskGraph` (OpenSpec) based on requirements.
2.  **Validate Plan:** Run ODIN Layer 1-3 checks (Types, Specs, Proofs).
3.  **Execute:** Agents implement code (`Artifacts`) defined in the plan.
4.  **Verify Code:** Run ODIN Layer 4-5 checks (Contracts, Tests).
5.  **Review:** OpenSpec agents review the deliverables against the original definition.

## Directory Structure Strategy

*   **`pkg/ssot/`**: Single Source of Truth (Database of all project knowledge).
*   **`pkg/orchestration/`**: The brain. Manages `TaskGraph` (Dependencies) and `Registry` (Artifacts).
*   **`legacy_openspec/`**: Reference library of proven patterns (Review Agents, Decision Logic).
*   **`.outline/`**: ODIN validation artifacts (proofs, specs).

## Key Directives

*   **Deliverables Tracking:** Every line of code must trace back to a defined `Artifact` in the `Registry`.
*   **Validation First:** No code is "done" until it passes the 5-layer validation stack.
*   **Idempotency:** All operations must be safe to retry.
*   **Sanity:** Always verify file paths and contents before modification.

## Project Governance & Transparency

To maintain high standards, all agents must consult the following live documents:

*   **[Known Issues & Debt](docs/KNOWN_ISSUES.md):** Active limitations and planned hardening tasks.
*   **[Agent Protocols](AGENTS.md):** Detailed roles, responsibilities, and workflow state machine.
*   **[Implementation Status](IMPLEMENTATION-STATUS.md):** Real-time progress tracking and phase validation results.
*   **[Master Plan](docs/guides/00-MASTER-PLAN.md):** The architectural north star.

