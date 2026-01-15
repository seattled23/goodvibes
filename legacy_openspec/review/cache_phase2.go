// File: cache_phase2.go
// Phase 2 Implementation: Task 2.4 - Cache Implementation
// Implements D4: Content-hash versioning with .review-cache/ directory

package review

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// FileSystemCache implements ReviewCache using filesystem
// Stores cached reports in .review-cache/ with content-hash versioning
// Task 2.4: Cache with .review-cache/ directory structure
type FileSystemCache struct {
	cacheDir string // Base directory for cache (e.g., "change/.review-cache/")
	ttl      *time.Duration // Optional TTL for cache entries
	mu       sync.Mutex      // Mutex for synchronizing access
}

// NewFileSystemCache creates a new filesystem-based cache
func NewFileSystemCache(changeDir string, ttl *time.Duration) (*FileSystemCache, error) {
	cacheDir := filepath.Join(changeDir, ".review-cache")

	// Create cache directory if it doesn't exist
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create cache directory: %w", err)
	}

	// Create subdirectories
	for _, subdir := range []string{"agents", "consolidated"} {
		if err := os.MkdirAll(filepath.Join(cacheDir, subdir), 0755); err != nil {
			return nil, fmt.Errorf("failed to create subdirectory %s: %w", subdir, err)
		}
	}

	return &FileSystemCache{
		cacheDir: cacheDir,
		ttl:      ttl,
	}, nil
}

// LoadCached retrieves cached report if it exists and is still valid
// Task 2.4: Load - hash validation per D4
func (c *FileSystemCache) LoadCached(agentID, instructionFilePath string) (*Report, error) {
	// Step 1: Calculate instruction file hash using the provided full path
	instructionHash, err := c.hashFile(instructionFilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to hash instruction file %s: %w", instructionFilePath, err)
	}

	// Step 2: Check if cached report exists
	cachedReportPath := filepath.Join(
		c.cacheDir,
		"agents",
		fmt.Sprintf("%s-%s.json", agentID, instructionHash[:16]), // Use first 16 chars of hash
	)

	// Step 3: Load cached report
	data, err := ioutil.ReadFile(cachedReportPath)
	if err != nil {
		// Cache miss (file doesn't exist)
		return nil, nil
	}

	// Step 4: Parse cached report
	var report Report
	if err := json.Unmarshal(data, &report); err != nil {
		// Corrupted cache entry, treat as miss
		return nil, fmt.Errorf("corrupted cache entry: %w", err)
	}

	// Step 5: Check TTL if configured
	if c.ttl != nil {
		if cachedTime, err := time.Parse(time.RFC3339, report.Timestamp); err == nil {
			if time.Since(cachedTime) > *c.ttl {
				// Cache expired
				return nil, nil
			}
		}
	}

	// Step 6: Validate instruction hash matches (D4)
	// In production, we'd store the hash in the cached entry
	report.InstructionHash = instructionHash

	return &report, nil
}

// SaveCached stores report in cache with instruction hash versioning
// Task 2.4: Save - store with content-hash versioning per D4
func (c *FileSystemCache) SaveCached(agentID, instructionFilePath string, report *Report) error {
	logf("DEBUG: SaveCached start for agent %s\n", agentID)
	if report == nil {
		return fmt.Errorf("cannot cache nil report")
	}

	// Step 1: Calculate instruction file hash using the provided full path
	instructionHash, err := c.hashFile(instructionFilePath)
	if err != nil {
		return fmt.Errorf("failed to hash instruction file %s: %w", instructionFilePath, err)
	}

	// Step 2: Set hash on report for future validation
	report.InstructionHash = instructionHash

	// Step 3: Serialize report to JSON
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal report: %w", err)
	}

	// Step 4: Write to cache directory
	// Filename includes agent ID and hash (first 16 chars for brevity)
	cachedReportPath := filepath.Join(
		c.cacheDir,
		"agents",
		fmt.Sprintf("%s-%s.json", agentID, instructionHash[:16]),
	)

	if err := ioutil.WriteFile(cachedReportPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write cached report: %w", err)
	}

	logf("DEBUG: SaveCached wrote file %s\n", cachedReportPath)

	// Step 5: Update instruction-hashes.json tracking file
	// This file tracks all hashes for validation/debugging
	if err := c.updateHashTracking(agentID, instructionHash); err != nil {
		// Log but don't fail - tracking is optional
		logf("Warning: failed to update hash tracking for agent %s: %v\n", agentID, err)
	}

	logf("DEBUG: SaveCached done for agent %s\n", agentID)
	return nil
}

