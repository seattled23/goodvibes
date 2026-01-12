# Phase 4: Agent Task Auto-Generation

**Status:** Not Started  
**Dependencies:** Phase 1 (Orchestration), Phase 2 (SSOT Schema), Phase 3 (Validation Integration)  
**Estimated Effort:** 3-4 hours  
**Output:** Automatic task generation from SSOT with minimal context

## Objective

Build a system that queries the SSOT database, identifies work that needs to be done, generates minimal-context task packages, and creates agent-ready tasks with clear acceptance criteria.

## Architecture

```
┌─────────────────────────────────────────────────────────┐
│                    SSOT Database                        │
│  - Artifacts (features, code, tests)                   │
│  - Relationships (dependencies, validations)           │
│  - State (in_progress, completed, validated)           │
└────────────────┬────────────────────────────────────────┘
                 │
                 ↓ Query
┌─────────────────────────────────────────────────────────┐
│              Task Generator Engine                      │
│  1. Find "next actionable" artifacts                   │
│  2. Build minimal context package                      │
│  3. Generate acceptance criteria                       │
│  4. Create agent task                                  │
└────────────────┬────────────────────────────────────────┘
                 │
                 ↓ Emit
┌─────────────────────────────────────────────────────────┐
│                  Agent Task Package                     │
│  - Task ID                                             │
│  - Task Type (implement/test/document)                 │
│  - Context (ONLY what's needed)                        │
│  - Acceptance Criteria (testable)                      │
│  - Parent Artifact ID                                  │
└─────────────────────────────────────────────────────────┘
```

## Implementation

### Step 1: Task Query Engine

**Create:** `pkg/ssot/task_generator.go`

```go
package ssot

import (
    "context"
    "encoding/json"
    "fmt"
    "time"
)

type TaskGenerator struct {
    ssot *SSOT
}

func NewTaskGenerator(ssot *SSOT) *TaskGenerator {
    return &TaskGenerator{ssot: ssot}
}

// FindNextWork queries SSOT for artifacts that need work
func (tg *TaskGenerator) FindNextWork(ctx context.Context) ([]*WorkItem, error) {
    // Query for "blocked" or "pending" artifacts
    rows, err := tg.ssot.db.QueryContext(ctx, `
        SELECT 
            a.id, a.type, a.name, a.location, a.state, a.spec, a.metadata
        FROM artifacts a
        WHERE a.state IN ('pending', 'blocked', 'in_progress')
        ORDER BY 
            CASE a.state
                WHEN 'pending' THEN 1
                WHEN 'in_progress' THEN 2
                WHEN 'blocked' THEN 3
            END,
            a.created_at ASC
    `)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var items []*WorkItem
    for rows.Next() {
        var item WorkItem
        var specJSON, metaJSON string
        
        err := rows.Scan(
            &item.ArtifactID, &item.ArtifactType, &item.ArtifactName,
            &item.Location, &item.State, &specJSON, &metaJSON,
        )
        if err != nil {
            return nil, err
        }
        
        json.Unmarshal([]byte(specJSON), &item.Spec)
        json.Unmarshal([]byte(metaJSON), &item.Metadata)
        
        // Check dependencies
        item.BlockedBy, err = tg.getBlockingDependencies(ctx, item.ArtifactID)
        if err != nil {
            return nil, err
        }
        
        // Determine if actionable
        item.IsActionable = len(item.BlockedBy) == 0 && item.State != "completed"
        
        items = append(items, &item)
    }
    
    return items, rows.Err()
}

type WorkItem struct {
    ArtifactID   string
    ArtifactType string
    ArtifactName string
    Location     string
    State        string
    Spec         map[string]interface{}
    Metadata     map[string]interface{}
    BlockedBy    []string
    IsActionable bool
}

// getBlockingDependencies returns artifacts that must be completed first
func (tg *TaskGenerator) getBlockingDependencies(ctx context.Context, artifactID string) ([]string, error) {
    rows, err := tg.ssot.db.QueryContext(ctx, `
        SELECT DISTINCT source_id
        FROM relationships r
        JOIN artifacts a ON a.id = r.source_id
        WHERE r.target_id = ?
          AND r.rel_type = 'depends_on'
          AND a.state NOT IN ('completed', 'validated')
    `, artifactID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var blockers []string
    for rows.Next() {
        var id string
        rows.Scan(&id)
        blockers = append(blockers, id)
    }
    
    return blockers, rows.Err()
}
```

