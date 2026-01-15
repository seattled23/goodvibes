package main

import (
	"context"
	"fmt"
	"time"

	"github.com/seattled23/goodvibes/pkg/contracts"
	"github.com/seattled23/goodvibes/pkg/ssot"
	"github.com/seattled23/goodvibes/pkg/storage"
	"github.com/spf13/cobra"
)

func taskCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "task",
		Short: "Manage atomic tasks",
		Long: `Manage atomic tasks in the SSOT database.

Atomic tasks are individual units of work that:
- Have clear acceptance criteria
- Are assigned to specific agent tiers
- Track dependencies and status
- Generate context packages`,
	}

	cmd.AddCommand(taskCreateCmd())
	cmd.AddCommand(taskListCmd())
	cmd.AddCommand(taskStatusCmd())

	return cmd
}

func taskCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new atomic task",
		Example: `  # Create task for a feature
  autocode task create --feature-id feature-123 --goal "Implement JWT auth"

  # Create with acceptance criteria
  autocode task create --feature-id feature-123 --goal "Add tests" --criteria "Coverage >90%"

  # Create with agent tier and model
  autocode task create --feature-id feature-123 --goal "Design API" --tier planning --model opus`,
		RunE: runTaskCreate,
	}

	cmd.Flags().String("feature-id", "", "Feature ID (required)")
	cmd.Flags().String("goal", "", "Task goal (required)")
	cmd.Flags().String("criteria", "", "Acceptance criteria")
	cmd.Flags().String("tier", "execution", "Agent tier (planning, orchestration, execution, debugging)")
	cmd.Flags().String("model", "sonnet", "Model (opus, sonnet, haiku, gemini)")

	cmd.MarkFlagRequired("feature-id")
	cmd.MarkFlagRequired("goal")

	return cmd
}

func runTaskCreate(cmd *cobra.Command, args []string) error {
	// Get flags
	dbPath, _ := cmd.Flags().GetString("db")
	featureID, _ := cmd.Flags().GetString("feature-id")
	goal, _ := cmd.Flags().GetString("goal")
	criteria, _ := cmd.Flags().GetString("criteria")
	tierStr, _ := cmd.Flags().GetString("tier")
	modelStr, _ := cmd.Flags().GetString("model")

	// Validate tier
	var tier storage.AgentTier
	switch tierStr {
	case "planning":
		tier = storage.TierPlanning
	case "orchestration":
		tier = storage.TierOrchestration
	case "execution":
		tier = storage.TierExecution
	case "debugging":
		tier = storage.TierDebugging
	default:
		return fmt.Errorf("invalid tier: %s (must be planning, orchestration, execution, or debugging)", tierStr)
	}

	// Validate model
	var model storage.Model
	switch modelStr {
	case "opus":
		model = storage.ModelOpus
	case "sonnet":
		model = storage.ModelSonnet
	case "haiku":
		model = storage.ModelHaiku
	case "gemini":
		model = storage.ModelGemini
	default:
		return fmt.Errorf("invalid model: %s (must be opus, sonnet, haiku, or gemini)", modelStr)
	}

	// Open storage
	store, err := storage.NewSQLiteStorage(dbPath)
	if err != nil {
		return fmt.Errorf("failed to open storage: %w", err)
	}
	defer store.Close()

	ctx := context.Background()

	// Verify feature exists
	_, err = store.GetFeature(ctx, featureID)
	if err != nil {
		return fmt.Errorf("feature not found: %s", featureID)
	}

	// Create task
	task := &storage.AtomicTask{
		ID:                 ssot.GenerateID(ssot.PrefixTask),
		FeatureID:          featureID,
		Goal:               goal,
		AcceptanceCriteria: criteria,
		AgentTier:          tier,
		Model:              model,
		Status:             storage.TaskStatusPending,
		Dependencies:       []string{},
		Placeholders:       []string{},
		CreatedAt:          time.Now(),
	}

	// PRE: task is valid
	contracts.Pre(task.ID != "", "task ID is empty")
	contracts.Pre(task.FeatureID != "", "feature ID is empty")
	contracts.Pre(task.Goal != "", "goal is empty")

	if err := store.CreateTask(ctx, task); err != nil {
		return fmt.Errorf("failed to create task: %w", err)
	}

	// POST: task was created
	_, err = store.GetTask(ctx, task.ID)
	contracts.Post(err == nil, "task not found after creation")

	// Output success
	fmt.Printf("✓ Created task: %s\n", task.ID)
	fmt.Printf("  Feature:     %s\n", task.FeatureID)
	fmt.Printf("  Goal:        %s\n", task.Goal)
	fmt.Printf("  Agent Tier:  %s\n", task.AgentTier)
	fmt.Printf("  Model:       %s\n", task.Model)
	fmt.Printf("  Status:      %s\n", task.Status)

	if criteria != "" {
		fmt.Printf("  Criteria:    %s\n", criteria)
	}

	return nil
}

func taskListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List tasks",
		Example: `  # List all tasks
  autocode task list

  # Filter by feature
  autocode task list --feature-id feature-123

  # Filter by status
  autocode task list --status pending`,
		RunE: runTaskList,
	}

	cmd.Flags().String("feature-id", "", "Filter by feature ID")
	cmd.Flags().String("status", "", "Filter by status (pending, in_progress, completed, failed)")
	cmd.Flags().Int("limit", 20, "Maximum number of tasks to list")

	return cmd
}

func runTaskList(cmd *cobra.Command, args []string) error {
	// Get flags
	dbPath, _ := cmd.Flags().GetString("db")
	featureID, _ := cmd.Flags().GetString("feature-id")
	statusStr, _ := cmd.Flags().GetString("status")
	limit, _ := cmd.Flags().GetInt("limit")

	// Build filter
	filter := &storage.TaskFilter{
		Limit: limit,
	}

	if featureID != "" {
		filter.FeatureID = &featureID
	}

	if statusStr != "" {
		var status storage.TaskStatus
		switch statusStr {
		case "pending":
			status = storage.TaskStatusPending
		case "in_progress":
			status = storage.TaskStatusInProgress
		case "completed":
			status = storage.TaskStatusCompleted
		case "failed":
			status = storage.TaskStatusFailed
		default:
			return fmt.Errorf("invalid status: %s", statusStr)
		}
		filter.Status = &status
	}

	// Open storage
	store, err := storage.NewSQLiteStorage(dbPath)
	if err != nil {
		return fmt.Errorf("failed to open storage: %w", err)
	}
	defer store.Close()

	ctx := context.Background()

	// List tasks
	tasks, err := store.ListTasks(ctx, filter)
	if err != nil {
		return fmt.Errorf("failed to list tasks: %w", err)
	}

	if len(tasks) == 0 {
		fmt.Println("No tasks found")
		return nil
	}

	// Display tasks
	fmt.Printf("Found %d task(s):\n\n", len(tasks))

	for _, task := range tasks {
		fmt.Printf("  %s\n", task.ID)
		fmt.Printf("    Goal:    %s\n", task.Goal)
		fmt.Printf("    Status:  %s\n", task.Status)
		fmt.Printf("    Tier:    %s\n", task.AgentTier)
		fmt.Printf("    Model:   %s\n", task.Model)
		fmt.Printf("    Created: %s\n", task.CreatedAt.Format(time.RFC3339))
		fmt.Println()
	}

	return nil
}

func taskStatusCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "status <task-id>",
		Short: "Show task status",
		Args:  cobra.ExactArgs(1),
		RunE:  runTaskStatus,
	}

	return cmd
}

func runTaskStatus(cmd *cobra.Command, args []string) error {
	// Get flags
	dbPath, _ := cmd.Flags().GetString("db")
	taskID := args[0]

	// Open storage
	store, err := storage.NewSQLiteStorage(dbPath)
	if err != nil {
		return fmt.Errorf("failed to open storage: %w", err)
	}
	defer store.Close()

	ctx := context.Background()

	// Get task
	task, err := store.GetTask(ctx, taskID)
	if err != nil {
		return fmt.Errorf("task not found: %s", taskID)
	}

	// Display full task details
	fmt.Printf("Task: %s\n\n", task.ID)
	fmt.Printf("  Feature:     %s\n", task.FeatureID)
	fmt.Printf("  Goal:        %s\n", task.Goal)
	fmt.Printf("  Status:      %s\n", task.Status)
	fmt.Printf("  Agent Tier:  %s\n", task.AgentTier)
	fmt.Printf("  Model:       %s\n", task.Model)
	fmt.Printf("  Created:     %s\n", task.CreatedAt.Format(time.RFC3339))

	if task.AcceptanceCriteria != "" {
		fmt.Printf("  Criteria:    %s\n", task.AcceptanceCriteria)
	}

	if len(task.Dependencies) > 0 {
		fmt.Printf("  Dependencies: %v\n", task.Dependencies)
	}

	if task.CompletedAt != nil {
		fmt.Printf("  Completed:   %s\n", task.CompletedAt.Format(time.RFC3339))
	}

	return nil
}
