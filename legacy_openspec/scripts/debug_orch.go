//go:build ignore || tools
// +build ignore tools

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/seattled23/goodvibes/legacy_openspec/review"
	_ "github.com/seattled23/goodvibes/legacy_openspec/review/agents"
)

func main() {
	fmt.Println("[debug] starting program")
	tmp := filepath.Join(os.TempDir(), "orch-debug")
	os.RemoveAll(tmp)
	changePath := filepath.Join(tmp, "openspec", "changes", "cli-pass")
	if err := os.MkdirAll(filepath.Join(changePath, "specs", "comp"), 0o755); err != nil {
		fmt.Printf("mkdir failed: %v\n", err)
		os.Exit(2)
	}
	spec := "# Comp\n### REQ-001: THE SYSTEM SHALL do X\n#### Scenario:\n**GIVEN** x **WHEN** y **THEN** z\n"
	if err := os.WriteFile(filepath.Join(changePath, "specs", "comp", "spec.md"), []byte(spec), 0644); err != nil {
		fmt.Printf("write spec failed: %v\n", err)
		os.Exit(2)
	}

	// ensure we run from tmp
	cwd, _ := os.Getwd()
	defer os.Chdir(cwd)
	os.Chdir(tmp)

	fmt.Println("[debug] creating orchestrator")
	orch := review.NewOrchestrator(review.GlobalRegistry())
	cfg := &review.OrchestratorConfig{Agents: []string{}, Parallel: false}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Println("[debug] running orch.Review")
	res, err := orch.Review(ctx, "cli-pass", cfg)
	if err != nil {
		fmt.Printf("orchestrator review failed: %v\n", err)
		os.Exit(3)
	}

	fmt.Println("[debug] marshaling report")
	b, _ := json.MarshalIndent(res, "", "  ")
	fmt.Printf("ConsolidatedReport:\n%s\n", string(b))

	fmt.Printf("[debug] overall status: %s, score: %d\n", res.OverallStatus, res.OverallScore)
	if res.OverallStatus == review.StatusBlocked {
		fmt.Printf("Result BLOCKED, exiting 1\n")
		os.Exit(1)
	}

	fmt.Printf("Result OK\n")
}
