package review

import (
	"context"
	"testing"
)

// dummyAgent provides deterministic findings for testing
type dummyAgent struct {
	name             string
	description      string
	findings         []Finding
	instructionFile  string
}

func (d *dummyAgent) Name() string        { return d.name }
func (d *dummyAgent) Description() string { return d.description }
func (d *dummyAgent) InstructionFile() string { return d.instructionFile }
func (d *dummyAgent) Review(ctx context.Context, changeID string) (*Report, error) {
    r := &Report{
        Agent:     d.name,
        Change:    changeID,
        Timestamp: "2025-12-30T10:00:00Z",
        Findings:  d.findings,
    }
    // Ensure SeverityCounts populated for aggregator_phase2 which reads this field
    r.SeverityCounts = r.CountsBySeverity()
    r.Score = r.CalculateScore()
    r.Status = string(r.DetermineStatus())
    return r, nil
}

func TestAggregateReportsAndConflicts(t *testing.T) {
    t.Parallel()

    // Two agents that report the same issue with different severities
    a1 := &dummyAgent{
        name:        "gap-analysis",
        description: "Gap Analysis Agent",
        findings: []Finding{
            {ID: "1", Title: "Missing test specification", Severity: "HIGH", Description: "Spec tests missing"},
            {ID: "2", Title: "Unclear requirement", Severity: "MEDIUM"},
        },
		instructionFile: "testdata/instr_dummy.md",
    }
    a2 := &dummyAgent{
        name:        "capability-coverage",
        description: "Capability Coverage Agent",
        findings: []Finding{
            {ID: "1", Title: "Missing test specification", Severity: "CRITICAL", Description: "Blocking: tests absent"},
            {ID: "3", Title: "Placeholder spec", Severity: "LOW"},
        },
		instructionFile: "testdata/instr_dummy.md",
    }

    reg := NewRegistry()
    if err := reg.Register(a1); err != nil { t.Fatalf("register a1: %v", err) }
    if err := reg.Register(a2); err != nil { t.Fatalf("register a2: %v", err) }

    orch := NewOrchestrator(reg)

    // Build reports
    r1, _ := a1.Review(context.Background(), "change-x")
    r2, _ := a2.Review(context.Background(), "change-x")

    consolidated := orch.AggregateReports([]*Report{r1, r2})

    if len(consolidated.AgentsRun) != 2 {
        t.Fatalf("expected 2 agents run, got %d", len(consolidated.AgentsRun))
    }

    // Verify severity counts are summed
    counts := consolidated.ConsolidatedCounts
    if counts.Critical != 1 || counts.High != 1 || counts.Medium != 1 || counts.Low != 1 {
        t.Fatalf("unexpected counts: %+v", counts)
    }

    // Verify conflicts detected for same titled finding with differing severity
    if len(consolidated.Conflicts) != 1 {
        t.Fatalf("expected 1 conflict, got %d", len(consolidated.Conflicts))
    }
    conflict := consolidated.Conflicts[0]
    if conflict.SeverityDifference < 2 {
        t.Fatalf("expected severity difference >=2, got %d", conflict.SeverityDifference)
    }

    // Verify sorting places CRITICAL before HIGH
    if len(consolidated.AllFindings) < 2 {
        t.Fatalf("insufficient findings for sort test")
    }
    if consolidated.AllFindings[0].Severity != "CRITICAL" {
        t.Fatalf("expected first finding CRITICAL, got %s", consolidated.AllFindings[0].Severity)
    }
}
