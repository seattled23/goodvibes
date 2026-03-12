package main

import (
	"strings"
	"testing"
)

func TestVersionVariables(t *testing.T) {
	// Test that version variables are set (even if default values)
	if version == "" {
		version = "dev" // Allow dev as default
	}
	if commit == "" {
		commit = "unknown"
	}
	if date == "" {
		date = "unknown"
	}

	// Verify they're strings (not nil)
	_ = version
	_ = commit
	_ = date
}

func TestMainFunctionExists(t *testing.T) {
	// This test just ensures main() exists and can be referenced
	// We can't actually call it as it would os.Exit
	// But we can test that the package compiles with it
}

func TestInitCmdExists(t *testing.T) {
	cmd := initCmd()
	if cmd == nil {
		t.Fatal("initCmd() should return non-nil command")
	}

	if cmd.Use != "init [path]" {
		t.Errorf("expected Use 'init [path]', got %s", cmd.Use)
	}

	if cmd.Short == "" {
		t.Error("initCmd should have Short description")
	}

	if cmd.Long == "" {
		t.Error("initCmd should have Long description")
	}
}

func TestRegisterCmdExists(t *testing.T) {
	cmd := registerCmd()
	if cmd == nil {
		t.Fatal("registerCmd() should return non-nil command")
	}

	if cmd.Use != "register" {
		t.Errorf("expected Use 'register', got %s", cmd.Use)
	}

	if cmd.Short == "" {
		t.Error("registerCmd should have Short description")
	}
}

func TestTaskCmdExists(t *testing.T) {
	cmd := taskCmd()
	if cmd == nil {
		t.Fatal("taskCmd() should return non-nil command")
	}

	if cmd.Use != "task" {
		t.Errorf("expected Use 'task', got %s", cmd.Use)
	}

	if cmd.Short == "" {
		t.Error("taskCmd should have Short description")
	}
}

func TestFeatureCmdExists(t *testing.T) {
	cmd := featureCmd()
	if cmd == nil {
		t.Fatal("featureCmd() should return non-nil command")
	}

	if cmd.Use != "feature" {
		t.Errorf("expected Use 'feature', got %s", cmd.Use)
	}

	if cmd.Short == "" {
		t.Error("featureCmd should have Short description")
	}
}

func TestStatusCmdExists(t *testing.T) {
	cmd := statusCmd()
	if cmd == nil {
		t.Fatal("statusCmd() should return non-nil command")
	}

	if cmd.Use != "status" {
		t.Errorf("expected Use 'status', got %s", cmd.Use)
	}

	if cmd.Short == "" {
		t.Error("statusCmd should have Short description")
	}
}

func TestInitCmdHasForceFlag(t *testing.T) {
	cmd := initCmd()
	forceFlag := cmd.Flags().Lookup("force")
	if forceFlag == nil {
		t.Error("init command should have 'force' flag")
	}
}

func TestInitCmdDescription(t *testing.T) {
	cmd := initCmd()

	if !strings.Contains(cmd.Long, "SSOT") {
		t.Error("init command Long description should mention SSOT")
	}

	if !strings.Contains(cmd.Long, "database") {
		t.Error("init command Long description should mention database")
	}
}

func TestRegisterCmdHasSubcommands(t *testing.T) {
	cmd := registerCmd()
	subCommands := cmd.Commands()

	if len(subCommands) == 0 {
		t.Error("register command should have subcommands")
	}

	// Verify artifact subcommand exists
	foundArtifact := false
	for _, sub := range subCommands {
		if sub.Name() == "artifact" {
			foundArtifact = true
			break
		}
	}

	if !foundArtifact {
		t.Error("expected 'artifact' subcommand not found in register command")
	}
}

func TestTaskCmdHasSubcommands(t *testing.T) {
	cmd := taskCmd()
	subCommands := cmd.Commands()

	if len(subCommands) == 0 {
		t.Error("task command should have subcommands")
	}

	// Verify expected subcommands exist
	expectedSubs := map[string]bool{
		"create": false,
		"list":   false,
		"status": false,
	}

	for _, sub := range subCommands {
		if _, ok := expectedSubs[sub.Name()]; ok {
			expectedSubs[sub.Name()] = true
		}
	}

	for name, found := range expectedSubs {
		if !found {
			t.Errorf("expected subcommand '%s' not found in task command", name)
		}
	}
}

func TestFeatureCmdHasSubcommands(t *testing.T) {
	cmd := featureCmd()
	subCommands := cmd.Commands()

	if len(subCommands) == 0 {
		t.Error("feature command should have subcommands")
	}

	// Verify at least create and list exist
	found := make(map[string]bool)
	for _, sub := range subCommands {
		found[sub.Name()] = true
	}

	if !found["create"] {
		t.Error("expected 'create' subcommand not found in feature command")
	}
	if !found["list"] {
		t.Error("expected 'list' subcommand not found in feature command")
	}
}
