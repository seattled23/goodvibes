package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/seattled23/goodvibes/pkg/contracts"
	"github.com/seattled23/goodvibes/pkg/ssot"
	"github.com/seattled23/goodvibes/pkg/storage"
	"github.com/spf13/cobra"
)

func registerCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "register",
		Short: "Register artifacts in SSOT database",
		Long: `Register artifacts (files, specs, tests, docs, metadata) in the SSOT database.

This creates an artifact entry with:
- Unique ID
- Type classification
- Content hash for change detection
- Status tracking
- Timestamps`,
	}

	cmd.AddCommand(registerArtifactCmd())

	return cmd
}

func registerArtifactCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "artifact <file>",
		Short: "Register an artifact",
		Long: `Register a file as an artifact in the SSOT database.

The file will be hashed, and metadata will be stored for tracking
changes, dependencies, and validations.`,
		Example: `  # Register a source file
  autocode register artifact main.go

  # Register with explicit type
  autocode register artifact --type spec requirements.md

  # Register with description
  autocode register artifact --desc "Main entry point" main.go`,
		Args: cobra.ExactArgs(1),
		RunE: runRegisterArtifact,
	}

	cmd.Flags().String("type", "", "Artifact type (file, spec, test, doc, metadata)")
	cmd.Flags().String("name", "", "Artifact name (defaults to basename)")
	cmd.Flags().String("desc", "", "Artifact description")

	return cmd
}

func runRegisterArtifact(cmd *cobra.Command, args []string) error {
	// Get flags
	dbPath, _ := cmd.Flags().GetString("db")
	artifactType, _ := cmd.Flags().GetString("type")
	name, _ := cmd.Flags().GetString("name")
	description, _ := cmd.Flags().GetString("desc")

	// Get file path
	filePath := args[0]

	// Validate file exists
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return fmt.Errorf("failed to resolve path: %w", err)
	}

	fileInfo, err := os.Stat(absPath)
	if err != nil {
		return fmt.Errorf("file not found: %w", err)
	}

	if fileInfo.IsDir() {
		return fmt.Errorf("path is a directory, not a file: %s", absPath)
	}

	// Default name to basename
	if name == "" {
		name = filepath.Base(absPath)
	}

	// Infer type from extension if not specified
	if artifactType == "" {
		artifactType = string(inferArtifactType(absPath))
	}

	// Validate type
	validTypes := map[string]bool{
		"file": true, "spec": true, "test": true, "doc": true, "metadata": true,
	}
	if !validTypes[artifactType] {
		return fmt.Errorf("invalid artifact type: %s (must be file, spec, test, doc, or metadata)", artifactType)
	}

	// Compute content hash
	contentHash, err := hashFile(absPath)
	if err != nil {
		return fmt.Errorf("failed to hash file: %w", err)
	}

	// Open storage
	store, err := storage.NewSQLiteStorage(dbPath)
	if err != nil {
		return fmt.Errorf("failed to open storage: %w", err)
	}
	defer store.Close()

	// Create artifact
	artifact := &storage.Artifact{
		ID:          ssot.GenerateID(ssot.PrefixArtifact),
		Type:        storage.ArtifactType(artifactType),
		Name:        name,
		Description: description,
		Path:        absPath,
		ContentHash: contentHash,
		Status:      storage.ArtifactStatusPending,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// PRE: artifact is valid
	contracts.Pre(artifact.ID != "", "artifact ID is empty")
	contracts.Pre(artifact.Type != "", "artifact type is empty")
	contracts.Pre(artifact.Name != "", "artifact name is empty")

	ctx := context.Background()
	if err := store.CreateArtifact(ctx, artifact); err != nil {
		return fmt.Errorf("failed to register artifact: %w", err)
	}

	// Verify artifact was created
	_, err = store.GetArtifact(ctx, artifact.ID)
	contracts.Post(err == nil, "artifact not found after creation")

	// Output success
	fmt.Printf("✓ Registered artifact: %s\n", artifact.ID)
	fmt.Printf("  Type:        %s\n", artifact.Type)
	fmt.Printf("  Name:        %s\n", artifact.Name)
	fmt.Printf("  Path:        %s\n", artifact.Path)
	fmt.Printf("  Content Hash: %s\n", artifact.ContentHash[:16]+"...")

	if description != "" {
		fmt.Printf("  Description: %s\n", description)
	}

	return nil
}

// inferArtifactType infers artifact type from file extension
func inferArtifactType(filePath string) storage.ArtifactType {
	ext := filepath.Ext(filePath)
	base := filepath.Base(filePath)

	// Test files
	if len(base) > 8 && base[len(base)-8:] == "_test.go" {
		return storage.ArtifactTypeTest
	}
	if len(base) > 8 && base[len(base)-8:] == ".test.js" {
		return storage.ArtifactTypeTest
	}

	// Docs
	if ext == ".md" || ext == ".txt" || ext == ".rst" {
		return storage.ArtifactTypeDoc
	}

	// Specs
	if ext == ".spec" || ext == ".yaml" || ext == ".yml" || ext == ".json" {
		return storage.ArtifactTypeSpec
	}

	// Metadata
	if base == "package.json" || base == "go.mod" || base == "Cargo.toml" {
		return storage.ArtifactTypeMetadata
	}

	// Default to file
	return storage.ArtifactTypeFile
}

// hashFile computes SHA-256 hash of file contents
func hashFile(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}

	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}
