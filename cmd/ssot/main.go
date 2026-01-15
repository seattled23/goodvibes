package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var version = "0.1.0-alpha"

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

var rootCmd = &cobra.Command{
	Use:   "ssot",
	Short: "Single Source of Truth management CLI",
	Long: `SSOT provides a unified database for development artifacts, validations, and agent tasks.

This CLI allows you to:
- Initialize SSOT databases
- Register artifacts (features, code, tests, docs)
- Define relationships and dependencies
- Run validations and log results
- Generate agent tasks from SSOT
- Query project status and roadmaps`,
	Version: version,
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version number",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("ssot version %s\n", version)
	},
}

func init() {
	// Global flags
	rootCmd.PersistentFlags().StringP("db", "d", "./ssot.db", "Path to SSOT database file")
	rootCmd.PersistentFlags().BoolP("verbose", "v", false, "Enable verbose output")
	
	rootCmd.AddCommand(versionCmd)
}