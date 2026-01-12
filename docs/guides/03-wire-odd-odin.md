# Phase 3: Wire ODD/ODIN Into SSOT

**Status:** Not Started  
**Dependencies:** Phase 1 (Orchestration Core), Phase 2 (SSOT Schema)  
**Estimated Effort:** 2-3 hours  
**Output:** Automatic validation logging to SSOT

## Objective

Integrate existing ODD/ODIN validation systems so that validation results automatically log to the SSOT database, updating artifact states without manual intervention.

## Current ODD/ODIN Systems

From your existing codebase, identify validation points:

### 1. Type Validators (ODD)
- Located in: `pkg/compliance/` or similar
- Purpose: Validate type safety, contracts
- Current: Logs to stdout/files
- Target: Log to SSOT

### 2. Integration Validators (ODIN)
- Located in: Test files, CI/CD scripts
- Purpose: Validate system integration
- Current: Test runner output
- Target: Log to SSOT + auto-update states

### 3. Compliance Validators
- Located in: `pkg/compliance/`
- Purpose: Verify compliance with project standards
- Current: Manual checks
- Target: Auto-log to SSOT

## Implementation Strategy

### Step 1: Create Validation Interface

**Create:** `pkg/ssot/validation.go`

```go
package ssot

import (
    "context"
    "encoding/json"
    "time"
)

type Validation struct {
    ID          string                 `json:"id"`
    ArtifactID  string                 `json:"artifact_id"`
    Validator   string                 `json:"validator"`
    Result      ValidationResult       `json:"result"`
    Details     map[string]interface{} `json:"details,omitempty"`
    AutoLogged  bool                   `json:"auto_logged"`
    ExecutedAt  time.Time              `json:"executed_at"`
    ExecutedBy  string                 `json:"executed_by,omitempty"`
}

type ValidationResult string

const (
    ValidationPass ValidationResult = "pass"
    ValidationFail ValidationResult = "fail"
    ValidationWarn ValidationResult = "warn"
    ValidationSkip ValidationResult = "skip"
)

// LogValidation records a validation result and optionally updates artifact state
func (s *SSOT) LogValidation(ctx context.Context, v *Validation) error {
    detailsJSON, err := json.Marshal(v.Details)
    if err != nil {
        return err
    }
    
    tx, err := s.db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()
    
    // Insert validation record
    _, err = tx.ExecContext(ctx, `
        INSERT INTO validations (id, artifact_id, validator, result, details, auto_logged, executed_by)
        VALUES (?, ?, ?, ?, ?, ?, ?)
    `, v.ID, v.ArtifactID, v.Validator, v.Result, detailsJSON, v.AutoLogged, v.ExecutedBy)
    if err != nil {
        return err
    }
    
    // Auto-update artifact state if validation passed
    if v.Result == ValidationPass {
        artifact, err := s.GetArtifact(ctx, v.ArtifactID)
        if err != nil {
            return err
        }
        
        // State transition logic
        newState := determineNewState(artifact.State, v.Validator)
        if newState != artifact.State {
            err = s.UpdateArtifactStateInTx(ctx, tx, v.ArtifactID, newState, 
                fmt.Sprintf("Validation passed: %s", v.Validator), v.ExecutedBy)
            if err != nil {
                return err
            }
        }
    }
    
    return tx.Commit()
}

// determineNewState calculates the new state based on validation results
func determineNewState(currentState string, validator string) string {
    switch currentState {
    case "completed":
        // After completion, passing validation moves to "validated"
        return "validated"
    case "in_progress":
        // During development, passing tests keeps state as is
        return "in_progress"
    default:
        return currentState
    }
}

// GetLatestValidation returns the most recent validation for an artifact
func (s *SSOT) GetLatestValidation(ctx context.Context, artifactID string, validator string) (*Validation, error) {
    var v Validation
    var detailsJSON string
    
    err := s.db.QueryRowContext(ctx, `
        SELECT id, artifact_id, validator, result, details, auto_logged, executed_at, executed_by
        FROM validations
        WHERE artifact_id = ? AND validator = ?
        ORDER BY executed_at DESC
        LIMIT 1
    `, artifactID, validator).Scan(
        &v.ID, &v.ArtifactID, &v.Validator, &v.Result, &detailsJSON,
        &v.AutoLogged, &v.ExecutedAt, &v.ExecutedBy,
    )
    
    if err != nil {
        return nil, err
    }
    
    if detailsJSON != "" {
        json.Unmarshal([]byte(detailsJSON), &v.Details)
    }
    
    return &v, nil
}

// GetValidationHistory returns all validations for an artifact, ordered by time
func (s *SSOT) GetValidationHistory(ctx context.Context, artifactID string) ([]*Validation, error) {
    rows, err := s.db.QueryContext(ctx, `
        SELECT id, artifact_id, validator, result, details, auto_logged, executed_at, executed_by
        FROM validations
        WHERE artifact_id = ?
        ORDER BY executed_at DESC
    `, artifactID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var validations []*Validation
    for rows.Next() {
        var v Validation
        var detailsJSON string
        
        err := rows.Scan(
            &v.ID, &v.ArtifactID, &v.Validator, &v.Result, &detailsJSON,
            &v.AutoLogged, &v.ExecutedAt, &v.ExecutedBy,
        )
        if err != nil {
            return nil, err
        }
        
        if detailsJSON != "" {
            json.Unmarshal([]byte(detailsJSON), &v.Details)
        }
        
        validations = append(validations, &v)
    }
    
    return validations, rows.Err()
}
```

