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

// CapabilityCoverageAgent verifies that each feature has corresponding specifications
type CapabilityCoverageAgent struct{}

// NewCapabilityCoverageAgent creates a new capability coverage agent
func NewCapabilityCoverageAgent() *CapabilityCoverageAgent {
	return &CapabilityCoverageAgent{}
}

// Name returns the agent name
func (a *CapabilityCoverageAgent) Name() string {
	return "capability-coverage"
}

// Description returns the agent description
func (a *CapabilityCoverageAgent) Description() string {
	return "Verifies that each feature in proposal has corresponding spec coverage"
}

// InstructionFile returns the path to the instruction file for this agent
func (a *CapabilityCoverageAgent) InstructionFile() string {
	return "openspec/review-agents/capability-coverage.instructions.md"
}

// Review performs capability coverage analysis
func (a *CapabilityCoverageAgent) Review(ctx context.Context, changeID string) (*review.Report, error) {
	report := review.NewReport()

	changePath := filepath.Join("openspec", "changes", changeID)

	// Extract features from proposal and design
	features := a.extractFeatures(changePath, report)

	// Map specs to features
	specCoverage := a.mapSpecsToFeatures(changePath, features, report)

	// Check for uncovered features
	a.checkCoverage(features, specCoverage, report)

	// Check for orphaned specs
	a.checkOrphanedSpecs(changePath, features, report)

	// Check dependencies
	a.checkDependencies(changePath, report)

	return report, nil
}

// extractFeatures extracts features from proposal.md and design.md
func (a *CapabilityCoverageAgent) extractFeatures(changePath string, report *review.Report) map[string]bool {
	features := make(map[string]bool)

	// Extract from proposal
	proposalPath := filepath.Join(changePath, "proposal.md")
	if content, err := os.ReadFile(proposalPath); err == nil {
		a.extractFeaturesFromContent(string(content), features)
	}

	// Extract from design
	designPath := filepath.Join(changePath, "design.md")
	if content, err := os.ReadFile(designPath); err == nil {
		a.extractFeaturesFromContent(string(content), features)
	}

	// Note: don't auto-add spec directory names to features here; features should be
	// derived from proposal/design content. Orphaned specs are detected separately.

	return features
}

// extractFeaturesFromContent extracts feature identifiers from text
func (a *CapabilityCoverageAgent) extractFeaturesFromContent(content string, features map[string]bool) {
	// Look for feature patterns in structured lists:
	// - 1. **feature-name**: description
	// - - **feature-name**: description
	// - `feature-name`

	// Match bold hyphenated words in lists
	re := regexp.MustCompile(`(?:^|\n)(?:[\d\.\s*-]+)\*\*([a-z0-9]+(?:-[a-z0-9]+)+)\*\*`)
	matches := re.FindAllStringSubmatch(content, -1)

	for _, match := range matches {
		if len(match) >= 2 {
			features[match[1]] = true
		}
	}

	// Match hyphenated words in backticks
	re2 := regexp.MustCompile("`([a-z0-9]+(?:-[a-z0-9]+)+)`")
	matches2 := re2.FindAllStringSubmatch(content, -1)

	for _, match := range matches2 {
		if len(match) >= 2 {
			features[match[1]] = true
		}
	}

	// Match plain hyphenated words (less certain, but helps catch mentioned features)
	// Must be preceded by space or start of line, and followed by space or punctuation.
	re3 := regexp.MustCompile(`(?:\s|^)([a-z0-9]+(?:-[a-z0-9]+)+)(?:\s|[.,!?;]|$)`)
	matches3 := re3.FindAllStringSubmatch(content, -1)
	for _, match := range matches3 {
		if len(match) >= 2 {
			features[match[1]] = true
		}
	}
}