### Step 2: Context Package Builder

**Create:** `pkg/ssot/context_builder.go`

```go
package ssot

import (
    "context"
    "fmt"
)

type ContextPackage struct {
    ArtifactID          string                 `json:"artifact_id"`
    ArtifactName        string                 `json:"artifact_name"`
    ArtifactType        string                 `json:"artifact_type"`
    Spec                map[string]interface{} `json:"spec"`
    
    // MINIMAL context - only what's needed
    Dependencies        []ContextArtifact      `json:"dependencies,omitempty"`
    RelatedTests        []ContextArtifact      `json:"related_tests,omitempty"`
    RelatedDocs         []ContextArtifact      `json:"related_docs,omitempty"`
    ValidationResults   []ValidationSummary    `json:"validation_results,omitempty"`
    
    // Constraints from parent features
    Constraints         []string               `json:"constraints,omitempty"`
}

type ContextArtifact struct {
    ID       string                 `json:"id"`
    Name     string                 `json:"name"`
    Type     string                 `json:"type"`
    Location string                 `json:"location"`
    Spec     map[string]interface{} `json:"spec,omitempty"`
}

type ValidationSummary struct {
    Validator  string `json:"validator"`
    Result     string `json:"result"`
    LastRun    string `json:"last_run"`
    ErrorCount int    `json:"error_count,omitempty"`
}

// BuildContext creates minimal context for an artifact
func (tg *TaskGenerator) BuildContext(ctx context.Context, artifactID string) (*ContextPackage, error) {
    // Get artifact
    artifact, err := tg.ssot.GetArtifact(ctx, artifactID)
    if err != nil {
        return nil, err
    }
    
    pkg := &ContextPackage{
        ArtifactID:   artifact.ID,
        ArtifactName: artifact.Name,
        ArtifactType: artifact.Type,
        Spec:         artifact.Spec,
    }
    
    // Get dependencies (only completed ones)
    deps, err := tg.ssot.GetDependencies(ctx, artifactID)
    if err != nil {
        return nil, err
    }
    
    for _, dep := range deps {
        if dep.State == "completed" || dep.State == "validated" {
            pkg.Dependencies = append(pkg.Dependencies, ContextArtifact{
                ID:       dep.ID,
                Name:     dep.Name,
                Type:     dep.Type,
                Location: dep.Location,
                Spec:     dep.Spec,
            })
        }
    }
    
    // Get related tests (if implementing code)
    if artifact.Type == "code" {
        tests, err := tg.getRelatedTests(ctx, artifactID)
        if err != nil {
            return nil, err
        }
        pkg.RelatedTests = tests
    }
    
    // Get validation history (only recent)
    validations, err := tg.ssot.GetValidationHistory(ctx, artifactID)
    if err != nil {
        return nil, err
    }
    
    // Summarize validations (don't include full details)
    seen := make(map[string]bool)
    for _, v := range validations {
        if seen[v.Validator] {
            continue
        }
        seen[v.Validator] = true
        
        summary := ValidationSummary{
            Validator: v.Validator,
            Result:    string(v.Result),
            LastRun:   v.ExecutedAt.Format(time.RFC3339),
        }
        
        if v.Result == ValidationFail {
            if errors, ok := v.Details["errors"].([]interface{}); ok {
                summary.ErrorCount = len(errors)
            }
        }
        
        pkg.ValidationResults = append(pkg.ValidationResults, summary)
    }
    
    // Extract constraints from parent features
    if artifact.Type == "code" || artifact.Type == "test" {
        constraints, err := tg.extractConstraints(ctx, artifactID)
        if err != nil {
            return nil, err
        }
        pkg.Constraints = constraints
    }
    
    return pkg, nil
}

func (tg *TaskGenerator) getRelatedTests(ctx context.Context, artifactID string) ([]ContextArtifact, error) {
    rows, err := tg.ssot.db.QueryContext(ctx, `
        SELECT a.id, a.name, a.type, a.location
        FROM artifacts a
        JOIN relationships r ON r.source_id = a.id
        WHERE r.target_id = ? AND r.rel_type = 'validates' AND a.type = 'test'
    `, artifactID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var tests []ContextArtifact
    for rows.Next() {
        var test ContextArtifact
        rows.Scan(&test.ID, &test.Name, &test.Type, &test.Location)
        tests = append(tests, test)
    }
    
    return tests, rows.Err()
}

func (tg *TaskGenerator) extractConstraints(ctx context.Context, artifactID string) ([]string, error) {
    // Find parent feature(s)
    rows, err := tg.ssot.db.QueryContext(ctx, `
        SELECT a.spec
        FROM artifacts a
        JOIN relationships r ON r.source_id = a.id
        WHERE r.target_id = ? AND r.rel_type = 'child_of' AND a.type = 'feature'
    `, artifactID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var constraints []string
    for rows.Next() {
        var specJSON string
        rows.Scan(&specJSON)
        
        var spec map[string]interface{}
        json.Unmarshal([]byte(specJSON), &spec)
        
        // Extract constraints from spec
        if c, ok := spec["constraints"].([]interface{}); ok {
            for _, constraint := range c {
                if s, ok := constraint.(string); ok {
                    constraints = append(constraints, s)
                }
            }
        }
    }
    
    return constraints, rows.Err()
}
```

