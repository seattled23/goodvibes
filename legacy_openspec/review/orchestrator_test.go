package review

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

// mockAgent is a test double that implements ReviewAgent
type mockAgent struct {
	name            string
	findings        int
	severity        Severity
	instructionFile string
	// For recursive review testing: simulate findings over iterations
	iterationSeverities []string
	callCount           int
	// Lock to protect callCount in parallel tests
	mu sync.Mutex
}

func (m *mockAgent) Name() string {
	return m.name
}

func (m *mockAgent) Description() string {
	return "mock agent for testing"
}

func (m *mockAgent) InstructionFile() string {
	return m.instructionFile
}

func (m *mockAgent) Review(ctx context.Context, changeID string) (*Report, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	report := NewReport()
	report.Agent = m.name
	report.Change = changeID
	report.Timestamp = time.Now().Format(time.RFC3339)

	// Base findings (for non-recursive tests)
	for i := 0; i < m.findings; i++ {
		report.AddFinding(Finding{
			ID:             fmt.Sprintf("finding-%s-%d", m.name, i),
			Title:          "test finding",
			Severity:       m.severity.String(),
			Location:       "test.md",
			Description:    "test description",
			Recommendation: "fix it",
		})
	}

	// Recursive iteration findings
	if len(m.iterationSeverities) > 0 {
		idx := m.callCount
		if idx >= len(m.iterationSeverities) {
			idx = len(m.iterationSeverities) - 1
		}
		sev := m.iterationSeverities[idx]
		if sev != "" {
			report.AddFinding(Finding{
				ID:             fmt.Sprintf("iter-finding-%d", m.callCount),
				Title:          "recursive finding",
				Severity:       sev,
				Location:       "test.md",
				Description:    "iteration finding",
				Recommendation: "fix it",
			})
		}
	}
	
	// AddFinding calls updateCounts(), so report.Score is automatically calculated

	m.callCount++
	return report, nil
}