### Step 2: Create Validation Adapters

**Create:** `pkg/ssot/adapters/validators.go`

These adapters wrap existing validators and automatically log results.

```go
package adapters

import (
    "context"
    "fmt"
    "time"
    
    "github.com/seattled23/autocode-real/pkg/ssot"
)

// ValidatorAdapter wraps any validation function
type ValidatorAdapter struct {
    ssot      *ssot.SSOT
    validator string
}

func NewValidatorAdapter(ssot *ssot.SSOT, validatorName string) *ValidatorAdapter {
    return &ValidatorAdapter{
        ssot:      ssot,
        validator: validatorName,
    }
}

// Run executes a validation and auto-logs the result
func (va *ValidatorAdapter) Run(ctx context.Context, artifactID string, validationFunc func() (bool, map[string]interface{}, error)) error {
    // Execute the actual validation
    passed, details, err := validationFunc()
    
    result := ssot.ValidationPass
    if err != nil || !passed {
        result = ssot.ValidationFail
        if details == nil {
            details = make(map[string]interface{})
        }
        if err != nil {
            details["error"] = err.Error()
        }
    }
    
    // Log to SSOT
    validation := &ssot.Validation{
        ID:         generateID(),
        ArtifactID: artifactID,
        Validator:  va.validator,
        Result:     result,
        Details:    details,
        AutoLogged: true,
        ExecutedAt: time.Now(),
        ExecutedBy: "system",
    }
    
    return va.ssot.LogValidation(ctx, validation)
}
```

### Step 3: Wrap Existing Validators

#### Example: Type Validator (ODD)

**Modify:** `pkg/compliance/type_validator.go`

```go
package compliance

import (
    "context"
    
    "github.com/seattled23/autocode-real/pkg/ssot"
    "github.com/seattled23/autocode-real/pkg/ssot/adapters"
)

// TypeValidator validates type safety
type TypeValidator struct {
    ssot *ssot.SSOT
}

func NewTypeValidator(ssot *ssot.SSOT) *TypeValidator {
    return &TypeValidator{ssot: ssot}
}

// Validate checks type safety for an artifact
func (tv *TypeValidator) Validate(ctx context.Context, artifactID string, code string) error {
    adapter := adapters.NewValidatorAdapter(tv.ssot, "odd-type-check")
    
    return adapter.Run(ctx, artifactID, func() (bool, map[string]interface{}, error) {
        // Your existing type validation logic
        passed, errors := tv.checkTypes(code)
        
        details := map[string]interface{}{
            "lines_checked": len(strings.Split(code, "\n")),
            "errors_found":  len(errors),
        }
        
        if len(errors) > 0 {
            details["errors"] = errors
        }
        
        return passed, details, nil
    })
}

func (tv *TypeValidator) checkTypes(code string) (bool, []string) {
    // Existing implementation
    return true, nil
}
```

#### Example: Unit Test Integration

**Create:** `pkg/ssot/adapters/test_adapter.go`

