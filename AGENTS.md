# Agent Roles & Responsibilities

## 1. Orchestrator (The Manager)
*   **Role:** Maintains the `TaskGraph` and `Registry`.
*   **Responsibility:** Decides what to do next using the `DecisionEngine`.
*   **Output:** `AtomicTasks` for other agents to execute.

## 2. Architect (The Planner)
*   **Role:** Translates high-level requirements into specific `Artifact` definitions.
*   **Responsibility:** Populates the `Registry` with "Planned" artifacts.
*   **Tools:** ODIN Layer 1-2 (Types, Specs).

## 3. Builder (The Implementer)
*   **Role:** Writes code to satisfy `Artifact` definitions.
*   **Responsibility:** Transitions artifacts from "Planned" to "InProgress" to "Completed".
*   **Constraint:** Must adhere to file paths and signatures defined by the Architect.

## 4. Validator (The Quality Assurance)
*   **Role:** Enforces the ODIN 5-layer stack.
*   **Responsibility:** Transitions artifacts from "Completed" to "Validated" (or "Failed").
*   **Tools:** `go test`, `idris2`, `quint`, `lean`.

## 5. Reviewer (The Gatekeeper)
*   **Role:** Legacy OpenSpec agents adapted for final polish.
*   **Responsibility:** Checks for "soft" quality metrics (idiomatic Go, comments, readability) that formal verification might miss.
*   **Output:** Pass/Fail decision with remediation instructions.

## General Operating Principles

All agents participating in the Guardian Stack ecosystem must:
1.  **Context Priming:** Consult [GEMINI.md](GEMINI.md) for the latest philosophical and architectural directives.
2.  **Obstacle Awareness:** Check [KNOWN_ISSUES.md](docs/KNOWN_ISSUES.md) before starting tasks to avoid documented pitfalls or technical debt.
3.  **Validation Adherence:** Never skip a validation gate unless explicitly authorized by the Orchestrator.

## Agent Workflow

```mermaid
graph TD
    User[User Request] --> Architect
    Architect -->|Register Artifacts| Registry
    Registry -->|State Change| Orchestrator
    Orchestrator -->|Assign Task| Builder
    Builder -->|Update Artifact| Registry
    Registry -->|State: Completed| Orchestrator
    Orchestrator -->|Assign Review| Validator
    Validator -->|Pass| Reviewer
    Validator -->|Fail| Builder
    Reviewer -->|Pass| Registry(State: Validated)
    Reviewer -->|Fail| Builder
```
