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

// IntegrationPointsAgent validates external dependencies and integration patterns
type IntegrationPointsAgent struct{}

// NewIntegrationPointsAgent creates a new integration points agent
func NewIntegrationPointsAgent() *IntegrationPointsAgent {
	return &IntegrationPointsAgent{}
}

// Name returns the agent name
func (a *IntegrationPointsAgent) Name() string {
	return "integration-points"
}

// Description returns the agent description
func (a *IntegrationPointsAgent) Description() string {
	return "Maps external dependencies, validates interface contracts, and assesses integration risks"
}

// InstructionFile returns the path to the instruction file for this agent
func (a *IntegrationPointsAgent) InstructionFile() string {
	return "openspec/review-agents/integration-points.instructions.md"
}

// Review performs integration points analysis
func (a *IntegrationPointsAgent) Review(ctx context.Context, changeID string) (*review.Report, error) {
	report := review.NewReport()

	changePath := filepath.Join("openspec", "changes", changeID)

	// Analyze dependencies
	dependencies := a.analyzeDependencies(changePath, report)

	// Check interface contracts
	a.checkInterfaceContracts(changePath, dependencies, report)

	// Assess integration risks
	a.assessIntegrationRisks(changePath, dependencies, report)

	// Check data flow consistency
	a.checkDataFlow(changePath, report)

	// Validate CLI integration (if applicable)
	a.validateCLIIntegration(changePath, report)

	return report, nil
}

// analyzeDependencies identifies external dependencies
func (a *IntegrationPointsAgent) analyzeDependencies(changePath string, report *review.Report) map[string][]string {
	dependencies := make(map[string][]string)

	specsPath := filepath.Join(changePath, "specs")
	entries, err := os.ReadDir(specsPath)
	if err != nil {
		return dependencies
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
		componentName := entry.Name()

		// Look for dependency patterns
		patterns := []string{
			`Depends On:\s*\x60([^` + "`" + `]+)\x60`,
			`Used By:\s*\x60([^` + "`" + `]+)\x60`,
			`Integrates With:\s*\x60([^` + "`" + `]+)\x60`,
		}

		for _, pattern := range patterns {
			re := regexp.MustCompile(pattern)
			matches := re.FindAllStringSubmatch(specContent, -1)

			for _, match := range matches {
				if len(match) > 1 {
					dep := match[1]
					dependencies[componentName] = append(dependencies[componentName], dep)
				}
			}
		}

		// Look for external library mentions
		if strings.Contains(specContent, "import") ||
			strings.Contains(specContent, "library") ||
			strings.Contains(specContent, "package") {

			// Extract library names
			libRe := regexp.MustCompile(`(?:import|use|require)\s+["']([^"']+)["']`)
			libMatches := libRe.FindAllStringSubmatch(specContent, -1)

			for _, match := range libMatches {
				if len(match) > 1 {
					dependencies[componentName] = append(dependencies[componentName], "external:"+match[1])
				}
			}
		}
	}

	return dependencies
}

// checkInterfaceContracts validates interface contracts are well-defined
func (a *IntegrationPointsAgent) checkInterfaceContracts(changePath string, dependencies map[string][]string, report *review.Report) {
	specsPath := filepath.Join(changePath, "specs")

	for component := range dependencies {
		specFile := filepath.Join(specsPath, component, "spec.md")
		content, err := os.ReadFile(specFile)
		if err != nil {
			continue
		}

		specContent := string(content)

		// Check for interface definitions
		hasInterface := strings.Contains(specContent, "Interface") ||
			strings.Contains(specContent, "API") ||
			strings.Contains(specContent, "contract")

		// Check for request/response schemas
		hasSchemas := strings.Contains(specContent, "Request:") ||
			strings.Contains(specContent, "Response:") ||
			strings.Contains(specContent, "Schema:")

		// Check for error handling
		hasErrorHandling := strings.Contains(specContent, "Error") ||
			strings.Contains(specContent, "error handling") ||
			strings.Contains(specContent, "failure")

		if len(dependencies[component]) > 0 {
			if !hasInterface {
				report.AddFinding(review.Finding{
					Title:          fmt.Sprintf("Component has dependencies but lacks interface definition: %s", component),
					Severity:       review.SeverityHigh.String(),
					Location:       "Contracts",
					Recommendation: "Add interface contract with method signatures and data schemas",
				})
			}

			if !hasSchemas {
				report.AddFinding(review.Finding{
					Title:          fmt.Sprintf("Component lacks request/response schemas: %s", component),
					Severity:       review.SeverityMedium.String(),
					Location:       "Contracts",
					Recommendation: "Add schema definitions for API contracts",
				})
			}

			if !hasErrorHandling {
				report.AddFinding(review.Finding{
					Title:          fmt.Sprintf("Component lacks error handling specification: %s", component),
					Severity:       review.SeverityMedium.String(),
					Location:       "Contracts",
					Recommendation: "Add error codes, error messages, and recovery strategies",
				})
			}
		}
	}
}

