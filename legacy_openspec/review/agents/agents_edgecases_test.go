package agents_test

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/seattled23/goodvibes/legacy_openspec/review"
	_ "github.com/seattled23/goodvibes/legacy_openspec/review/agents"
)

// copyInstructionFiles copies instruction files from source to destination
func copyInstructionFiles(t *testing.T, dst string) {
	// Find project root by looking for go.mod
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("could not get working directory: %v", err)
	}
	
	// Search upward for go.mod to find project root
	projectRoot := cwd
	for {
		if _, err := os.Stat(filepath.Join(projectRoot, "go.mod")); err == nil {
			break
		}
		parent := filepath.Dir(projectRoot)
		if parent == projectRoot {
			t.Fatalf("could not find project root (go.mod)")
		}
		projectRoot = parent
	}
	
	srcInstrDir := filepath.Join(projectRoot, "openspec", "review-agents")
	dstInstrDir := filepath.Join(dst, "openspec", "review-agents")
	
	if err := os.MkdirAll(dstInstrDir, 0755); err != nil {
		t.Fatalf("mkdir instruction dir: %v", err)
	}
	
	files := []string{
		"gap-analysis.instructions.md",
		"capability-coverage.instructions.md",
		"requirements-completeness.instructions.md",
		"architecture-validation.instructions.md",
		"integration-points.instructions.md",
		"user-experience.instructions.md",
	}
	
	for _, fname := range files {
		src := filepath.Join(srcInstrDir, fname)
		dst := filepath.Join(dstInstrDir, fname)
		
		srcFile, err := os.Open(src)
		if err != nil {
			t.Logf("warning: could not open %s: %v", src, err)
			continue
		}
		defer srcFile.Close()
		
		dstFile, err := os.Create(dst)
		if err != nil {
			t.Fatalf("could not create %s: %v", dst, err)
		}
		defer dstFile.Close()
		
		if _, err := io.Copy(dstFile, srcFile); err != nil {
			t.Fatalf("could not copy %s: %v", fname, err)
		}
	}
}

func TestRequirementsCompleteness_TruncatedProposal(t *testing.T) {
	tmp := t.TempDir()
	copyInstructionFiles(t, tmp)
	
	changePath := filepath.Join(tmp, "openspec", "changes", "trunc-prop")
	if err := os.MkdirAll(filepath.Join(changePath, "specs", "comp"), 0755); err != nil {
		t.Fatalf("mkdir failed: %v", err)
	}
	// Truncated proposal (<200 chars)
	os.WriteFile(filepath.Join(changePath, "proposal.md"), []byte("short rationale"), 0644)
	// Add minimal spec
	spec := "# Comp\n### REQ-001: THE SYSTEM SHALL do X\n#### Scenario:\n**GIVEN** x **WHEN** y **THEN** z\n"
	os.WriteFile(filepath.Join(changePath, "specs", "comp", "spec.md"), []byte(spec), 0644)

	orig, _ := os.Getwd()
	defer os.Chdir(orig)
	os.Chdir(tmp)

	orch := review.NewOrchestrator(review.GlobalRegistry())
	cfg := &review.OrchestratorConfig{Agents: []string{"requirements-completeness"}, Parallel: false}
	res, err := orch.Review(context.Background(), "trunc-prop", cfg)
	if err != nil {
		t.Fatalf("orchestrator review failed: %v", err)
	}

	// Expect at least one HIGH finding about missing error handling specification
	// (Requirements-completeness agent prioritizes error handling gaps over proposal length)
	counts := res.ConsolidatedCounts
	if counts.High == 0 {
		// Log findings for diagnosis
		for _, f := range res.AllFindings {
			t.Logf("Finding: %s - %s (severity: %s)", f.Title, f.Description, f.Severity)
		}
		t.Fatalf("expected high findings for missing error handling, got: %+v", counts)
	}
}

