package review

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
)

// statefulAgent returns different results across successive Review() calls
type statefulAgent struct {
	name            string
	mu              sync.Mutex
	callCount       int
	findingsByCall  map[int]struct {
		count    int
		severity Severity
	}
	instructionFile string
}

func (s *statefulAgent) Name() string { return s.name }
func (s *statefulAgent) Description() string {
	return "stateful agent for integration tests"
}
func (s *statefulAgent) InstructionFile() string { return s.instructionFile }
func (s *statefulAgent) Review(ctx context.Context, changeID string) (*Report, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.callCount++
	entry, ok := s.findingsByCall[s.callCount]
	if !ok {
		// default: 1 medium finding
		entry = struct{count int; severity Severity}{count: 1, severity: SeverityMedium}
	}

	report := NewReport()
	report.Agent = s.name
	report.Change = changeID
	for i := 0; i < entry.count; i++ {
		report.AddFinding(Finding{
			ID: fmt.Sprintf("f-%d-%d", s.callCount, i),
			Title: "dynamic finding",
			Severity: entry.severity.String(),
			Location: "test.md",
			Description: "desc",
			Recommendation: "fix",
		})
	}
	return report, nil
}

// testCache is a simple in-memory cache implementing ReviewCache
type testCache struct {
	mu sync.Mutex
	store map[string]*Report
	loads int
	saves int
}

func newTestCache() *testCache {
	return &testCache{store: make(map[string]*Report)}
}

func (c *testCache) key(agentID, changePath string) string { return agentID + "|" + changePath }

func (c *testCache) LoadCached(agentID, changePath string) (*Report, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.loads++
	r, ok := c.store[c.key(agentID, changePath)]
	if !ok {
		return nil, fmt.Errorf("cache miss")
	}
	return r, nil
}

func (c *testCache) SaveCached(agentID, changePath string, report *Report) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.saves++
	c.store[c.key(agentID, changePath)] = report
	return nil
}

func (c *testCache) InvalidateCache(changePath string) error { return nil }
func (c *testCache) ValidateCache(changePath string, agentID string, instructionFilePath string) error { return nil }

func TestMakeApprovalDecisionPaths(t *testing.T) {
	// Test BLOCKED (CRITICAL)
	reg := NewRegistry()
	reg.Register(&mockAgent{name: "a", findings: 1, severity: SeverityCritical, instructionFile: "testdata/instr_dummy.md"})
	orch := NewOrchestrator(reg)
	res, err := orch.Review(context.Background(), "cid-blocked", DefaultConfig())
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	dec := orch.MakeApprovalDecision(res, nil)
	if dec.Status != "BLOCKED" {
		t.Fatalf("expected BLOCKED, got %s", dec.Status)
	}

	// Test NEEDS_WORK (HIGH threshold exceeded)
	reg2 := NewRegistry()
	reg2.Register(&mockAgent{name: "b", findings: 3, severity: SeverityHigh, instructionFile: "testdata/instr_dummy.md"})
	orch2 := NewOrchestrator(reg2)
	res2, _ := orch2.Review(context.Background(), "cid-needs", DefaultConfig())
	dec2 := orch2.MakeApprovalDecision(res2, nil)
	if dec2.Status != "NEEDS_WORK" {
		t.Fatalf("expected NEEDS_WORK, got %s", dec2.Status)
	}

	// Test CONDITIONAL (MEDIUM threshold exceeded)
	reg3 := NewRegistry()
	reg3.Register(&mockAgent{name: "c", findings: 6, severity: SeverityMedium, instructionFile: "testdata/instr_dummy.md"})
	orch3 := NewOrchestrator(reg3)
	res3, _ := orch3.Review(context.Background(), "cid-cond", DefaultConfig())
	dec3 := orch3.MakeApprovalDecision(res3, nil)
	if dec3.Status != "CONDITIONAL" {
		t.Fatalf("expected CONDITIONAL, got %s", dec3.Status)
	}

	// Test APPROVED (no findings)
	reg4 := NewRegistry()
	reg4.Register(&mockAgent{name: "d", findings: 0, severity: SeverityLow, instructionFile: "testdata/instr_dummy.md"})
	orch4 := NewOrchestrator(reg4)
	res4, _ := orch4.Review(context.Background(), "cid-ok", DefaultConfig())
	dec4 := orch4.MakeApprovalDecision(res4, nil)
	if dec4.Status != "APPROVED" {
		t.Fatalf("expected APPROVED, got %s", dec4.Status)
	}
}

func TestReviewRecursiveMaxIterations(t *testing.T) {
	reg := NewRegistry()
	// Agent that returns 1 medium finding every call (no improvement)
	sa := &statefulAgent{name: "stutter", findingsByCall: map[int]struct {
		count    int
		severity Severity
	}{}, instructionFile: "testdata/instr_dummy.md"}
	reg.Register(sa)
	orch := NewOrchestrator(reg)
	config := &OrchestratorConfig{MaxIterations: 2, Threshold: 90}

	result, err := orch.ReviewRecursive(context.Background(), "c-rec", config)
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	// Accept either convergence or explicit stop reasons
	if !(result.StoppedReason == "max_iterations" || result.StoppedReason == "no_improvement" || result.Converged) {
		t.Fatalf("expected max_iterations, no_improvement, or convergence; got stoppedReason=%q, converged=%v", result.StoppedReason, result.Converged)
	}
	if len(result.Iterations) > config.MaxIterations {
		t.Fatalf("expected at most %d iterations, got %d", config.MaxIterations, len(result.Iterations))
	}
}

func TestParseAgentOutputMalformed(t *testing.T) {
	orch := NewOrchestrator(NewRegistry())
	_, err := orch.parseAgentOutput("this is not a fenced json", "agent-x")
	if err == nil {
		t.Fatal("expected parse error for malformed output")
	}

	// Test missing fields in report validation
	r := NewReport()
	r.Agent = ""
	r.Timestamp = ""
	r.Status = ""
	if err := orch.validateReport(r); err == nil {
		t.Fatal("expected validation error for missing fields")
	}
}

func TestExecuteAgentCaching(t *testing.T) {
	// Create temporary instruction file (invokeAgent reads it but returns mock JSON)
	fpath := "testdata/instr_dummy.md"
	// ensure file exists
	_ = writeTestFile(fpath, "# instruction placeholder")

	agent := Agent{ID: "cache-agent", Name: "cache-agent", InstructionFile: fpath}
	orch := NewOrchestrator(NewRegistry())
	orch.registry.Register(&mockAgent{name: "cache-agent", instructionFile: fpath})
	cache := newTestCache()
	orch.SetCache(cache)

	// First call should save to cache
	r1, err := orch.ExecuteAgent(context.Background(), agent, "change-1")
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	if cache.saves == 0 {
		t.Fatalf("expected cache save to be invoked")
	}

	// Second call should hit cache (LoadCached) and return same content
	r2, err := orch.ExecuteAgent(context.Background(), agent, "change-1")
	if err != nil { t.Fatalf("unexpected error on cached load: %v", err) }
	if cache.loads == 0 {
		t.Fatalf("expected cache load to be invoked")
	}
	if r1.Agent != r2.Agent {
		t.Fatalf("expected cached report agent match: %s vs %s", r1.Agent, r2.Agent)
	}
}

// helper to write small test file
func writeTestFile(path, content string) error {
	// create parent dir if needed
	dir := ""
	if idx := strings.LastIndex(path, "/"); idx >= 0 {
		dir = path[:idx]
	}
	if dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	return os.WriteFile(path, []byte(content), 0644)
}
