// Package main provides the CLI entry point for the terraquote application.
// This package uses the Cobra CLI framework to provide a structured command-line interface.
// with subcommands for pricing data management and (future) cost estimation.
package main

import (
	"fmt"
	"os"

	"github.com/raafeh/terraquote/internal/logging"
	"github.com/spf13/cobra"
)

var (
	// globalLogger is the global logger instance used throughout the application.
	globalLogger logging.Logger
)

// rootCmd is the root command for the terraquote CLI.
// All subcommands are registered under this root command.
var rootCmd = &cobra.Command{
	Use:   "terraquote",
	Short: "Terraform cost estimation tool",
	Long: `terraquote parses Terraform plans and HCL to estimate cloud costs across AWS, Azure, and GCP.

Common workflows:
- Run cost estimates from a Terraform plan file
- Estimate directly from HCL without running terraform plan
- Sync and manage pricing cache for online or air-gapped use
- Integrate with CI/CD for cost gates and PR comments`,
	Example: `  # Show top-level help and commands
  terraquote --help

  # Estimate from a Terraform plan JSON file with detailed output
  terraquote estimate plan.json --format detailed

  # Estimate directly from Terraform configuration with variable files
  terraquote check . --var-file=prod.tfvars --format json

  # Sync pricing data for all providers with verbose output
  terraquote pricing sync --providers aws,azure,gcp --verbose

  # Check pricing cache status and freshness thresholds
  terraquote pricing status --freshness-tolerance-days 45

  # Use GitHub-friendly output and apply a cost threshold
  terraquote estimate plan.json --format github --threshold-monthly 500`,
	PersistentPreRunE: ensureAppConfig,
}

// GetRootCmd returns the root command. This is exported for testing purposes.
func GetRootCmd() *cobra.Command {
	return rootCmd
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

func init() {
	rootCmd.PersistentFlags().StringVar(&configFilePath, "config", "", "Path to configuration file (.terraquote.yml/.terraquote.yaml)")

	// Initialize global logger from environment or use defaults.
	config := logging.LoadConfigFromEnv()
	globalLogger = logging.NewLogger(config)
	logging.SetDefault(globalLogger)
}

// Test comment
