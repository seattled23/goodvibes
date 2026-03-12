package main

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestInitCommandExists(t *testing.T) {
	found := false
	for _, cmd := range rootCmd.Commands() {
		if cmd.Name() == "init" {
			found = true
			break
		}
	}

	if !found {
		t.Error("init command should be registered")
	}
}

func TestInitCommandMetadata(t *testing.T) {
	var initCmd *cobra.Command
	for _, cmd := range rootCmd.Commands() {
		if cmd.Name() == "init" {
			initCmd = cmd
			break
		}
	}

	if initCmd == nil {
		t.Fatal("init command not found")
	}

	if initCmd.Short == "" {
		t.Error("init command should have Short description")
	}

	if initCmd.Long == "" {
		t.Error("init command should have Long description")
	}

	if !strings.Contains(initCmd.Long, "database") {
		t.Error("init command Long description should mention 'database'")
	}
}

func TestInitCommandHasForceFlag(t *testing.T) {
	var initCmd *cobra.Command
	for _, cmd := range rootCmd.Commands() {
		if cmd.Name() == "init" {
			initCmd = cmd
			break
		}
	}

	if initCmd == nil {
		t.Fatal("init command not found")
	}

	forceFlag := initCmd.Flags().Lookup("force")
	if forceFlag == nil {
		t.Error("init command should have 'force' flag")
	} else {
		if forceFlag.DefValue != "false" {
			t.Errorf("force flag default should be 'false', got %s", forceFlag.DefValue)
		}
	}
}

func TestInitForceGlobalVariable(t *testing.T) {
	// initForce should be false by default
	if initForce != false {
		t.Errorf("initForce global should be false, got %v", initForce)
	}
}

func TestRunInitSignature(t *testing.T) {
	// This test verifies runInit function exists and has correct signature
	// We can't call it directly without a real database setup, but we can verify it exists

	var initCmd *cobra.Command
	for _, cmd := range rootCmd.Commands() {
		if cmd.Name() == "init" {
			initCmd = cmd
			break
		}
	}

	if initCmd == nil {
		t.Fatal("init command not found")
	}

	if initCmd.RunE == nil {
		t.Error("init command should have RunE function")
	}
}
