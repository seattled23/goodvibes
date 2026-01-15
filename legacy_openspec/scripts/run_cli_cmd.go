//go:build ignore || tools
// +build ignore tools

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// Small helper to exercise the CLI in a subprocess so 'go test ./...' does not try to import the cmd/cli main package.
func main(){
	tmp := filepath.Join(os.TempDir(), "cli-debug")
	os.RemoveAll(tmp)
	changePath := filepath.Join(tmp, "openspec", "changes", "cli-pass")
	os.MkdirAll(filepath.Join(changePath, "specs", "comp"), 0755)
	spec := "# Comp\n### REQ-001: THE SYSTEM SHALL do X\n#### Scenario:\n**GIVEN** x **WHEN** y **THEN** z\n\n## ADDED\n"
	os.WriteFile(filepath.Join(changePath, "specs", "comp", "spec.md"), []byte(spec), 0644)

	orig, _ := os.Getwd()
	defer os.Chdir(orig)
	os.Chdir(tmp)

	// Execute CLI in a subprocess using 'go run' to avoid import cycles during 'go test'.
	cmd := exec.Command("go", "run", "./cmd/cli", "review", "cli-pass", "--json", "--output=report.json")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Printf("CLI returned error: %v\n", err)
	}

	// Read report.json
	if data, err := os.ReadFile("report.json"); err == nil {
		fmt.Printf("Report.json:\n%s\n", string(data))
	} else {
		fmt.Printf("Could not read report.json: %v\n", err)
	}
}
