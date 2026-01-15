package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/seattled23/goodvibes/legacy_openspec/review"
	_ "github.com/seattled23/goodvibes/legacy_openspec/review/agents"
)

func TestDebugReviewReport(t *testing.T) {
	changePath := filepath.Join("openspec", "changes", "cli-pass")
	// Create under repository openspec so agents find it during review
	if err := os.MkdirAll(filepath.Join(changePath, "specs", "comp"), 0o755); err != nil {
		t.Fatalf("mkdir failed: %v", err)
	}
	// Ensure cleanup after test
	t.Cleanup(func() {
		_ = os.RemoveAll(changePath)
	})
	// Create minimal spec
	spec := "# Comp\n### REQ-001: THE SYSTEM SHALL do X\n#### Scenario:\n**GIVEN** x **WHEN** y **THEN** z\n"
	if err := os.WriteFile(filepath.Join(changePath, "specs", "comp", "spec.md"), []byte(spec), 0644); err != nil {
		t.Fatalf("write spec failed: %v", err)
	}

	orch := review.NewOrchestrator(review.GlobalRegistry())
	cfg := &review.OrchestratorConfig{Agents: []string{}, Parallel: false}

	res, err := orch.Review(context.Background(), "cli-pass", cfg)
	if err != nil {
		t.Fatalf("orchestrator review failed: %v", err)
	}

	b, _ := json.MarshalIndent(res, "", "  ")
	t.Logf("ConsolidatedReport:\n%s", string(b))

	if res.OverallStatus == review.StatusBlocked {
		t.Fatalf("expected not blocked; got blocked. Report: %s", string(b))
	}
}
