package review

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"
)

// Report represents the output from a review agent
type Report struct {
	Agent                  string         `json:"agent"`      // Agent name that produced this report
	Change                 string         `json:"change"`     // Change ID being reviewed
	Timestamp              string         `json:"timestamp"`  // ISO 8601 timestamp
	Findings               []Finding      `json:"findings"`   // Array of findings
	Score                  int            `json:"score"`      // Overall quality score (0-100)
	Status                 string         `json:"status"`     // APPROVED|CONDITIONAL|NEEDS_WORK|BLOCKED
	Error                  string         `json:"error,omitempty"` // Error message if execution failed
	SeverityCounts         SeverityCounts `json:"severity_counts,omitempty"` // Counts by severity level
	ExecutionTimeSeconds   int            `json:"execution_time_seconds,omitempty"` // How long agent took to run
	InstructionHash        string         `json:"instruction_hash,omitempty"` // Hash of agent instruction for cache validation
}

// Finding represents a single issue found by a review agent
type Finding struct {
	ID               string `json:"id"`               // Unique finding ID
	Title            string `json:"title"`            // Brief title
	Severity         string `json:"severity"`         // CRITICAL|HIGH|MEDIUM|LOW
	Location         string `json:"location"`         // File/location reference
	Description      string `json:"description"`      // Detailed explanation
	Recommendation   string `json:"recommendation"`   // Suggested fix
	Evidence         string `json:"evidence"`         // Supporting evidence
	AffectedComponent string `json:"affected_component"` // Component reference
}

// SeverityCounts is defined in severity.go (imported from that package)

// ConsolidatedReport aggregates findings from multiple agents
type ConsolidatedReport struct {
	ChangeID            string                 `json:"change_id,omitempty"`         // ID of change being reviewed
	Timestamp           string                 `json:"timestamp"`                   // ISO 8601 timestamp
	AgentsRun           []string               `json:"agents_run"`                  // Which agents ran
	AgentsSkipped       []string               `json:"agents_skipped,omitempty"`    // Which agents skipped
	FindingsByAgent     map[string][]Finding   `json:"findings_by_agent"`           // Findings grouped by agent
	AllFindings         []Finding              `json:"all_findings"`                // Deduplicated findings
	ConsolidatedCounts  SeverityCounts         `json:"consolidated_counts"`         // Aggregate counts
	Conflicts           []ConflictFinding      `json:"conflicts,omitempty"`         // Disagreements between agents
	Summary             string                 `json:"summary"`                     // Human-readable summary
	ApprovalStatus      string                 `json:"approval_status,omitempty"`   // Set by MakeApprovalDecision (APPROVED|CONDITIONAL|BLOCKED)
	ApprovalReason      string                 `json:"approval_reason,omitempty"`   // Set by MakeApprovalDecision
	AgentScores         map[string]int         `json:"agent_scores,omitempty"`      // Individual agent scores
	OverallScore        int                    `json:"overall_score"`               // Aggregate quality score (0-100) for CLI
	OverallStatus       ApprovalStatus         `json:"overall_status"`              // Overall approval status for CLI
	mu                  sync.Mutex
} 

// ConflictFinding represents a disagreement between agents on severity
type ConflictFinding struct {
	Issue              string    `json:"issue"`              // What agents disagree on
	Agents             []string  `json:"agents"`             // Which agents involved
	Perspectives       []Finding `json:"perspectives"`       // Different views from each agent
	Resolution         string    `json:"resolution"`         // How the conflict was resolved
	SeverityDifference int       `json:"severity_difference_count"` // How many severity levels apart
}

// NewReport creates a basic report structure
func NewReport() *Report {
	return &Report{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Findings:  make([]Finding, 0),
		Score:     100, // Start at perfect, deduct as findings are added
		Status:    "APPROVED",
	}
}

// NewConsolidatedReport creates a new consolidated report
func NewConsolidatedReport(changeID string) *ConsolidatedReport {
	return &ConsolidatedReport{
		ChangeID:        changeID,
		AgentsRun:       make([]string, 0),
		AgentsSkipped:   make([]string, 0),
		FindingsByAgent: make(map[string][]Finding),
		AllFindings:     make([]Finding, 0),
		Conflicts:       make([]ConflictFinding, 0),
		AgentScores:     make(map[string]int),
	}
} 

// AddFinding adds a finding to the report and updates the score
func (r *Report) AddFinding(finding Finding) {
	r.Findings = append(r.Findings, finding)
	r.updateCounts()
}

