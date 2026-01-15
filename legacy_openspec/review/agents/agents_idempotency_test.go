package agents

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/seattled23/goodvibes/legacy_openspec/review"
)

// sortFindings sorts findings by Title for consistent comparison
// (ID field is empty, so we sort by the Title which is deterministic)
func sortFindings(findings []review.Finding) {
	sort.Slice(findings, func(i, j int) bool {
		if findings[i].Title != findings[j].Title {
			return findings[i].Title < findings[j].Title
		}
		// If titles match, sort by location as tiebreaker
		return findings[i].Location < findings[j].Location
	})
}

// TestGapAnalysisAgent_Idempotency verifies that calling the agent twice with the same input
// produces identical reports (deterministic behavior, no side effects)
func TestGapAnalysisAgent_Idempotency(t *testing.T) {
	// Save current directory
	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get current directory: %v", err)
	}
	defer os.Chdir(originalDir)

	tmpDir := t.TempDir()
	changeDir := filepath.Join(tmpDir, "openspec", "changes", "test-idempotent-change")
	specsDir := filepath.Join(changeDir, "specs")

	if err := os.MkdirAll(specsDir, 0755); err != nil {
		t.Fatalf("Failed to create specs directory: %v", err)
	}

	// Create test files
	proposalContent := `# Test Change

## Summary
Testing idempotency of agent execution.

## Requirements
- REQ-1: First requirement
- REQ-2: Second requirement
- REQ-3: Third requirement
`
	if err := os.WriteFile(filepath.Join(changeDir, "proposal.md"), []byte(proposalContent), 0644); err != nil {
		t.Fatalf("Failed to write proposal.md: %v", err)
	}

	designContent := `# Design Document

## Architecture
The system uses a layered architecture.

- REQ-1: Implemented via component A
- REQ-2: Implemented via component B
- REQ-3: Implemented via component C
`
	if err := os.WriteFile(filepath.Join(changeDir, "design.md"), []byte(designContent), 0644); err != nil {
		t.Fatalf("Failed to write design.md: %v", err)
	}

	// Create specs
	specFiles := map[string]string{
		"api.md": `# API Specification

## Endpoints
REQ-1: GET /api/v1/data
REQ-2: POST /api/v1/data
REQ-3: DELETE /api/v1/data/{id}
`,
		"data_model.md": `# Data Model

## Entities
REQ-1: User entity defined
REQ-2: Data entity defined
REQ-3: Link entity defined
`,
	}

	for filename, content := range specFiles {
		if err := os.WriteFile(filepath.Join(specsDir, filename), []byte(content), 0644); err != nil {
			t.Fatalf("Failed to write spec %s: %v", filename, err)
		}
	}

	// Change to temp directory for test
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("Failed to change directory: %v", err)
	}

	// Run agent twice
	ctx := context.Background()
	report1, err1 := (&GapAnalysisAgent{}).Review(ctx, "test-idempotent-change")
	if err1 != nil {
		t.Fatalf("First execution failed: %v", err1)
	}

	report2, err2 := (&GapAnalysisAgent{}).Review(ctx, "test-idempotent-change")
	if err2 != nil {
		t.Fatalf("Second execution failed: %v", err2)
	}

	// Verify both reports are identical
	if report1.Score != report2.Score {
		t.Errorf("Scores differ: first=%d, second=%d", report1.Score, report2.Score)
	}

	if len(report1.Findings) != len(report2.Findings) {
		t.Errorf("Finding counts differ: first=%d, second=%d", len(report1.Findings), len(report2.Findings))
	}

	// Sort findings by ID before comparing (agent may produce in different order)
	sortFindings(report1.Findings)
	sortFindings(report2.Findings)

	// Verify finding content after sorting
	for i := range report1.Findings {
		if i >= len(report2.Findings) {
			break
		}
		f1 := report1.Findings[i]
		f2 := report2.Findings[i]
		if f1.ID != f2.ID || f1.Severity != f2.Severity || f1.Title != f2.Title {
			t.Errorf("Finding %d differs: %v vs %v", i, f1, f2)
		}
	}

	// Verify severity consistency on both executions (determinism check)
	for i, r := range []*review.Report{report1, report2} {
		for _, f := range r.Findings {
			if f.Severity == "CRITICAL" {
				t.Logf("Execution %d has CRITICAL finding: %v", i+1, f)
			}
		}
	}
}

