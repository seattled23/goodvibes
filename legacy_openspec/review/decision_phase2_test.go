package review

import (
	"testing"
)

func TestMakeApprovalDecision_DefaultThresholds(t *testing.T) {
    t.Parallel()

    orch := NewOrchestrator(NewRegistry())

    newReport := func() *ConsolidatedReport {
        return &ConsolidatedReport{
            AllFindings:        []Finding{},
            ConsolidatedCounts: SeverityCounts{},
        }
    }

    // Case 1: CRITICAL present -> BLOCKED
    cr := newReport()
    cr.AllFindings = []Finding{{ID: "c1", Title: "Critical issue", Severity: "CRITICAL"}}
    cr.ConsolidatedCounts = SeverityCounts{Critical: 1}
    d := orch.MakeApprovalDecision(cr, nil)
    if d.Status != "BLOCKED" {
        t.Fatalf("expected BLOCKED, got %s", d.Status)
    }

    // Case 2: High > threshold -> NEEDS_WORK
    hi := newReport()
    hi.AllFindings = []Finding{{ID: "h1", Title: "High issue", Severity: "HIGH"}}
    hi.ConsolidatedCounts = SeverityCounts{High: 3}
    d = orch.MakeApprovalDecision(hi, nil)
    if d.Status != "NEEDS_WORK" {
        t.Fatalf("expected NEEDS_WORK, got %s", d.Status)
    }

    // Case 3: Medium > threshold -> CONDITIONAL
    med := newReport()
    med.ConsolidatedCounts = SeverityCounts{Medium: 6}
    d = orch.MakeApprovalDecision(med, nil)
    if d.Status != "CONDITIONAL" {
        t.Fatalf("expected CONDITIONAL, got %s", d.Status)
    }

    // Case 4: Conflicts present -> CONDITIONAL
    conf := newReport()
    conf.Conflicts = []ConflictFinding{{Issue: "disagree", SeverityDifference: 2}}
    d = orch.MakeApprovalDecision(conf, nil)
    if d.Status != "CONDITIONAL" {
        t.Fatalf("expected CONDITIONAL for conflicts, got %s", d.Status)
    }

    // Case 5: Clean -> APPROVED
    clean := newReport()
    d = orch.MakeApprovalDecision(clean, nil)
    if d.Status != "APPROVED" {
        t.Fatalf("expected APPROVED, got %s", d.Status)
    }
}

func TestValidateDecision(t *testing.T) {
    t.Parallel()
    orch := NewOrchestrator(NewRegistry())
    good := &ApprovalDecision{Status: "APPROVED", Reason: "All good"}
    if err := orch.ValidateDecision(good); err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    bad := &ApprovalDecision{Status: "", Reason: "no status"}
    if err := orch.ValidateDecision(bad); err == nil {
        t.Fatalf("expected error for empty status")
    }
}
