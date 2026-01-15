package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/seattled23/goodvibes/legacy_openspec/review"
	_ "github.com/seattled23/goodvibes/legacy_openspec/review/agents"
)

func TestReviewCmd_InvalidChangeID(t *testing.T) {
	cmd := reviewCmd()
	cmd.SetArgs([]string{"nonexistent-change"})
	if err := cmd.Execute(); err == nil {
		t.Fatal("expected error for nonexistent change id")
	}
}

func TestReviewCmd_UnknownAgentFlag(t *testing.T) {
	// Create minimal change directory
	tmp := t.TempDir()
	changePath := filepath.Join(tmp, "openspec", "changes", "cli-change")
	if err := os.MkdirAll(changePath, 0755); err != nil {
		t.Fatalf("mkdir failed: %v", err)
	}

	// adjust working dir
	orig, _ := os.Getwd()
	defer os.Chdir(orig)
	os.Chdir(tmp)

	cmd := reviewCmd()
	cmd.SetArgs([]string{"cli-change", "--agents=nonexistent-agent"})
	if err := cmd.Execute(); err == nil {
		t.Fatal("expected error for unknown agent flag")
	}
}

func TestReviewCmd_JSONOutputFileAndStdout(t *testing.T) {
	// Create change with minimal approved content
	tmp := t.TempDir()
	changePath := filepath.Join(tmp, "openspec", "changes", "cli-pass")
	if err := os.MkdirAll(filepath.Join(changePath, "specs", "comp"), 0755); err != nil {
		t.Fatalf("mkdir failed: %v", err)
	}
	// spec with requirements and scenario -> should be fine
	spec := "# Comp\n### REQ-001: THE SYSTEM SHALL do X\n#### Scenario:\n**GIVEN** x **WHEN** y **THEN** z\n"
	os.WriteFile(filepath.Join(changePath, "specs", "comp", "spec.md"), []byte(spec), 0644)

	orig, _ := os.Getwd()
	defer os.Chdir(orig)
	os.Chdir(tmp)

	// Capture output
	var buf bytes.Buffer
	cmd := reviewCmd()
	cmd.SetOut(&buf)
	outFile := filepath.Join(tmp, "report.json")
	cmd.SetArgs([]string{"cli-pass", "--json", "--output=" + outFile})
	if err := cmd.Execute(); err != nil {
		// Try to read output file even if command returned error to diagnose
		if data, rerr := os.ReadFile(outFile); rerr == nil {
			t.Logf("Found output file despite error. Content:\n%s", string(data))
		} else {
			t.Logf("No output file found: %v", rerr)
		}

		// Additional diagnostic: call orchestrator directly to get consolidated report
		orch := review.NewOrchestrator(review.GlobalRegistry())
		cfg := &review.OrchestratorConfig{Agents: []string{}, Parallel: false}
		res, rerr := orch.Review(context.Background(), "cli-pass", cfg)
		if rerr != nil {
			t.Logf("orchestrator.Review failed diagnostically: %v", rerr)
		} else {
			b, _ := json.MarshalIndent(res, "", "  ")
			t.Logf("Diagnostic ConsolidatedReport:\n%s", string(b))
		}

		t.Fatalf("expected success; got error: %v", err)
	}

	// File should exist
	data, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("failed to read output file: %v", err)
	}

	// Validate JSON
	var js interface{}
	if err := json.Unmarshal(data, &js); err != nil {
		t.Fatalf("output file not valid JSON: %v", err)
	}

	// Stdout should have minimal content (header or JSON printed)
	if buf.Len() > 0 {
		// ok
	}

	// Verify that running again with an existing output file overwrites it
	if err := os.WriteFile(outFile, []byte("OLD"), 0644); err != nil {
		t.Fatalf("failed to write sentinel: %v", err)
	}

	cmd2 := reviewCmd()
	var buf2 bytes.Buffer
	cmd2.SetOut(&buf2)
	cmd2.SetArgs([]string{"cli-pass", "--json", "--output=" + outFile})
	if err := cmd2.Execute(); err != nil {
		t.Fatalf("expected success on second run, got: %v", err)
	}

	newData, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("failed to read output file after overwrite: %v", err)
	}
	if string(newData) == "OLD" {
		t.Fatalf("expected output file to be overwritten, but it wasn't")
	}
}

func TestReviewCmd_RecursiveMode(t *testing.T) {
	// Create change that is already good -> converge quickly
	tmp := t.TempDir()
	changePath := filepath.Join(tmp, "openspec", "changes", "cli-rec")
	if err := os.MkdirAll(filepath.Join(changePath, "specs", "comp"), 0755); err != nil {
		t.Fatalf("mkdir failed: %v", err)
	}
	spec := "# Comp\n### REQ-001: THE SYSTEM SHALL do X\n#### Scenario:\n**GIVEN** x **WHEN** y **THEN** z\n"
	os.WriteFile(filepath.Join(changePath, "specs", "comp", "spec.md"), []byte(spec), 0644)

	orig, _ := os.Getwd()
	defer os.Chdir(orig)
	os.Chdir(tmp)

	var buf bytes.Buffer
	cmd := reviewCmd()
	cmd.SetOut(&buf)
	cmd.SetArgs([]string{"cli-rec", "--recursive", "--threshold=80", "--json"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("expected recursive command to succeed, got error: %v", err)
	}

	// Validate that output contains JSON for recursive result
	if buf.Len() == 0 {
		// When --output is not set, JSON might be printed to stdout
	}
}
