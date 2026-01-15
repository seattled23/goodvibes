package main

import (
	"context"
	"fmt"

	"github.com/seattled23/goodvibes/pkg/storage"
	"github.com/spf13/cobra"
)

func statusCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show SSOT database status",
		Long: `Show status summary of the SSOT database.

Displays counts of artifacts, features, tasks, and validations.`,
		RunE: runStatus,
	}

	return cmd
}

func runStatus(cmd *cobra.Command, args []string) error {
	// Get flags
	dbPath, _ := cmd.Flags().GetString("db")

	// Open storage
	store, err := storage.NewSQLiteStorage(dbPath)
	if err != nil {
		return fmt.Errorf("failed to open storage: %w", err)
	}
	defer store.Close()

	ctx := context.Background()

	// Count artifacts
	artifacts, err := store.ListArtifacts(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to list artifacts: %w", err)
	}

	// Count tasks
	tasks, err := store.ListTasks(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to list tasks: %w", err)
	}

	// Count features
	features, err := store.ListFeatures(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to list features: %w", err)
	}

	// Count by status
	pendingTasks := 0
	inProgressTasks := 0
	completedTasks := 0
	failedTasks := 0

	for _, task := range tasks {
		switch task.Status {
		case storage.TaskStatusPending:
			pendingTasks++
		case storage.TaskStatusInProgress:
			inProgressTasks++
		case storage.TaskStatusCompleted:
			completedTasks++
		case storage.TaskStatusFailed:
			failedTasks++
		}
	}

	// Display status
	fmt.Println("SSOT Database Status")
	fmt.Println("====================")
	fmt.Println()
	fmt.Printf("Artifacts:       %d\n", len(artifacts))
	fmt.Printf("Features:        %d\n", len(features))
	fmt.Printf("Tasks:           %d\n", len(tasks))
	fmt.Println()
	fmt.Println("Task Breakdown:")
	fmt.Printf("  Pending:       %d\n", pendingTasks)
	fmt.Printf("  In Progress:   %d\n", inProgressTasks)
	fmt.Printf("  Completed:     %d\n", completedTasks)
	fmt.Printf("  Failed:        %d\n", failedTasks)

	return nil
}
