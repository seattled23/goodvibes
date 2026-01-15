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

// ArchitectureValidationAgent validates design-requirements alignment
type ArchitectureValidationAgent struct{}

// NewArchitectureValidationAgent creates a new architecture validation agent
func NewArchitectureValidationAgent() *ArchitectureValidationAgent {
	return &ArchitectureValidationAgent{}
}

// Name returns the agent name
func (a *ArchitectureValidationAgent) Name() string {
	return "architecture-validation"
}

// Description returns the agent description
func (a *ArchitectureValidationAgent) Description() string {
	return "Validates design-requirements alignment, architectural consistency, and pattern compliance"
}

// InstructionFile returns the path to the instruction file for this agent
func (a *ArchitectureValidationAgent) InstructionFile() string {
	return "openspec/review-agents/architecture-validation.instructions.md"
}

// Review performs architecture validation
func (a *ArchitectureValidationAgent) Review(ctx context.Context, changeID string) (*review.Report, error) {
	report := review.NewReport()

	changePath := filepath.Join("openspec", "changes", changeID)

	// Load design document
	designPath := filepath.Join(changePath, "design.md")
	designContent, designErr := os.ReadFile(designPath)

	// Load requirements from specs
	requirements := a.extractRequirements(changePath)

	// If design exists, perform validation
	if designErr == nil {
		design := string(designContent)
		a.checkDesignRequirementAlignment(designPath, design, requirements, report)
		a.checkArchitecturalConsistency(changePath, design, report)
		a.checkPatterns(designPath, design, report)
		a.checkScalability(designPath, design, report)
	} else {
		// Design missing - check if it's needed
		if len(requirements) > 5 {
			report.AddFinding(review.Finding{
				Title:          "Complex change lacks design document",
				Severity:       review.SeverityHigh.String(),
				Location:       "Architecture",
				Recommendation: fmt.Sprintf("Create %s with architectural decisions", designPath),
			})
		}
	}

	// Check consistency between design and specs
	a.checkDesignSpecConsistency(changePath, report)

	// Score and status are calculated automatically by ConsolidatedReport during aggregation

	return report, nil
}

// extractRequirements extracts all requirements from specs
func (a *ArchitectureValidationAgent) extractRequirements(changePath string) map[string]string {
	requirements := make(map[string]string)

	specsPath := filepath.Join(changePath, "specs")
	entries, err := os.ReadDir(specsPath)
	if err != nil {
		return requirements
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

		// Extract REQ- IDs
		re := regexp.MustCompile(`###\s+(REQ-[A-Z]+-\d+):\s*(.+)`)
		matches := re.FindAllStringSubmatch(string(content), -1)

		for _, match := range matches {
			if len(match) >= 3 {
				requirements[match[1]] = match[2]
			}
		}
	}

	return requirements
}

// checkDesignRequirementAlignment checks if design addresses all requirements
func (a *ArchitectureValidationAgent) checkDesignRequirementAlignment(designPath, design string, requirements map[string]string, report *review.Report) {
	// Check if design references requirements
	for reqID := range requirements {
		if !strings.Contains(design, reqID) {
			report.AddFinding(review.Finding{
				Title:          fmt.Sprintf("Requirement not referenced in design: %s", reqID),
				Severity:       review.SeverityMedium.String(),
				Location:       "Alignment",
				Recommendation: "Add design decision or component description that addresses this requirement",
			})
		}
	}

	// Check for design decisions
	hasDesignDecisions := strings.Contains(design, "## D") ||
		strings.Contains(design, "Design Decision") ||
		strings.Contains(design, "### D")

	if !hasDesignDecisions && len(requirements) > 0 {
		report.AddFinding(review.Finding{
			Title:          "Design document lacks explicit design decisions",
			Severity:       review.SeverityHigh.String(),
			Location:       "Design",
			Recommendation: "Add design decisions with format: D1, D2, etc. with rationale and trade-offs",
		})
	}
}

// checkArchitecturalConsistency checks consistency across documents
func (a *ArchitectureValidationAgent) checkArchitecturalConsistency(changePath, design string, report *review.Report) {
	// Extract component mentions from design
	components := a.extractComponents(design)

	// Check if components have corresponding specs
	specsPath := filepath.Join(changePath, "specs")
	entries, err := os.ReadDir(specsPath)
	if err != nil {
		return
	}

	specNames := make(map[string]bool)
	for _, entry := range entries {
		if entry.IsDir() {
			specNames[entry.Name()] = true
		}
	}

	// Check for components without specs
	for component := range components {
		normalized := strings.ToLower(strings.ReplaceAll(component, " ", "-"))
		if !specNames[normalized] && !specNames[component] {
			report.AddFinding(review.Finding{
				Title:          fmt.Sprintf("Component mentioned in design but no spec found: %s", component),
				Severity:       review.SeverityMedium.String(),
				Location:       "Consistency",
				Recommendation: fmt.Sprintf("Create specs/%s/spec.md or remove reference from design", normalized),
			})
		}
	}
}

// extractComponents extracts component names from design
func (a *ArchitectureValidationAgent) extractComponents(design string) map[string]bool {
	components := make(map[string]bool)

	// Look for explicit component patterns
	re := regexp.MustCompile(`(?:Component|Module|Service|Agent|Capability):\s*([A-Za-z0-9][A-Za-z0-9\s-]+)`)
	matches := re.FindAllStringSubmatch(design, -1)

	for _, match := range matches {
		if len(match) >= 2 {
			component := strings.TrimSpace(match[1])
			if len(component) > 2 {
				// Normalize to hyphenated for spec lookup
				normalized := strings.ToLower(strings.ReplaceAll(component, " ", "-"))
				components[normalized] = true
			}
		}
	}

	// Also look for hyphenated identifiers in backticks (e.g. `my-component`)
	re2 := regexp.MustCompile("`([a-z0-9]+(?:-[a-z0-9]+)+)`")
	matches2 := re2.FindAllStringSubmatch(design, -1)

	for _, match := range matches2 {
		if len(match) >= 2 {
			components[match[1]] = true
		}
	}

	return components
}

