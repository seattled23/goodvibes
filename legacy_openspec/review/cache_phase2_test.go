package review

import (
	"io/ioutil"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFileSystemCache(t *testing.T) {
    t.Logf("starting TestFileSystemCache")
    testDir, err := ioutil.TempDir("", "cachetest")
    if err != nil { t.Fatalf("tempdir: %v", err) }
    t.Logf("tempdir created: %s", testDir)
    defer func() {
        t.Logf("cleaning up tempdir: %s", testDir)
        os.RemoveAll(testDir)
    }()

    // Create a dummy instruction file for hashing
    instrPath := filepath.Join(testDir, "mock-agent.instructions.md")
    t.Logf("creating instruction file: %s", instrPath)
    if err := ioutil.WriteFile(instrPath, []byte("version 1"), 0644); err != nil { t.Fatalf("write instr: %v", err) }

    // Setup cache
    t.Logf("creating filesystem cache at: %s", testDir)
    cache, err := NewFileSystemCache(testDir, nil)
    if err != nil { t.Fatalf("new cache: %v", err) }

    // Test 1: Save and Load
    report := NewReport()
    report.Agent = "mock-agent"
    report.Change = "change-1"
    report.AddFinding(Finding{Title: "Test Finding", Severity: "LOW"})

    t.Logf("saving report to cache for agent mock-agent")
    if err := cache.SaveCached("mock-agent", instrPath, report); err != nil { t.Fatalf("save cached: %v", err) }

    t.Logf("loading report from cache for agent mock-agent")
    loadedReport, err := cache.LoadCached("mock-agent", instrPath)
    if err != nil { t.Fatalf("load cached: %v", err) }
    if loadedReport == nil { t.Fatal("expected loaded report, got nil") }
    if loadedReport.Agent != report.Agent { t.Fatalf("expected agent %s, got %s", report.Agent, loadedReport.Agent) }
    if loadedReport.Change != report.Change { t.Fatalf("expected change %s, got %s", report.Change, loadedReport.Change) }

    // Test 2: Cache Invalidation on Instruction Change
    t.Logf("updating instruction file to invalidate cache")
    if err := ioutil.WriteFile(instrPath, []byte("version 2"), 0644); err != nil { t.Fatalf("update instr: %v", err) }
    loadedReport, err = cache.LoadCached("mock-agent", instrPath)
    if err != nil { t.Fatalf("load after instr change: %v", err) }
    if loadedReport != nil { t.Fatal("expected cache miss after instruction change") }

    // Test 3: TTL expiration
    oneMs := 1 * time.Millisecond
    ttlCache, err := NewFileSystemCache(testDir, &oneMs)
    if err != nil { t.Fatalf("new ttl cache: %v", err) }

    if err := ioutil.WriteFile(instrPath, []byte("version 3"), 0644); err != nil { t.Fatalf("write instr for ttl: %v", err) }
    report.Change = "change-2"
    if err := ttlCache.SaveCached("mock-agent", instrPath, report); err != nil { t.Fatalf("save ttl cached: %v", err) }

    time.Sleep(2 * time.Millisecond)

    loadedReport, err = ttlCache.LoadCached("mock-agent", instrPath)
    if err != nil { t.Fatalf("load after ttl expire: %v", err) }
    if loadedReport != nil { t.Fatal("expected cache miss after TTL expiration") }

    // Test 4: InvalidateCache function
    if err := ioutil.WriteFile(instrPath, []byte("version 4"), 0644); err != nil { t.Fatalf("write instr for invalidate: %v", err) }
    if err := cache.SaveCached("mock-agent-2", instrPath, report); err != nil { t.Fatalf("save for invalidate: %v", err) }
    if err := cache.InvalidateCache(testDir); err != nil { t.Fatalf("invalidate cache: %v", err) }

    loadedReport, err = cache.LoadCached("mock-agent-2", instrPath) // Use agent-2 as agent-1's instruction hash changed
    if err != nil { t.Fatalf("load after invalidate: %v", err) }
    if loadedReport != nil { t.Fatal("expected cache miss after explicit invalidation") }
}

// TODO: Add tests for error cases and edge cases
// - Corrupted JSON in cache
// - Permissions issues for cache directory
// - Empty instruction file (hash error)
// - Consolidated report caching
// - Test `ValidateCache` function