// updateCounts recalculates severity counts from findings
func (r *Report) updateCounts() {
	r.Score = r.CalculateScore()
	r.Status = string(r.DetermineStatus())
}

// CountsBySeverity returns counts of findings by severity level
func (r *Report) CountsBySeverity() SeverityCounts {
	counts := SeverityCounts{}
	for _, f := range r.Findings {
		switch strings.ToUpper(f.Severity) {
		case "CRITICAL":
			counts.Critical++
		case "HIGH":
			counts.High++
		case "MEDIUM":
			counts.Medium++
		case "LOW":
			counts.Low++
		}
	}
	return counts
}

// CalculateScore calculates the overall score based on findings
// Formula: 100 - (Critical*20 + High*20 + Medium*5 + Low*1)
func (r *Report) CalculateScore() int {
	counts := r.CountsBySeverity()
	score := 100 - (counts.Critical*40 + counts.High*20 + counts.Medium*5 + counts.Low*1)
	if score < 0 {
		score = 0
	}
	return score
}

// DetermineStatus determines approval status based on findings
func (r *Report) DetermineStatus() ApprovalStatus {
	counts := r.CountsBySeverity()
	if counts.Critical > 0 {
		return StatusBlocked
	}
	if counts.High > 0 {
		return StatusNeedsWork
	}
	if counts.Medium > 0 {
		return StatusConditional
	}
	return StatusApproved
}

// ToJSON serializes the report to JSON bytes
func (r *Report) ToJSON() ([]byte, error) {
	return json.MarshalIndent(r, "", "  ")
}

// ToMarkdown converts the report to markdown format
func (r *Report) ToMarkdown() string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("# Review Report: %s\n\n", r.Agent))
	sb.WriteString(fmt.Sprintf("**Timestamp**: %s\n", r.Timestamp))
	if r.Change != "" {
		sb.WriteString(fmt.Sprintf("**Change**: %s\n", r.Change))
	}

	sb.WriteString(fmt.Sprintf("**Status**: %s\n", r.Status))
	sb.WriteString(fmt.Sprintf("**Score**: %d/100\n\n", r.Score))

	counts := r.CountsBySeverity()
	sb.WriteString("## Summary\n\n")
	sb.WriteString(fmt.Sprintf("- **Critical**: %d\n", counts.Critical))
	sb.WriteString(fmt.Sprintf("- **High**: %d\n", counts.High))
	sb.WriteString(fmt.Sprintf("- **Medium**: %d\n", counts.Medium))
	sb.WriteString(fmt.Sprintf("- **Low**: %d\n\n", counts.Low))

	if r.Error != "" {
		sb.WriteString(fmt.Sprintf("**Error**: %s\n\n", r.Error))
		return sb.String()
	}

	if len(r.Findings) == 0 {
		sb.WriteString("✅ No issues found.\n")
		return sb.String()
	}

	sb.WriteString("## Findings\n\n")

	// Group findings by severity
	bySeverity := make(map[string][]Finding)
	severityOrder := []string{"CRITICAL", "HIGH", "MEDIUM", "LOW"}
	for _, f := range r.Findings {
		sev := strings.ToUpper(f.Severity)
		bySeverity[sev] = append(bySeverity[sev], f)
	}

	// Write findings in severity order
	for _, sev := range severityOrder {
		findings := bySeverity[sev]
		if len(findings) == 0 {
			continue
		}

		sb.WriteString(fmt.Sprintf("### %s Issues (%d)\n\n", sev, len(findings)))

		for i, f := range findings {
			sb.WriteString(fmt.Sprintf("#### %d. %s\n\n", i+1, f.Title))
			
			if f.Location != "" {
				sb.WriteString(fmt.Sprintf("**Location**: %s\n\n", f.Location))
			}

			if f.Description != "" {
				sb.WriteString(fmt.Sprintf("**Description**: %s\n\n", f.Description))
			}

			if f.Recommendation != "" {
				sb.WriteString(fmt.Sprintf("**Recommendation**: %s\n\n", f.Recommendation))
			}

			if f.Evidence != "" {
				sb.WriteString(fmt.Sprintf("**Evidence**: %s\n\n", f.Evidence))
			}
		}
	}

	return sb.String()
}

