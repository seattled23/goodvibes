package review_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/seattled23/goodvibes/legacy_openspec/review"
	_ "github.com/seattled23/goodvibes/legacy_openspec/review/agents"
)

func TestOrchestrator_MinimalSpecApproved(t *testing.T) {
	tmp := t.TempDir()
	changeID := "minimal-approved"
	changePath := filepath.Join(tmp, "openspec", "changes", changeID)
	if err := os.MkdirAll(filepath.Join(changePath, "specs", "comp"), 0o755); err != nil {
		t.Fatalf("mkdir failed: %v", err)
	}

	// Create a robust proposal (long enough and with required sections)
	proposal := "# Proposal\n\n## Why\nThis change addresses a user visible issue and includes detailed motivation so it is not considered too brief." +
		" This paragraph is long enough to avoid the too brief heuristic. It describes background, rationale and tradeoffs in sufficient detail.\n\n" +
		"## What\nWe add a minimal capability for testing the review pipeline.\n\n## Impact\nLow risk.\n"
	if err := os.WriteFile(filepath.Join(changePath, "proposal.md"), []byte(proposal), 0644); err != nil {
		t.Fatalf("write proposal failed: %v", err)
	}

	// Create tasks.md with structured tasks and effort
	tasks := "# Tasks\n\n## Task 1: Add spec\n- Effort: 1h\n- Dependencies: none\n"
	if err := os.WriteFile(filepath.Join(changePath, "tasks.md"), []byte(tasks), 0644); err != nil {
		t.Fatalf("write tasks failed: %v", err)
	}

	// Create a spec with delta header, requirement, scenario and acceptance
	spec := "# Comp\n\n## ADDED\n\n### REQ-001: THE SYSTEM SHALL do X\nThis requirement describes the desired behavior.\n\n#### Scenario:\n**GIVEN** a precondition\n**WHEN** the action occurs\n**THEN** the result occurs\n\n**ACCEPTANCE**: The system returns success and the state is updated.\n"
	if err := os.WriteFile(filepath.Join(changePath, "specs", "comp", "spec.md"), []byte(spec), 0644); err != nil {
		t.Fatalf("write spec failed: %v", err)
	}

	// Run orchestrator
	orig, _ := os.Getwd()
	defer os.Chdir(orig)
	os.Chdir(tmp)

	orch := review.NewOrchestrator(review.GlobalRegistry())
	cfg := &review.OrchestratorConfig{Agents: []string{}, Parallel: false}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	res, err := orch.Review(ctx, changeID, cfg)
	if err != nil {
		t.Fatalf("orchestrator review failed: %v", err)
	}

	b, _ := json.MarshalIndent(res, "", "  ")
	t.Logf("Consolidated report:\n%s", string(b))

	if res.OverallStatus != review.StatusApproved {
		t.Fatalf("expected APPROVED but got %s (score: %d)", res.OverallStatus, res.OverallScore)
	}
}
