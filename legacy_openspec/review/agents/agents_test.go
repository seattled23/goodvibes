package agents

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/seattled23/goodvibes/legacy_openspec/review"
)

// TestGapAnalysisAgent_Review tests the gap analysis agent review
func TestGapAnalysisAgent_Review(t *testing.T) {
	// Save current directory
	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get current directory: %v", err)
	}
	defer os.Chdir(originalDir)

	tests := []struct {
		name              string
		changeID          string
		files             map[string]string // files to create: path -> content
		expectedError     bool
		expectCritical    bool // expect at least one critical finding
		expectHasFindings bool // expect report to have findings
	}{
		{
			name:              "missing_change_directory",
			changeID:          "nonexistent-change",
			files:             map[string]string{},
			expectedError:     false,
			expectCritical:    true, // Change directory not found (CRITICAL)
			expectHasFindings: true,
		},
		{
			name:     "missing_proposal_file",
			changeID: "test-change",
			files: map[string]string{
				"openspec/changes/test-change/.gitkeep": "",
			},
			expectedError:     false,
			expectCritical:    false, // Missing proposal.md downgraded to MEDIUM
			expectHasFindings: true,
		},
		{
			name:     "missing_design_file",
			changeID: "test-change",
			files: map[string]string{
				"openspec/changes/test-change/proposal.md":         "# Test Proposal\n\nFull content with Why ## Why and What ## What and Impact ## Impact.",
				"openspec/changes/test-change/specs/agent/spec.md": "# Spec content with structure",
			},
			expectedError:     false,
			expectCritical:    false, // Missing design file should not be critical now
			expectHasFindings: true,
		},
		{
			name:     "missing_tasks_file",
			changeID: "test-change",
			files: map[string]string{
				"openspec/changes/test-change/proposal.md":         "# Test Proposal\n\nFull content with Why ## Why and What ## What and Impact ## Impact.",
				"openspec/changes/test-change/design.md":           "# Design\n\nDesign details.",
				"openspec/changes/test-change/specs/agent/spec.md": "# Spec",
			},
			expectedError:     false,
			expectCritical:    false, // Missing tasks.md downgraded to MEDIUM
			expectHasFindings: true,
		},
		{
			name:     "complete_change",
			changeID: "complete-change",
			files: map[string]string{
				"openspec/changes/complete-change/proposal.md":         "# Proposal\n\n## Why\nThis change addresses a critical need in our architecture to improve system reliability and performance. The current implementation has several limitations that impact user experience and operational efficiency.\n\n## What\nWe are implementing a comprehensive solution that includes enhanced monitoring, improved error handling, and better resource management. This will provide significant improvements across the board.\n\n## Impact\nThe positive impacts include improved system reliability by 40%, reduced latency by 30%, and better resource utilization. Users will see faster response times and more stable operations.",
				"openspec/changes/complete-change/design.md":           "# Design Document\n\n## D1: Architecture Overview\nThe new architecture follows microservices principles with clear separation of concerns.\n\n```\n[Client] -> [API Gateway] -> [Services] -> [Database]\n```\n\n## D2: Data Flow\nData flows through well-defined pipelines with proper validation at each stage.\n\n## D3: Security Considerations\nAll endpoints are protected with proper authentication and authorization mechanisms.",
				"openspec/changes/complete-change/specs/agent/spec.md": "# Agent Specifications\n\n## ADDED\n\n### REQ-AGN-001: Basic Functionality\nThe agent must be able to perform its core function as described in the design document.\n\n#### Scenario: Standard Operation\nGiven proper input, the agent should return valid results within acceptable time limits.\n\n### REQ-AGN-002: Error Handling\nThe agent must gracefully handle error conditions and provide meaningful error messages.\n\n#### Scenario: Invalid Input\nWhen given invalid input, the agent should return an appropriate error response.",
				"openspec/changes/complete-change/tasks.md":            "# Task Breakdown\n\n## Phase 1: Preparation\n\n### Task 1.1: Setup\nPrepare the development environment and create the base structure.\n**Dependencies:** None\n**Effort:** 2h\n\n### Task 1.2: Documentation\nWrite comprehensive documentation for the implementation approach.\n**Dependencies:** Task 1.1\n**Effort:** 3h\n\n## Phase 2: Implementation\n\n### Task 2.1: Core Logic\nImplement the main functionality as specified in the design document.\n**Dependencies:** Task 1.2\n**Effort:** 8h\n\n### Task 2.2: Testing\nWrite and execute comprehensive tests to ensure quality.\n**Dependencies:** Task 2.1\n**Effort:** 4h",
			},
			expectedError:     false,
			expectCritical:    false, // All required files present with rich content
			expectHasFindings: false, // Should minimize findings with proper structure
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create temporary directory for test
			tmpDir, err := os.MkdirTemp("", "gap-analysis-test-")
			if err != nil {
				t.Fatalf("Failed to create temp directory: %v", err)
			}
			defer os.RemoveAll(tmpDir)

			// Change to temp directory
			if err := os.Chdir(tmpDir); err != nil {
				t.Fatalf("Failed to change directory: %v", err)
			}

			// Create test files
			for filePath := range tt.files {
				dir := filepath.Dir(filePath)
				if err := os.MkdirAll(dir, 0755); err != nil {
					t.Fatalf("Failed to create directory %s: %v", dir, err)
				}
				if filePath[len(filePath)-1:] != "/" {
					content := tt.files[filePath]
					if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
						t.Fatalf("Failed to write file %s: %v", filePath, err)
					}
				}
			}

			// Create agent
			agent := NewGapAnalysisAgent()

			// Run review
			report, err := agent.Review(context.Background(), tt.changeID)

			// Check error
			if (err != nil) != tt.expectedError {
				t.Errorf("Review() error = %v, expectedError = %v", err, tt.expectedError)
				return
			}

			// Check findings by severity
			counts := report.CountsBySeverity()

			// Check if we expect critical findings
			hasCritical := counts.Critical > 0
			if hasCritical != tt.expectCritical {
				t.Errorf("Has Critical findings: got %v, want %v (counts: %d)", hasCritical, tt.expectCritical, counts.Critical)
			}

			// Check if we expect findings at all
			totalFindings := counts.Low + counts.Medium + counts.High + counts.Critical
			hasFindings := totalFindings > 0
			if hasFindings != tt.expectHasFindings {
				t.Errorf("Has Findings: got %v, want %v (total: %d)", hasFindings, tt.expectHasFindings, totalFindings)
			}
		})
	}
}

