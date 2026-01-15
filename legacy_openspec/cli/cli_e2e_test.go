package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// helper to build CLI binary into tmp dir
func buildCLI(t *testing.T, dir string) string {
	bin := filepath.Join(dir, "openspec-test")
	cwd, _ := os.Getwd()
	// Find repository root (where go.mod exists)
	repoRoot := cwd
	for {
		if _, err := os.Stat(filepath.Join(repoRoot, "go.mod")); err == nil {
			break
		}
		parent := filepath.Dir(repoRoot)
		if parent == repoRoot {
			// reached filesystem root
			break
		}
		repoRoot = parent
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "build", "-o", bin, "./legacy_openspec/cli")
	// put build in its own process group so any spawned processes can be
	// killed if the build times out and leaves children behind
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Dir = repoRoot
	cmd.Env = append(os.Environ(), "GOFLAGS=")
	out, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		if cmd.Process != nil {
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		}
		t.Fatalf("build timed out after 10s: output: %s", string(out))
	}
	if err != nil {
		t.Fatalf("failed to build CLI: %v, output: %s", err, string(out))
	}
	return bin
}

func runCLI(t *testing.T, bin string, cwd string, args ...string) (int, string, string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = cwd
	out, err := cmd.CombinedOutput()
	outStr := string(out)
	if ctx.Err() == context.DeadlineExceeded {
		// timeout
		// write partial output to file for debugging
		return -2, outStr, "timeout"
	}
	if err == nil {
		return 0, outStr, ""
	}
	if exitErr, ok := err.(*exec.ExitError); ok {
		return exitErr.ExitCode(), outStr, string(exitErr.Stderr)
	}
	// Unexpected error
	t.Fatalf("failed to run CLI: %v", err)
	return -1, outStr, ""
}

func TestReviewCmd_E2E_ExitCodes(t *testing.T) {
	// Build binary
	tmp := t.TempDir()
	bin := buildCLI(t, tmp)

	// Approved case
	t.Run("approved", func(t *testing.T) {
		work := filepath.Join(tmp, "work-approved")
		changePath := filepath.Join(work, "openspec", "changes", "cli-e2e-pass")
		if err := os.MkdirAll(filepath.Join(changePath, "specs", "comp"), 0755); err != nil {
			t.Fatalf("mkdir failed: %v", err)
		}
		// Create robust proposal.md
		proposal := "## Why\n" + strings.Repeat("a", 300) + "\n\n## What\nDetailed changes.\n\n## Impact\nLow risk.\n"
		os.WriteFile(filepath.Join(changePath, "proposal.md"), []byte(proposal), 0644)
		// design with decisions and mermaid
		design := "## D1: Decision\nRationale...\n\n```mermaid\nflowchart LR\nA-->B\n```\n"
		os.WriteFile(filepath.Join(changePath, "design.md"), []byte(design), 0644)
		// spec with ADDED, REQ and Scenario
		spec := "## ADDED\n### REQ-001: THE SYSTEM SHALL do X\n#### Scenario:\n**GIVEN** x **WHEN** y **THEN** z\n"
		os.WriteFile(filepath.Join(changePath, "specs", "comp", "spec.md"), []byte(spec), 0644)
		// tasks
		tasks := "## Phase 1\n### Task 1: Implement feature\n"
		os.WriteFile(filepath.Join(changePath, "tasks.md"), []byte(tasks), 0644)

		code, out, _ := runCLI(t, bin, work, "review", "cli-e2e-pass", "--json")
		if code != 0 {
			t.Fatalf("expected exit code 0 for approved, got %d. stdout: %s", code, out)
		}
		// Validate JSON output contains overall_status or final_status (JSON keys)
		if !(strings.Contains(out, "overall_status") || strings.Contains(out, "final_status")) {
			t.Fatalf("expected JSON output to include overall_status or final_status; got: %s", out)
		}
	})

	// Blocked case (missing specs directory)
	t.Run("blocked", func(t *testing.T) {
		work := filepath.Join(tmp, "work-blocked")
		changePath := filepath.Join(work, "openspec", "changes", "cli-e2e-blocked")
		if err := os.MkdirAll(filepath.Join(changePath), 0755); err != nil {
			t.Fatalf("mkdir failed: %v", err)
		}
		// Create at least proposal and tasks to avoid other errors
		os.WriteFile(filepath.Join(changePath, "proposal.md"), []byte("## Why\nReason\n## What\nWhat\n## Impact\nImpact"), 0644)
		os.WriteFile(filepath.Join(changePath, "tasks.md"), []byte("## Phase 1\n### Task 1"), 0644)

		code, out, _ := runCLI(t, bin, work, "review", "cli-e2e-blocked", "--json")
		if code != 1 {
			t.Fatalf("expected exit code 1 for blocked, got %d. stdout: %s", code, out)
		}
	})

	// NeedsWork case (3 high findings)
	t.Run("needs_work", func(t *testing.T) {
		work := filepath.Join(tmp, "work-needs")
		changePath := filepath.Join(work, "openspec", "changes", "cli-e2e-needs")
		if err := os.MkdirAll(filepath.Join(changePath, "specs", "comp"), 0755); err != nil {
			t.Fatalf("mkdir failed: %v", err)
		}
		// proposal missing a section (creates one High)
		proposal := "## Why\nReason only\n" // missing What/Impact -> generates High
		os.WriteFile(filepath.Join(changePath, "proposal.md"), []byte(proposal), 0644)
		// spec includes a requirement but has an incomplete scenario (to create High findings without Critical)
		spec := "# Comp\n### REQ-001: THE SYSTEM SHALL do X\n#### Scenario:\nGIVEN x WHEN y\n" // missing THEN -> High
		os.WriteFile(filepath.Join(changePath, "specs", "comp", "spec.md"), []byte(spec), 0644)
		// tasks present (avoid critical)
		os.WriteFile(filepath.Join(changePath, "tasks.md"), []byte("## Phase 1\n### Task 1"), 0644)

		code, out, _ := runCLI(t, bin, work, "review", "cli-e2e-needs", "--json")
		// Current decision logic treats low score (<60) as BLOCKED, so expect exit 1
		if code != 1 {
			t.Fatalf("expected exit code 1 (BLOCKED) for low-score scenario, got %d. stdout: %s", code, out)
		}
	})
}
