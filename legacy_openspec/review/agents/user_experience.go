package agents

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/seattled23/goodvibes/legacy_openspec/review"
)

// UserExperienceAgent validates CLI usability and user-facing documentation
type UserExperienceAgent struct{}

// NewUserExperienceAgent creates a new user experience agent
func NewUserExperienceAgent() *UserExperienceAgent {
	return &UserExperienceAgent{}
}

// Name returns the agent name
func (a *UserExperienceAgent) Name() string {
	return "user-experience"
}

// Description returns the agent description
func (a *UserExperienceAgent) Description() string {
	return "Validates CLI usability, output clarity, error messages, and documentation completeness"
}

// InstructionFile returns the path to the instruction file for this agent
func (a *UserExperienceAgent) InstructionFile() string {
	return "openspec/review-agents/user-experience.instructions.md"
}

// Review performs user experience analysis
func (a *UserExperienceAgent) Review(ctx context.Context, changeID string) (*review.Report, error) {
	report := review.NewReport()

	changePath := filepath.Join("openspec", "changes", changeID)

	// Check CLI usability
	a.validateCLIUsability(changePath, report)

	// Check output formats
	a.validateOutputFormats(changePath, report)

	// Check error handling
	a.validateErrorHandling(changePath, report)

	// Check documentation
	a.validateDocumentation(changePath, report)

	// Check workflow integration
	a.validateWorkflowIntegration(changePath, report)

	return report, nil
}

// validateCLIUsability checks CLI command structure and consistency
func (a *UserExperienceAgent) validateCLIUsability(changePath string, report *review.Report) {
	// Check design and specs for CLI mentions
	files := []string{
		filepath.Join(changePath, "design.md"),
		filepath.Join(changePath, "proposal.md"),
	}

	hasCLI := false
	var cliContent string

	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			continue
		}

		fileContent := string(content)
		if strings.Contains(fileContent, "openspec ") || strings.Contains(fileContent, "CLI") {
			hasCLI = true
			cliContent = fileContent
			break
		}
	}

	if !hasCLI {
		return // No CLI changes in this proposal
	}

	// Check command structure (verb-noun pattern)
	re := regexp.MustCompile(`openspec\s+([a-z]+)\s+([a-z-]+)`)
	matches := re.FindAllStringSubmatch(cliContent, -1)

	if len(matches) == 0 {
		report.AddFinding(review.Finding{
			Title:          "CLI commands found but don't follow verb-noun pattern",
			Severity:       review.SeverityMedium.String(),
			Location:       "CLI",
			Recommendation: "Use pattern: openspec <verb> <noun>, e.g., 'openspec review change-id'",
		})
	}

	// Check for help text
	hasHelpText := strings.Contains(cliContent, "help") ||
		strings.Contains(cliContent, "usage") ||
		strings.Contains(cliContent, "Usage:")

	if !hasHelpText {
		report.AddFinding(review.Finding{
			Title:          "CLI commands lack help text specification",
			Severity:       review.SeverityHigh.String(),
			Location:       "CLI",
			Recommendation: "Add help text and usage examples for all commands",
		})
	}

	// Check for examples
	hasExamples := strings.Contains(cliContent, "Example:") ||
		strings.Contains(cliContent, "```bash") ||
		strings.Contains(cliContent, "```sh")

	if !hasExamples {
		report.AddFinding(review.Finding{
			Title:          "CLI commands lack usage examples",
			Severity:       review.SeverityMedium.String(),
			Location:       "CLI",
			Recommendation: "Add concrete examples showing typical usage",
		})
	}

	// Check flag naming (should have long form)
	shortFlags := regexp.MustCompile(`-[a-z]\s`).FindAllString(cliContent, -1)
	if len(shortFlags) > 0 {
		// Check if long forms exist
		longFlags := regexp.MustCompile(`--[a-z-]+`).FindAllString(cliContent, -1)
		if len(longFlags) < len(shortFlags) {
			report.AddFinding(review.Finding{
				Title:          "Short flags should have corresponding long forms",
				Severity:       review.SeverityMedium.String(),
				Location:       "CLI",
				Recommendation: "Provide long form for all flags, e.g., -o and --output",
			})
		}
	}
}