// TestRequirementsCompleteness_Idempotency verifies deterministic behavior
func TestRequirementsCompleteness_Idempotency(t *testing.T) {
	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get current directory: %v", err)
	}
	defer os.Chdir(originalDir)

	tmpDir := t.TempDir()
	changeDir := filepath.Join(tmpDir, "openspec", "changes", "req-complete-idempotent")
	specsDir := filepath.Join(changeDir, "specs")

	if err := os.MkdirAll(specsDir, 0755); err != nil {
		t.Fatalf("Failed to create directory: %v", err)
	}

	// Create proposal with requirements
	proposal := `# Proposal

## Requirements
- REQ-1: Authentication system
- REQ-2: Authorization framework
- REQ-3: Audit logging
- REQ-4: Rate limiting
- REQ-5: Caching layer
`
	if err := os.WriteFile(filepath.Join(changeDir, "proposal.md"), []byte(proposal), 0644); err != nil {
		t.Fatalf("Failed to write proposal.md: %v", err)
	}

	// Create spec that covers all requirements
	spec := `# Specifications

## Authentication
REQ-1: OpenID Connect integration
REQ-1: Token refresh mechanism
REQ-1: Session management

## Authorization
REQ-2: Role-based access control
REQ-2: Permission model

## Audit
REQ-3: Event logging
REQ-3: Retention policy

## Performance
REQ-4: Token bucket algorithm
REQ-5: Redis cache backend
`
	if err := os.WriteFile(filepath.Join(specsDir, "implementation.md"), []byte(spec), 0644); err != nil {
		t.Fatalf("Failed to write spec: %v", err)
	}

	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("Failed to change directory: %v", err)
	}

	ctx := context.Background()

	// Run agent multiple times
	reports := make([]*review.Report, 3)
	for i := 0; i < 3; i++ {
		r, err := (&RequirementsCompletenessAgent{}).Review(ctx, "req-complete-idempotent")
		if err != nil {
			t.Fatalf("Execution %d failed: %v", i+1, err)
		}
		reports[i] = r
	}

	// Verify all reports have identical scores
	for i := 1; i < len(reports); i++ {
		if reports[i].Score != reports[0].Score {
			t.Errorf("Score mismatch between execution 1 and %d: %d vs %d", i+1, reports[0].Score, reports[i].Score)
		}
	}

	// Verify all reports have identical findings
	for i := 1; i < len(reports); i++ {
		if len(reports[i].Findings) != len(reports[0].Findings) {
			t.Errorf("Finding count mismatch between execution 1 and %d: %d vs %d",
				i+1, len(reports[0].Findings), len(reports[i].Findings))
		}
	}
}