// mapSpecsToFeatures builds coverage map
func (a *CapabilityCoverageAgent) mapSpecsToFeatures(changePath string, features map[string]bool, report *review.Report) map[string]string {
	coverage := make(map[string]string)

	specsPath := filepath.Join(changePath, "specs")
	entries, err := os.ReadDir(specsPath)
	if err != nil {
		return coverage
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		specFile := filepath.Join(specsPath, entry.Name(), "spec.md")
		if _, err := os.Stat(specFile); err == nil {
			// Check if this spec covers a known feature
			featureName := entry.Name()
			if features[featureName] {
				coverage[featureName] = specFile
			}

			// Check spec completeness
			content, err := os.ReadFile(specFile)
			if err == nil {
				specContent := string(content)

				// Count requirements
				reqCount := strings.Count(specContent, "### REQ-")
				scenarioCount := strings.Count(specContent, "#### Scenario:")

				if reqCount == 0 {
					report.AddFinding(review.Finding{
						Title:          fmt.Sprintf("Spec has no requirements: %s", specFile),
						Severity:       review.SeverityHigh.String(),
						Location:       "Coverage",
						Recommendation: "Add requirements with REQ- prefix",
					})
				} else if scenarioCount < reqCount {
					completeness := (scenarioCount * 100) / reqCount
					if completeness < 50 {
						report.AddFinding(review.Finding{
							Title:          fmt.Sprintf("Spec has incomplete scenario coverage (%d%%): %s", completeness, specFile),
							Severity:       review.SeverityMedium.String(),
							Location:       "Coverage",
							Recommendation: "Add scenarios for all requirements",
						})
					}
				}
			}
		}
	}

	return coverage
}

// checkCoverage checks for features without specs
func (a *CapabilityCoverageAgent) checkCoverage(features map[string]bool, coverage map[string]string, report *review.Report) {
	for feature := range features {
		if _, covered := coverage[feature]; !covered {
			// Check if this is a significant feature or just a common word
			if len(feature) > 8 || strings.Contains(feature, "review") || strings.Contains(feature, "agent") {
				report.AddFinding(review.Finding{
					Title:          fmt.Sprintf("Feature lacks specification: %s", feature),
					Severity:       review.SeverityHigh.String(),
					Location:       "Coverage",
					Recommendation: fmt.Sprintf("Create specs/%s/spec.md with requirements", feature),
				})
			}
		}
	}
}

// checkOrphanedSpecs checks for specs without corresponding features
func (a *CapabilityCoverageAgent) checkOrphanedSpecs(changePath string, features map[string]bool, report *review.Report) {
	specsPath := filepath.Join(changePath, "specs")
	entries, err := os.ReadDir(specsPath)
	if err != nil {
		return
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		specName := entry.Name()
		if !features[specName] {
			// This spec doesn't correspond to any mentioned feature
			specFile := filepath.Join(specsPath, specName, "spec.md")
			if _, err := os.Stat(specFile); err == nil {
				report.AddFinding(review.Finding{
					Title:          fmt.Sprintf("Spec exists but feature not mentioned in proposal: %s", specName),
					Severity:       review.SeverityLow.String(),
					Location:       "Coverage",
					Recommendation: "Either add feature to proposal or remove orphaned spec",
				})
			}
		}
	}
}

// checkDependencies checks for dependency cycles and ordering
func (a *CapabilityCoverageAgent) checkDependencies(changePath string, report *review.Report) {
	specsPath := filepath.Join(changePath, "specs")
	entries, err := os.ReadDir(specsPath)
	if err != nil {
		return
	}

	// Build dependency graph
	dependencies := make(map[string][]string)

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
		specName := entry.Name()

		// Look for "Depends On:" or cross-references
		re := regexp.MustCompile("(?:Depends On|Used By):\\s*`([^`]+)`")
		matches := re.FindAllStringSubmatch(specContent, -1)

		for _, match := range matches {
			if len(match) > 1 {
				dep := match[1]
				dependencies[specName] = append(dependencies[specName], dep)
			}
		}
	}

	// Check for circular dependencies using DFS
	visited := make(map[string]bool)
	recStack := make(map[string]bool)

	var hasCycle func(string) bool
	hasCycle = func(node string) bool {
		visited[node] = true
		recStack[node] = true

		for _, dep := range dependencies[node] {
			if !visited[dep] {
				if hasCycle(dep) {
					return true
				}
			} else if recStack[dep] {
				return true
			}
		}

		recStack[node] = false
		return false
	}

	for spec := range dependencies {
		if !visited[spec] {
			if hasCycle(spec) {
				report.AddFinding(review.Finding{
					Title:          fmt.Sprintf("Circular dependency detected involving: %s", spec),
					Severity:       review.SeverityCritical.String(),
					Location:       "Dependencies",
					Recommendation: "Remove circular dependencies to enable proper implementation ordering",
				})
				break
			}
		}
	}
}

func init() {
	review.Register(NewCapabilityCoverageAgent())
}
