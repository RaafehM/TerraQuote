package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/raafeh/terraquote/internal/estimate"
	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/handlers/aws"
	"github.com/raafeh/terraquote/internal/handlers/azure"
	"github.com/raafeh/terraquote/internal/handlers/gcp"
	"github.com/raafeh/terraquote/internal/parser"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
	"github.com/spf13/cobra"
)

var (
	coverageCmd = &cobra.Command{
		Use:   "coverage [plan-file]",
		Short: "Analyze resource handler coverage from a Terraform plan",
		Long: `Analyze resource handler coverage from a Terraform plan JSON file.

This command parses a Terraform plan JSON file and reports which resource types
are supported by handlers and which are not, along with coverage statistics.

The plan file should be a JSON file containing Terraform plan output in the standard format.`,
		Args: cobra.ExactArgs(1),
		RunE: runCoverage,
	}

	coverageFormatFlag string
	coverageOutputFlag string
)

func init() {
	// Add coverage command to root.
	rootCmd.AddCommand(coverageCmd)

	// Coverage command flags.
	coverageCmd.Flags().StringVar(&coverageFormatFlag, "format", "table", "Output format (table, json)")
	coverageCmd.Flags().StringVar(&coverageOutputFlag, "output", "", "Output file path (default: stdout)")
}

// runCoverage executes the coverage command.
// This command parses a Terraform plan JSON file and reports resource handler coverage.
func runCoverage(cmd *cobra.Command, args []string) error {
	planFile := args[0]

	// Validate plan file exists.
	if _, err := os.Stat(planFile); os.IsNotExist(err) {
		return fmt.Errorf("plan file not found: %s", planFile)
	}

	// Validate format flag.
	validFormats := map[string]bool{
		"table": true,
		"json":  true,
	}
	if !validFormats[coverageFormatFlag] {
		return fmt.Errorf("invalid format: %s (must be one of: table, json)", coverageFormatFlag)
	}

	// Parse plan file.
	plan, err := parser.ParsePlanFile(planFile)
	if err != nil {
		return fmt.Errorf("failed to parse plan: %w", err)
	}

	// Extract resource changes.
	resourceChanges := parser.ExtractResourceChanges(plan)

	// Initialize database and lookup engine.
	ctx := context.Background()
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		return fmt.Errorf("failed to initialize pricing cache: %w", err)
	}
	defer db.Close()

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		return fmt.Errorf("failed to create lookup engine: %w", err)
	}

	// Register handlers.
	registry := handlers.NewRegistry()
	allHandlers := []handlers.ResourceHandler{
		// AWS handlers.
		aws.NewEC2Handler(),
		aws.NewS3Handler(),
		aws.NewRDSHandler(),
		aws.NewEBSHandler(),
		aws.NewLambdaHandler(),
		aws.NewDynamoDBHandler(),
		aws.NewELBHandler(),
		aws.NewCLBHandler(),
		aws.NewCloudFrontHandler(),
		aws.NewEKSClusterHandler(),
		aws.NewEKSNodeGroupHandler(),
		// Azure handlers.
		azure.NewVMHandler(),
		azure.NewStorageHandler(),
		azure.NewAKSClusterHandler(),
		azure.NewAKSNodePoolHandler(),
		azure.NewAppServicePlanHandler(),
		azure.NewAppServiceHandler(),
		azure.NewMSSQLDatabaseHandler(),
		azure.NewSQLDatabaseHandler(),
		azure.NewCosmosDBHandler(),
		// GCP handlers.
		gcp.NewComputeHandler(),
		gcp.NewStorageHandler(),
		gcp.NewGKEClusterHandler(),
		gcp.NewGKENodePoolHandler(),
		gcp.NewCloudRunHandler(),
		gcp.NewCloudSQLHandler(),
		gcp.NewBigQueryHandler(),
	}
	if err := registry.RegisterBatch(allHandlers); err != nil {
		return fmt.Errorf("failed to register handlers: %w", err)
	}

	// Create calculator.
	calculator, err := estimate.NewCalculator(estimate.Config{
		Registry:     registry,
		LookupEngine: lookupEngine,
	})
	if err != nil {
		return fmt.Errorf("failed to create calculator: %w", err)
	}

	// Calculate costs (this also generates coverage report).
	result, err := calculator.Calculate(ctx, resourceChanges)
	if err != nil {
		return fmt.Errorf("failed to calculate costs: %w", err)
	}

	// Determine output destination.
	var outputWriter io.Writer = os.Stdout
	if coverageOutputFlag != "" {
		file, err := os.Create(coverageOutputFlag)
		if err != nil {
			return fmt.Errorf("failed to create output file: %w", err)
		}
		defer file.Close()
		outputWriter = file
	}

	// Format and write output.
	if coverageFormatFlag == "json" {
		if err := formatCoverageJSON(outputWriter, result.CoverageReport); err != nil {
			return fmt.Errorf("failed to format JSON output: %w", err)
		}
	} else {
		if err := formatCoverageTable(outputWriter, result.CoverageReport); err != nil {
			return fmt.Errorf("failed to format table output: %w", err)
		}
	}

	return nil
}

// formatCoverageTable formats the coverage report as a human-readable table.
func formatCoverageTable(w io.Writer, report *handlers.CoverageReport) error {
	if report == nil {
		return fmt.Errorf("coverage report is nil")
	}

	formatted := handlers.FormatReport(report)
	_, err := fmt.Fprint(w, formatted)
	return err
}

// formatCoverageJSON formats the coverage report as JSON.
func formatCoverageJSON(w io.Writer, report *handlers.CoverageReport) error {
	if report == nil {
		return fmt.Errorf("coverage report is nil")
	}

	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(report)
}
