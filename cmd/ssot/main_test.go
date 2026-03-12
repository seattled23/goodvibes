package main

import (
	"strings"
	"testing"
)

func TestVersionVariable(t *testing.T) {
	if version == "" {
		t.Error("version variable should not be empty")
	}
}

func TestRootCommandExists(t *testing.T) {
	if rootCmd == nil {
		t.Fatal("rootCmd should not be nil")
	}

	if rootCmd.Use != "ssot" {
		t.Errorf("expected Use to be 'ssot', got %s", rootCmd.Use)
	}
}

func TestRootCommandHasRequiredFields(t *testing.T) {
	if rootCmd.Short == "" {
		t.Error("Short description should not be empty")
	}

	if rootCmd.Long == "" {
		t.Error("Long description should not be empty")
	}

	// Check for SSOT content (case insensitive)
	longLower := strings.ToLower(rootCmd.Long)
	if !strings.Contains(longLower, "ssot") && !strings.Contains(longLower, "single source of truth") {
		t.Error("Long description should mention SSOT or Single Source of Truth")
	}
}

func TestVersionCommandExists(t *testing.T) {
	found := false
	for _, cmd := range rootCmd.Commands() {
		if cmd.Name() == "version" {
			found = true
			if cmd.Short == "" {
				t.Error("version command should have Short description")
			}
			break
		}
	}

	if !found {
		t.Error("version command not found in root commands")
	}
}

func TestPersistentFlagsExist(t *testing.T) {
	// Test db flag
	dbFlag := rootCmd.PersistentFlags().Lookup("db")
	if dbFlag == nil {
		t.Error("db flag should be registered")
	} else {
		if dbFlag.DefValue != "./ssot.db" {
			t.Errorf("db flag default should be './ssot.db', got %s", dbFlag.DefValue)
		}
	}

	// Test verbose flag
	verboseFlag := rootCmd.PersistentFlags().Lookup("verbose")
	if verboseFlag == nil {
		t.Error("verbose flag should be registered")
	} else {
		if verboseFlag.DefValue != "false" {
			t.Errorf("verbose flag default should be 'false', got %s", verboseFlag.DefValue)
		}
	}
}

func TestInitFunction(t *testing.T) {
	// Test that init() was called (version command should be registered)
	found := false
	for _, cmd := range rootCmd.Commands() {
		if cmd.Name() == "version" {
			found = true
			break
		}
	}

	if !found {
		t.Error("init() should have registered version command")
	}
}

func TestRootCommandVersion(t *testing.T) {
	if rootCmd.Version != version {
		t.Errorf("rootCmd.Version should be %s, got %s", version, rootCmd.Version)
	}
}
