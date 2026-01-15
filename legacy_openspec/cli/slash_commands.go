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

// openspecReviewCmd implements the /openspec-review slash command
// Usage: openspec openspec-review <change-id> [flags]
func openspecReviewCmd() *cobra.Command {
	var (
		agents     []string
		recursive  bool
		threshold  int
		outputFile string
		jsonOutput bool
		parallel   bool
		format     string // human, json, summary
	)

	cmd := &cobra.Command{
		Use:   "openspec-review <change-id>",
		Short: "🔍 Review a change proposal (slash command interface)",
		Long: `Review a change proposal using specialized review agents.

This command provides a slash-command-style interface for reviewing OpenSpec change proposals.
It's equivalent to 'openspec review' but optimized for interactive/slash-command workflows.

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
  2 - Error during review`,
		Example: `  # Quick review with summary output
  openspec openspec-review my-change

  # Full review with all agents
  openspec openspec-review add-review-agent-system --format=human

  # Review specific agents only
  openspec openspec-review my-change --agents=gap-analysis,requirements-completeness

  # Recursive review until quality threshold met
  openspec openspec-review my-change --recursive --threshold=80

  # Output as JSON
  openspec openspec-review my-change --format=json`,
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

			// Print header based on format
			switch format {
			case "json":
				jsonOutput = true
			case "summary":
				// Short format for slash commands
				fmt.Printf("🔍 Reviewing: %s\n", changeID)
			case "human", "":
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
				if format == "human" || format == "" {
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
					if format == "summary" {
						printSummaryResult(result)
					} else {
						printRecursiveResult(result)
					}
				}
			} else {
				// Single-pass review
				if format == "human" || format == "" {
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
					if format == "summary" {
						printSummaryConsolidated(report)
					} else {
						printConsolidatedReport(report)
					}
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
					fmt.Printf("\n✅ APPROVED (score: %d/100)\n", finalScore)
				}
				return nil
			case review.StatusConditional:
				if !jsonOutput {
					fmt.Printf("\n⚠️  CONDITIONAL (score: %d/100)\n", finalScore)
					fmt.Println("Address high-priority issues before implementing.")
				}
				os.Exit(0) // Still exit 0 for conditional
				return nil
			case review.StatusBlocked:
				if !jsonOutput {
					fmt.Printf("\n❌ BLOCKED (score: %d/100)\n", finalScore)
					fmt.Println("Critical issues must be resolved before proceeding.")
				}
				os.Exit(1)
				return nil
			}

			return nil
		},
	}

	cmd.Flags().StringSliceVar(&agents, "agents", []string{}, "Comma-separated list of agents to run (default: all)")
	cmd.Flags().BoolVar(&recursive, "recursive", false, "Enable recursive review loops until threshold met")
	cmd.Flags().IntVar(&threshold, "threshold", 80, "Quality score threshold for approval (0-100)")
	cmd.Flags().StringVarP(&outputFile, "output", "o", "", "Output file path")
	cmd.Flags().StringVar(&format, "format", "human", "Output format: human, summary, or json")
	cmd.Flags().BoolVar(&parallel, "parallel", false, "Run agents in parallel")

	return cmd
}

// printSummaryResult prints a compact summary of recursive review results
func printSummaryResult(result *review.RecursiveResult) {
	fmt.Printf("Status: %s\n", statusEmoji(result.FinalStatus))
	fmt.Printf("Score: %d/100\n", result.FinalScore)
	fmt.Printf("Iterations: %d\n", len(result.Iterations))
	if result.FinalStatus == review.StatusApproved {
		fmt.Println("✅ Ready to implement")
	} else if result.FinalStatus == review.StatusBlocked {
		fmt.Println("❌ Blocking issues found")
	}
}

// printSummaryConsolidated prints a compact summary of consolidated report
func printSummaryConsolidated(report *review.ConsolidatedReport) {
	status := report.ConsolidatedCounts.DetermineStatus()
	score := report.ConsolidatedCounts.CalculateScore()
	fmt.Printf("Status: %s\n", statusEmoji(status))
	fmt.Printf("Score: %d/100\n", score)
	fmt.Printf("Agents Completed: %d\n", len(report.AgentsRun))
	if status == review.StatusApproved {
		fmt.Println("✅ Ready to implement")
	} else if status == review.StatusBlocked {
		fmt.Println("❌ Blocking issues found")
	}
}

// statusEmoji returns an emoji representation of approval status
func statusEmoji(status review.ApprovalStatus) string {
	switch status {
	case review.StatusApproved:
		return "✅ APPROVED"
	case review.StatusConditional:
		return "⚠️  CONDITIONAL"
	case review.StatusBlocked:
		return "❌ BLOCKED"
	default:
		return "❓ UNKNOWN"
	}
}