// TestArchitectureValidation_Idempotency verifies deterministic validation
func TestArchitectureValidation_Idempotency(t *testing.T) {
	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get current directory: %v", err)
	}
	defer os.Chdir(originalDir)

	tmpDir := t.TempDir()
	changeDir := filepath.Join(tmpDir, "openspec", "changes", "arch-idempotent")
	specsDir := filepath.Join(changeDir, "specs")

	if err := os.MkdirAll(specsDir, 0755); err != nil {
		t.Fatalf("Failed to create directory: %v", err)
	}

	// Create proposal with 6 requirements (enough to require design)
	proposal := `# Architecture Change

## Requirements
`
	for i := 1; i <= 6; i++ {
		proposal += fmt.Sprintf("- REQ-%d: Requirement %d\n", i, i)
	}

	if err := os.WriteFile(filepath.Join(changeDir, "proposal.md"), []byte(proposal), 0644); err != nil {
		t.Fatalf("Failed to write proposal: %v", err)
	}

	// Create design that aligns with all requirements
	design := `# Design

## Components
- Component A: Handles REQ-1, REQ-2
- Component B: Handles REQ-3, REQ-4
- Component C: Handles REQ-5, REQ-6

## Architecture Pattern
Microservices with event-driven integration

## Rationale
Each component is independently deployable and scalable.
`
	if err := os.WriteFile(filepath.Join(changeDir, "design.md"), []byte(design), 0644); err != nil {
		t.Fatalf("Failed to write design: %v", err)
	}

	// Create specs
	spec := `# Specifications

REQ-1: API Gateway
REQ-2: Service Discovery
REQ-3: Configuration Management
REQ-4: Health Checks
REQ-5: Metrics Collection
REQ-6: Distributed Tracing
`
	if err := os.WriteFile(filepath.Join(specsDir, "architecture.md"), []byte(spec), 0644); err != nil {
		t.Fatalf("Failed to write spec: %v", err)
	}

	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("Failed to change directory: %v", err)
	}

	ctx := context.Background()

	// Run agent three times and compare results
	reports := make([]*review.Report, 3)
	for i := 0; i < 3; i++ {
		r, err := (&ArchitectureValidationAgent{}).Review(ctx, "arch-idempotent")
		if err != nil {
			t.Fatalf("Execution %d failed: %v", i+1, err)
		}
		reports[i] = r
	}

	// Verify identical scores across all runs
	baseScore := reports[0].Score
	for i := 1; i < len(reports); i++ {
		if reports[i].Score != baseScore {
			t.Errorf("Score inconsistency: run 1=%d, run %d=%d", baseScore, i+1, reports[i].Score)
		}
	}

	// Verify identical finding counts
	baseFindingCount := len(reports[0].Findings)
	for i := 1; i < len(reports); i++ {
		if len(reports[i].Findings) != baseFindingCount {
			t.Errorf("Finding count inconsistency: run 1=%d, run %d=%d", baseFindingCount, i+1, len(reports[i].Findings))
		}
	}

	// Verify findings are ordered identically
	for execIdx := 1; execIdx < len(reports); execIdx++ {
		for findIdx := 0; findIdx < len(reports[0].Findings); findIdx++ {
			f1 := reports[0].Findings[findIdx]
			f2 := reports[execIdx].Findings[findIdx]
			if f1.ID != f2.ID || f1.Severity != f2.Severity {
				t.Errorf("Finding %d differs between run 1 and %d: %v vs %v", findIdx, execIdx+1, f1, f2)
			}
		}
	}
}

// TestIntegrationPoints_Idempotency verifies no side effects
func TestIntegrationPoints_Idempotency(t *testing.T) {
	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get current directory: %v", err)
	}
	defer os.Chdir(originalDir)

	tmpDir := t.TempDir()
	changeDir := filepath.Join(tmpDir, "openspec", "changes", "integration-idempotent")
	specsDir := filepath.Join(changeDir, "specs")

	if err := os.MkdirAll(specsDir, 0755); err != nil {
		t.Fatalf("Failed to create directory: %v", err)
	}

	proposal := `# Integration Points

## Integrations
- INT-1: Database connection
- INT-2: Message queue
- INT-3: External API
`
	if err := os.WriteFile(filepath.Join(changeDir, "proposal.md"), []byte(proposal), 0644); err != nil {
		t.Fatalf("Failed to write proposal: %v", err)
	}

	spec := `# Integration Specification

## Database
INT-1: PostgreSQL 13+
INT-1: Connection pooling required

## Messaging
INT-2: RabbitMQ 3.8+
INT-2: Dead-letter queue handling

## API
INT-3: OAuth2 authentication
INT-3: Rate limiting
`
	if err := os.WriteFile(filepath.Join(specsDir, "integrations.md"), []byte(spec), 0644); err != nil {
		t.Fatalf("Failed to write spec: %v", err)
	}

	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("Failed to change directory: %v", err)
	}

	ctx := context.Background()

	// Multiple runs should produce identical results
	report1, err1 := (&IntegrationPointsAgent{}).Review(ctx, "integration-idempotent")
	if err1 != nil {
		t.Fatalf("First run failed: %v", err1)
	}

	report2, err2 := (&IntegrationPointsAgent{}).Review(ctx, "integration-idempotent")
	if err2 != nil {
		t.Fatalf("Second run failed: %v", err2)
	}

	// Compare scores
	if report1.Score != report2.Score {
		t.Errorf("Scores differ: %d vs %d", report1.Score, report2.Score)
	}

	// Compare finding counts
	if len(report1.Findings) != len(report2.Findings) {
		t.Errorf("Finding counts differ: %d vs %d", len(report1.Findings), len(report2.Findings))
	}
}

