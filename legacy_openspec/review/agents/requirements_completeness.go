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

// RequirementsCompletenessAgent validates EARS notation and scenario completeness
type RequirementsCompletenessAgent struct{}

// NewRequirementsCompletenessAgent creates a new requirements completeness agent
func NewRequirementsCompletenessAgent() *RequirementsCompletenessAgent {
	return &RequirementsCompletenessAgent{}
}

// Name returns the agent name
func (a *RequirementsCompletenessAgent) Name() string {
	return "requirements-completeness"
}

// Description returns the agent description
func (a *RequirementsCompletenessAgent) Description() string {
	return "Validates EARS notation, scenario completeness, and testability of requirements"
}

// InstructionFile returns the path to the instruction file for this agent
func (a *RequirementsCompletenessAgent) InstructionFile() string {
	return "openspec/review-agents/requirements-completeness.instructions.md"
}

// Review performs requirements completeness analysis
func (a *RequirementsCompletenessAgent) Review(ctx context.Context, changeID string) (*review.Report, error) {
	report := review.NewReport()
	changePath := filepath.Join("openspec", "changes", changeID)
	specsPath := filepath.Join(changePath, "specs")

	entries, err := os.ReadDir(specsPath)
	if err != nil {
		report.AddFinding(review.Finding{
			Title:          "Cannot read specs directory",
			Severity:       review.SeverityCritical.String(),
			Location:       "Structure",
			Recommendation: fmt.Sprintf("Ensure %s exists and is readable", specsPath),
		})
	}

	// Check each spec file
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		specFile := filepath.Join(specsPath, entry.Name(), "spec.md")
		if _, err := os.Stat(specFile); err == nil {
			a.analyzeSpecFile(specFile, report)
		}
	}

	return report, nil
}

// analyzeSpecFile analyzes a single spec file
func (a *RequirementsCompletenessAgent) analyzeSpecFile(specPath string, report *review.Report) {
	content, err := os.ReadFile(specPath)
	if err != nil {
		return
	}

	specContent := string(content)

	// Extract requirements
	requirements := a.extractRequirements(specContent)

	for reqID, reqText := range requirements {
		// Validate EARS notation
		a.validateEARS(specPath, reqID, reqText, report)

		// Check for vague language
		a.checkVagueLanguage(specPath, reqID, reqText, report)

		// Verify scenario exists
		a.checkScenarioExists(specPath, reqID, specContent, report)
	}

	// Check overall testability
	a.assessTestability(specPath, specContent, report)

	// Check for error handling
	if !strings.Contains(strings.ToLower(specContent), "error handling") &&
		!strings.Contains(strings.ToLower(specContent), "failure mode") &&
		!strings.Contains(strings.ToLower(specContent), "invalid input") {
		report.AddFinding(review.Finding{
			Title:          "Spec lacks error handling specification",
			Severity:       review.SeverityHigh.String(),
			Location:       "Exceptions",
			Recommendation: "Add a section describing how the system handles error conditions, invalid inputs, and failure modes",
		})
	}
}

// extractRequirements extracts requirements from spec content
func (a *RequirementsCompletenessAgent) extractRequirements(content string) map[string]string {
	requirements := make(map[string]string)

	// Match requirements: ### REQ-XXX-NNN: Description
	re := regexp.MustCompile(`###\s+(REQ-[A-Z0-9-]+):\s*(.+?)(?:\n|$)`)
	matches := re.FindAllStringSubmatch(content, -1)

	for _, match := range matches {
		if len(match) >= 3 {
			reqID := match[1]
			reqDesc := match[2]

			// Get full requirement text (including following paragraph)
			reqIndex := strings.Index(content, match[0])
			if reqIndex != -1 {
				// Find next ### or #### or end
				nextHeader := strings.Index(content[reqIndex+len(match[0]):], "\n### ")
				if nextHeader == -1 {
					nextHeader = len(content) - reqIndex - len(match[0])
				}

				fullText := content[reqIndex : reqIndex+len(match[0])+nextHeader]
				requirements[reqID] = fullText
			} else {
				requirements[reqID] = reqDesc
			}
		}
	}

	return requirements
}

// validateEARS checks if requirement follows EARS notation
func (a *RequirementsCompletenessAgent) validateEARS(specPath, reqID, reqText string, report *review.Report) {
	reqUpper := strings.ToUpper(reqText)

	// EARS patterns
	hasShall := strings.Contains(reqUpper, " SHALL ")
	hasMust := strings.Contains(reqUpper, " MUST ")
	hasWhen := strings.Contains(reqUpper, "WHEN ")
	hasWhile := strings.Contains(reqUpper, "WHILE ")
	hasIf := strings.Contains(reqUpper, "IF ")

	isEARS := hasShall || hasMust || hasWhen || hasWhile || hasIf

	if !isEARS {
		report.AddFinding(review.Finding{
			Title:          fmt.Sprintf("Requirement does not follow EARS notation: %s", reqID),
			Severity:       review.SeverityHigh.String(),
			Location:       "EARS",
			Recommendation: "Rewrite requirement using EARS patterns: 'The system SHALL', 'WHEN X the system SHALL Y', etc.",
		})
	}

	// Check for weak modal verbs
	weakVerbs := []string{"SHOULD", "COULD", "MIGHT", "MAY"}
	for _, verb := range weakVerbs {
		if strings.Contains(reqUpper, " "+verb+" ") {
			report.AddFinding(review.Finding{
				Title:          fmt.Sprintf("Requirement uses weak modal verb '%s': %s", verb, reqID),
				Severity:       review.SeverityMedium.String(),
				Location:       "EARS",
				Recommendation: fmt.Sprintf("Replace '%s' with 'SHALL' or 'MUST' for mandatory requirements", verb),
			})
		}
	}
}