// assessIntegrationRisks identifies integration risks
func (a *IntegrationPointsAgent) assessIntegrationRisks(changePath string, dependencies map[string][]string, report *review.Report) {
	specsPath := filepath.Join(changePath, "specs")

	for component, deps := range dependencies {
		specFile := filepath.Join(specsPath, component, "spec.md")
		content, err := os.ReadFile(specFile)
		if err != nil {
			continue
		}

		specContent := string(content)

		// Check for retry/circuit breaker patterns
		hasResiliencePatterns := strings.Contains(specContent, "retry") ||
			strings.Contains(specContent, "circuit breaker") ||
			strings.Contains(specContent, "timeout") ||
			strings.Contains(specContent, "fallback")

		// Check for network handling
		hasNetworkHandling := strings.Contains(specContent, "network") ||
			strings.Contains(specContent, "connection") ||
			strings.Contains(specContent, "HTTP")

		// If component has external dependencies
		externalDeps := 0
		for _, dep := range deps {
			if strings.HasPrefix(dep, "external:") {
				externalDeps++
			}
		}

		if externalDeps > 0 {
			if !hasResiliencePatterns {
				report.AddFinding(review.Finding{
					Title:          fmt.Sprintf("Component with external dependencies lacks resilience patterns: %s", component),
					Severity:       review.SeverityHigh.String(),
					Location:       "Resilience",
					Recommendation: "Add retry logic, circuit breakers, and timeout handling",
				})
			}

			if hasNetworkHandling && !hasResiliencePatterns {
				report.AddFinding(review.Finding{
					Title:          fmt.Sprintf("Network operations without failure handling: %s", component),
					Severity:       review.SeverityCritical.String(),
					Location:       "Resilience",
					Recommendation: "Add network error handling, retries, and fallback strategies",
				})
			}
		}

		// Check for single point of failure
		if len(deps) > 5 {
			report.AddFinding(review.Finding{
				Title:          fmt.Sprintf("Component has many dependencies (%d): %s", len(deps), component),
				Severity:       review.SeverityMedium.String(),
				Location:       "Risk",
				Recommendation: "Consider splitting component or using facade pattern to reduce coupling",
			})
		}
	}
}

// checkDataFlow traces data flow across components
func (a *IntegrationPointsAgent) checkDataFlow(changePath string, report *review.Report) {
	specsPath := filepath.Join(changePath, "specs")
	entries, err := os.ReadDir(specsPath)
	if err != nil {
		return
	}

	// Check each spec for data transformation descriptions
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

		// Check for data flow documentation
		hasDataFlow := strings.Contains(specContent, "data flow") ||
			strings.Contains(specContent, "Data Flow") ||
			strings.Contains(specContent, "transformation")

		// Check for schema evolution
		hasSchemaEvolution := strings.Contains(specContent, "schema") ||
			strings.Contains(specContent, "version") ||
			strings.Contains(specContent, "migration")

		// Look for data processing keywords
		processesData := strings.Contains(specContent, "process") ||
			strings.Contains(specContent, "transform") ||
			strings.Contains(specContent, "parse") ||
			strings.Contains(specContent, "serialize")

		if processesData && !hasDataFlow {
			report.AddFinding(review.Finding{
				Title:          fmt.Sprintf("Component processes data but lacks flow documentation: %s", entry.Name()),
				Severity:       review.SeverityLow.String(),
				Location:       "DataFlow",
				Recommendation: "Add data flow diagrams or descriptions",
			})
		}

		if processesData && !hasSchemaEvolution {
			report.AddFinding(review.Finding{
				Title:          fmt.Sprintf("Component lacks schema versioning strategy: %s", entry.Name()),
				Severity:       review.SeverityLow.String(),
				Location:       "DataFlow",
				Recommendation: "Document schema versioning and migration strategy",
			})
		}
	}
}

// validateCLIIntegration validates OpenSpec CLI integration
func (a *IntegrationPointsAgent) validateCLIIntegration(changePath string, report *review.Report) {
	// Check if this change includes CLI integration
	designPath := filepath.Join(changePath, "design.md")
	content, err := os.ReadFile(designPath)
	if err != nil {
		return
	}

	designContent := string(content)

	// Check for CLI mentions
	hasCLI := strings.Contains(designContent, "CLI") ||
		strings.Contains(designContent, "command") ||
		strings.Contains(designContent, "openspec ")

	if !hasCLI {
		return
	}

	// Validate CLI patterns
	hasVerbNoun := strings.Contains(designContent, "verb-noun") ||
		regexp.MustCompile(`openspec [a-z]+`).MatchString(designContent)

	if !hasVerbNoun {
		report.AddFinding(review.Finding{
			Title:          "CLI integration doesn't follow verb-noun pattern",
			Severity:       review.SeverityMedium.String(),
			Location:       "CLI",
			Recommendation: "Ensure CLI commands follow pattern: openspec <verb> <noun>",
		})
	}

	// Check for flag documentation
	hasFlags := strings.Contains(designContent, "--") ||
		strings.Contains(designContent, "flag")

	if hasCLI && !hasFlags {
		report.AddFinding(review.Finding{
			Title:          "CLI integration lacks flag documentation",
			Severity:       review.SeverityLow.String(),
			Location:       "CLI",
			Recommendation: "Document all CLI flags with descriptions",
		})
	}

	// Check for exit codes
	hasExitCodes := strings.Contains(designContent, "exit code") ||
		strings.Contains(designContent, "return code")

	if hasCLI && !hasExitCodes {
		report.AddFinding(review.Finding{
			Title:          "CLI integration lacks exit code specification",
			Severity:       review.SeverityMedium.String(),
			Location:       "CLI",
			Recommendation: "Document exit codes: 0=success, 1=error, etc.",
		})
	}
}

func init() {
	review.Register(NewIntegrationPointsAgent())
}
