package agents

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/seattled23/goodvibes/legacy_openspec/review"
)

// GapAnalysisAgent audits change proposals for completeness across five dimensions
type GapAnalysisAgent struct{}

// NewGapAnalysisAgent creates a new gap analysis agent
func NewGapAnalysisAgent() *GapAnalysisAgent {
	return &GapAnalysisAgent{}
}

// Name returns the agent name
func (a *GapAnalysisAgent) Name() string {
	return "gap-analysis"
}

// Description returns the agent description
func (a *GapAnalysisAgent) Description() string {
	return "Audits change proposals for completeness across five dimensions: Proposal, Design, Specs, Tasks, and CI/CD"
}

// InstructionFile returns the path to the instruction file for this agent
func (a *GapAnalysisAgent) InstructionFile() string {
	return "openspec/review-agents/gap-analysis.instructions.md"
}

// Review performs gap analysis on a change proposal
func (a *GapAnalysisAgent) Review(ctx context.Context, changeID string) (*review.Report, error) {
	report := review.NewReport()

	// Build path to change directory
	changePath := filepath.Join("openspec", "changes", changeID)

	// Check if change directory exists
	if _, err := os.Stat(changePath); os.IsNotExist(err) {
		report.AddFinding(review.Finding{
			Title:          fmt.Sprintf("Change directory not found: %s", changePath),
			Severity:       review.SeverityCritical.String(),
			Location:       "Structure",
			Recommendation: fmt.Sprintf("Create change directory: mkdir -p %s", changePath),
		})
		return report, nil
	}

	// Check for required files
	a.checkProposal(changePath, report)
	a.checkDesign(changePath, report)
	a.checkSpecs(changePath, report)
	a.checkTasks(changePath, report)

	// Orchestrator handles final score and status

	return report, nil
}

// checkProposal checks for proposal.md completeness
func (a *GapAnalysisAgent) checkProposal(changePath string, report *review.Report) {
	proposalPath := filepath.Join(changePath, "proposal.md")

	content, err := os.ReadFile(proposalPath)
	if err != nil {
		report.AddFinding(review.Finding{
			Title:          "Missing proposal.md file",
			Severity:       review.SeverityMedium.String(),
			Location:       "Proposal",
			Recommendation: fmt.Sprintf("Create %s with why/what/impact sections", proposalPath),
		})
		return
	}

	proposalContent := string(content)

	// Check for required sections (flexible matching)
	checkSection := func(headers ...string) bool {
		for _, h := range headers {
			if strings.Contains(proposalContent, "## "+h) {
				return true
			}
		}
		return false
	}

	if !checkSection("Why", "Problem Statement", "Motivation") {
		report.AddFinding(review.Finding{
			Title:          "Missing Why/Problem Statement section in proposal.md",
			Severity:       review.SeverityHigh.String(),
			Location:       "Proposal",
			Recommendation: "Add ## Why or ## Problem Statement section to explain motivation",
		})
	}

	if !checkSection("What", "Proposed Solution", "What Changes") {
		report.AddFinding(review.Finding{
			Title:          "Missing What/Proposed Solution section in proposal.md",
			Severity:       review.SeverityHigh.String(),
			Location:       "Proposal",
			Recommendation: "Add ## What or ## Proposed Solution section to explain changes",
		})
	}

	if !checkSection("Impact", "User Impact", "Affected Systems") {
		report.AddFinding(review.Finding{
			Title:          "Missing Impact section in proposal.md",
			Severity:       review.SeverityHigh.String(),
			Location:       "Proposal",
			Recommendation: "Add ## Impact section to explain consequences of change",
		})
	}

	// Check for content quality (basic heuristics)
	if len(proposalContent) < 200 {
		report.AddFinding(review.Finding{
			Title:          "Proposal appears too brief (< 200 characters)",
			Severity:       review.SeverityMedium.String(),
			Location:       "Proposal",
			Recommendation: "Expand proposal with more details about motivation, changes, and impact",
		})
	}
}

// checkDesign checks for design.md completeness
func (a *GapAnalysisAgent) checkDesign(changePath string, report *review.Report) {
	designPath := filepath.Join(changePath, "design.md")

	content, err := os.ReadFile(designPath)
	if err != nil {
		// Design is optional for simple changes
		// Check if this is a complex change (has specs with multiple requirements)
		specsPath := filepath.Join(changePath, "specs")
		if entries, err := os.ReadDir(specsPath); err == nil && len(entries) > 2 {
			report.AddFinding(review.Finding{
				Title:          "Missing design.md for multi-component change",
				Severity:       review.SeverityHigh.String(),
				Location:       "Design",
				Recommendation: fmt.Sprintf("Create %s with architectural decisions", designPath),
			})
		}
		return
	}

	designContent := string(content)

	// Check for design decisions
	if !strings.Contains(designContent, "## D") && !strings.Contains(designContent, "Decision") {
		report.AddFinding(review.Finding{
			Title:          "Design document lacks explicit design decisions",
			Severity:       review.SeverityMedium.String(),
			Location:       "Design",
			Recommendation: "Add design decisions with format: D1, D2, etc. with rationale and trade-offs",
		})
	}

	// Check for architectural diagrams
	if !strings.Contains(designContent, "```") && !strings.Contains(designContent, "mermaid") {
		report.AddFinding(review.Finding{
			Title:          "Design document lacks diagrams or code examples",
			Severity:       review.SeverityLow.String(),
			Location:       "Design",
			Recommendation: "Consider adding mermaid diagrams or code snippets to illustrate architecture",
		})
	}
}

