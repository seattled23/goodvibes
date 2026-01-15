package review

import (
	"context"
	"fmt"
	"time"
)

// Orchestrator coordinates review agents and produces consolidated reports
type Orchestrator struct {
	registry  *Registry
	maxIter   int
	threshold int
	// Optional cache for agent reports (content-hash based caching)
	cache ReviewCache
}

// SetCache attaches a ReviewCache implementation to the orchestrator
func (o *Orchestrator) SetCache(c ReviewCache) {
	o.cache = c
} 

// OrchestratorConfig holds orchestrator configuration
type OrchestratorConfig struct {
	// MaxIterations is the maximum number of recursive review loops (default: 3)
	MaxIterations int
	
	// Threshold is the minimum quality score for approval (default: 80)
	Threshold int
	
	// Agents is the list of agent names to run (empty = all agents)
	Agents []string
	
	// Recursive enables recursive review loops until threshold met
	Recursive bool
	
	// Parallel enables parallel agent execution
	Parallel bool
}

// DefaultConfig returns default orchestrator configuration
func DefaultConfig() *OrchestratorConfig {
	return &OrchestratorConfig{
		MaxIterations: 3,
		Threshold:     80,
		Agents:        []string{},
		Recursive:     false,
		Parallel:      false,
	}
}

// NewOrchestrator creates a new review orchestrator
func NewOrchestrator(registry *Registry) *Orchestrator {
	return &Orchestrator{
		registry:  registry,
		maxIter:   3,
		threshold: 80,
	}
}

// Review performs a single-pass review
func (o *Orchestrator) Review(ctx context.Context, changeID string, config *OrchestratorConfig) (*ConsolidatedReport, error) {
	if config == nil {
		config = DefaultConfig()
	}
	
	logf("DEBUG: Review started for change=%s; config=%+v\n", changeID, config)

	// Get agents to run
	agents, err := o.selectAgents(config.Agents)
	if err != nil {
		logf("DEBUG: selectAgents failed: %v\n", err)
		return nil, fmt.Errorf("failed to select agents: %w", err)
	}
	
	if len(agents) == 0 {
		logf("DEBUG: no agents selected for review (agents list empty)\n")
		return nil, fmt.Errorf("no agents selected for review")
	}
	
	// Create consolidated report
	consolidated := NewConsolidatedReport(changeID)
	
	// Run agents
	if config.Parallel {
		err = o.runAgentsParallel(ctx, changeID, agents, consolidated)
	} else {
		err = o.runAgentsSequential(ctx, changeID, agents, consolidated)
	}
	
	if err != nil {
		return nil, fmt.Errorf("failed to run agents: %w", err)
	}
	
	// Calculate overall score based on consolidated findings (worst-case view)
	// This ensures that if one agent finds critical issues, the score reflects it
	consolidated.OverallScore = consolidated.ConsolidatedCounts.CalculateScore()

	// Determine status using the decision logic
	decision := o.MakeApprovalDecision(consolidated, nil)
	consolidated.SetApprovalDecision(decision.Status, decision.Reason)
	consolidated.OverallStatus = ApprovalStatus(decision.Status)

	return consolidated, nil
}