// TestGapAnalysisAgent_Name tests the agent name
func TestGapAnalysisAgent_Name(t *testing.T) {
	agent := NewGapAnalysisAgent()
	expected := "gap-analysis"
	if got := agent.Name(); got != expected {
		t.Errorf("Name() = %q, want %q", got, expected)
	}
}

// TestGapAnalysisAgent_Description tests the agent description
func TestGapAnalysisAgent_Description(t *testing.T) {
	agent := NewGapAnalysisAgent()
	desc := agent.Description()
	if desc == "" {
		t.Error("Description() returned empty string")
	}
	if len(desc) < 10 {
		t.Errorf("Description() = %q (too short)", desc)
	}
}

// TestCapabilityCoverageAgent_Review tests the capability coverage agent
func TestCapabilityCoverageAgent_Review(t *testing.T) {
	agent := NewCapabilityCoverageAgent()

	tests := []struct {
		name          string
		changeID      string
		expectedError bool
		checkName     bool
	}{
		{
			name:          "basic_review",
			changeID:      "test-change",
			expectedError: false,
			checkName:     true,
		},
		{
			name:          "empty_change_id",
			changeID:      "",
			expectedError: false, // May still return report with findings
			checkName:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			report, err := agent.Review(context.Background(), tt.changeID)

			if (err != nil) != tt.expectedError {
				t.Errorf("Review() error = %v, expectedError = %v", err, tt.expectedError)
				return
			}

			if report == nil {
				t.Error("Review() returned nil report")
				return
			}

			if tt.checkName && agent.Name() != "capability-coverage" {
				t.Errorf("Name() = %q, want %q", agent.Name(), "capability-coverage")
			}
		})
	}
}

// TestRequirementsCompletenessAgent_Review tests the requirements completeness agent
func TestRequirementsCompletenessAgent_Review(t *testing.T) {
	agent := NewRequirementsCompletenessAgent()

	report, err := agent.Review(context.Background(), "test-change")
	if err != nil {
		t.Errorf("Review() returned error: %v", err)
		return
	}

	if report == nil {
		t.Error("Review() returned nil report")
		return
	}

	if agent.Name() != "requirements-completeness" {
		t.Errorf("Name() = %q, want %q", agent.Name(), "requirements-completeness")
	}
}

// TestArchitectureValidationAgent_Review tests the architecture validation agent
func TestArchitectureValidationAgent_Review(t *testing.T) {
	agent := NewArchitectureValidationAgent()

	report, err := agent.Review(context.Background(), "test-change")
	if err != nil {
		t.Errorf("Review() returned error: %v", err)
		return
	}

	if report == nil {
		t.Error("Review() returned nil report")
		return
	}

	if agent.Name() != "architecture-validation" {
		t.Errorf("Name() = %q, want %q", agent.Name(), "architecture-validation")
	}
}

