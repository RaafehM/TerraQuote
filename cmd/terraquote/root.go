// Package main provides the CLI entry point for the terraquote application.
// This package uses the Cobra CLI framework to provide a structured command-line interface.
// with subcommands for pricing data management and (future) cost estimation.
package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// rootCmd is the root command for the terraquote CLI.
// All subcommands are registered under this root command.
var rootCmd = &cobra.Command{
	Use:     "terraquote",
	Short:   "Terraform cost estimation tool",
	Long:    "terraquote is a CLI tool that parses Terraform plans and estimates cloud infrastructure costs across AWS, Azure, and GCP.",
	Version: "0.1.0",
}

// Execute runs the CLI application.
// This is the main entry point called from main.go. It parses command-line arguments,
// routes to the appropriate command handler, and handles errors by printing them
// to stderr and exiting with a non-zero status code.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