// checkVagueLanguage checks for subjective or vague terms
func (a *RequirementsCompletenessAgent) checkVagueLanguage(specPath, reqID, reqText string, report *review.Report) {
	vagueTerms := []string{
		"appropriate", "reasonable", "user-friendly", "intuitive",
		"fast", "slow", "efficient", "simple", "complex",
		"good", "bad", "better", "worse", "optimal",
		"as needed", "if necessary", "where applicable",
	}

	reqLower := strings.ToLower(reqText)

	for _, term := range vagueTerms {
		if strings.Contains(reqLower, term) {
			report.AddFinding(review.Finding{
				Title:          fmt.Sprintf("Requirement contains vague term '%s': %s", term, reqID),
				Severity:       review.SeverityMedium.String(),
				Location:       "Vagueness",
				Recommendation: fmt.Sprintf("Replace '%s' with specific, measurable criteria", term),
			})
		}
	}
}

// checkScenarioExists verifies that requirement has a scenario
func (a *RequirementsCompletenessAgent) checkScenarioExists(specPath, reqID, fullContent string, report *review.Report) {
	// Find the requirement in content
	reqIndex := strings.Index(fullContent, reqID)
	if reqIndex == -1 {
		return
	}

	// Look for scenario in the next 1000 characters
	searchSpace := fullContent[reqIndex:]
	if len(searchSpace) > 1000 {
		searchSpace = searchSpace[:1000]
	}

	hasScenario := strings.Contains(searchSpace, "#### Scenario:")

	if !hasScenario {
		report.AddFinding(review.Finding{
			Title:          fmt.Sprintf("Requirement lacks scenario: %s", reqID),
			Severity:       review.SeverityCritical.String(),
			Location:       "Scenarios",
			Recommendation: "Add scenario with Given/When/Then/Acceptance structure",
		})
		return
	}

	// Check scenario structure
	hasGiven := strings.Contains(searchSpace, "**GIVEN**") || strings.Contains(searchSpace, "GIVEN")
	hasWhen := strings.Contains(searchSpace, "**WHEN**") || strings.Contains(searchSpace, "WHEN")
	hasThen := strings.Contains(searchSpace, "**THEN**") || strings.Contains(searchSpace, "THEN")
	hasAcceptance := strings.Contains(searchSpace, "**ACCEPTANCE**") || strings.Contains(searchSpace, "ACCEPTANCE")

	if !hasGiven || !hasWhen || !hasThen {
		report.AddFinding(review.Finding{
			Title:          fmt.Sprintf("Scenario lacks proper Given/When/Then structure: %s", reqID),
			Severity:       review.SeverityHigh.String(),
			Location:       "Scenarios",
			Recommendation: "Ensure scenario has GIVEN (setup), WHEN (action), THEN (expected outcome)",
		})
	}

	if !hasAcceptance {
		report.AddFinding(review.Finding{
			Title:          fmt.Sprintf("Scenario lacks acceptance criteria: %s", reqID),
			Severity:       review.SeverityMedium.String(),
			Location:       "Scenarios",
			Recommendation: "Add ACCEPTANCE section with testable pass/fail criteria",
		})
	}
}

// assessTestability evaluates overall testability of spec
func (a *RequirementsCompletenessAgent) assessTestability(specPath string, content string, report *review.Report) {
	// Check for cross-references and traceability
	hasCrossRefs := strings.Contains(content, "Cross-References") ||
		strings.Contains(content, "## Cross-References")

	if !hasCrossRefs {
		report.AddFinding(review.Finding{
			Title:          fmt.Sprintf("Spec lacks cross-references section: %s", specPath),
			Severity:       review.SeverityLow.String(),
			Location:       "Traceability",
			Recommendation: "Add Cross-References section linking to dependencies and related specs",
		})
	}

	// Check for examples
	hasExamples := strings.Contains(content, "```") ||
		strings.Contains(content, "Example:")

	if !hasExamples {
		report.AddFinding(review.Finding{
			Title:          fmt.Sprintf("Spec lacks code examples: %s", specPath),
			Severity:       review.SeverityLow.String(),
			Location:       "Testability",
			Recommendation: "Add code examples to illustrate expected behavior",
		})
	}

	// Check requirement density (should have reasonable number)
	reqCount := strings.Count(content, "### REQ-")
	if reqCount == 0 {
		report.AddFinding(review.Finding{
			Title:          fmt.Sprintf("Spec has no requirements: %s", specPath),
			Severity:       review.SeverityCritical.String(),
			Location:       "Requirements",
			Recommendation: "Add at least one requirement with REQ- prefix",
		})
	} else if reqCount > 10 {
		report.AddFinding(review.Finding{
			Title:          fmt.Sprintf("Spec has many requirements (%d): %s", reqCount, specPath),
			Severity:       review.SeverityLow.String(),
			Location:       "Requirements",
			Recommendation: "Consider splitting into multiple focused specs",
		})
	}
}

func init() {
	review.Register(NewRequirementsCompletenessAgent())
}
