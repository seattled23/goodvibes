package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestCaptureTestRunOutput runs a targeted go test for the CLI package with
// a 10-second timeout, writes the combined output to a file, then reads it
// back to ensure we capture test output even in presence of short lags.
func TestCaptureTestRunOutput(t *testing.T) {
	// Create temp dir for output
	tmp := t.TempDir()
	outFile := filepath.Join(tmp, "test_run_output.txt")

	// Run go test for the specific test to limit runtime
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "go", "test", "./cmd/cli", "-run", "TestReviewCmd_E2E_ExitCodes", "-v")
	// ensure child processes are placed in their own process group so we can
	// reliably kill the entire group on timeout to avoid lingering children
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Env = append(os.Environ(), "GOFLAGS=")

	out, err := cmd.CombinedOutput()
	// Write output regardless of error/timeout
	if err := os.WriteFile(outFile, out, 0644); err != nil {
		t.Fatalf("failed to write output file: %v", err)
	}

	// If the context timed out, attempt to kill the process group and fail
	if ctx.Err() == context.DeadlineExceeded {
		if cmd.Process != nil {
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		}
		t.Fatalf("test run timed out after 10s; output saved to %s", outFile)
	}

	// Read file back
	data, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("failed to read output file: %v", err)
	}

	if len(data) == 0 {
		t.Fatalf("test output file is empty: %s", outFile)
	}

	// Log a short snippet for visibility
	snippet := string(data)[:min(len(data), 1024)]
	t.Logf("Captured test output (first 1024 chars):\n%s", snippet)

	// Parse failing tests and append a concise summary to the same output file
	s := string(data)
	failRe := regexp.MustCompile(`(?m)^--- FAIL: (\S+)`)
	matches := failRe.FindAllStringSubmatchIndex(s, -1)

	var summaryBuilder strings.Builder
	if len(matches) == 0 {
		// Try to detect package-level failures like: "FAIL	./cmd/cli [setup failed]"
		packageFailRe := regexp.MustCompile(`(?m)^FAIL\s+(\S+)(.*)`)
		pkgMatches := packageFailRe.FindAllStringSubmatch(s, -1)
		if len(pkgMatches) == 0 {
			summaryBuilder.WriteString("\n==== FAILING TESTS SUMMARY: 0 failing tests\n")
			summaryBuilder.WriteString("No failing tests detected.\n")
		} else {
			summaryBuilder.WriteString("\n==== FAILING TESTS SUMMARY (package failures):\n")
			for _, pm := range pkgMatches {
				summaryBuilder.WriteString("- Package: ")
				summaryBuilder.WriteString(pm[1])
				if strings.TrimSpace(pm[2]) != "" {
					summaryBuilder.WriteString(" ")
					summaryBuilder.WriteString(strings.TrimSpace(pm[2]))
				}
				summaryBuilder.WriteString("\n")
			}
		}
	} else {
		summaryBuilder.WriteString("\n==== FAILING TESTS SUMMARY:\n")
		for i, m := range matches {
			start := m[0]
			// find boundary: next '--- ' occurrence or 'FAIL\t' or end of string
			end := len(s)
			if i+1 < len(matches) {
				end = matches[i+1][0]
			} else {
				// look for package-level PASS/FAIL markers
				if idx := strings.Index(s[start:], "\nPASS\t"); idx >= 0 {
					end = start + idx
				} else if idx := strings.Index(s[start:], "\nFAIL\t"); idx >= 0 {
					end = start + idx
				}
			}

			block := strings.TrimSpace(s[start:end])
			// Extract test name from first line
			firstLineEnd := strings.Index(block, "\n")
			firstLine := block
			if firstLineEnd >= 0 {
				firstLine = block[:firstLineEnd]
			}
			summaryBuilder.WriteString("- ")
			summaryBuilder.WriteString(firstLine)
			summaryBuilder.WriteString("\n")

			// Include short excerpt (first 200 chars)
			excerpt := block
			if len(excerpt) > 200 {
				excerpt = excerpt[:200] + "..."
			}
			summaryBuilder.WriteString("  " + excerpt + "\n\n")
		}
	}

	summary := summaryBuilder.String()

	// Append summary to file
	f, err := os.OpenFile(outFile, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatalf("failed to open output file for appending: %v", err)
	}
	defer f.Close()
	if _, err := f.WriteString(summary); err != nil {
		t.Fatalf("failed to append summary to file: %v", err)
	}

	// Log the summary for quick visibility
	t.Logf("Appended failing tests summary to %s:\n%s", outFile, summary)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
