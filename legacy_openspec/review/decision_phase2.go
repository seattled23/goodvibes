// File: decision_phase2.go
// Phase 2 Implementation: Task 2.3 - Approval Decisioning
// Implements D5: Severity thresholds (CRITICAL>0=BLOCKED, HIGH>2=NEEDS_WORK, MEDIUM>5=CONDITIONAL)

package review

import (
	"fmt"
	"time"
)

// ApprovalDecision represents the final determination on whether to approve/block a change
type ApprovalDecision struct {
	Status            string    `json:"status"` // APPROVED, CONDITIONAL, NEEDS_WORK, BLOCKED
	Reason            string    `json:"reason"`
	AppliedThresholds Thresholds `json:"applied_thresholds"`
	CriticalFindings  []Finding  `json:"critical_findings"`
	HighFindings      []Finding  `json:"high_findings"`
	Timestamp         string    `json:"timestamp"`
	OverrideApplied   bool      `json:"override_applied,omitempty"`
	OverrideReason    string    `json:"override_reason,omitempty"`
}

// Thresholds define when decision status changes
type Thresholds struct {
	CriticalBlocksChange bool `json:"critical_blocks_change"` // If true, any CRITICAL blocks
	HighThreshold        int  `json:"high_threshold"`         // e.g., >2 HIGH blocks
	MediumThreshold      int  `json:"medium_threshold"`       // e.g., >5 MEDIUM warns
}

// MakeApprovalDecision applies severity thresholds to determine merge approval
// Task 2.3: Decision algorithm with CRITICAL>0, HIGH>2, MEDIUM>5 thresholds
func (o *Orchestrator) MakeApprovalDecision(consolidated *ConsolidatedReport, customThresholds *Thresholds) *ApprovalDecision {
	decision := &ApprovalDecision{
		Timestamp: time.Now().Format(time.RFC3339),
		AppliedThresholds: o.getThresholds(customThresholds),
		CriticalFindings: []Finding{},
		HighFindings:     []Finding{},
	}

	// Extract critical and high severity findings
	for _, finding := range consolidated.AllFindings {
		if finding.Severity == "CRITICAL" {
			decision.CriticalFindings = append(decision.CriticalFindings, finding)
		} else if finding.Severity == "HIGH" {
			decision.HighFindings = append(decision.HighFindings, finding)
		}
	}

	// Apply D5 algorithm: CRITICAL>0=BLOCKED, HIGH>2=NEEDS_WORK, MEDIUM>5=CONDITIONAL
	counts := consolidated.ConsolidatedCounts

	// Step 1: Check CRITICAL threshold (default: >0 blocks change)
	if decision.AppliedThresholds.CriticalBlocksChange && len(decision.CriticalFindings) > 0 {
		decision.Status = "BLOCKED"
		decision.Reason = fmt.Sprintf(
			"Change BLOCKED: %d critical issue(s) found. %s",
			len(decision.CriticalFindings),
			decision.CriticalFindings[0].Title,
		)
		return decision
	}

	// Step 2: Check HIGH threshold (default: >2 high findings)
	if counts.High > decision.AppliedThresholds.HighThreshold {
		decision.Status = "NEEDS_WORK"
		decision.Reason = fmt.Sprintf(
			"Change NEEDS_WORK: %d high severity issue(s) found (threshold: >%d). %s",
			counts.High,
			decision.AppliedThresholds.HighThreshold,
			decision.HighFindings[0].Title,
		)
		return decision
	}

	// Step 3: Check MEDIUM threshold (default: >5 medium findings = conditional)
	if counts.Medium > decision.AppliedThresholds.MediumThreshold {
		decision.Status = "CONDITIONAL"
		decision.Reason = fmt.Sprintf(
			"Change CONDITIONAL: %d medium severity issue(s) found (threshold: >%d). Approval allowed with mitigations.",
			counts.Medium,
			decision.AppliedThresholds.MediumThreshold,
		)
		return decision
	}

	// Step 4: Check for conflicts and flag for review
	if len(consolidated.Conflicts) > 0 {
		decision.Status = "CONDITIONAL"
		decision.Reason = fmt.Sprintf(
			"Change CONDITIONAL: %d conflict(s) detected between agents. Manual review required to resolve disagreement.",
			len(consolidated.Conflicts),
		)
		return decision
	}

	// Step 5: All checks passed
	decision.Status = "APPROVED"
	decision.Reason = "Change APPROVED: All findings within acceptable thresholds."

	return decision
}

// ApplyOverride allows emergency approval bypassing thresholds
// Task 2.3: Override mechanism with audit trail
func (o *Orchestrator) ApplyOverride(decision *ApprovalDecision, overrideReason string, overrideKey string) *ApprovalDecision {
	// In production, verify overrideKey is valid (e.g., signed token, verified user)
	// For now, accept if override reason is provided

	if overrideReason == "" {
		return decision // No override applied
	}

	decision.Status = "APPROVED" // Override always approves
	decision.OverrideApplied = true
	decision.OverrideReason = overrideReason
	decision.Reason = fmt.Sprintf("OVERRIDE APPLIED: %s (original decision: %s)", overrideReason, decision.Reason)

	return decision
}

// getThresholds returns default or custom thresholds
func (o *Orchestrator) getThresholds(custom *Thresholds) Thresholds {
	if custom != nil {
		return *custom
	}

	// D5 defaults: CRITICAL>0 blocks, HIGH>2 needs work, MEDIUM>5 conditional
	return Thresholds{
		CriticalBlocksChange: true,
		HighThreshold:        2,
		MediumThreshold:      5,
	}
}

// ValidateDecision checks consistency of approval decision
// Helper for Task 2.3 testing
func (o *Orchestrator) ValidateDecision(decision *ApprovalDecision) error {
	if decision.Status == "" {
		return fmt.Errorf("decision status is empty")
	}

	validStatuses := map[string]bool{
		"APPROVED":     true,
		"CONDITIONAL":  true,
		"NEEDS_WORK":   true,
		"BLOCKED":      true,
	}

	if !validStatuses[decision.Status] {
		return fmt.Errorf("invalid decision status: %s", decision.Status)
	}

	if decision.Reason == "" {
		return fmt.Errorf("decision reason is empty")
	}

	// Consistency checks
	if decision.Status == "APPROVED" && len(decision.CriticalFindings) > 0 {
		return fmt.Errorf("APPROVED decision with critical findings is inconsistent")
	}

	if decision.Status == "BLOCKED" && decision.AppliedThresholds.CriticalBlocksChange && len(decision.CriticalFindings) == 0 {
		return fmt.Errorf("BLOCKED decision without critical findings is inconsistent")
	}

	return nil
}

// DecisionWithAudit tracks who made the decision and when
type DecisionWithAudit struct {
	Decision          *ApprovalDecision `json:"decision"`
	DecidedBy         string            `json:"decided_by"`
	DecisionTime      time.Time         `json:"decision_time"`
	AuditTrail        []AuditEntry      `json:"audit_trail,omitempty"`
}

// AuditEntry logs each decision step
type AuditEntry struct {
	Timestamp string `json:"timestamp"`
	Action    string `json:"action"`
	Details   string `json:"details,omitempty"`
}
