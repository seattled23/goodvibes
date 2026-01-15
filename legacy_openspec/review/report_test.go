package review

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestReportCreation(t *testing.T) {
	report := NewReport()
	
	if report.Agent != "" {
		t.Errorf("expected empty agent, got '%s'", report.Agent)
	}
	if report.Change != "" {
		t.Errorf("expected empty change, got '%s'", report.Change)
	}
	if len(report.Findings) != 0 {
		t.Errorf("expected empty findings, got %d", len(report.Findings))
	}
	if report.Score != 100 {
		t.Errorf("expected initial score 100, got %d", report.Score)
	}
	if report.Status != "APPROVED" {
		t.Errorf("expected initial status APPROVED, got %s", report.Status)
	}
	// Verify timestamp is set and roughly current
	reportTime, err := time.Parse(time.RFC3339, report.Timestamp)
	if err != nil {
		t.Errorf("invalid timestamp format: %v", err)
	}
	if time.Since(reportTime) > 1*time.Second {
		t.Errorf("timestamp not current: %s", report.Timestamp)
	}
}

func TestAddFinding(t *testing.T) {
	report := NewReport()
	report.Agent = "test-agent"
	report.Change = "test-change"
	
	finding := Finding{
		ID:               "finding-1",
		Title:            "Missing specification",
		Severity:         "HIGH",
		Location:         "spec.md:42",
		Description:      "Missing requirement",
		Recommendation:   "Add requirement",
		Evidence:         "Section not found",
		AffectedComponent: "spec",
	}
	report.AddFinding(finding)
	
	if len(report.Findings) != 1 {
		t.Errorf("expected 1 finding, got %d", len(report.Findings))
	}
	
	reportFinding := report.Findings[0]
	if reportFinding.ID != "finding-1" {
		t.Errorf("expected ID 'finding-1', got '%s'", reportFinding.ID)
	}
	if reportFinding.Title != "Missing specification" {
		t.Errorf("expected title 'Missing specification', got '%s'", reportFinding.Title)
	}
	if reportFinding.Severity != "HIGH" {
		t.Errorf("expected severity HIGH, got %s", reportFinding.Severity)
	}
	if reportFinding.Location != "spec.md:42" {
		t.Errorf("expected location 'spec.md:42', got '%s'", reportFinding.Location)
	}
	if reportFinding.Description != "Missing requirement" {
		t.Errorf("expected description 'Missing requirement', got '%s'", reportFinding.Description)
	}
	if reportFinding.Recommendation != "Add requirement" {
		t.Errorf("expected recommendation 'Add requirement', got '%s'", reportFinding.Recommendation)
	}
	if reportFinding.AffectedComponent != "spec" {
		t.Errorf("expected affected component 'spec', got '%s'", reportFinding.AffectedComponent)
	}
}


func TestCountsBySeverity(t *testing.T) {
	report := NewReport()
	report.Agent = "test-agent"
	report.Change = "test-change"
	
	// Add findings with different severities
	report.AddFinding(Finding{Title: "Critical 1", Severity: "CRITICAL"})
	report.AddFinding(Finding{Title: "Critical 2", Severity: "CRITICAL"})
	report.AddFinding(Finding{Title: "High 1", Severity: "HIGH"})
	report.AddFinding(Finding{Title: "Medium 1", Severity: "MEDIUM"})
	report.AddFinding(Finding{Title: "Medium 2", Severity: "MEDIUM"})
	report.AddFinding(Finding{Title: "Medium 3", Severity: "MEDIUM"})
	report.AddFinding(Finding{Title: "Low 1", Severity: "LOW"})
	
	counts := report.CountsBySeverity()
	
	if counts.Critical != 2 {
		t.Errorf("expected 2 CRITICAL, got %d", counts.Critical)
	}
	if counts.High != 1 {
		t.Errorf("expected 1 HIGH, got %d", counts.High)
	}
	if counts.Medium != 3 {
		t.Errorf("expected 3 MEDIUM, got %d", counts.Medium)
	}
	if counts.Low != 1 {
		t.Errorf("expected 1 LOW, got %d", counts.Low)
	}
}

func TestCalculateScore(t *testing.T) {
	tests := []struct {
		name       string
		critical   int
		high       int
		medium     int
		low        int
		wantScore  int
	}{
		{
			name:      "no findings",
			critical:  0,
			high:      0,
			medium:    0,
			low:       0,
			wantScore: 100,
		},
		{
			name:      "only low",
			critical:  0,
			high:      0,
			medium:    0,
			low:       5,
			wantScore: 95, // 100 - (5*1) = 95
		},
		{
			name:      "critical blocks",
			critical:  1,
			high:      0,
			medium:    0,
			low:       0,
			wantScore: 60, // 100 - (1*40) = 60
		},
		{
			name:      "mixed findings",
			critical:  0,
			high:      2,
			medium:    3,
			low:       1,
			wantScore: 44, // 100 - (2*20 + 3*5 + 1*1) = 100 - 56 = 44
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			report := NewReport()
			for i := 0; i < tt.critical; i++ {
				report.AddFinding(Finding{Title: "Critical", Severity: "CRITICAL"})
			}
			for i := 0; i < tt.high; i++ {
				report.AddFinding(Finding{Title: "High", Severity: "HIGH"})
			}
			for i := 0; i < tt.medium; i++ {
				report.AddFinding(Finding{Title: "Medium", Severity: "MEDIUM"})
			}
			for i := 0; i < tt.low; i++ {
				report.AddFinding(Finding{Title: "Low", Severity: "LOW"})
			}
			
			score := report.CalculateScore()
			if score != tt.wantScore {
				t.Errorf("CalculateScore() = %d, want %d", score, tt.wantScore)
			}
		})
	}
}