// validateOutputFormats checks output clarity and machine-parsability
func (a *UserExperienceAgent) validateOutputFormats(changePath string, report *review.Report) {
	specsPath := filepath.Join(changePath, "specs")
	entries, err := os.ReadDir(specsPath)
	if err != nil {
		return
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		specFile := filepath.Join(specsPath, entry.Name(), "spec.md")
		content, err := os.ReadFile(specFile)
		if err != nil {
			continue
		}

		specContent := string(content)

		// Check for output format specifications
		producesOutput := strings.Contains(specContent, "output") ||
			strings.Contains(specContent, "print") ||
			strings.Contains(specContent, "display") ||
			strings.Contains(specContent, "report")

		if !producesOutput {
			continue
		}

		// Check for JSON support
		hasJSON := strings.Contains(specContent, "JSON") ||
			strings.Contains(specContent, "json") ||
			strings.Contains(specContent, "--json")

		if !hasJSON {
			report.AddFinding(review.Finding{
				Title:          fmt.Sprintf("Component produces output but lacks JSON format option: %s", entry.Name()),
				Severity:       review.SeverityMedium.String(),
				Location:       "Output",
				Recommendation: "Add --json flag for machine-readable output",
			})
		}

		// Check for progress indicators
		longRunning := strings.Contains(specContent, "long-running") ||
			strings.Contains(specContent, "async") ||
			strings.Contains(specContent, "background")

		hasProgress := strings.Contains(specContent, "progress") ||
			strings.Contains(specContent, "indicator") ||
			strings.Contains(specContent, "spinner")

		if longRunning && !hasProgress {
			report.AddFinding(review.Finding{
				Title:          fmt.Sprintf("Long-running operation lacks progress indicator: %s", entry.Name()),
				Severity:       review.SeverityMedium.String(),
				Location:       "Output",
				Recommendation: "Add progress indicators for operations taking >2 seconds",
			})
		}

		// Check for color coding
		hasColorCoding := strings.Contains(specContent, "color") ||
			strings.Contains(specContent, "red") ||
			strings.Contains(specContent, "green") ||
			strings.Contains(specContent, "yellow")

		hasErrors := strings.Contains(specContent, "error") ||
			strings.Contains(specContent, "warning")

		if hasErrors && !hasColorCoding {
			report.AddFinding(review.Finding{
				Title:          fmt.Sprintf("Error output lacks color coding specification: %s", entry.Name()),
				Severity:       review.SeverityLow.String(),
				Location:       "Output",
				Recommendation: "Use color coding: red=error, yellow=warning, green=success",
			})
		}
	}
}

// validateErrorHandling checks error message quality
func (a *UserExperienceAgent) validateErrorHandling(changePath string, report *review.Report) {
	specsPath := filepath.Join(changePath, "specs")
	entries, err := os.ReadDir(specsPath)
	if err != nil {
		return
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		specFile := filepath.Join(specsPath, entry.Name(), "spec.md")
		content, err := os.ReadFile(specFile)
		if err != nil {
			continue
		}

		specContent := string(content)

		// Check for error handling
		hasErrorHandling := strings.Contains(specContent, "error") ||
			strings.Contains(specContent, "Error") ||
			strings.Contains(specContent, "failure")

		if !hasErrorHandling {
			continue
		}

		// Check for remediation guidance
		hasRemediation := strings.Contains(specContent, "remediation") ||
			strings.Contains(specContent, "fix") ||
			strings.Contains(specContent, "resolve") ||
			strings.Contains(specContent, "suggestion")

		if !hasRemediation {
			report.AddFinding(review.Finding{
				Title:          fmt.Sprintf("Error handling lacks remediation guidance: %s", entry.Name()),
				Severity:       review.SeverityMedium.String(),
				Location:       "Errors",
				Recommendation: "Include specific remediation steps in error messages",
			})
		}

		// Check for exit codes
		hasExitCodes := strings.Contains(specContent, "exit code") ||
			strings.Contains(specContent, "return code")

		if !hasExitCodes {
			report.AddFinding(review.Finding{
				Title:          fmt.Sprintf("Error handling lacks exit code specification: %s", entry.Name()),
				Severity:       review.SeverityMedium.String(),
				Location:       "Errors",
				Recommendation: "Document exit codes for different error conditions",
			})
		}

		// Check for generic error messages
		genericErrors := []string{
			"failed", "error occurred", "something went wrong",
			"unexpected error", "unknown error",
		}

		for _, generic := range genericErrors {
			if strings.Contains(strings.ToLower(specContent), generic) {
				report.AddFinding(review.Finding{
					Title:          fmt.Sprintf("Spec contains generic error message '%s': %s", generic, entry.Name()),
					Severity:       review.SeverityHigh.String(),
					Location:       "Errors",
					Recommendation: "Replace generic errors with specific, actionable messages",
				})
			}
		}
	}
}