// AddReport adds a report's findings to the consolidated report
func (cr *ConsolidatedReport) AddReport(agentID string, report *Report) {
	cr.mu.Lock()
	defer cr.mu.Unlock()

	cr.FindingsByAgent[agentID] = report.Findings
	cr.AllFindings = append(cr.AllFindings, report.Findings...)

	// Update counts
	counts := report.CountsBySeverity()
	cr.ConsolidatedCounts.Critical += counts.Critical
	cr.ConsolidatedCounts.High += counts.High
	cr.ConsolidatedCounts.Medium += counts.Medium
	cr.ConsolidatedCounts.Low += counts.Low

	// Record agent score for aggregate scoring
	if cr.AgentScores == nil {
		cr.AgentScores = make(map[string]int)
	}
	cr.AgentScores[agentID] = report.Score

	// Track agent run order
	cr.AgentsRun = append(cr.AgentsRun, agentID)
}

// CountsBySeverity returns the consolidated counts of findings by severity level
func (cr *ConsolidatedReport) CountsBySeverity() SeverityCounts {
	return cr.ConsolidatedCounts
}

// SetApprovalDecision records the approval decision
func (cr *ConsolidatedReport) SetApprovalDecision(status, reason string) {
	cr.ApprovalStatus = status
	cr.ApprovalReason = reason
}

// ToJSON serializes the consolidated report to JSON
func (cr *ConsolidatedReport) ToJSON() ([]byte, error) {
	return json.MarshalIndent(cr, "", "  ")
}

// ToMarkdown converts the consolidated report to markdown
func (cr *ConsolidatedReport) ToMarkdown() string {
	var sb strings.Builder

	sb.WriteString("# Consolidated Review Report\n\n")
	sb.WriteString(fmt.Sprintf("**Change ID**: %s\n", cr.ChangeID))
	sb.WriteString(fmt.Sprintf("**Timestamp**: %s\n\n", cr.Timestamp))

	sb.WriteString("## Summary\n\n")
	sb.WriteString(fmt.Sprintf("- **Agents Run**: %s\n", strings.Join(cr.AgentsRun, ", ")))
	if len(cr.AgentsSkipped) > 0 {
		sb.WriteString(fmt.Sprintf("- **Agents Skipped**: %s\n", strings.Join(cr.AgentsSkipped, ", ")))
	}
	sb.WriteString(fmt.Sprintf("- **Total Findings**: %d\n", len(cr.AllFindings)))
	sb.WriteString(fmt.Sprintf("- **Critical**: %d\n", cr.ConsolidatedCounts.Critical))
	sb.WriteString(fmt.Sprintf("- **High**: %d\n", cr.ConsolidatedCounts.High))
	sb.WriteString(fmt.Sprintf("- **Medium**: %d\n", cr.ConsolidatedCounts.Medium))
	sb.WriteString(fmt.Sprintf("- **Low**: %d\n\n", cr.ConsolidatedCounts.Low))

	if cr.ApprovalStatus != "" {
		sb.WriteString(fmt.Sprintf("**Approval Status**: %s\n", cr.ApprovalStatus))
		if cr.ApprovalReason != "" {
			sb.WriteString(fmt.Sprintf("**Reason**: %s\n\n", cr.ApprovalReason))
		}
	}

	if cr.Summary != "" {
		sb.WriteString(fmt.Sprintf("**Summary**: %s\n\n", cr.Summary))
	}

	// By-agent summary
	if len(cr.FindingsByAgent) > 0 {
		sb.WriteString("## Findings by Agent\n\n")
		for agentID, findings := range cr.FindingsByAgent {
			sb.WriteString(fmt.Sprintf("### %s\n", agentID))
			sb.WriteString(fmt.Sprintf("**Findings**: %d\n\n", len(findings)))

			for i, f := range findings {
				sb.WriteString(fmt.Sprintf("%d. **[%s]** %s\n", i+1, f.Severity, f.Title))
			}
			sb.WriteString("\n")
		}
	}

	// Conflicts
	if len(cr.Conflicts) > 0 {
		sb.WriteString("## Conflicts\n\n")
		for _, conflict := range cr.Conflicts {
			sb.WriteString(fmt.Sprintf("### %s\n", conflict.Issue))
			sb.WriteString(fmt.Sprintf("**Agents**: %s\n", strings.Join(conflict.Agents, ", ")))
			sb.WriteString(fmt.Sprintf("**Resolution**: %s\n\n", conflict.Resolution))
		}
	}

	return sb.String()
}
