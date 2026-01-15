// Package main provides the autocode CLI.
//
// Goodvibes is an autonomous development engine that decomposes features
// into atomic tasks, executes them with multi-tier agents, and resynthe sizes
// results into working software.
package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	// Version information (set by build)
	version = "dev"
	commit  = "unknown"
	date    = "unknown"
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "autocode",
		Short: "Goodvibes - Autonomous Development Engine",
		Long: `Goodvibes is an autonomous development engine that:
- Decomposes features into atomic tasks
- Executes tasks with multi-tier agents (Opus/Sonnet/Haiku/Gemini)
- Resynthesizes outputs into working software
- Maintains Single Source of Truth (SSOT) database
- Generates dual-view documentation (human + AI optimized)`,
		Version: fmt.Sprintf("%s (commit: %s, built: %s)", version, commit, date),
	}

	// Global flags
	rootCmd.PersistentFlags().String("db", "autocode.db", "Path to SSOT database")
	rootCmd.PersistentFlags().Bool("verbose", false, "Enable verbose logging")

	// Add subcommands
	rootCmd.AddCommand(initCmd())
	rootCmd.AddCommand(registerCmd())
	rootCmd.AddCommand(taskCmd())
	rootCmd.AddCommand(featureCmd())
	rootCmd.AddCommand(statusCmd())

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