```go
package adapters

import (
    "context"
    "encoding/json"
    "os/exec"
    "strings"
    
    "github.com/seattled23/autocode-real/pkg/ssot"
)

// TestAdapter runs tests and logs results to SSOT
type TestAdapter struct {
    ssot *ssot.SSOT
}

func NewTestAdapter(ssot *ssot.SSOT) *TestAdapter {
    return &TestAdapter{ssot: ssot}
}

// RunGoTests executes Go tests and logs results
func (ta *TestAdapter) RunGoTests(ctx context.Context, artifactID string, packagePath string) error {
    adapter := NewValidatorAdapter(ta.ssot, "go-test")
    
    return adapter.Run(ctx, artifactID, func() (bool, map[string]interface{}, error) {
        // Run go test
        cmd := exec.CommandContext(ctx, "go", "test", "-v", "-json", packagePath)
        output, err := cmd.CombinedOutput()
        
        if err != nil {
            return false, map[string]interface{}{
                "output": string(output),
            }, err
        }
        
        // Parse test results
        results := parseGoTestOutput(output)
        
        passed := results["failed"].(int) == 0
        
        return passed, results, nil
    })
}

func parseGoTestOutput(output []byte) map[string]interface{} {
    // Parse JSON test output
    lines := strings.Split(string(output), "\n")
    
    var passed, failed, skipped int
    for _, line := range lines {
        var event map[string]interface{}
        if err := json.Unmarshal([]byte(line), &event); err != nil {
            continue
        }
        
        action, ok := event["Action"].(string)
        if !ok {
            continue
        }
        
        switch action {
        case "pass":
            passed++
        case "fail":
            failed++
        case "skip":
            skipped++
        }
    }
    
    return map[string]interface{}{
        "passed":  passed,
        "failed":  failed,
        "skipped": skipped,
    }
}
```

### Step 4: CI/CD Integration

**Create:** `scripts/ci-validation-hook.sh`

This script runs in CI/CD and logs all validations to SSOT.

```bash
#!/bin/bash
set -e

ARTIFACT_ID="$1"
SSOT_DB="${SSOT_DB:-./ssot.db}"

# Run validation
./bin/ssot validate "$ARTIFACT_ID" --ssot-db="$SSOT_DB"

# The validation tool automatically logs to SSOT
echo "✓ Validation results logged to SSOT"
```

**Modify:** `.github/workflows/ci.yml` (or equivalent)

```yaml
jobs:
  validate:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      
      - name: Setup Go
        uses: actions/setup-go@v4
        with:
          go-version: '1.21'
      
      - name: Initialize SSOT
        run: |
          make ssot-init
      
      - name: Run validations with SSOT logging
        env:
          SSOT_DB: ./ssot.db
        run: |
          # Run tests with SSOT integration
          go test ./... -v
          
          # Log results are automatically captured
      
      - name: Upload SSOT database
        uses: actions/upload-artifact@v3
        with:
          name: ssot-db
          path: ssot.db
```

### Step 5: CLI Integration

**Create:** `cmd/cli/validate.go`

```go
package main

import (
    "context"
    "fmt"
    
    "github.com/seattled23/autocode-real/pkg/ssot"
    "github.com/seattled23/autocode-real/pkg/ssot/adapters"
    "github.com/spf13/cobra"
)

var validateCmd = &cobra.Command{
    Use:   "validate [artifact-id]",
    Short: "Run validations on an artifact",
    Args:  cobra.ExactArgs(1),
    RunE: func(cmd *cobra.Command, args []string) error {
        artifactID := args[0]
        ssotDB := cmd.Flag("ssot-db").Value.String()
        
        // Connect to SSOT
        ssot, err := ssot.New(ssotDB)
        if err != nil {
            return err
        }
        defer ssot.Close()
        
        // Get artifact
        artifact, err := ssot.GetArtifact(context.Background(), artifactID)
        if err != nil {
            return err
        }
        
        fmt.Printf("Validating artifact: %s (%s)\n", artifact.Name, artifact.Type)
        
        // Run appropriate validators based on artifact type
        switch artifact.Type {
        case "code":
            return validateCodeArtifact(ssot, artifact)
        case "feature":
            return validateFeatureArtifact(ssot, artifact)
        case "test":
            return validateTestArtifact(ssot, artifact)
        default:
            return fmt.Errorf("unsupported artifact type: %s", artifact.Type)
        }
    },
}

func validateCodeArtifact(ssot *ssot.SSOT, artifact *ssot.Artifact) error {
    ctx := context.Background()
    
    // Run type validation
    typeValidator := compliance.NewTypeValidator(ssot)
    if err := typeValidator.Validate(ctx, artifact.ID, artifact.Location); err != nil {
        return err
    }
    
    // Run tests
    testAdapter := adapters.NewTestAdapter(ssot)
    if err := testAdapter.RunGoTests(ctx, artifact.ID, artifact.Location); err != nil {
        return err
    }
    
    fmt.Println("✓ All validations passed")
    return nil
}
```