func TestDetermineStatus(t *testing.T) {
	tests := []struct {
		name      string
		critical  int
		high      int
		wantStatus ApprovalStatus
	}{
		{
			name:       "approved - no findings",
			critical:   0,
			high:       0,
			wantStatus: StatusApproved,
		},
		{
			name:       "blocked - one critical",
			critical:   1,
			high:       0,
			wantStatus: StatusBlocked,
		},
		{
			name:       "conditional - two high (score=60)",
			critical:   0,
			high:       2,
			wantStatus: StatusConditional,
		},
		{
			name:       "blocked - critical wins over high",
			critical:   1,
			high:       2,
			wantStatus: StatusBlocked,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			report := NewReport()
			for i := 0; i < tt.critical; i++ {
				report.AddFinding(Finding{Title: "Critical", Severity: "CRITICAL"})
			}
			for i := 0; i < tt.high; i++ {
				report.AddFinding(Finding{Title: "High", Severity: "HIGH"})
			}
			
			counts := report.CountsBySeverity()
			status := counts.DetermineStatus()
			if status != tt.wantStatus {
				t.Errorf("DetermineStatus() = %s, want %s", status, tt.wantStatus)
			}
		})
	}
}

func TestReportToJSON(t *testing.T) {
	report := NewReport()
	report.Agent = "test-agent"
	report.Change = "test-change"
	report.AddFinding(Finding{
		Title:       "Missing spec",
		Severity:    "HIGH",
		Location:    "spec.md:42",
		Description: "Spec is incomplete",
		Recommendation: "Complete the spec",
	})
	
	jsonBytes, err := report.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON() error = %v", err)
	}
	
	// Verify it's valid JSON
	var unmarshaled Report
	if err := json.Unmarshal(jsonBytes, &unmarshaled); err != nil {
		t.Fatalf("invalid JSON output: %v", err)
	}
	
	if unmarshaled.Change != "test-change" {
		t.Errorf("unmarshaled change = %s, want test-change", unmarshaled.Change)
	}
	if unmarshaled.Agent != "test-agent" {
		t.Errorf("unmarshaled agent = %s, want test-agent", unmarshaled.Agent)
	}
	if len(unmarshaled.Findings) != 1 {
		t.Errorf("unmarshaled findings count = %d, want 1", len(unmarshaled.Findings))
	}
}

func TestReportToMarkdown(t *testing.T) {
	report := NewReport()
	report.Agent = "test-agent"
	report.Change = "test-change"
	report.AddFinding(Finding{
		Title:          "Critical issue",
		Severity:       "CRITICAL",
		Location:       "spec.md",
		Description:    "Missing requirement",
		Recommendation: "Add requirement",
	})
	report.AddFinding(Finding{
		Title:          "Design incomplete",
		Severity:       "HIGH",
		Location:       "design.md",
		Description:    "Design needs expansion",
		Recommendation: "Expand design",
	})
	
	md := report.ToMarkdown()
	
	if !strings.Contains(md, "test-agent") {
		t.Error("markdown missing agent name")
	}
	if !strings.Contains(md, "test-change") {
		t.Error("markdown missing change ID")
	}
	if !strings.Contains(md, "CRITICAL") {
		t.Error("markdown missing CRITICAL severity")
	}
	if !strings.Contains(md, "Critical issue") {
		t.Error("markdown missing finding title")
	}
	if !strings.Contains(md, "Add requirement") {
		t.Error("markdown missing recommendation")
	}
}

func TestConsolidatedReportCreation(t *testing.T) {
	consolidated := NewConsolidatedReport("test-change")
	
	if consolidated.ChangeID != "test-change" {
		t.Errorf("expected change ID 'test-change', got '%s'", consolidated.ChangeID)
	}
	if len(consolidated.AgentsRun) != 0 {
		t.Errorf("expected empty agents run, got %d", len(consolidated.AgentsRun))
	}
	if len(consolidated.FindingsByAgent) != 0 {
		t.Errorf("expected empty findings by agent, got %d", len(consolidated.FindingsByAgent))
	}
	if len(consolidated.AllFindings) != 0 {
		t.Errorf("expected empty all findings, got %d", len(consolidated.AllFindings))
	}
}