// ReviewRecursive performs recursive review until threshold met or max iterations
func (o *Orchestrator) ReviewRecursive(ctx context.Context, changeID string, config *OrchestratorConfig) (*RecursiveResult, error) {
	if config == nil {
		config = DefaultConfig()
	}
	
	result := &RecursiveResult{
		ChangeID:   changeID,
		Iterations: make([]*IterationResult, 0),
		Threshold:  config.Threshold,
		MaxIter:    config.MaxIterations,
	}
	
	previousScore := 0
	noImprovementCount := 0
	
	for i := 0; i < config.MaxIterations; i++ {
		// Run review iteration
		report, err := o.Review(ctx, changeID, config)
		if err != nil {
			return nil, fmt.Errorf("iteration %d failed: %w", i+1, err)
		}
		
		// Record iteration
		iteration := &IterationResult{
			Number:    i + 1,
			Report:    report,
			Score:     report.OverallScore,
			Counts:    report.ConsolidatedCounts,
			Timestamp: time.Now(),
		}
		result.Iterations = append(result.Iterations, iteration)
		
		// Check convergence
		if report.OverallScore >= config.Threshold {
			result.Converged = true
			result.FinalScore = report.OverallScore
			result.FinalStatus = report.OverallStatus
			break
		}
		
		// Check for score improvement
		if report.OverallScore <= previousScore {
			noImprovementCount++
			if noImprovementCount >= 2 {
				// No improvement for 2 iterations, stop
				result.StoppedReason = "no_improvement"
				result.FinalScore = report.OverallScore
				result.FinalStatus = report.OverallStatus
				break
			}
		} else {
			noImprovementCount = 0
		}
		
		previousScore = report.OverallScore
	}
	
	// Set final values
	if len(result.Iterations) > 0 {
		lastIteration := result.Iterations[len(result.Iterations)-1]
		result.FinalScore = lastIteration.Score
		result.FinalStatus = lastIteration.Report.OverallStatus
	}
	
	if !result.Converged && result.StoppedReason == "" {
		result.StoppedReason = "max_iterations"
	}
	
	return result, nil
}

// selectAgents selects which agents to run
func (o *Orchestrator) selectAgents(agentNames []string) ([]ReviewAgent, error) {
	if len(agentNames) == 0 {
		// Run all agents
		metadata := o.registry.List()
		agents := make([]ReviewAgent, len(metadata))
		for i, m := range metadata {
			agents[i] = m.Agent
		}
		logf("DEBUG: selectAgents: returning all %d agents\n", len(agents))
		return agents, nil
	}

	// Run specific agents
	agents := make([]ReviewAgent, 0, len(agentNames))
	for _, name := range agentNames {
		agent, err := o.registry.Get(name)
		if err != nil {
			return nil, fmt.Errorf("agent %s not found: %w", name, err)
		}
		agents = append(agents, agent)
	}

	return agents, nil
}

// runAgentsSequential runs agents one at a time
func (o *Orchestrator) runAgentsSequential(ctx context.Context, changeID string, agents []ReviewAgent, consolidated *ConsolidatedReport) error {
	for _, agent := range agents {
		select {
		case <-ctx.Done():
			logf("DEBUG: runAgentsSequential: context done while waiting to start agent=%s\n", agent.Name())
			return ctx.Err()
		default:
		}
		logf("DEBUG: runAgentsSequential: starting agent=%s\n", agent.Name())

		report, err := o.ExecuteAgent(ctx, Agent{ID: agent.Name(), Name: agent.Name(), InstructionFile: agent.InstructionFile()}, changeID)
		logf("DEBUG: runAgentsSequential: completed agent=%s err=%v\n", agent.Name(), err)
		if err != nil {
			return fmt.Errorf("agent %s failed: %w", agent.Name(), err)
		}

		consolidated.AddReport(agent.Name(), report)
	}

	logf("DEBUG: runAgentsSequential: all agents complete\n")
	return nil
}

// runAgentsParallel runs agents in parallel
func (o *Orchestrator) runAgentsParallel(ctx context.Context, changeID string, agents []ReviewAgent, consolidated *ConsolidatedReport) error {
	type result struct {
		agentName string
		report    *Report
		err       error
	}

	results := make(chan result, len(agents))

	// Launch agents
	for _, agent := range agents {
		logf("DEBUG: runAgentsParallel: launching goroutine for agent=%s\n", agent.Name())
		go func(a ReviewAgent) {
			logf("DEBUG: runAgentsParallel: goroutine start agent=%s\n", a.Name())
			report, err := o.ExecuteAgent(ctx, Agent{ID: a.Name(), Name: a.Name(), InstructionFile: a.InstructionFile()}, changeID)
			logf("DEBUG: runAgentsParallel: goroutine finished agent=%s err=%v\n", a.Name(), err)
			results <- result{a.Name(), report, err}
		}(agent)
	}

	// Collect results
	for i := 0; i < len(agents); i++ {
		select {
		case <-ctx.Done():
			logf("DEBUG: runAgentsParallel: context done while collecting results (i=%d)\n", i)
			return ctx.Err()
		case res := <-results:
			logf("DEBUG: runAgentsParallel: received result from agent=%s err=%v\n", res.agentName, res.err)
			if res.err != nil {
				return res.err
			}
			consolidated.AddReport(res.agentName, res.report)
		}
	}
	logf("DEBUG: runAgentsParallel: all results collected\n")

	return nil
}

