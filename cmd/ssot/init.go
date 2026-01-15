package main

import (
	"fmt"
	"os"

	"github.com/seattled23/goodvibes/pkg/ssot"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize a new SSOT database",
	Long: `Create a new SSOT database with schema migrations applied.

Example:
  ssot init                    # Creates ./ssot.db
  ssot init --db=./custom.db   # Creates custom database
  ssot init --force            # Overwrite existing database`,
	RunE: runInit,
}

var initForce bool

func init() {
	rootCmd.AddCommand(initCmd)
	initCmd.Flags().BoolVar(&initForce, "force", false, "Overwrite existing database")
}

func runInit(cmd *cobra.Command, args []string) error {
	dbPath, _ := cmd.Flags().GetString("db")
	verbose, _ := cmd.Flags().GetBool("verbose")

	if verbose {
		fmt.Printf("Initializing SSOT database at: %s\n", dbPath)
	}

	// Check if database already exists
	if !initForce {
		if _, err := os.Stat(dbPath); err == nil {
			return fmt.Errorf("database already exists at %s (use --force to overwrite)", dbPath)
		}
	}

	// Create new database
	db, err := ssot.New(dbPath)
	if err != nil {
		return fmt.Errorf("failed to create database: %w", err)
	}
	defer db.Close()

	fmt.Printf("✅ SSOT database initialized successfully\n")
	fmt.Printf("   Location: %s\n", dbPath)
	// Note: Schema version check removed as currently SchemaVersion is not exposed on SSOT struct yet, 
	// relying on New() to apply schema.

	return nil
}