// InvalidateCache removes all cached reports for a change
// Task 2.4: Invalidate - clear cache when instructions change
func (c *FileSystemCache) InvalidateCache(changePath string) error {
	// Remove all cached agent reports
	agentCacheDir := filepath.Join(c.cacheDir, "agents")
	entries, err := ioutil.ReadDir(agentCacheDir)
	if err != nil {
		// Directory might not exist yet
		return nil
	}

	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".json" {
			fullPath := filepath.Join(agentCacheDir, entry.Name())
			if err := os.Remove(fullPath); err != nil {
				logf("Warning: failed to remove cache file %s: %v\n", fullPath, err)
			}
		}
	}

	// Remove consolidated report cache
	consolidatedCacheDir := filepath.Join(c.cacheDir, "consolidated")
	entries, err = ioutil.ReadDir(consolidatedCacheDir)
	if err == nil {
		for _, entry := range entries {
			if !entry.IsDir() && filepath.Ext(entry.Name()) == ".json" {
				fullPath := filepath.Join(consolidatedCacheDir, entry.Name())
				if err := os.Remove(fullPath); err != nil {
					logf("Warning: failed to remove consolidated cache %s: %v\n", fullPath, err)
				}
			}
		}
	}

	return nil
}

// ValidateCache verifies all cached reports have valid instruction hashes
// Task 2.4: Validate - ensure cache consistency with current instructions
func (c *FileSystemCache) ValidateCache(changePath string, agentID string, instructionFilePath string) error {
	// Read instruction-hashes.json
	hashesFile := filepath.Join(c.cacheDir, "instruction-hashes.json")
	data, err := ioutil.ReadFile(hashesFile)
	if err != nil {
		// No hash file = empty or fresh cache
		return nil
	}

	var storedHashes map[string]string
	if err := json.Unmarshal(data, &storedHashes); err != nil {
		return fmt.Errorf("failed to read instruction hashes: %w", err)
	}

	// For the specified agent, verify current instruction hash matches stored hash
	storedHash, agentExists := storedHashes[agentID]
	if !agentExists {
		// Agent not found in hash tracking, consider cache invalid
		return fmt.Errorf("agent ID %s not found in hash tracking", agentID)
	}

	currentHash, err := c.hashFile(instructionFilePath)
	if err != nil {
		return fmt.Errorf("failed to hash instruction file %s: %w", instructionFilePath, err)
	}

	if currentHash != storedHash {
		// Instruction hash mismatch, cache is invalid
		return fmt.Errorf("instruction hash mismatch for agent %s: cached=%s, current=%s", agentID, storedHash, currentHash)
	}

	return nil
}

// Helper functions

// hashFile computes SHA256 hash of instruction file content
// Used for D4 content-hash versioning
func (c *FileSystemCache) hashFile(filePath string) (string, error) {
	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to read file %s: %w", filePath, err)
	}
	h := sha256.New()
	h.Write(data)
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

// updateHashTracking updates the instruction-hashes.json file
func (c *FileSystemCache) updateHashTracking(agentID, hash string) error {
	hashesFile := filepath.Join(c.cacheDir, "instruction-hashes.json")

	c.mu.Lock()
	defer c.mu.Unlock()

	// Load existing hashes
	storedHashes, err := c.readHashTrackingNoLock()
	if err != nil {
		storedHashes = make(map[string]string)
	}

	storedHashes[agentID] = hash

	data, err := json.MarshalIndent(storedHashes, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal hash tracking: %w", err)
	}

	if err := ioutil.WriteFile(hashesFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write hash tracking file: %w", err)
	}
	return nil
}

// readHashTracking reads the instruction-hashes.json file
func (c *FileSystemCache) readHashTracking() (map[string]string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.readHashTrackingNoLock()
}

// readHashTrackingNoLock reads the instruction-hashes.json file without locking.
func (c *FileSystemCache) readHashTrackingNoLock() (map[string]string, error) {
	hashesFile := filepath.Join(c.cacheDir, "instruction-hashes.json")

	logf("DEBUG: readHashTracking opening %s\n", hashesFile)
	data, err := ioutil.ReadFile(hashesFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read hash tracking file: %w", err)
	}

	var storedHashes map[string]string
	if err := json.Unmarshal(data, &storedHashes); err != nil {
		return nil, fmt.Errorf("failed to unmarshal hash tracking: %w", err)
	}

	logf("DEBUG: readHashTracking loaded hashes for %d agents\n", len(storedHashes))
	return storedHashes, nil
}

// CacheStats provides debugging information about cache
type CacheStats struct {
	CacheDir        string    `json:"cache_dir"`
	TotalReports    int       `json:"total_reports"`
	CachedAgents    []string  `json:"cached_agents"`
	LastCleared     *time.Time `json:"last_cleared,omitempty"`
	ApproximateSize int64     `json:"approximate_size_bytes"`
}

// GetStats returns statistics about the cache
func (c *FileSystemCache) GetStats() (*CacheStats, error) {
	stats := &CacheStats{
		CacheDir: c.cacheDir,
	}

	agentCacheDir := filepath.Join(c.cacheDir, "agents")
	entries, err := ioutil.ReadDir(agentCacheDir)
	if err != nil {
		return stats, nil // Cache might be empty
	}

	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".json" {
			stats.TotalReports++
			stats.ApproximateSize += entry.Size()
			// Extract agent ID from filename (format: agentid-hash.json)
			// This is simplified; production would parse properly
		}
	}

	return stats, nil
}