### Step 3: Task Template Engine

**Create:** `pkg/ssot/task_templates.go`

```go
package ssot

import (
    "fmt"
    "strings"
)

type TaskTemplate struct {
    Type               string
    Instructions       string
    AcceptanceCriteria []string
    ValidationSteps    []string
}

// GenerateTask creates an agent-ready task from context
func (tg *TaskGenerator) GenerateTask(ctx *ContextPackage) (*TaskTemplate, error) {
    switch ctx.ArtifactType {
    case "feature":
        return tg.generateFeatureTask(ctx)
    case "code":
        return tg.generateCodeTask(ctx)
    case "test":
        return tg.generateTestTask(ctx)
    case "doc":
        return tg.generateDocTask(ctx)
    default:
        return nil, fmt.Errorf("unsupported artifact type: %s", ctx.ArtifactType)
    }
}

func (tg *TaskGenerator) generateCodeTask(ctx *ContextPackage) (*TaskTemplate, error) {
    instructions := fmt.Sprintf(`# Implement: %s

## Objective
Implement the code artifact defined in the specification below.

## Specification
%s

## Dependencies (Already Completed)
%s

## Constraints
%s

## Related Tests
%s

## Implementation Requirements
1. Write production-quality Go code
2. Follow project conventions and patterns
3. Ensure type safety and error handling
4. Write inline documentation for public APIs
5. Keep functions small and focused

`, ctx.ArtifactName, formatSpec(ctx.Spec), formatDependencies(ctx.Dependencies), formatConstraints(ctx.Constraints), formatTests(ctx.RelatedTests))
    
    acceptanceCriteria := []string{
        "Code compiles without errors",
        "All existing tests still pass",
        "New code passes type validation (ODD)",
        "Code follows project conventions",
        "Public functions have documentation",
    }
    
    // Add spec-specific criteria
    if req, ok := ctx.Spec["requirements"].([]interface{}); ok {
        for _, r := range req {
            if s, ok := r.(string); ok {
                acceptanceCriteria = append(acceptanceCriteria, s)
            }
        }
    }
    
    validationSteps := []string{
        "go build ./...",
        "go test ./...",
        "ssot validate " + ctx.ArtifactID,
    }
    
    return &TaskTemplate{
        Type:               "implement",
        Instructions:       instructions,
        AcceptanceCriteria: acceptanceCriteria,
        ValidationSteps:    validationSteps,
    }, nil
}

func (tg *TaskGenerator) generateTestTask(ctx *ContextPackage) (*TaskTemplate, error) {
    instructions := fmt.Sprintf(`# Write Tests: %s

## Objective
Write comprehensive tests for the code artifact.

## Code to Test
%s

## Test Requirements
%s

## Coverage Requirements
- Unit tests for all public functions
- Integration tests for critical paths
- Edge case coverage
- Error handling validation

