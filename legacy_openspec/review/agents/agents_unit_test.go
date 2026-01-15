package agents

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// helper to prepare minimal change with given files
func prepareChange(t *testing.T, changeID string, files map[string]string) (cleanup func()) {
	orig, _ := os.Getwd()
	tmp, err := os.MkdirTemp("", changeID+"-test-")
	if err != nil {
		t.Fatalf("failed create temp dir: %v", err)
	}
	if err := os.Chdir(tmp); err != nil {
		t.Fatalf("chdir failed: %v", err)
	}

	for p, c := range files {
		d := filepath.Dir(p)
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatalf("failed create dir %s: %v", d, err)
		}
		if err := os.WriteFile(p, []byte(c), 0644); err != nil {
			t.Fatalf("failed write file %s: %v", p, err)
		}
	}

	return func() {
		os.Chdir(orig)
		os.RemoveAll(tmp)
	}
}

func TestCapabilityCoverageAgent_CoversFeatures(t *testing.T) {
	agent := NewCapabilityCoverageAgent()

	files := map[string]string{
		"openspec/changes/sample-change/proposal.md":                       "# Proposal\n\n## What\n- review-orchestrator\n- gap-analysis\n",
		"openspec/changes/sample-change/specs/review-orchestrator/spec.md": "# Spec for review-orchestrator\n### REQ-ORCH-001: Basic requirement\n#### Scenario:\n**GIVEN** x **WHEN** y **THEN** z\n",
		// gap-analysis spec is intentionally missing to trigger coverage finding
	}
	cleanup := prepareChange(t, "sample-change", files)
	defer cleanup()

	report, err := agent.Review(context.Background(), "sample-change")
	if err != nil {
		t.Fatalf("agent.Review error: %v", err)
	}

	counts := report.CountsBySeverity()
	if counts.High == 0 && counts.Medium == 0 && counts.Critical == 0 && counts.Low == 0 {
		t.Fatalf("expected at least one finding for missing spec for Feature B")
	}
}

func TestRequirementsCompletenessAgent_EARSValidation(t *testing.T) {
	agent := NewRequirementsCompletenessAgent()

	files := map[string]string{
		"openspec/changes/req-change/specs/agent/spec.md": `# Spec\n\n### REQ-AGN-001: The system SHALL respond to ping messages\n\n#### Scenario:\n#### Scenario:\n**GIVEN** a request **WHEN** ping **THEN** reply with pong\n\n`,
	}
	cleanup := prepareChange(t, "req-change", files)
	defer cleanup()

	report, err := agent.Review(context.Background(), "req-change")
	if err != nil {
		t.Fatalf("Review error: %v", err)
	}

	// Expect findings for malformed or missing EARS structure
	counts := report.CountsBySeverity()
	total := counts.Critical + counts.High + counts.Medium + counts.Low
	if total == 0 {
		t.Fatalf("expected findings for EARS issues, got none")
	}
}

func TestArchitectureValidationAgent_Inconsistency(t *testing.T) {
	agent := NewArchitectureValidationAgent()

	files := map[string]string{
		"openspec/changes/arch-change/design.md":     "# Design\n\nStates this uses DB-X but specs require DB-Y\n",
		"openspec/changes/arch-change/specs/spec.md": "# Spec\n\nRequires DB-Y\n",
	}
	cleanup := prepareChange(t, "arch-change", files)
	defer cleanup()

	report, err := agent.Review(context.Background(), "arch-change")
	if err != nil {
		t.Fatalf("Review error: %v", err)
	}

	// Expect at least one high or medium finding for inconsistency
	counts := report.CountsBySeverity()
	if counts.High+counts.Medium+counts.Critical == 0 {
		t.Fatalf("expected inconsistency findings, got none")
	}
}

func TestIntegrationPointsAgent_MissingContracts(t *testing.T) {
	agent := NewIntegrationPointsAgent()

	files := map[string]string{
		"openspec/changes/int-change/specs/service-a/spec.md": "# Service A\n\nIntegrates With: `service-b`\n\n// Note: No 'Interface' or 'Request:' sections included to trigger findings\n",
	}
	cleanup := prepareChange(t, "int-change", files)
	defer cleanup()

	report, err := agent.Review(context.Background(), "int-change")
	if err != nil {
		t.Fatalf("Review error: %v", err)
	}

	counts := report.CountsBySeverity()
	if counts.High+counts.Medium+counts.Critical == 0 {
		t.Fatalf("expected integration contract findings, got none")
	}
}