func TestOrchestratorReviewSequential(t *testing.T) {
	registry := NewRegistry()
	
	// Register mock agents
	registry.Register(&mockAgent{name: "mock-a", findings: 2, severity: SeverityHigh, instructionFile: "testdata/instr_dummy.md"})
	registry.Register(&mockAgent{name: "mock-b", findings: 1, severity: SeverityMedium, instructionFile: "testdata/instr_dummy.md"})
	
	orchestrator := NewOrchestrator(registry)
	config := &OrchestratorConfig{
		Agents:    []string{},
		Parallel:  false,
		Recursive: false,
	}
	
	result, err := orchestrator.Review(context.Background(), "test-change", config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	if result == nil {
		t.Fatal("expected non-nil consolidated report")
	}
	
	counts := result.CountsBySeverity()
	if counts.High != 2 {
		t.Errorf("expected 2 HIGH findings, got %d", counts.High)
	}
	if counts.Medium != 1 {
		t.Errorf("expected 1 MEDIUM finding, got %d", counts.Medium)
	}
}

func TestOrchestratorReviewParallel(t *testing.T) {
	registry := NewRegistry()
	
	registry.Register(&mockAgent{name: "mock-a", findings: 1, severity: SeverityCritical, instructionFile: "testdata/instr_dummy.md"})
	registry.Register(&mockAgent{name: "mock-b", findings: 2, severity: SeverityHigh, instructionFile: "testdata/instr_dummy.md"})
	registry.Register(&mockAgent{name: "mock-c", findings: 3, severity: SeverityMedium, instructionFile: "testdata/instr_dummy.md"})
	
	orchestrator := NewOrchestrator(registry)
	config := &OrchestratorConfig{
		Agents:    []string{},
		Parallel:  true,
		Recursive: false,
	}
	
	result, err := orchestrator.Review(context.Background(), "test-change", config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	counts := result.CountsBySeverity()
	if counts.Critical != 1 {
		t.Errorf("expected 1 CRITICAL, got %d", counts.Critical)
	}
	if counts.High != 2 {
		t.Errorf("expected 2 HIGH, got %d", counts.High)
	}
	if counts.Medium != 3 {
		t.Errorf("expected 3 MEDIUM, got %d", counts.Medium)
	}
}

func TestOrchestratorSelectAgents(t *testing.T) {
	registry := NewRegistry()
	registry.Register(&mockAgent{name: "agent-a"})
	registry.Register(&mockAgent{name: "agent-b"})
	registry.Register(&mockAgent{name: "agent-c"})
	
	orchestrator := NewOrchestrator(registry)
	
	tests := []struct {
		name      string
		agentList []string
		wantCount int
		wantErr   bool
	}{
		{
			name:      "all agents when empty list",
			agentList: []string{},
			wantCount: 3,
			wantErr:   false,
		},
		{
			name:      "specific agents",
			agentList: []string{"agent-a", "agent-b"},
			wantCount: 2,
			wantErr:   false,
		},
		{
			name:      "nonexistent agent",
			agentList: []string{"agent-d"},
			wantCount: 0,
			wantErr:   true,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			agents, err := orchestrator.selectAgents(tt.agentList)
			if (err != nil) != tt.wantErr {
				t.Errorf("selectAgents() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if len(agents) != tt.wantCount {
				t.Errorf("selectAgents() got %d agents, want %d", len(agents), tt.wantCount)
			}
		})
	}
}

func TestOrchestratorRecursiveReview(t *testing.T) {
	registry := NewRegistry()
	registry.Register(&mockAgent{name: "mock-a", findings: 0, severity: SeverityLow, instructionFile: "testdata/instr_dummy.md"})
	
	orchestrator := NewOrchestrator(registry)
	config := &OrchestratorConfig{
		MaxIterations: 3,
		Threshold:     80,
		Recursive:     true,
	}
	
	result, err := orchestrator.ReviewRecursive(context.Background(), "test-change", config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	if result.ChangeID != "test-change" {
		t.Errorf("expected change ID 'test-change', got '%s'", result.ChangeID)
	}
	
	if result.Converged == false {
		t.Error("expected convergence with no findings")
	}
	
	if len(result.Iterations) == 0 {
		t.Fatal("expected at least one iteration")
	}
}



func TestOrchestratorDetectSelfReview(t *testing.T) {
	registry := NewRegistry()
	orchestrator := NewOrchestrator(registry)
	
	tests := []struct {
		changeID string
		want     bool
	}{
		{"add-review-agent-system", true},
		{"add-other-change", false},
		{"some-other-id", false},
	}
	
	for _, tt := range tests {
		t.Run(tt.changeID, func(t *testing.T) {
			got := orchestrator.DetectSelfReview(tt.changeID)
			if got != tt.want {
				t.Errorf("DetectSelfReview(%s) = %v, want %v", tt.changeID, got, tt.want)
			}
		})
	}
}

func TestRecursiveResultToMarkdown(t *testing.T) {
	result := &RecursiveResult{
		ChangeID:   "test-change",
		Threshold:  80,
		MaxIter:    3,
		Converged:  true,
		FinalScore: 95,
		FinalStatus: StatusApproved,
	}
	
	// Add a dummy iteration
	result.Iterations = append(result.Iterations, &IterationResult{
		Number: 1,
		Score:  95,
		Report: &ConsolidatedReport{
			ChangeID: "test-change",
			OverallScore: 95,
			OverallStatus: StatusApproved,
		},
	})
	
	md := result.ToMarkdown()
	if md == "" {
		t.Fatal("expected non-empty markdown output")
	}
	if !strings.Contains(md, "test-change") {
		t.Error("expected change ID in markdown")
	}
	if !strings.Contains(md, "95") {
		t.Error("expected score in markdown")
	}
}

func TestOrchestratorRecursiveNoImprovement(t *testing.T) {
	// Create a new registry for this test
	registry := NewRegistry()
	// Agent that returns stagnant findings (HIGH severity = 80 score)
	// Scores: 80, 80, 80, 95(MEDIUM)
	// Should stop after 3 iterations (80 -> 80 -> 80: no improvement for 2 iters)
	mockStagnantAgent := &mockAgent{
		name:                "mock-stagnant",
		iterationSeverities: []string{"HIGH", "HIGH", "HIGH", "MEDIUM"},
		instructionFile:     "testdata/instr_dummy.md",
	}
	registry.Register(mockStagnantAgent)

	orchestrator := NewOrchestrator(registry)
	config := &OrchestratorConfig{
		MaxIterations: 5,
		Threshold:     90, // Unreachable with HIGH finding
		Recursive:     true,
	}

	result, err := orchestrator.ReviewRecursive(context.Background(), "test-stagnant", config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Converged {
		t.Error("expected not to converge")
	}
	if result.StoppedReason != "no_improvement" {
		t.Errorf("expected stopped reason 'no_improvement', got '%s'", result.StoppedReason)
	}
	if len(result.Iterations) != 3 {
		t.Errorf("expected 3 iterations, got %d", len(result.Iterations))
	}
	// Final score should be 80 (1 HIGH finding)
	if result.FinalScore != 80 {
		t.Errorf("expected final score 80, got %d", result.FinalScore)
	}
}

func TestOrchestratorRecursiveMaxIterations(t *testing.T) {
	// Create a new registry for this test
	registry := NewRegistry()
	// Agent that improves but doesn't reach threshold
	// Iter 1: CRITICAL (60)
	// Iter 2: HIGH (80)
	// Iter 3: MEDIUM (95)
	// Iter 4: LOW (99)
	mockImprovingAgent := &mockAgent{
		name:                "mock-improving",
		iterationSeverities: []string{"CRITICAL", "HIGH", "MEDIUM", "LOW"},
		instructionFile:     "testdata/instr_dummy.md",
	}
	registry.Register(mockImprovingAgent)

	orchestrator := NewOrchestrator(registry)
	config := &OrchestratorConfig{
		MaxIterations: 2, // Stop after 2 iterations
		Threshold:     90,
		Recursive:     true,
	}

	result, err := orchestrator.ReviewRecursive(context.Background(), "test-max-iter", config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Converged {
		t.Error("expected not to converge")
	}
	if result.StoppedReason != "max_iterations" {
		t.Errorf("expected stopped reason 'max_iterations', got '%s'", result.StoppedReason)
	}
	if len(result.Iterations) != config.MaxIterations {
		t.Errorf("expected %d iterations, got %d", config.MaxIterations, len(result.Iterations))
	}
	// Final score should be from 2nd iteration (HIGH -> 80)
	if result.FinalScore != 80 {
		t.Errorf("expected final score 80, got %d", result.FinalScore)
	}
}

func TestOrchestratorRecursiveConvergence(t *testing.T) {
	registry := NewRegistry()
	// Perfect score (no findings)
	mockPassAgent := &mockAgent{
		name:                "mock-pass",
		iterationSeverities: []string{""},
		instructionFile:     "testdata/instr_dummy.md",
	}
	registry.Register(mockPassAgent)

	orchestrator := NewOrchestrator(registry)
	config := &OrchestratorConfig{
		MaxIterations: 5,
		Threshold:     80,
		Recursive:     true,
	}

	mockPassAgent.callCount = 0
	result, err := orchestrator.ReviewRecursive(context.Background(), "test-convergence", config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !result.Converged {
		t.Error("expected convergence with perfect score")
	}

	if len(result.Iterations) != 1 {
		t.Errorf("expected 1 iteration for perfect score, got %d", len(result.Iterations))
	}
	if result.FinalScore != 100 {
		t.Errorf("expected final score 100, got %d", result.FinalScore)
	}
}