`, ctx.ArtifactName, formatDependencies(ctx.Dependencies), formatSpec(ctx.Spec))
    
    acceptanceCriteria := []string{
        "All tests pass",
        "Code coverage >= 80%",
        "Tests are deterministic (no flakiness)",
        "Tests follow table-driven test pattern",
        "Tests include edge cases and error scenarios",
    }
    
    validationSteps := []string{
        "go test -v ./" + ctx.ArtifactID,
        "go test -race ./" + ctx.ArtifactID,
        "go test -cover ./" + ctx.ArtifactID,
    }
    
    return &TaskTemplate{
        Type:               "test",
        Instructions:       instructions,
        AcceptanceCriteria: acceptanceCriteria,
        ValidationSteps:    validationSteps,
    }, nil
}

func (tg *TaskGenerator) generateFeatureTask(ctx *ContextPackage) (*TaskTemplate, error) {
    instructions := fmt.Sprintf(`# Design Feature: %s

## Objective
Design the feature according to the specification and break it down into implementable artifacts.

## Feature Specification
%s

## Design Requirements
1. Break feature into:
   - Requirements (EARS notation)
   - Code artifacts (functions/packages)
   - Test artifacts
   - Documentation artifacts
2. Define relationships and dependencies
3. Create acceptance criteria for each artifact
4. Register all artifacts in SSOT

`, ctx.ArtifactName, formatSpec(ctx.Spec))
    
    acceptanceCriteria := []string{
        "Feature broken into requirements",
        "Each requirement in EARS format",
        "All artifacts defined in SSOT",
        "Dependencies clearly mapped",
        "Acceptance criteria defined for each artifact",
    }
    
    validationSteps := []string{
        "ssot query --feature=" + ctx.ArtifactID,
        "ssot validate-structure " + ctx.ArtifactID,
    }
    
    return &TaskTemplate{
        Type:               "design",
        Instructions:       instructions,
        AcceptanceCriteria: acceptanceCriteria,
        ValidationSteps:    validationSteps,
    }, nil
}

func (tg *TaskGenerator) generateDocTask(ctx *ContextPackage) (*TaskTemplate, error) {
    instructions := fmt.Sprintf(`# Document: %s

## Objective
Write clear, accurate documentation for the artifact.

## Artifact to Document
%s

## Documentation Requirements
- Clear purpose statement
- Usage examples
- API reference (if applicable)
- Integration guide (if applicable)
- Troubleshooting section

`, ctx.ArtifactName, formatDependencies(ctx.Dependencies))
    
    acceptanceCriteria := []string{
        "Documentation is clear and accurate",
        "Examples are runnable",
        "Markdown formatting is correct",
        "Links are valid",
        "Documentation validates (if schema exists)",
    }
    
    return &TaskTemplate{
        Type:               "document",
        Instructions:       instructions,
        AcceptanceCriteria: acceptanceCriteria,
        ValidationSteps:    []string{},
    }, nil
}

// Helper formatters
func formatSpec(spec map[string]interface{}) string {
    // Convert spec to readable format
    var parts []string
    for k, v := range spec {
        parts = append(parts, fmt.Sprintf("- %s: %v", k, v))
    }
    return strings.Join(parts, "\n")
}

func formatDependencies(deps []ContextArtifact) string {
    if len(deps) == 0 {
        return "(None)"
    }
    
    var parts []string
    for _, dep := range deps {
        parts = append(parts, fmt.Sprintf("- %s (%s): %s", dep.Name, dep.Type, dep.Location))
    }
    return strings.Join(parts, "\n")
}

func formatConstraints(constraints []string) string {
    if len(constraints) == 0 {
        return "(None)"
    }
    
    var parts []string
    for _, c := range constraints {
        parts = append(parts, fmt.Sprintf("- %s", c))
    }
    return strings.Join(parts, "\n")
}

func formatTests(tests []ContextArtifact) string {
    if len(tests) == 0 {
        return "(None defined yet)"
    }
    
    var parts []string
    for _, test := range tests {
        parts = append(parts, fmt.Sprintf("- %s: %s", test.Name, test.Location))
    }
    return strings.Join(parts, "\n")
}
```

### Step 4: Task Execution & Logging

