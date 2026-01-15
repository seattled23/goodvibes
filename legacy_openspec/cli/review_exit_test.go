package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestReviewCmd_ReturnsExitErrorForBadChange(t *testing.T) {
	tmp := t.TempDir()
	changePath := filepath.Join(tmp, "openspec", "changes", "cli-bad")
	if err := os.MkdirAll(changePath, 0755); err != nil {
		t.Fatalf("mkdir failed: %v", err)
	}
	// create a deliberately too-brief proposal
	os.WriteFile(filepath.Join(changePath, "proposal.md"), []byte("short"), 0644)
	// no specs, no tasks

	orig, _ := os.Getwd()
	defer os.Chdir(orig)
	os.Chdir(tmp)

	var buf bytes.Buffer
	cmd := reviewCmd()
	cmd.SetOut(&buf)
	cmd.SetArgs([]string{"cli-bad", "--json", "--output=report.json"})
	err := cmd.Execute()
	if err == nil {
		t.Fatalf("expected error (NEEDS_WORK or BLOCKED) for bad change, got nil")
	}
	if _, ok := err.(*exitError); !ok {
		t.Fatalf("expected *exitError, got %T: %v", err, err)
	}
}