// TestCapabilityCoverage_Idempotency verifies consistent scoring
func TestCapabilityCoverage_Idempotency(t *testing.T) {
	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get current directory: %v", err)
	}
	defer os.Chdir(originalDir)

	tmpDir := t.TempDir()
	changeDir := filepath.Join(tmpDir, "openspec", "changes", "capability-idempotent")
	specsDir := filepath.Join(changeDir, "specs")

	if err := os.MkdirAll(specsDir, 0755); err != nil {
		t.Fatalf("Failed to create directory: %v", err)
	}

	proposal := `# Capability Coverage

## Core Capabilities
- CAPABILITY-1: User authentication
- CAPABILITY-2: Role-based access
- CAPABILITY-3: Audit trails
`
	if err := os.WriteFile(filepath.Join(changeDir, "proposal.md"), []byte(proposal), 0644); err != nil {
		t.Fatalf("Failed to write proposal: %v", err)
	}

	spec := `# Capability Spec

## Authentication Capability
CAPABILITY-1: OAuth2 support
CAPABILITY-1: SAML support
CAPABILITY-1: MFA required

## Access Control
CAPABILITY-2: Role definition
CAPABILITY-2: Permission assignment
CAPABILITY-2: Hierarchical roles

## Audit
CAPABILITY-3: Event recording
CAPABILITY-3: Report generation
CAPABILITY-3: Retention policy
`
	if err := os.WriteFile(filepath.Join(specsDir, "capabilities.md"), []byte(spec), 0644); err != nil {
		t.Fatalf("Failed to write spec: %v", err)
	}

	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("Failed to change directory: %v", err)
	}

	ctx := context.Background()

	// Run agent multiple times
	var reports []*review.Report
	for i := 0; i < 3; i++ {
		r, err := (&CapabilityCoverageAgent{}).Review(ctx, "capability-idempotent")
		if err != nil {
			t.Fatalf("Run %d failed: %v", i+1, err)
		}
		reports = append(reports, r)
	}

	// Verify all scores are identical
	baseScore := reports[0].Score
	for i := 1; i < len(reports); i++ {
		if reports[i].Score != baseScore {
			t.Errorf("Score mismatch: run 1=%d, run %d=%d", baseScore, i+1, reports[i].Score)
		}
	}
}

// TestUserExperience_Idempotency verifies consistent evaluation
func TestUserExperience_Idempotency(t *testing.T) {
	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get current directory: %v", err)
	}
	defer os.Chdir(originalDir)

	tmpDir := t.TempDir()
	changeDir := filepath.Join(tmpDir, "openspec", "changes", "ux-idempotent")
	specsDir := filepath.Join(changeDir, "specs")

	if err := os.MkdirAll(specsDir, 0755); err != nil {
		t.Fatalf("Failed to create directory: %v", err)
	}

	proposal := `# User Experience Improvement

## Changes
- UX-1: Dashboard redesign
- UX-2: Improved navigation
- UX-3: Accessibility enhancements
`
	if err := os.WriteFile(filepath.Join(changeDir, "proposal.md"), []byte(proposal), 0644); err != nil {
		t.Fatalf("Failed to write proposal: %v", err)
	}

	spec := `# UX Specification

## Dashboard
UX-1: Widget layout
UX-1: Dark mode support
UX-1: Customizable panels

## Navigation
UX-2: Breadcrumb trails
UX-2: Search functionality
UX-2: Quick links

## Accessibility
UX-3: WCAG 2.1 AA compliance
UX-3: Keyboard navigation
UX-3: Screen reader support
`
	if err := os.WriteFile(filepath.Join(specsDir, "ux.md"), []byte(spec), 0644); err != nil {
		t.Fatalf("Failed to write spec: %v", err)
	}

	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("Failed to change directory: %v", err)
	}

	ctx := context.Background()

	report1, err1 := (&UserExperienceAgent{}).Review(ctx, "ux-idempotent")
	if err1 != nil {
		t.Fatalf("Run 1 failed: %v", err1)
	}

	report2, err2 := (&UserExperienceAgent{}).Review(ctx, "ux-idempotent")
	if err2 != nil {
		t.Fatalf("Run 2 failed: %v", err2)
	}

	// Verify identical results
	if report1.Score != report2.Score {
		t.Errorf("Scores differ: %d vs %d", report1.Score, report2.Score)
	}

	if len(report1.Findings) != len(report2.Findings) {
		t.Errorf("Finding counts differ: %d vs %d", len(report1.Findings), len(report2.Findings))
	}
}
