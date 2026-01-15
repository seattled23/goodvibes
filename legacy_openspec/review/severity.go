package review

import "fmt"

// Severity represents the severity level of a finding
type Severity int

const (
	// SeverityLow represents nice-to-have enhancements
	SeverityLow Severity = iota
	// SeverityMedium represents quality issues that should be addressed
	SeverityMedium
	// SeverityHigh represents important issues that must be addressed soon
	SeverityHigh
	// SeverityCritical represents blocking issues that must be fixed immediately
	SeverityCritical
)

// String returns the string representation of a severity level
func (s Severity) String() string {
	switch s {
	case SeverityLow:
		return "LOW"
	case SeverityMedium:
		return "MEDIUM"
	case SeverityHigh:
		return "HIGH"
	case SeverityCritical:
		return "CRITICAL"
	default:
		return "UNKNOWN"
	}
}

// ParseSeverity converts a string to a Severity
func ParseSeverity(s string) (Severity, error) {
	switch s {
	case "LOW":
		return SeverityLow, nil
	case "MEDIUM":
		return SeverityMedium, nil
	case "HIGH":
		return SeverityHigh, nil
	case "CRITICAL":
		return SeverityCritical, nil
	default:
		return SeverityLow, fmt.Errorf("unknown severity: %s", s)
	}
}

// Weight returns the scoring weight for this severity
// Used in quality score calculation: 100 - (CRITICAL×40 + HIGH×20 + MEDIUM×5 + LOW×1)
func (s Severity) Weight() int {
	switch s {
	case SeverityLow:
		return 1
	case SeverityMedium:
		return 5
	case SeverityHigh:
		return 20
	case SeverityCritical:
		return 40
	default:
		return 0
	}
}

// ApprovalStatus represents the approval readiness of a change
type ApprovalStatus string

const (
	// StatusApproved indicates the change is ready to implement (score ≥ 80, no CRITICAL)
	StatusApproved ApprovalStatus = "APPROVED"	// StatusNeedsWork indicates the change has issues to address (score 60-80, HIGH findings)
	StatusNeedsWork ApprovalStatus = "NEEDS_WORK"	// StatusConditional indicates the change needs sign-off (score ≥ 60, no CRITICAL)
	StatusConditional ApprovalStatus = "CONDITIONAL"
	// StatusBlocked indicates the change must fix issues (score < 60 OR CRITICAL > 0)
	StatusBlocked ApprovalStatus = "BLOCKED"
)

// SeverityCounts holds counts of findings by severity
type SeverityCounts struct {
	Critical int `json:"critical"`
	High     int `json:"high"`
	Medium   int `json:"medium"`
	Low      int `json:"low"`
}

// Total returns the total number of findings
func (sc SeverityCounts) Total() int {
	return sc.Critical + sc.High + sc.Medium + sc.Low
}

// CalculateScore computes quality score: 100 - (CRITICAL×40 + HIGH×20 + MEDIUM×5 + LOW×1)
func (sc SeverityCounts) CalculateScore() int {
	score := 100 - (sc.Critical*40 + sc.High*20 + sc.Medium*5 + sc.Low*1)
	if score < 0 {
		return 0
	}
	return score
}

// DetermineStatus determines approval status based on score and CRITICAL count
func (sc SeverityCounts) DetermineStatus() ApprovalStatus {
	score := sc.CalculateScore()
	
	// Any CRITICAL issue blocks approval
	if sc.Critical > 0 {
		return StatusBlocked
	}
	
	// Score-based determination
	if score >= 80 {
		return StatusApproved
	} else if score >= 60 {
		return StatusConditional
	}
	
	return StatusBlocked
}

// String provides a summary of severity counts
func (sc SeverityCounts) String() string {
	return fmt.Sprintf("CRITICAL: %d, HIGH: %d, MEDIUM: %d, LOW: %d (Score: %d/100)",
		sc.Critical, sc.High, sc.Medium, sc.Low, sc.CalculateScore())
}
