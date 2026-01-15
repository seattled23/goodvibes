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

func featureCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "feature",
		Short: "Manage features",
		Long: `Manage high-level features in the SSOT database.

Features represent major units of functionality that are decomposed
into atomic tasks for execution.`,
	}

	cmd.AddCommand(featureCreateCmd())
	cmd.AddCommand(featureListCmd())

	return cmd
}

func featureCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create <name>",
		Short: "Create a new feature",
		Example: `  # Create simple feature
  autocode feature create "User authentication"

  # Create with description and complexity
  autocode feature create "User auth" --desc "JWT-based authentication" --complexity moderate`,
		Args: cobra.ExactArgs(1),
		RunE: runFeatureCreate,
	}

	cmd.Flags().String("desc", "", "Feature description")
	cmd.Flags().String("complexity", "simple", "Complexity (simple, moderate, complex, very_complex)")
	cmd.Flags().String("prd-section", "", "PRD section reference")

	return cmd
}

func runFeatureCreate(cmd *cobra.Command, args []string) error {
	// Get flags
	dbPath, _ := cmd.Flags().GetString("db")
	name := args[0]
	description, _ := cmd.Flags().GetString("desc")
	complexityStr, _ := cmd.Flags().GetString("complexity")
	prdSection, _ := cmd.Flags().GetString("prd-section")

	// Validate complexity
	var complexity storage.FeatureComplexity
	switch complexityStr {
	case "simple":
		complexity = storage.ComplexitySimple
	case "moderate":
		complexity = storage.ComplexityModerate
	case "complex":
		complexity = storage.ComplexityComplex
	case "very_complex":
		complexity = storage.ComplexityVeryComplex
	default:
		return fmt.Errorf("invalid complexity: %s (must be simple, moderate, complex, or very_complex)", complexityStr)
	}

	// Open storage
	store, err := storage.NewSQLiteStorage(dbPath)
	if err != nil {
		return fmt.Errorf("failed to open storage: %w", err)
	}
	defer store.Close()

	// Create feature
	feature := &storage.Feature{
		ID:          ssot.GenerateID(ssot.PrefixFeature),
		Name:        name,
		Description: description,
		PRDSection:  prdSection,
		Complexity:  complexity,
		Status:      storage.FeatureStatusPending,
		CreatedAt:   time.Now(),
	}

	// PRE: feature is valid
	contracts.Pre(feature.ID != "", "feature ID is empty")
	contracts.Pre(feature.Name != "", "feature name is empty")

	ctx := context.Background()
	if err := store.CreateFeature(ctx, feature); err != nil {
		return fmt.Errorf("failed to create feature: %w", err)
	}

	// POST: feature was created
	_, err = store.GetFeature(ctx, feature.ID)
	contracts.Post(err == nil, "feature not found after creation")

	// Output success
	fmt.Printf("✓ Created feature: %s\n", feature.ID)
	fmt.Printf("  Name:       %s\n", feature.Name)
	fmt.Printf("  Complexity: %s\n", feature.Complexity)
	fmt.Printf("  Status:     %s\n", feature.Status)

	if description != "" {
		fmt.Printf("  Description: %s\n", description)
	}

	return nil
}

func featureListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List features",
		Example: `  # List all features
  autocode feature list

  # Filter by status
  autocode feature list --status pending`,
		RunE: runFeatureList,
	}

	cmd.Flags().String("status", "", "Filter by status")
	cmd.Flags().Int("limit", 20, "Maximum number of features to list")

	return cmd
}

func runFeatureList(cmd *cobra.Command, args []string) error {
	// Get flags
	dbPath, _ := cmd.Flags().GetString("db")
	statusStr, _ := cmd.Flags().GetString("status")
	limit, _ := cmd.Flags().GetInt("limit")

	// Build filter
	filter := &storage.FeatureFilter{
		Limit: limit,
	}

	if statusStr != "" {
		var status storage.FeatureStatus
		switch statusStr {
		case "pending":
			status = storage.FeatureStatusPending
		case "decomposed":
			status = storage.FeatureStatusDecomposed
		case "in_progress":
			status = storage.FeatureStatusInProgress
		case "synthesized":
			status = storage.FeatureStatusSynthesized
		case "completed":
			status = storage.FeatureStatusCompleted
		case "failed":
			status = storage.FeatureStatusFailed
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

	// List features
	features, err := store.ListFeatures(ctx, filter)
	if err != nil {
		return fmt.Errorf("failed to list features: %w", err)
	}

	if len(features) == 0 {
		fmt.Println("No features found")
		return nil
	}

	// Display features
	fmt.Printf("Found %d feature(s):\n\n", len(features))

	for _, feature := range features {
		fmt.Printf("  %s\n", feature.ID)
		fmt.Printf("    Name:       %s\n", feature.Name)
		fmt.Printf("    Status:     %s\n", feature.Status)
		fmt.Printf("    Complexity: %s\n", feature.Complexity)
		fmt.Printf("    Tasks:      %d\n", feature.AtomicTaskCount)
		fmt.Printf("    Created:    %s\n", feature.CreatedAt.Format(time.RFC3339))

		if feature.Description != "" {
			fmt.Printf("    Description: %s\n", feature.Description)
		}

		fmt.Println()
	}

	return nil
}
