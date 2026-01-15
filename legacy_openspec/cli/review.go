package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/seattled23/goodvibes/legacy_openspec/review"
	_ "github.com/seattled23/goodvibes/legacy_openspec/review/agents" // Register agents
	"github.com/spf13/cobra"
)

// exitError is used to signal exit codes without calling os.Exit directly (so tests can run in-process)
type exitError struct {
	Code int
	Msg  string
}

func (e *exitError) Error() string { return e.Msg }

func reviewCmd() *cobra.Command {
	var (
		agents     []string
		recursive  bool
		threshold  int
		outputFile string
		jsonOutput bool
		parallel   bool
	)

	cmd := &cobra.Command{
		Use:   "review <change-id>",
		Short: "Review a change proposal for quality and completeness",
		Long: `Review a change proposal using specialized review agents.

The review command runs multiple review agents to check:
- Gap Analysis: Completeness across proposal, design, specs, tasks
- Capability Coverage: Feature-to-spec coverage
- Requirements Completeness: EARS notation and testability
- Architecture Validation: Design-requirements alignment
- Integration Points: Dependencies and contracts
- User Experience: CLI usability and documentation

Exit codes:
  0 - Approved (score >= 80, no CRITICAL issues)
  1 - Blocked (score < 60 OR has CRITICAL issues)
  2 - Needs work (score between thresholds / HIGH findings) 
  3 - Error during review
`,

		Example: `  # Review with all agents
  openspec review add-review-agent-system

  # Review with specific agents
  openspec review my-change --agents=gap-analysis,requirements-completeness

  # Recursive review until quality threshold met
  openspec review my-change --recursive --threshold=80

  # Output to JSON file
  openspec review my-change --output=report.json --json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			changeID := args[0]

			// Verify change directory exists
			changePath := filepath.Join("openspec", "changes", changeID)
			if _, err := os.Stat(changePath); os.IsNotExist(err) {
				return fmt.Errorf("change not found: %s (path: %s)", changeID, changePath)
			}

			// Create orchestrator
			orchestrator := review.NewOrchestrator(review.GlobalRegistry())

			// Verify we have agents
			if len(review.List()) == 0 {
				return fmt.Errorf("no review agents registered - this is a bug")
			}

			// Build config
			config := &review.OrchestratorConfig{
				MaxIterations: 3,
				Threshold:     threshold,
				Agents:        agents,
				Recursive:     recursive,
				Parallel:      parallel,
			}

			// Validate agents
			if len(agents) > 0 {
				for _, agentName := range agents {
					if !review.Has(agentName) {
						return fmt.Errorf("unknown agent: %s", agentName)
					}
				}
			}

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
			defer cancel()

			// Print header
			if !jsonOutput {
				fmt.Printf("🔍 Reviewing change: %s\n\n", changeID)

				// List agents that will run
				agentsToRun := agents
				if len(agentsToRun) == 0 {
					metadata := review.List()
					agentsToRun = make([]string, len(metadata))
					for i, m := range metadata {
						agentsToRun[i] = m.Name
					}
				}

				fmt.Printf("Agents: %s\n", strings.Join(agentsToRun, ", "))
				if recursive {
					fmt.Printf("Mode: Recursive (threshold: %d/100, max iterations: %d)\n", threshold, config.MaxIterations)
				} else {
					fmt.Printf("Mode: Single-pass\n")
				}
				fmt.Println()
			}

			// Run review
			var outputData interface{}
			var finalStatus review.ApprovalStatus
			var finalScore int

			if recursive {
				// Recursive review
				if !jsonOutput {
					fmt.Println("Running recursive review...")
					fmt.Println()
				}

				result, err := orchestrator.ReviewRecursive(ctx, changeID, config)
				if err != nil {
					return fmt.Errorf("review failed: %w", err)
				}

				outputData = result
				finalStatus = result.FinalStatus
				finalScore = result.FinalScore

				// Print results
				if !jsonOutput {
					printRecursiveResult(result)
				}
			} else {
				// Single-pass review
				if !jsonOutput {
					fmt.Println("Running review agents...")
					fmt.Println()
				}

				report, err := orchestrator.Review(ctx, changeID, config)
				if err != nil {
					return fmt.Errorf("review failed: %w", err)
				}

				outputData = report
				finalStatus = report.OverallStatus
				finalScore = report.OverallScore

				// Print results
				if !jsonOutput {
					printConsolidatedReport(report)
				}
			}

			// Output to file or JSON
			if jsonOutput || outputFile != "" {
				data, err := json.MarshalIndent(outputData, "", "  ")
				if err != nil {
					return fmt.Errorf("failed to marshal JSON: %w", err)
				}

				if outputFile != "" {
					if err := os.WriteFile(outputFile, data, 0644); err != nil {
						return fmt.Errorf("failed to write output file: %w", err)
					}
					if !jsonOutput {
						fmt.Printf("\n✅ Report saved to: %s\n", outputFile)
					}
				} else {
					fmt.Println(string(data))
				}
			}

			// Exit with appropriate code
			switch finalStatus {
			case review.StatusApproved:
				if !jsonOutput {
					fmt.Printf("\n✅ Review result: APPROVED (score: %d/100)\n", finalScore)
				}
				return nil
			case review.StatusNeedsWork:
				if !jsonOutput {
					fmt.Printf("\n⚠️  Review result: NEEDS_WORK (score: %d/100)\n", finalScore)
					fmt.Println("Address high-priority issues before implementing.")
				}
				// Return an exit error so callers (tests) don't terminate the process
				return &exitError{Code: 2, Msg: "NEEDS_WORK"}
			case review.StatusConditional:
				if !jsonOutput {
					fmt.Printf("\n⚠️  Review result: CONDITIONAL (score: %d/100)\n", finalScore)
					fmt.Println("Approval allowed with mitigations; track medium/low issues as tech debt.")
				}
				// Conditional treated as permitted to proceed
				return nil
			case review.StatusBlocked:
				if !jsonOutput {
					fmt.Printf("\n❌ Review result: BLOCKED (score: %d/100)\n", finalScore)
					fmt.Println("Critical issues must be resolved before proceeding.")
				}
				return &exitError{Code: 1, Msg: "BLOCKED"}
			}
			return nil
		},
	}

	cmd.Flags().StringSliceVar(&agents, "agents", []string{}, "Comma-separated list of agents to run (default: all)")
	cmd.Flags().BoolVar(&recursive, "recursive", false, "Enable recursive review loops until threshold met")
	cmd.Flags().IntVar(&threshold, "threshold", 80, "Quality score threshold for approval (0-100)")
	cmd.Flags().StringVarP(&outputFile, "output", "o", "", "Output file path")
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output as JSON")
	cmd.Flags().BoolVar(&parallel, "parallel", false, "Run agents in parallel")

	return cmd
}

func listAgentsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list-agents",
		Short: "List available review agents",
		Run: func(cmd *cobra.Command, args []string) {
			metadata := review.List()

			if len(metadata) == 0 {
				fmt.Println("No review agents registered.")
				return
			}

			fmt.Println("Available Review Agents:")
			fmt.Println()

			for _, m := range metadata {
				fmt.Printf("  • %s\n", m.Name)
				fmt.Printf("    %s\n", m.Description)
				fmt.Println()
			}
		},
	}

	return cmd
}

func printConsolidatedReport(report *review.ConsolidatedReport) {
	fmt.Printf("📊 Review Results\n")
	fmt.Printf("================\n\n")

	fmt.Printf("Change: %s\n", report.ChangeID)
	fmt.Printf("Score: %d/100\n", report.ConsolidatedCounts.CalculateScore())

	counts := report.ConsolidatedCounts
	fmt.Printf("Findings: %s\n\n", counts.String())

	// Print summary by agent
	fmt.Println("Agent Summary:")
	for agentID, findings := range report.FindingsByAgent {
		agentCounts := review.SeverityCounts{}
		for _, f := range findings {
			switch strings.ToUpper(f.Severity) {
			case "CRITICAL":
				agentCounts.Critical++
			case "HIGH":
				agentCounts.High++
			case "MEDIUM":
				agentCounts.Medium++
			case "LOW":
				agentCounts.Low++
			}
		}
		score := agentCounts.CalculateScore()

		icon := "✅"
		if agentCounts.Critical > 0 {
			icon = "❌"
		} else if agentCounts.High > 0 {
			icon = "⚠️"
		}

		total := agentCounts.Total()
		fmt.Printf("  %s %s: %d/100 (%d issues)\n", icon, agentID, score, total)
	}
	fmt.Println()

	// Print critical and high issues
	if counts.Critical > 0 || counts.High > 0 {
		fmt.Println("Key Issues:")

		for _, f := range report.AllFindings {
			if strings.ToUpper(f.Severity) == "CRITICAL" || strings.ToUpper(f.Severity) == "HIGH" {
				fmt.Printf("  [%s] %s: %s\n", f.Severity, f.Title, f.Description)
				if f.Recommendation != "" {
					fmt.Printf("    → %s\n", f.Recommendation)
				}
			}
		}
		fmt.Println()
	}
}

func printRecursiveResult(result *review.RecursiveResult) {
	fmt.Printf("🔄 Recursive Review Results\n")
	fmt.Printf("===========================\n\n")

	fmt.Printf("Change: %s\n", result.ChangeID)
	fmt.Printf("Iterations: %d/%d\n", len(result.Iterations), result.MaxIter)
	fmt.Printf("Converged: %v\n", result.Converged)
	if result.StoppedReason != "" {
		fmt.Printf("Stopped: %s\n", result.StoppedReason)
	}
	fmt.Printf("Final Score: %d/100\n\n", result.FinalScore)

	// Print iteration history
	fmt.Println("Iteration History:")
	for _, iter := range result.Iterations {
		fmt.Printf("  Iteration %d: %d/100 (%d issues)\n",
			iter.Number, iter.Score, iter.Counts.Total())
	}
	fmt.Println()

	// Print latest report summary
	if len(result.Iterations) > 0 {
		lastReport := result.Iterations[len(result.Iterations)-1].Report
		printConsolidatedReport(lastReport)
	}
}
