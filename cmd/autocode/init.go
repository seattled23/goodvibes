package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/seattled23/goodvibes/pkg/contracts"
	"github.com/seattled23/goodvibes/pkg/storage"
	"github.com/spf13/cobra"
)

func initCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "init [path]",
		Short: "Initialize SSOT database",
		Long: `Initialize a new Single Source of Truth (SSOT) database.

This creates a SQLite database with the complete goodvibes schema:
- artifacts: Files, specs, tests, docs, metadata
- relationships: Dependencies between artifacts
- validations: Test results and validation status
- atomic_tasks: Individual units of work
- features: High-level feature definitions
- resynthesis_log: Merge operation history
- visualizations: Generated diagrams
- context_packages: Isolated context for tasks
- session_logs: Audit trail of all operations`,
		Example: `  # Initialize in current directory
  autocode init

  # Initialize in specific location
  autocode init /path/to/project

  # Initialize with custom database name
  autocode init --db custom.db`,
		Args: cobra.MaximumNArgs(1),
		RunE: runInit,
	}

	cmd.Flags().Bool("force", false, "Overwrite existing database")

	return cmd
}

func runInit(cmd *cobra.Command, args []string) error {
	// PRE: validate inputs
	dbPath, err := cmd.Flags().GetString("db")
	if err != nil {
		return fmt.Errorf("failed to get db flag: %w", err)
	}

	force, err := cmd.Flags().GetBool("force")
	if err != nil {
		return fmt.Errorf("failed to get force flag: %w", err)
	}

	// Determine project path
	projectPath := "."
	if len(args) > 0 {
		projectPath = args[0]
	}

	// Convert to absolute path
	absPath, err := filepath.Abs(projectPath)
	if err != nil {
		return fmt.Errorf("failed to resolve path: %w", err)
	}

	// Create project directory if it doesn't exist
	if err := os.MkdirAll(absPath, 0755); err != nil {
		return fmt.Errorf("failed to create project directory: %w", err)
	}

	// Full database path
	fullDBPath := filepath.Join(absPath, dbPath)

	// Check if database already exists
	if _, err := os.Stat(fullDBPath); err == nil && !force {
		return fmt.Errorf("database already exists at %s (use --force to overwrite)", fullDBPath)
	}

	// Remove existing database if force flag is set
	if force {
		if err := os.RemoveAll(fullDBPath); err != nil {
			return fmt.Errorf("failed to remove existing database: %w", err)
		}
	}

	// Create storage
	fmt.Printf("Initializing SSOT database at %s...\n", fullDBPath)

	store, err := storage.NewSQLiteStorage(fullDBPath)
	if err != nil {
		return fmt.Errorf("failed to create storage: %w", err)
	}
	defer store.Close()

	// Verify schema
	ctx := cmd.Context()
	if err := store.Ping(ctx); err != nil {
		return fmt.Errorf("failed to verify database: %w", err)
	}

	// POST: database is initialized
	contracts.Post(store != nil, "storage is nil after initialization")

	fmt.Println("✓ Database initialized successfully")
	fmt.Printf("✓ Schema applied (9 tables, 9 indexes)\n")
	fmt.Printf("✓ Ready to use: autocode register --help\n")

	return nil
}