// validateDocumentation checks documentation completeness
func (a *UserExperienceAgent) validateDocumentation(changePath string, report *review.Report) {
	// Check if AGENTS.md or similar documentation exists
	projectRoot := filepath.Join("openspec")
	agentsDoc := filepath.Join(projectRoot, "AGENTS.md")

	content, err := os.ReadFile(agentsDoc)
	if err != nil {
		report.AddFinding(review.Finding{
			Title:          "AGENTS.md documentation not found",
			Severity:       review.SeverityLow.String(),
			Location:       "Documentation",
			Recommendation: "Create or update AGENTS.md with agent usage instructions",
		})
		return
	}

	docContent := string(content)

	// Check if this change mentions new commands/features that should be documented
	proposalPath := filepath.Join(changePath, "proposal.md")
	proposalContent, _ := os.ReadFile(proposalPath)

	// Look for new CLI commands or features
	newCommands := regexp.MustCompile(`openspec\s+[a-z]+`).FindAllString(string(proposalContent), -1)

	for _, cmd := range newCommands {
		if !strings.Contains(docContent, cmd) {
			report.AddFinding(review.Finding{
				Title:          fmt.Sprintf("New command not documented in AGENTS.md: %s", cmd),
				Severity:       review.SeverityHigh.String(),
				Location:       "Documentation",
				Recommendation: fmt.Sprintf("Add documentation for '%s' to AGENTS.md", cmd),
			})
		}
	}

	// Check for examples in documentation
	hasExamples := strings.Contains(docContent, "Example:") ||
		strings.Contains(docContent, "```")

	if !hasExamples {
		report.AddFinding(review.Finding{
			Title:          "AGENTS.md lacks usage examples",
			Severity:       review.SeverityMedium.String(),
			Location:       "Documentation",
			Recommendation: "Add concrete examples showing typical workflows",
		})
	}
}

// validateWorkflowIntegration checks workflow integration
func (a *UserExperienceAgent) validateWorkflowIntegration(changePath string, report *review.Report) {
	// Check if design discusses workflow integration
	designPath := filepath.Join(changePath, "design.md")
	content, err := os.ReadFile(designPath)
	if err != nil {
		return
	}

	designContent := string(content)

	// Check for workflow mentions
	hasWorkflow := strings.Contains(designContent, "workflow") ||
		strings.Contains(designContent, "integration") ||
		strings.Contains(designContent, "fits into")

	if !hasWorkflow {
		report.AddFinding(review.Finding{
			Title:          "Design lacks workflow integration discussion",
			Severity:       review.SeverityLow.String(),
			Location:       "Workflow",
			Recommendation: "Add section explaining how this fits into existing OpenSpec workflow",
		})
	}

	// Check for backward compatibility
	hasCompatibility := strings.Contains(designContent, "backward") ||
		strings.Contains(designContent, "compatibility") ||
		strings.Contains(designContent, "breaking change")

	if !hasCompatibility {
		report.AddFinding(review.Finding{
			Title:          "Design doesn't discuss backward compatibility",
			Severity:       review.SeverityLow.String(),
			Location:       "Workflow",
			Recommendation: "Add section discussing backward compatibility and migration path",
		})
	}

	// Check for opt-in/opt-out mechanisms
	hasOptional := strings.Contains(designContent, "optional") ||
		strings.Contains(designContent, "opt-in") ||
		strings.Contains(designContent, "skip")

	designLower := strings.ToLower(designContent)
	isMandatory := strings.Contains(designLower, "required") ||
		strings.Contains(designLower, "mandatory") ||
		strings.Contains(designLower, "must run")

	if isMandatory && !hasOptional {
		report.AddFinding(review.Finding{
			Title:          "Mandatory workflow step should have opt-out mechanism",
			Severity:       review.SeverityMedium.String(),
			Location:       "Workflow",
			Recommendation: "Consider making step optional or providing skip flag",
		})
	}
}

func init() {
	review.Register(NewUserExperienceAgent())
}