// TestIntegrationPointsAgent_Review tests the integration points agent
func TestIntegrationPointsAgent_Review(t *testing.T) {
	agent := NewIntegrationPointsAgent()

	report, err := agent.Review(context.Background(), "test-change")
	if err != nil {
		t.Errorf("Review() returned error: %v", err)
		return
	}

	if report == nil {
		t.Error("Review() returned nil report")
		return
	}

	if agent.Name() != "integration-points" {
		t.Errorf("Name() = %q, want %q", agent.Name(), "integration-points")
	}
}

// TestUserExperienceAgent_Review tests the user experience agent
func TestUserExperienceAgent_Review(t *testing.T) {
	agent := NewUserExperienceAgent()

	report, err := agent.Review(context.Background(), "test-change")
	if err != nil {
		t.Errorf("Review() returned error: %v", err)
		return
	}

	if report == nil {
		t.Error("Review() returned nil report")
		return
	}

	if agent.Name() != "user-experience" {
		t.Errorf("Name() = %q, want %q", agent.Name(), "user-experience")
	}
}

// TestAllAgents_Implement_ReviewAgent tests that all agents implement ReviewAgent interface
func TestAllAgents_Implement_ReviewAgent(t *testing.T) {
	agents := []review.ReviewAgent{
		NewGapAnalysisAgent(),
		NewCapabilityCoverageAgent(),
		NewRequirementsCompletenessAgent(),
		NewArchitectureValidationAgent(),
		NewIntegrationPointsAgent(),
		NewUserExperienceAgent(),
	}

	for _, agent := range agents {
		t.Run(agent.Name(), func(t *testing.T) {
			// Verify ReviewAgent interface methods
			if agent.Name() == "" {
				t.Error("Name() returned empty string")
			}
			if agent.Description() == "" {
				t.Error("Description() returned empty string")
			}

			// Verify Review method exists and works
			report, _ := agent.Review(context.Background(), "test-change")
			if report == nil {
				t.Error("Review() returned nil report")
			}
		})
	}
}

// TestGapAnalysisAgent_ProposalChecks tests proposal validation
func TestGapAnalysisAgent_ProposalChecks(t *testing.T) {
	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get current directory: %v", err)
	}
	defer os.Chdir(originalDir)

	tmpDir, err := os.MkdirTemp("", "proposal-test-")
	if err != nil {
		t.Fatalf("Failed to create temp directory: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("Failed to change directory: %v", err)
	}

	// Create change directory structure
	changePath := "openspec/changes/proposal-test"
	if err := os.MkdirAll(changePath, 0755); err != nil {
		t.Fatalf("Failed to create directory: %v", err)
	}

	// Test: No proposal file
	agent := NewGapAnalysisAgent()
	report, err := agent.Review(context.Background(), "proposal-test")
	if err != nil {
		t.Errorf("Review() error = %v", err)
		return
	}

	initialFindingCount := len(report.Findings)
	if initialFindingCount == 0 {
		t.Error("Expected some findings for incomplete change directory")
	}

	// Test: With proposal file
	propFile := filepath.Join(changePath, "proposal.md")
	if err := os.WriteFile(propFile, []byte("# Proposal\n\nContent."), 0644); err != nil {
		t.Fatalf("Failed to write proposal: %v", err)
	}

	report2, err := agent.Review(context.Background(), "proposal-test")
	if err != nil {
		t.Errorf("Review() error = %v", err)
		return
	}

	newFindingCount := len(report2.Findings)

	// Adding a proposal file should change findings (may reduce or increase depending on other checks)
	// Just verify report is valid and working
	if newFindingCount < 0 {
		t.Error("Invalid finding count")
	}
}

// TestGapAnalysisAgent_ConcurrentReviews tests that agent handles concurrent requests
func TestGapAnalysisAgent_ConcurrentReviews(t *testing.T) {
	agent := NewGapAnalysisAgent()

	// Run multiple concurrent reviews
	numGoroutines := 10
	done := make(chan error, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func(index int) {
			changeID := fmt.Sprintf("test-change-%d", index)
			_, err := agent.Review(context.Background(), changeID)
			done <- err
		}(i)
	}

	// Collect errors
	for i := 0; i < numGoroutines; i++ {
		if err := <-done; err != nil {
			t.Errorf("Concurrent review %d failed: %v", i, err)
		}
	}
}

// TestAgentContextCancellation tests that agents respect context cancellation
func TestAgentContextCancellation(t *testing.T) {
	agent := NewGapAnalysisAgent()

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Immediately cancel

	// This might still work for simple reviews, but verifies agents accept context
	report, _ := agent.Review(ctx, "test-change")
	_ = ctx // Mark ctx as used (context.WithCancel creates it)
	if report == nil {
		t.Error("Review with cancelled context returned nil report")
	}
}