**Create:** `pkg/ssot/task_execution.go`

```go
package ssot

import (
    "context"
    "encoding/json"
    "time"
)

type AgentTask struct {
    ID                 string                 `json:"id"`
    ArtifactID         string                 `json:"artifact_id"`
    TaskType           string                 `json:"task_type"`
    Context            *ContextPackage        `json:"context"`
    AcceptanceCriteria []string               `json:"acceptance_criteria"`
    ValidationSteps    []string               `json:"validation_steps"`
    Status             string                 `json:"status"`
    Result             map[string]interface{} `json:"result,omitempty"`
    Error              string                 `json:"error,omitempty"`
    CreatedAt          time.Time              `json:"created_at"`
    StartedAt          *time.Time             `json:"started_at,omitempty"`
    CompletedAt        *time.Time             `json:"completed_at,omitempty"`
}

// CreateTask saves a task to SSOT
func (tg *TaskGenerator) CreateTask(ctx context.Context, task *AgentTask) error {
    contextJSON, _ := json.Marshal(task.Context)
    criteriaJSON, _ := json.Marshal(task.AcceptanceCriteria)
    
    _, err := tg.ssot.db.ExecContext(ctx, `
        INSERT INTO agent_tasks (
            id, artifact_id, task_type, context, acceptance_criteria,
            status, created_at
        ) VALUES (?, ?, ?, ?, ?, ?, ?)
    `, task.ID, task.ArtifactID, task.TaskType, contextJSON, criteriaJSON,
       task.Status, task.CreatedAt)
    
    return err
}

// CompleteTask marks a task as complete and logs results
func (tg *TaskGenerator) CompleteTask(ctx context.Context, taskID string, result map[string]interface{}) error {
    resultJSON, _ := json.Marshal(result)
    now := time.Now()
    
    tx, err := tg.ssot.db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()
    
    // Update task
    _, err = tx.ExecContext(ctx, `
        UPDATE agent_tasks
        SET status = 'completed', result = ?, completed_at = ?
        WHERE id = ?
    `, resultJSON, now, taskID)
    if err != nil {
        return err
    }
    
    // Get artifact ID
    var artifactID string
    err = tx.QueryRowContext(ctx, "SELECT artifact_id FROM agent_tasks WHERE id = ?", taskID).Scan(&artifactID)
    if err != nil {
        return err
    }
    
    // Update artifact state
    err = tg.ssot.UpdateArtifactStateInTx(ctx, tx, artifactID, "completed", "Agent task completed", "agent")
    if err != nil {
        return err
    }
    
    return tx.Commit()
}
```

### Step 5: CLI Integration

**Create:** `cmd/cli/generate_tasks.go`

```go
package main

import (
    "context"
    "encoding/json"
    "fmt"
    "os"
    
    "github.com/seattled23/autocode-real/pkg/ssot"
    "github.com/spf13/cobra"
)

var generateTasksCmd = &cobra.Command{
    Use:   "generate-tasks",
    Short: "Generate agent tasks from SSOT",
    RunE: func(cmd *cobra.Command, args []string) error {
        ssotDB := cmd.Flag("ssot-db").Value.String()
        
        ssot, err := ssot.New(ssotDB)
        if err != nil {
            return err
        }
        defer ssot.Close()
        
        tg := ssot.NewTaskGenerator(ssot)
        
        // Find next work
        workItems, err := tg.FindNextWork(context.Background())
        if err != nil {
            return err
        }
        
        fmt.Printf("Found %d work items\n\n", len(workItems))
        
        // Generate tasks for actionable items
        var tasksGenerated int
        for _, item := range workItems {
            if !item.IsActionable {
                fmt.Printf("⏸️  %s - BLOCKED (waiting on: %v)\n", item.ArtifactName, item.BlockedBy)
                continue
            }
            
            // Build context
            ctx, err := tg.BuildContext(context.Background(), item.ArtifactID)
            if err != nil {
                fmt.Printf("❌ %s - Failed to build context: %v\n", item.ArtifactName, err)
                continue
            }
            
            // Generate task
            template, err := tg.GenerateTask(ctx)
            if err != nil {
                fmt.Printf("❌ %s - Failed to generate task: %v\n", item.ArtifactName, err)
                continue
            }
            
            // Save task
            task := &ssot.AgentTask{
                ID:                 generateID(),
                ArtifactID:         item.ArtifactID,
                TaskType:           template.Type,
                Context:            ctx,
                AcceptanceCriteria: template.AcceptanceCriteria,
                ValidationSteps:    template.ValidationSteps,
                Status:             "pending",
                CreatedAt:          time.Now(),
            }
            
            err = tg.CreateTask(context.Background(), task)
            if err != nil {
                fmt.Printf("❌ %s - Failed to save task: %v\n", item.ArtifactName, err)
                continue
            }
            
            // Write task to file
            taskFile := fmt.Sprintf("tasks/%s.json", task.ID)
            writeTaskFile(taskFile, template)
            
            fmt.Printf("✅ %s - Task generated: %s\n", item.ArtifactName, taskFile)
            tasksGenerated++
        }
        
        fmt.Printf("\n✅ Generated %d tasks\n", tasksGenerated)
        return nil
    },
}

func writeTaskFile(path string, template *ssot.TaskTemplate) error {
    os.MkdirAll("tasks", 0755)
    
    data, _ := json.MarshalIndent(template, "", "  ")
    return os.WriteFile(path, data, 0644)
}
```