func TestUserExperienceAgent_CLIConsistency(t *testing.T) {
	agent := NewUserExperienceAgent()

	files := map[string]string{
		"openspec/changes/ux-change/proposal.md": "# Proposal\n\nUser-facing CLI needs help text and examples",
	}
	cleanup := prepareChange(t, "ux-change", files)
	defer cleanup()

	report, err := agent.Review(context.Background(), "ux-change")
	if err != nil {
		t.Fatalf("Review error: %v", err)
	}

	counts := report.CountsBySeverity()
	if counts.Low+counts.Medium+counts.High+counts.Critical == 0 {
		t.Fatalf("expected UX findings for missing CLI docs/examples, got none")
	}
}

func TestCapabilityCoverageAgent_OrphanAndCircularDeps(t *testing.T) {
	agent := NewCapabilityCoverageAgent()

	files := map[string]string{
		"openspec/changes/cov-change/proposal.md":          "# Proposal\n\nIncludes review-orchestrator\n",
		"openspec/changes/cov-change/specs/orphan/spec.md": "# Orphan spec without feature\n",
		"openspec/changes/cov-change/specs/a/spec.md":      "# A\nDepends On: `b`\n",
		"openspec/changes/cov-change/specs/b/spec.md":      "# B\nDepends On: `a`\n",
	}
	cleanup := prepareChange(t, "cov-change", files)
	defer cleanup()

	report, err := agent.Review(context.Background(), "cov-change")
	if err != nil {
		t.Fatalf("Review error: %v", err)
	}

	counts := report.CountsBySeverity()
	// Expect critical from circular dependency and low from orphan spec
	if counts.Critical == 0 {
		t.Fatalf("expected critical finding for circular dependency, got none")
	}
	if counts.Low == 0 {
		t.Fatalf("expected low finding for orphan spec, got none")
	}
}

func TestRequirementsCompletenessAgent_VagueAndWeakVerbs(t *testing.T) {
	agent := NewRequirementsCompletenessAgent()

	files := map[string]string{
		"openspec/changes/req2/specs/thing/spec.md": `# Spec\n\n### REQ-THING-001: The system SHOULD be appropriate and provide reasonable feedback\n\n#### Scenario:\n**GIVEN** x **WHEN** y **THEN** z\n`,
	}
	cleanup := prepareChange(t, "req2", files)
	defer cleanup()

	report, err := agent.Review(context.Background(), "req2")
	if err != nil {
		t.Fatalf("Review error: %v", err)
	}

	counts := report.CountsBySeverity()
	// Expect medium vague term and medium for weak verb
	if counts.Medium == 0 {
		t.Fatalf("expected medium findings for vague/weak verbs, got none")
	}
}

func TestIntegrationPointsAgent_ExternalAndManyDeps(t *testing.T) {
	agent := NewIntegrationPointsAgent()

	// Build a spec with external import and multiple deps
	depsList := "Depends On: `d1`\nDepends On: `d2`\nDepends On: `d3`\nDepends On: `d4`\nDepends On: `d5`\nDepends On: `d6`\nimport \"github.com/lib/xyz\"\n"
	files := map[string]string{
		"openspec/changes/int2/specs/comp/spec.md": "# Comp\n\n" + depsList + "\n// no resilience patterns mentioned\n",
	}
	cleanup := prepareChange(t, "int2", files)
	defer cleanup()

	report, err := agent.Review(context.Background(), "int2")
	if err != nil {
		t.Fatalf("Review error: %v", err)
	}

	counts := report.CountsBySeverity()
	if counts.High == 0 && counts.Critical == 0 && counts.Medium == 0 {
		t.Fatalf("expected integration risk findings for external deps and missing resilience, got none")
	}
}

func TestExtractFeaturesFromContent(t *testing.T) {
	a := NewCapabilityCoverageAgent()
	features := make(map[string]bool)
	content := "This change adds review-orchestrator and fox-jumps-over which are features. the-quick should be ignored."
	a.extractFeaturesFromContent(content, features)
	if !features["review-orchestrator"] {
		t.Fatalf("expected feature review-orchestrator to be extracted")
	}
	if !features["fox-jumps-over"] && !features["fox-jumps"] {
		t.Fatalf("expected hyphenated feature extraction")
	}
}

func TestMapSpecsToFeatures_ScenarioCompleteness(t *testing.T) {
	a := NewCapabilityCoverageAgent()
	files := map[string]string{
		"openspec/changes/cov3/specs/comp/spec.md": "# Comp\n### REQ-001: R1\n### REQ-002: R2\n### REQ-003: R3\n#### Scenario:\n**GIVEN** a **WHEN** b **THEN** c\n",
	}
	cleanup := prepareChange(t, "cov3", files)
	defer cleanup()

	report, err := a.Review(context.Background(), "cov3")
	if err != nil {
		t.Fatalf("Review error: %v", err)
	}
	counts := report.CountsBySeverity()
	if counts.Medium == 0 {
		t.Fatalf("expected medium finding for incomplete scenario coverage, got none")
	}
}

