package review

import (
	"context"
	"testing"
)

type fixedAgent struct {
	id              string
	out             *Report
	instructionFile string
}

func (f *fixedAgent) Name() string { return f.id }
func (f *fixedAgent) Description() string { return "fixed output" }
func (f *fixedAgent) InstructionFile() string { return f.instructionFile }
func (f *fixedAgent) Review(ctx context.Context, changeID string) (*Report, error) {
    // Return a deep copy to avoid shared slices
    cp := *f.out
    cp.Change = changeID
    cp.Agent = f.id
    // Ensure SeverityCounts consistent
    cp.SeverityCounts = cp.CountsBySeverity()
    cp.Score = cp.CalculateScore()
    cp.Status = string(cp.DetermineStatus())
    return &cp, nil
}

func TestOrchestratorIdempotencySequential(t *testing.T) {
    t.Parallel()
    reg := NewRegistry()
    r := &Report{
        Timestamp: "2025-12-30T10:00:00Z",
        Findings: []Finding{
            {ID: "1", Title: "Issue A", Severity: "HIGH"},
            {ID: "2", Title: "Issue B", Severity: "LOW"},
        },
    }
    a := &fixedAgent{id: "A", out: r, instructionFile: "testdata/instr_dummy.md"}
    if err := reg.Register(a); err != nil { t.Fatalf("register: %v", err) }

    orch := NewOrchestrator(reg)
    cfg := &OrchestratorConfig{Parallel: false}

    c1, err := orch.Review(context.Background(), "change-1", cfg)
    if err != nil { t.Fatalf("review 1: %v", err) }
    c2, err := orch.Review(context.Background(), "change-1", cfg)
    if err != nil { t.Fatalf("review 2: %v", err) }

    if c1.ConsolidatedCounts != c2.ConsolidatedCounts || c1.OverallScore != c2.OverallScore || c1.OverallStatus != c2.OverallStatus {
        t.Fatalf("non-idempotent results: %+v vs %+v", c1.ConsolidatedCounts, c2.ConsolidatedCounts)
    }
}

func TestOrchestratorIdempotencyParallel(t *testing.T) {
    t.Parallel()
    reg := NewRegistry()
    r := &Report{
        Timestamp: "2025-12-30T10:00:00Z",
        Findings: []Finding{{ID: "1", Title: "Issue A", Severity: "MEDIUM"}},
    }
    a := &fixedAgent{id: "A", out: r, instructionFile: "testdata/instr_dummy.md"}
    b := &fixedAgent{id: "B", out: r, instructionFile: "testdata/instr_dummy.md"}
    if err := reg.Register(a); err != nil { t.Fatalf("register a: %v", err) }
    if err := reg.Register(b); err != nil { t.Fatalf("register b: %v", err) }

    orch := NewOrchestrator(reg)
    cfg := &OrchestratorConfig{Parallel: true}

    c1, err := orch.Review(context.Background(), "change-2", cfg)
    if err != nil { t.Fatalf("review 1: %v", err) }
    c2, err := orch.Review(context.Background(), "change-2", cfg)
    if err != nil { t.Fatalf("review 2: %v", err) }

    if c1.ConsolidatedCounts != c2.ConsolidatedCounts || c1.OverallScore != c2.OverallScore || c1.OverallStatus != c2.OverallStatus {
        t.Fatalf("non-idempotent parallel results")
    }
}