## Integration Points

### 1. Existing Validators → SSOT
```
[Existing Validator] → [ValidatorAdapter] → [SSOT.LogValidation] → [State Update]
```

### 2. CI/CD Pipeline → SSOT
```
[CI Test Run] → [TestAdapter] → [SSOT.LogValidation] → [Artifact State Updated]
```

### 3. Manual Validation → SSOT
```
[CLI Command] → [Validator] → [SSOT.LogValidation] → [State Tracked]
```

## State Transition Rules

Define clear rules for automatic state transitions:

```go
// State transition table
var stateTransitions = map[string]map[string]string{
    // Current state → Validator → New state
    "in_progress": {
        "go-test":          "in_progress",  // Keep working
        "odd-type-check":   "in_progress",
        "integration-test": "completed",    // All tests pass → completed
    },
    "completed": {
        "go-test":          "validated",    // Completed + tests → validated
        "odd-type-check":   "validated",
        "compliance-check": "validated",
    },
    "validated": {
        // Already validated, stays validated
        "*": "validated",
    },
}
```

## Testing Strategy

### Unit Tests

**Create:** `pkg/ssot/validation_test.go`

```go
func TestLogValidation(t *testing.T) {
    ssot := setupTestDB(t)
    defer ssot.Close()
    
    // Create test artifact
    artifact := &ssot.Artifact{
        ID:    "test-code-1",
        Type:  "code",
        State: "completed",
    }
    ssot.CreateArtifact(context.Background(), artifact)
    
    // Log validation
    validation := &ssot.Validation{
        ID:         "val-1",
        ArtifactID: "test-code-1",
        Validator:  "go-test",
        Result:     ssot.ValidationPass,
        Details: map[string]interface{}{
            "tests_passed": 10,
        },
        AutoLogged: true,
    }
    
    err := ssot.LogValidation(context.Background(), validation)
    assert.NoError(t, err)
    
    // Verify state updated
    updated, _ := ssot.GetArtifact(context.Background(), "test-code-1")
    assert.Equal(t, "validated", updated.State)
}
```

### Integration Tests

**Create:** `pkg/ssot/adapters/test_adapter_test.go`

```go
func TestTestAdapter_Integration(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping integration test")
    }
    
    ssot := setupTestDB(t)
    defer ssot.Close()
    
    adapter := adapters.NewTestAdapter(ssot)
    
    // Run actual tests
    err := adapter.RunGoTests(context.Background(), "test-artifact", "./testdata")
    assert.NoError(t, err)
    
    // Verify validation logged
    history, err := ssot.GetValidationHistory(context.Background(), "test-artifact")
    assert.NoError(t, err)
    assert.Len(t, history, 1)
    assert.Equal(t, ssot.ValidationPass, history[0].Result)
}
```

## Validation Checklist

- [ ] Validation interface created
- [ ] ValidatorAdapter implemented
- [ ] Existing validators wrapped
- [ ] Test adapter implemented
- [ ] CI/CD integration complete
- [ ] CLI validation command works
- [ ] State transitions automatic
- [ ] Unit tests pass
- [ ] Integration tests pass
- [ ] Documentation written

## Success Criteria

When complete, you should be able to:
1. Run any validation and have it auto-log to SSOT
2. See artifact states update automatically on validation pass
3. View complete validation history for any artifact
4. Run validations from CLI, CI/CD, or code
5. Track exactly when and why state changes occurred

## Next Phase

Once Phase 3 is complete and validated:
→ Proceed to `04-agent-task-generation.md`

---

**Implementation Notes:**
- Keep validators decoupled from SSOT
- Use adapters for clean integration
- Log ALL validations, even failures
- Make state transitions explicit and auditable