## Workflow Integration

### Automatic Task Generation

**Create:** `.github/workflows/generate-tasks.yml`

```yaml
name: Generate Agent Tasks

on:
  schedule:
    - cron: '0 */6 * * *'  # Every 6 hours
  workflow_dispatch:

jobs:
  generate:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      
      - name: Setup Go
        uses: actions/setup-go@v4
      
      - name: Download SSOT database
        run: |
          # Download latest SSOT from artifact store
          
      - name: Generate tasks
        run: |
          ./bin/ssot generate-tasks --ssot-db=./ssot.db
      
      - name: Create GitHub Issues for Tasks
        run: |
          for task in tasks/*.json; do
            # Parse task and create GitHub issue
            gh issue create --title "$(jq -r '.Instructions' $task)" --body "$(jq -r '.AcceptanceCriteria | join("\n")' $task)"
          done
        env:
          GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
```

## Testing Strategy

### Unit Tests

```go
func TestTaskGenerator_FindNextWork(t *testing.T) {
    ssot := setupTestDB(t)
    defer ssot.Close()
    
    // Create test artifacts
    createTestArtifact(ssot, "feature-1", "feature", "pending")
    createTestArtifact(ssot, "code-1", "code", "pending")
    createTestArtifact(ssot, "code-2", "code", "completed")
    
    // Add dependency: code-1 depends on code-2
    ssot.CreateRelationship(context.Background(), "code-1", "code-2", "depends_on")
    
    tg := ssot.NewTaskGenerator(ssot)
    work, err := tg.FindNextWork(context.Background())
    
    assert.NoError(t, err)
    assert.Len(t, work, 2)  // feature-1 and code-1
    
    // code-1 should not be actionable (blocked by code-2)
    var code1 *ssot.WorkItem
    for _, item := range work {
        if item.ArtifactID == "code-1" {
            code1 = item
            break
        }
    }
    
    assert.NotNil(t, code1)
    assert.False(t, code1.IsActionable)
    assert.Contains(t, code1.BlockedBy, "code-2")
}
```

## Validation Checklist

- [ ] Task query engine works
- [ ] Context builder creates minimal packages
- [ ] Task templates generate correctly
- [ ] Tasks save to SSOT database
- [ ] Task completion updates artifact states
- [ ] CLI commands work
- [ ] GitHub workflow integration works
- [ ] Unit tests pass
- [ ] Integration tests pass

## Success Criteria

When complete:
1. Query SSOT → Get list of actionable work
2. Generate task → Minimal context package created
3. Task includes clear acceptance criteria
4. Task completion auto-updates SSOT
5. Validation results logged automatically
6. Can query "what's next?" and get an answer

## Next Phase

Once Phase 4 is complete:
→ Proceed to `05-proof-of-concept.md` to validate end-to-end flow

---

**Key Insight:** Tasks are auto-generated from the SSOT truth, not from stale documentation. This ensures agents always work on the right thing with the right context.
