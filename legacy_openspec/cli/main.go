package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func main() {
	root := &cobra.Command{
		Use:   "openspec",
		Short: "OpenSpec CLI - Specification-driven development toolkit",
		Long:  "OpenSpec provides tools for managing, validating, and reviewing change proposals.",
	}

	root.AddCommand(checkCmd())
	root.AddCommand(reviewCmd())
	root.AddCommand(openspecReviewCmd())
	root.AddCommand(listAgentsCmd())

	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func checkCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "check",
		Short: "Run spec checks or diffs",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("dg-cli: check is not implemented in the PoC; use it to run offline checks against samples")
		},
	}
	return cmd
}