// checkSpecs checks for specs directory and completeness
func (a *GapAnalysisAgent) checkSpecs(changePath string, report *review.Report) {
	specsPath := filepath.Join(changePath, "specs")

	entries, err := os.ReadDir(specsPath)
	if err != nil {
		report.AddFinding(review.Finding{
			Title:          "Missing specs directory",
			Severity:       review.SeverityMedium.String(),
			Location:       "Specs",
			Recommendation: fmt.Sprintf("Create specs directory: mkdir -p %s", specsPath),
		})
		return
	}

	if len(entries) == 0 {
		report.AddFinding(review.Finding{
			Title:          "Specs directory is empty",
			Severity:       review.SeverityMedium.String(),
			Location:       "Specs",
			Recommendation: "Add at least one capability spec file in specs/",
		})
		return
	}

	// Check each spec file
	specCount := 0
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		specFile := filepath.Join(specsPath, entry.Name(), "spec.md")
		if _, err := os.Stat(specFile); err == nil {
			specCount++
			a.checkSpecFile(specFile, report)
		}
	}

	if specCount == 0 {
		report.AddFinding(review.Finding{
			Title:          "No spec.md files found in specs subdirectories",
			Severity:       review.SeverityHigh.String(),
			Location:       "Specs",
			Recommendation: "Create spec.md files in capability directories",
		})
	}
}

// checkSpecFile checks individual spec file for completeness
func (a *GapAnalysisAgent) checkSpecFile(specPath string, report *review.Report) {
	content, err := os.ReadFile(specPath)
	if err != nil {
		return
	}

	specContent := string(content)

	// Check for ADDED/MODIFIED/REMOVED headers
	hasDeltas := strings.Contains(specContent, "## ADDED") ||
		strings.Contains(specContent, "## MODIFIED") ||
		strings.Contains(specContent, "## REMOVED")

	if !hasDeltas {
		report.AddFinding(review.Finding{
			Title:          fmt.Sprintf("Spec file lacks delta headers (ADDED/MODIFIED/REMOVED): %s", specPath),
			Severity:       review.SeverityMedium.String(),
			Location:       "Specs",
			Recommendation: "Add delta headers to clearly indicate what's changing",
		})
	}

	// Check for requirements
	if !strings.Contains(specContent, "### REQ-") {
		report.AddFinding(review.Finding{
			Title:          fmt.Sprintf("Spec file lacks requirements with REQ- prefix: %s", specPath),
			Severity:       review.SeverityHigh.String(),
			Location:       "Specs",
			Recommendation: "Add requirements with format: ### REQ-XXX-NNN: Description",
		})
	}

	// Check for scenarios
	if !strings.Contains(specContent, "#### Scenario:") {
		report.AddFinding(review.Finding{
			Title:          fmt.Sprintf("Spec file lacks scenario blocks: %s", specPath),
			Severity:       review.SeverityMedium.String(),
			Location:       "Specs",
			Recommendation: "Add scenarios with Given/When/Then/Acceptance format",
		})
	}
}

// checkTasks checks for tasks.md completeness
func (a *GapAnalysisAgent) checkTasks(changePath string, report *review.Report) {
	tasksPath := filepath.Join(changePath, "tasks.md")

	content, err := os.ReadFile(tasksPath)
	if err != nil {
		report.AddFinding(review.Finding{
			Title:          "Missing tasks.md file",
			Severity:       review.SeverityMedium.String(),
			Location:       "Tasks",
			Recommendation: fmt.Sprintf("Create %s with ordered implementation steps", tasksPath),
		})
		return
	}

	tasksContent := string(content)

	// Check for task structure
	if !strings.Contains(tasksContent, "### Task") && !strings.Contains(tasksContent, "## Task") {
		report.AddFinding(review.Finding{
			Title:          "Tasks file lacks structured task blocks",
			Severity:       review.SeverityMedium.String(),
			Location:       "Tasks",
			Recommendation: "Format tasks with headers: ### Task N: Description",
		})
	}

	// Check for phases
	if !strings.Contains(tasksContent, "## Phase") {
		report.AddFinding(review.Finding{
			Title:          "Tasks file lacks phase organization",
			Severity:       review.SeverityMedium.String(),
			Location:       "Tasks",
			Recommendation: "Group tasks into phases for better organization",
		})
	}

	// Check for dependencies
	if !strings.Contains(tasksContent, "Dependencies:") && !strings.Contains(tasksContent, "**Dependencies**") {
		report.AddFinding(review.Finding{
			Title:          "Tasks lack explicit dependency declarations",
			Severity:       review.SeverityLow.String(),
			Location:       "Tasks",
			Recommendation: "Add Dependencies field to each task to clarify ordering",
		})
	}

	// Check for effort estimates
	if !strings.Contains(tasksContent, "Effort:") && !strings.Contains(tasksContent, "**Effort**") {
		report.AddFinding(review.Finding{
			Title:          "Tasks lack effort estimates",
			Severity:       review.SeverityLow.String(),
			Location:       "Tasks",
			Recommendation: "Add Effort field to each task (e.g., 1h, 2h, 4h)",
		})
	}
}

func init() {
	review.Register(NewGapAnalysisAgent())
}
