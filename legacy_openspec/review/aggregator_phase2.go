// File: aggregator_phase2.go
// Phase 2 Implementation: Task 2.2 - Report Aggregation & Conflict Detection
// Implements D6: Include all perspectives, flag contradictions

package review

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// AggregateReports combines findings from multiple agents into consolidated view
// Task 2.2: Aggregate findings, detect conflicts, compute consolidated status
func (o *Orchestrator) AggregateReports(reports []*Report) *ConsolidatedReport {
	consolidated := &ConsolidatedReport{
		Timestamp:     time.Now().Format(time.RFC3339),
		AgentsRun:     []string{},
		FindingsByAgent: make(map[string][]Finding),
		AllFindings:   []Finding{},
		ConsolidatedCounts: SeverityCounts{},
		Conflicts:    []ConflictFinding{},
		Summary:      "",
	}

	// Skip null reports and count agents
	validReports := []*Report{}
	for _, report := range reports {
		if report != nil && report.Status != "TIMEOUT" && report.Error == "" {
			validReports = append(validReports, report)
			consolidated.AgentsRun = append(consolidated.AgentsRun, report.Agent)
		} else if report != nil && report.Status == "TIMEOUT" {
			consolidated.AgentsSkipped = append(consolidated.AgentsSkipped, report.Agent)
		}
	}

	if len(validReports) == 0 {
		consolidated.Summary = "No valid reports to aggregate"
		return consolidated
	}

	// Step 1: Collect all findings
	for _, report := range validReports {
		consolidated.FindingsByAgent[report.Agent] = report.Findings
		consolidated.AllFindings = append(consolidated.AllFindings, report.Findings...)
		
		// Sum severity counts
		consolidated.ConsolidatedCounts.Critical += report.SeverityCounts.Critical
		consolidated.ConsolidatedCounts.High += report.SeverityCounts.High
		consolidated.ConsolidatedCounts.Medium += report.SeverityCounts.Medium
		consolidated.ConsolidatedCounts.Low += report.SeverityCounts.Low
	}

	// Step 2: Sort findings by severity (CRITICAL > HIGH > MEDIUM > LOW)
	consolidated.AllFindings = o.sortByServerity(consolidated.AllFindings)

	// Step 3: Detect conflicts (D6)
	// Conflict = same issue reported by multiple agents with different severity
	consolidated.Conflicts = o.DetectConflicts(validReports)

	// Step 4: Generate summary
	consolidated.Summary = o.generateSummary(consolidated)

	return consolidated
}

// sortByServerity orders findings with highest severity first
func (o *Orchestrator) sortByServerity(findings []Finding) []Finding {
	severityOrder := map[string]int{
		"CRITICAL": 4,
		"HIGH":     3,
		"MEDIUM":   2,
		"LOW":      1,
	}

	sort.Slice(findings, func(i, j int) bool {
		si := severityOrder[findings[i].Severity]
		sj := severityOrder[findings[j].Severity]
		if si != sj {
			return si > sj // Higher severity first
		}
		return findings[i].Title < findings[j].Title // Alphabetical as tiebreaker
	})

	return findings
}

// DetectConflicts identifies findings that multiple agents reported with different severity
// Task 2.2: Conflict detection - include all perspectives, flag contradictions
func (o *Orchestrator) DetectConflicts(reports []*Report) []ConflictFinding {
	conflicts := []ConflictFinding{}

	// Build map of finding titles -> agents reporting them + severity
	// Use a simple matching on title (could be improved with fuzzy matching)
	findingsByTitle := make(map[string][]FindingWithAgent)

	for _, report := range reports {
		for _, finding := range report.Findings {
			// Normalize title for matching
			normalizedTitle := strings.ToLower(strings.TrimSpace(finding.Title))
			findingsByTitle[normalizedTitle] = append(findingsByTitle[normalizedTitle], FindingWithAgent{
				Finding: finding,
				Agent:   report.Agent,
			})
		}
	}

	// Check for conflicts: same finding, different severity
	for title, instances := range findingsByTitle {
		if len(instances) < 2 {
			continue // Not a conflict if only one agent reported it
		}

		// Check if severities differ
		severityMap := make(map[string][]string) // severity -> agents
		for _, instance := range instances {
			severityMap[instance.Finding.Severity] = append(
				severityMap[instance.Finding.Severity],
				instance.Agent,
			)
		}

		// Conflict exists if more than one severity level
		if len(severityMap) > 1 {
			conflict := ConflictFinding{
				Issue:         title,
				Agents:        extractAgents(instances),
				Perspectives:  extractFindings(instances),
				Resolution:    "Include all perspectives, flagged for human review",
				SeverityDifference: len(severityMap),
			}
			conflicts = append(conflicts, conflict)
		}
	}

	return conflicts
}

// Helpers for conflict detection
type FindingWithAgent struct {
	Finding Finding
	Agent   string
}

func extractAgents(fwa []FindingWithAgent) []string {
	agents := []string{}
	seen := make(map[string]bool)
	for _, f := range fwa {
		if !seen[f.Agent] {
			agents = append(agents, f.Agent)
			seen[f.Agent] = true
		}
	}
	return agents
}

func extractFindings(fwa []FindingWithAgent) []Finding {
	findings := []Finding{}
	for _, f := range fwa {
		findings = append(findings, f.Finding)
	}
	return findings
}

// generateSummary creates human-readable summary of consolidated findings
func (o *Orchestrator) generateSummary(consolidated *ConsolidatedReport) string {
	critical := consolidated.ConsolidatedCounts.Critical
	high := consolidated.ConsolidatedCounts.High
	medium := consolidated.ConsolidatedCounts.Medium
	low := consolidated.ConsolidatedCounts.Low

	summary := fmt.Sprintf(
		"Consolidated Report: %d agents analyzed. Found %d critical, %d high, %d medium, %d low severity issues.",
		len(consolidated.AgentsRun),
		critical, high, medium, low,
	)

	if len(consolidated.AgentsSkipped) > 0 {
		summary += fmt.Sprintf(" Skipped agents: %s.", strings.Join(consolidated.AgentsSkipped, ", "))
	}

	if len(consolidated.Conflicts) > 0 {
		summary += fmt.Sprintf(" %d conflicts detected (agents disagree on severity).", len(consolidated.Conflicts))
	}

	return summary
}

// Types ConsolidatedReport and ConflictFinding are defined in report.go
