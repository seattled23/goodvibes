# Phase 3: Validation Logic

**Status:** In Progress
**Dependencies:** Phase 2 (SSOT Schema)
**Estimated Effort:** 2-3 days
**Output:** Validation engine capable of executing and logging checks.

## Objective

Implement the logic to run validations (tests, linters, contracts) and store results in the SSOT.

## Components

1.  **Validator Interface:** Generic interface for running checks.
2.  **Validation Engine:** Orchestrator for running validations.
3.  **Result Logger:** Component to persist results to SSOT.
4.  **Concrete Validators:**
    *   `GoTestValidator`: Runs `go test`.
    *   `LinterValidator`: Runs linters.
    *   `ContractValidator`: Checks design contracts.

## Step 1: Define Interfaces

**Create:** `pkg/validation/interface.go`

```go
package validation

import (
    "context"
)

type Result struct {
    ArtifactID string
    Validator  string
    Status     string // pass, fail, warn, skip
    Message    string
    Details    map[string]interface{}
}

type Validator interface {
    Name() string
    Validate(ctx context.Context, artifactID string) (*Result, error)
}
```

## Step 2: Implement Engine

**Create:** `pkg/validation/engine.go`

```go
package validation

import (
    "context"
    "fmt"
    
    "github.com/seattled23/goodvibes/pkg/ssot"
)

type Engine struct {
    ssot *ssot.SSOT
    validators map[string]Validator
}

func NewEngine(s *ssot.SSOT) *Engine {
    return &Engine{
        ssot: s,
        validators: make(map[string]Validator),
    }
}

func (e *Engine) Register(v Validator) {
    e.validators[v.Name()] = v
}

func (e *Engine) Run(ctx context.Context, artifactID string, validatorName string) (*Result, error) {
    v, ok := e.validators[validatorName]
    if !ok {
        return nil, fmt.Errorf("validator not found: %s", validatorName)
    }
    
    result, err := v.Validate(ctx, artifactID)
    if err != nil {
        return nil, err
    }
    
    // Log result to SSOT
    // e.ssot.CreateValidation(...) 
    
    return result, nil
}
```

## Step 3: Formal Validation (ODIN)

1.  **Types (Idris):** Verify Validator types and Result structures.
2.  **Specs (Quint):** Model the validation state transitions (Pending -> Running -> Result).
3.  **Proofs (Lean):** Prove that validation results are immutable once finalized (if applicable) or that state transitions are valid.