func TestConsolidatedReportAddReport(t *testing.T) {
	consolidated := NewConsolidatedReport("test-change")
	
	// Create first report
	report1 := NewReport()
	report1.Agent = "agent-a"
	report1.Change = "test-change"
	report1.AddFinding(Finding{Title: "Critical issue", Severity: "CRITICAL"})
	report1.AddFinding(Finding{Title: "Medium issue", Severity: "MEDIUM"})
	
	// Add to consolidated
	consolidated.AddReport("agent-a", report1)
	
	if len(consolidated.FindingsByAgent) != 1 {
		t.Errorf("expected 1 agent in findings map, got %d", len(consolidated.FindingsByAgent))
	}
	
	if len(consolidated.AllFindings) != 2 {
		t.Errorf("expected 2 findings in all findings, got %d", len(consolidated.AllFindings))
	}
	
	counts := consolidated.CountsBySeverity()
	if counts.Critical != 1 {
		t.Errorf("expected 1 CRITICAL, got %d", counts.Critical)
	}
	if counts.Medium != 1 {
		t.Errorf("expected 1 MEDIUM, got %d", counts.Medium)
	}
}

func TestConsolidatedReportMultipleAgents(t *testing.T) {
	consolidated := NewConsolidatedReport("test-change")
	
	// First agent report
	report1 := NewReport()
	report1.Agent = "agent-a"
	report1.AddFinding(Finding{Title: "Critical 1", Severity: "CRITICAL"})
	report1.AddFinding(Finding{Title: "Medium 1", Severity: "MEDIUM"})
	consolidated.AddReport("agent-a", report1)
	
	// Second agent report
	report2 := NewReport()
	report2.Agent = "agent-b"
	report2.AddFinding(Finding{Title: "High 1", Severity: "HIGH"})
	report2.AddFinding(Finding{Title: "High 2", Severity: "HIGH"})
	consolidated.AddReport("agent-b", report2)
	
	// Verify aggregation
	if len(consolidated.FindingsByAgent) != 2 {
		t.Errorf("expected 2 agents, got %d", len(consolidated.FindingsByAgent))
	}
	
	if len(consolidated.AllFindings) != 4 {
		t.Errorf("expected 4 total findings, got %d", len(consolidated.AllFindings))
	}
	
	counts := consolidated.CountsBySeverity()
	if counts.Critical != 1 {
		t.Errorf("expected 1 CRITICAL, got %d", counts.Critical)
	}
	if counts.High != 2 {
		t.Errorf("expected 2 HIGH, got %d", counts.High)
	}
	if counts.Medium != 1 {
		t.Errorf("expected 1 MEDIUM, got %d", counts.Medium)
	}
}

func TestConsolidatedReportStatus(t *testing.T) {
	tests := []struct {
		name         string
		findings     map[string][]Finding // agent -> findings
		wantStatus   ApprovalStatus
		wantApproved bool
	}{
		{
			name:         "all pass",
			findings:     map[string][]Finding{},
			wantStatus:   StatusApproved,
			wantApproved: true,
		},
		{
			name: "one critical",
			findings: map[string][]Finding{
				"agent": {Finding{Title: "Critical", Severity: "CRITICAL"}},
			},
			wantStatus:   StatusBlocked,
			wantApproved: false,
		},
		{
			name: "two high only (score=60, conditional)",
			findings: map[string][]Finding{
				"agent": {
					Finding{Title: "High 1", Severity: "HIGH"},
					Finding{Title: "High 2", Severity: "HIGH"},
				},
			},
			wantStatus:   StatusConditional,
			wantApproved: false,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			consolidated := NewConsolidatedReport("test")
			
			for agentID, findings := range tt.findings {
				report := NewReport()
				report.Agent = agentID
				for _, finding := range findings {
					report.AddFinding(finding)
				}
				consolidated.AddReport(agentID, report)
			}
			
			counts := consolidated.CountsBySeverity()
			status := counts.DetermineStatus()
			
			if status != tt.wantStatus {
				t.Errorf("DetermineStatus() = %s, want %s", status, tt.wantStatus)
			}
		})
	}
}

func TestConsolidatedReportMarkdown(t *testing.T) {
	consolidated := NewConsolidatedReport("test-change")
	consolidated.Timestamp = "2024-01-01T00:00:00Z"
	
	report := NewReport()
	report.Agent = "test-agent"
	report.AddFinding(Finding{
		Title:          "High priority issue",
		Severity:       "HIGH",
		Description:    "This is important",
		Recommendation: "Fix this",
	})
	
	consolidated.AddReport("test-agent", report)
	consolidated.Summary = "Review complete"
	
	md := consolidated.ToMarkdown()
	
	if !strings.Contains(md, "test-change") {
		t.Error("markdown missing change ID")
	}
	if !strings.Contains(md, "test-agent") {
		t.Error("markdown missing agent name")
	}
	if !strings.Contains(md, "HIGH") {
		t.Error("markdown missing severity")
	}
}