func TestRequirementsCompleteness_MalformedSpec(t *testing.T) {
	tmp := t.TempDir()
	copyInstructionFiles(t, tmp)
	changePath := filepath.Join(tmp, "openspec", "changes", "malformed-spec")
	if err := os.MkdirAll(filepath.Join(changePath, "specs", "comp"), 0755); err != nil {
		t.Fatalf("mkdir failed: %v", err)
	}
	// Proper proposal
	os.WriteFile(filepath.Join(changePath, "proposal.md"), []byte(strings.Repeat("detail ", 50)), 0644)
	// Malformed spec: missing REQ- prefix and scenario
	spec := "# Comp\n### XXX-001: This is not a REQ header\nSome text without scenario or delta headers.\n"
	os.WriteFile(filepath.Join(changePath, "specs", "comp", "spec.md"), []byte(spec), 0644)

	orig, _ := os.Getwd()
	defer os.Chdir(orig)
	os.Chdir(tmp)

	orch := review.NewOrchestrator(review.GlobalRegistry())
	cfg := &review.OrchestratorConfig{Agents: []string{"capability-coverage", "requirements-completeness"}, Parallel: false}
	res, err := orch.Review(context.Background(), "malformed-spec", cfg)
	if err != nil {
		t.Fatalf("orchestrator review failed: %v", err)
	}

	// Expect HIGH findings for missing requirements and scenarios
	counts := res.ConsolidatedCounts
	if counts.High == 0 && counts.Medium == 0 {
		t.Fatalf("expected medium/high findings for malformed spec, got: %+v", counts)
	}
}

func TestCapabilityCoverage_LargeNumberOfRequirements(t *testing.T) {
	tmp := t.TempDir()
	copyInstructionFiles(t, tmp)
	changePath := filepath.Join(tmp, "openspec", "changes", "many-reqs")
	if err := os.MkdirAll(filepath.Join(changePath, "specs", "comp"), 0755); err != nil {
		t.Fatalf("mkdir failed: %v", err)
	}
	os.WriteFile(filepath.Join(changePath, "proposal.md"), []byte(strings.Repeat("detailed explanation ", 50)), 0644)

	// Create many requirements
	var b strings.Builder
	b.WriteString("# Comp\n## ADDED\n")
	for i := 0; i < 200; i++ {
		b.WriteString(fmt.Sprintf("### REQ-AG-%03d: Requirement %d\nThis requirement number %d\n#### Scenario:\nGiven x when y then z\n", i, i, i))
	}
	if err := os.WriteFile(filepath.Join(changePath, "specs", "comp", "spec.md"), []byte(b.String()), 0644); err != nil {
		t.Fatalf("write spec failed: %v", err)
	}

	orig, _ := os.Getwd()
	defer os.Chdir(orig)
	os.Chdir(tmp)

	orch := review.NewOrchestrator(review.GlobalRegistry())
	cfg := &review.OrchestratorConfig{Agents: []string{"capability-coverage"}, Parallel: false}
	res, err := orch.Review(context.Background(), "many-reqs", cfg)
	if err != nil {
		t.Fatalf("orchestrator review failed: %v", err)
	}

	// Ensure it completes and returns a report (no panic/out of memory)
	if res == nil {
		t.Fatalf("expected report for many requirements, got nil")
	}
}

func TestArchitectureValidation_MisalignedDesign(t *testing.T) {
	tmp := t.TempDir()
	copyInstructionFiles(t, tmp)
	changePath := filepath.Join(tmp, "openspec", "changes", "misalign-design")
	if err := os.MkdirAll(filepath.Join(changePath, "specs", "comp"), 0755); err != nil {
		t.Fatalf("mkdir failed: %v", err)
	}
	// No design.md and specs have many requirements (>5) suggesting complex change
	os.WriteFile(filepath.Join(changePath, "proposal.md"), []byte(strings.Repeat("background ", 50)), 0644)
	
	// Create spec with >5 requirements to trigger design-required check
	specContent := "# Comp\n## ADDED\n"
	for i := 1; i <= 7; i++ {
		specContent += fmt.Sprintf("### REQ-A-%d: Something%d\n#### Scenario:\nGiven x when y then z\n", i, i)
	}
	os.WriteFile(filepath.Join(changePath, "specs", "comp", "spec.md"), []byte(specContent), 0644)

	orig, _ := os.Getwd()
	defer os.Chdir(orig)
	os.Chdir(tmp)

	orch := review.NewOrchestrator(review.GlobalRegistry())
	cfg := &review.OrchestratorConfig{Agents: []string{"architecture-validation"}, Parallel: false}
	res, err := orch.Review(context.Background(), "misalign-design", cfg)
	if err != nil {
		t.Fatalf("orchestrator review failed: %v", err)
	}

	// Expect HIGH findings about missing design document for complex change
	if res.ConsolidatedCounts.High == 0 {
		t.Logf("Report findings:")
		for _, f := range res.AllFindings {
			t.Logf("  - %s (severity: %s)", f.Title, f.Severity)
		}
		t.Fatalf("expected high findings for missing design, got: %+v", res.ConsolidatedCounts)
	}
}