func TestAnalyzeDependenciesLibExtraction(t *testing.T) {
	a := NewIntegrationPointsAgent()
	files := map[string]string{
		"openspec/changes/ideps/specs/comp/spec.md": "# Comp\nimport \"github.com/example/lib\"\n",
	}
	cleanup := prepareChange(t, "ideps", files)
	defer cleanup()

	report, err := a.Review(context.Background(), "ideps")
	if err != nil {
		t.Fatalf("Review error: %v", err)
	}

	counts := report.CountsBySeverity()
	if counts.High+counts.Medium+counts.Low+counts.Critical == 0 {
		t.Fatalf("expected findings regarding external lib usage, got none")
	}
}

func TestCheckDataFlowLowFindings(t *testing.T) {
	files := map[string]string{
		"openspec/AGENTS.md":                                    "# Agents doc\nSome project documentation without examples",
		"openspec/changes/comprehensive/proposal.md":            "# Proposal\n\nThis change adds openspec review command and new components",
		"openspec/changes/comprehensive/design.md":              "# Design\n\nThis describes CLI: openspec review change-id but lacks usage examples",
		"openspec/changes/comprehensive/specs/worker/spec.md":   "# Worker\nThis component will process and transform messages but lacks data flow docs\nprocess data and transform JSON\n",
		"openspec/changes/comprehensive/specs/comp/spec.md":     "# Comp\n### REQ-001: The system SHALL do X\n### REQ-002: The system SHALL do Y\n### REQ-003: The system SHALL do Z\n#### Scenario:\n**GIVEN** a **WHEN** b **THEN** c\n",
		"openspec/changes/comprehensive/specs/external/spec.md": "# External\nimport \"github.com/example/lib\"\nDepends On: `d1`\nDepends On: `d2`\nDepends On: `d3`\nDepends On: `d4`\nDepends On: `d5`\nDepends On: `d6`\n",
	}
	cleanup := prepareChange(t, "comprehensive", files)
	defer cleanup()

	// Run multiple agents to exercise many helper branches
	agents := []interface{}{
		NewCapabilityCoverageAgent(),
		NewRequirementsCompletenessAgent(),
		NewIntegrationPointsAgent(),
		NewUserExperienceAgent(),
	}

	totalFindings := 0
	for _, a := range agents {
		switch ag := a.(type) {
		case *CapabilityCoverageAgent:
			report, _ := ag.Review(context.Background(), "comprehensive")
			totalFindings += len(report.Findings)
		case *RequirementsCompletenessAgent:
			report, _ := ag.Review(context.Background(), "comprehensive")
			totalFindings += len(report.Findings)
		case *IntegrationPointsAgent:
			report, _ := ag.Review(context.Background(), "comprehensive")
			totalFindings += len(report.Findings)
		case *UserExperienceAgent:
			report, _ := ag.Review(context.Background(), "comprehensive")
			totalFindings += len(report.Findings)
		}
	}

	if totalFindings == 0 {
		t.Fatalf("expected some findings across agents, got none")
	}
}
func TestCapabilityCoverageAgent_SpecNoRequirements(t *testing.T) {
	agent := NewCapabilityCoverageAgent()

	files := map[string]string{
		"openspec/changes/cov2/specs/comp/spec.md": "# Comp spec with no REQ markers\n\nThis spec describes behavior but has no requirement blocks.\n",
	}
	cleanup := prepareChange(t, "cov2", files)
	defer cleanup()

	report, err := agent.Review(context.Background(), "cov2")
	if err != nil {
		t.Fatalf("Review error: %v", err)
	}

	counts := report.CountsBySeverity()
	if counts.High == 0 {
		t.Fatalf("expected HIGH finding for spec with no requirements, got none")
	}
}

func TestRequirementsCompletenessAgent_MissingScenario(t *testing.T) {
	agent := NewRequirementsCompletenessAgent()

	files := map[string]string{
		"openspec/changes/req3/specs/thing/spec.md": `# Spec\n\n### REQ-THING-002: THE SYSTEM SHALL do something important\n\nNo scenario provided here.`,
	}
	cleanup := prepareChange(t, "req3", files)
	defer cleanup()

	report, err := agent.Review(context.Background(), "req3")
	if err != nil {
		t.Fatalf("Review error: %v", err)
	}

	counts := report.CountsBySeverity()
	if counts.Critical == 0 {
		t.Fatalf("expected CRITICAL finding for requirement lacking scenario, got none")
	}
}