// checkPatterns checks for known patterns and anti-patterns
func (a *ArchitectureValidationAgent) checkPatterns(designPath, design string, report *review.Report) {
	// Check for good patterns
	goodPatterns := map[string]string{
		"orchestrator": "Uses orchestrator pattern for coordination",
		"registry":     "Uses registry pattern for extensibility",
		"factory":      "Uses factory pattern for object creation",
		"repository":   "Uses repository pattern for data access",
		"strategy":     "Uses strategy pattern for algorithms",
		"observer":     "Uses observer pattern for notifications",
		"adapter":      "Uses adapter pattern for integration",
	}

	foundPatterns := 0
	for pattern := range goodPatterns {
		if strings.Contains(strings.ToLower(design), pattern) {
			foundPatterns++
		}
	}

	// Check for anti-patterns
	antiPatterns := map[string]string{
		"god object":     "Avoid god objects that do too much",
		"tight coupling": "Reduce tight coupling between components",
		"circular":       "Avoid circular dependencies",
		"global state":   "Minimize global state",
		"magic number":   "Avoid magic numbers, use constants",
		"hard-coded":     "Avoid hard-coded values",
	}

	for antiPattern, message := range antiPatterns {
		if strings.Contains(strings.ToLower(design), antiPattern) {
			report.AddFinding(review.Finding{
				Title:          fmt.Sprintf("Potential anti-pattern detected: %s", antiPattern),
				Severity:       review.SeverityMedium.String(),
				Location:       "Patterns",
				Recommendation: message,
			})
		}
	}

	// Check for diagrams
	hasDiagrams := strings.Contains(design, "```") ||
		strings.Contains(design, "mermaid")

	if !hasDiagrams {
		report.AddFinding(review.Finding{
			Title:          "Design lacks architectural diagrams",
			Severity:       review.SeverityLow.String(),
			Location:       "Design",
			Recommendation: "Add mermaid diagrams to visualize architecture",
		})
	}
}

// checkScalability checks for scalability considerations
func (a *ArchitectureValidationAgent) checkScalability(designPath, design string, report *review.Report) {
	designLower := strings.ToLower(design)

	// Check for performance considerations
	perfKeywords := []string{
		"performance", "scalability", "cache", "async",
		"parallel", "concurrent", "optimization",
	}

	hasPerfConsiderations := false
	for _, keyword := range perfKeywords {
		if strings.Contains(designLower, keyword) {
			hasPerfConsiderations = true
			break
		}
	}

	// Check for blocking operations
	blockingPatterns := []string{
		"synchronous", "blocking", "sequential",
	}

	hasBlockingConcerns := false
	for _, pattern := range blockingPatterns {
		if strings.Contains(designLower, pattern) {
			hasBlockingConcerns = true
			break
		}
	}

	// If we see blocking concerns but no perf considerations
	if hasBlockingConcerns && !hasPerfConsiderations {
		report.AddFinding(review.Finding{
			Title:          "Design mentions blocking operations without performance analysis",
			Severity:       review.SeverityMedium.String(),
			Location:       "Scalability",
			Recommendation: "Add section discussing performance implications and mitigation strategies",
		})
	}

	// Check for error handling
	hasErrorHandling := strings.Contains(designLower, "error") ||
		strings.Contains(designLower, "failure") ||
		strings.Contains(designLower, "retry")

	if !hasErrorHandling {
		report.AddFinding(review.Finding{
			Title:          "Design lacks error handling strategy",
			Severity:       review.SeverityMedium.String(),
			Location:       "Resilience",
			Recommendation: "Add section describing error handling, retries, and failure modes",
		})
	}
}

// checkDesignSpecConsistency checks consistency between design and specs
func (a *ArchitectureValidationAgent) checkDesignSpecConsistency(changePath string, report *review.Report) {
	// Read design
	designPath := filepath.Join(changePath, "design.md")
	designContent, err := os.ReadFile(designPath)
	if err != nil {
		return
	}

	design := string(designContent)

	// Read all specs
	specsPath := filepath.Join(changePath, "specs")
	entries, err := os.ReadDir(specsPath)
	if err != nil {
		return
	}

	// Check for interface mismatches
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		specFile := filepath.Join(specsPath, entry.Name(), "spec.md")
		specContent, err := os.ReadFile(specFile)
		if err != nil {
			continue
		}

		spec := string(specContent)

		// Check if spec references design decisions
		hasDesignRef := strings.Contains(spec, "design.md") ||
			strings.Contains(spec, "Design") ||
			regexp.MustCompile(`D\d+`).MatchString(spec)

		// Check if design references this spec
		hasSpecRef := strings.Contains(design, entry.Name())

		if hasSpecRef && !hasDesignRef {
			report.AddFinding(review.Finding{
				Title:          fmt.Sprintf("Spec should reference design decisions: %s", entry.Name()),
				Severity:       review.SeverityLow.String(),
				Location:       "Consistency",
				Recommendation: "Add references to relevant design decisions in spec",
			})
		}
	}
}

func init() {
	review.Register(NewArchitectureValidationAgent())
}