// RecursiveResult holds results from recursive review
type RecursiveResult struct {
	ChangeID      string             `json:"change_id"`
	Iterations    []*IterationResult `json:"iterations"`
	Threshold     int                `json:"threshold"`
	MaxIter       int                `json:"max_iterations"`
	Converged     bool               `json:"converged"`
	StoppedReason string             `json:"stopped_reason,omitempty"`
	FinalScore    int                `json:"final_score"`
	FinalStatus   ApprovalStatus     `json:"final_status"`
}

// IterationResult holds results from a single iteration
type IterationResult struct {
	Number    int                `json:"number"`
	Report    *ConsolidatedReport `json:"report"`
	Score     int                `json:"score"`
	Counts    SeverityCounts     `json:"counts"`
	Timestamp time.Time          `json:"timestamp"`
}

// ToMarkdown converts recursive result to markdown
func (r *RecursiveResult) ToMarkdown() string {
	var md string
	
	md += fmt.Sprintf("# Recursive Review Report: %s\n\n", r.ChangeID)
	md += fmt.Sprintf("**Threshold**: %d/100\n", r.Threshold)
	md += fmt.Sprintf("**Max Iterations**: %d\n", r.MaxIter)
	md += fmt.Sprintf("**Iterations Run**: %d\n", len(r.Iterations))
	md += fmt.Sprintf("**Converged**: %v\n", r.Converged)
	
	if r.StoppedReason != "" {
		md += fmt.Sprintf("**Stopped Reason**: %s\n", r.StoppedReason)
	}
	
	md += fmt.Sprintf("**Final Score**: %d/100\n", r.FinalScore)
	md += fmt.Sprintf("**Final Status**: %s\n\n", r.FinalStatus)
	
	// Iteration history
	md += "## Iteration History\n\n"
	md += "| Iteration | Score | CRITICAL | HIGH | MEDIUM | LOW | Status |\n"
	md += "|-----------|-------|----------|------|--------|-----|--------|\n"
	
	for _, iter := range r.Iterations {
		md += fmt.Sprintf("| %d | %d/100 | %d | %d | %d | %d | %s |\n",
			iter.Number,
			iter.Score,
			iter.Counts.Critical,
			iter.Counts.High,
			iter.Counts.Medium,
			iter.Counts.Low,
			iter.Report.OverallStatus,
		)
	}
	md += "\n"
	
	// Quality progression chart (simple text-based)
	md += "## Quality Progression\n\n"
	md += "```\n"
	for _, iter := range r.Iterations {
		bars := iter.Score / 5
		md += fmt.Sprintf("Iteration %d: ", iter.Number)
		for i := 0; i < bars; i++ {
			md += "█"
		}
		md += fmt.Sprintf(" %d/100\n", iter.Score)
	}
	md += "```\n\n"
	
	// Latest report details
	if len(r.Iterations) > 0 {
		md += "## Latest Review Details\n\n"
		lastReport := r.Iterations[len(r.Iterations)-1].Report
		md += lastReport.ToMarkdown()
	}
	
	return md
}

// DetectSelfReview checks if review is for the review system itself
func (o *Orchestrator) DetectSelfReview(changeID string) bool {
	// Prevent infinite recursion when reviewing the review system
	return changeID == "add-review-agent-system"
}
