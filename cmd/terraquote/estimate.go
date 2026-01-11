package main

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/raafeh/terraquote/internal/estimate"
	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/handlers/aws"
	"github.com/raafeh/terraquote/internal/handlers/azure"
	"github.com/raafeh/terraquote/internal/handlers/gcp"
	"github.com/raafeh/terraquote/internal/output"
	"github.com/raafeh/terraquote/internal/parser"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
	"github.com/spf13/cobra"
)

var (
	estimateCmd = &cobra.Command{
		Use:   "estimate [plan-file]",
		Short: "Estimate costs from a Terraform plan",
		Long: `Estimate infrastructure costs from a Terraform plan JSON file.

This command parses a Terraform plan JSON file (generated with 'terraform show -json plan.out')
and estimates the monthly cost impact of the planned infrastructure changes.

The plan file should be a JSON file containing Terraform plan output in the standard format.`,
		Args: cobra.ExactArgs(1),
		RunE: runEstimate,
	}

	estimateFormatFlag  string
	estimateOutputFlag  string
	estimateVerboseFlag bool
)

func init() {
	// Add estimate command to root.
	rootCmd.AddCommand(estimateCmd)

	// Estimate command flags.
	estimateCmd.Flags().StringVar(&estimateFormatFlag, "format", "table", "Output format (table, json, detailed)")
	estimateCmd.Flags().StringVar(&estimateOutputFlag, "output", "", "Output file path (default: stdout)")
	estimateCmd.Flags().BoolVar(&estimateVerboseFlag, "verbose", false, "Enable verbose output")
}

// runEstimate executes the estimate command.
// This command parses a Terraform plan JSON file and estimates infrastructure costs.
// The implementation will be completed in later phases as the parser and estimation.
// engine are developed.
func runEstimate(cmd *cobra.Command, args []string) error {
	planFile := args[0]

	// Validate plan file exists.
	if _, err := os.Stat(planFile); os.IsNotExist(err) {
		return fmt.Errorf("plan file not found: %s", planFile)
	}

	// Validate format flag.
	validFormats := map[string]bool{
		"table":    true,
		"json":     true,
		"detailed": true,
	}
	if !validFormats[estimateFormatFlag] {
		return fmt.Errorf("invalid format: %s (must be one of: table, json, detailed)", estimateFormatFlag)
	}

	// Parse plan file.
	plan, err := parser.ParsePlanFile(planFile)
	if err != nil {
		return fmt.Errorf("failed to parse plan: %w", err)
	}

	// Extract resource changes.
	resourceChanges := parser.ExtractResourceChanges(plan)

	if estimateVerboseFlag {
		fmt.Fprintf(os.Stderr, "Parsing plan file: %s\n", planFile)
		fmt.Fprintf(os.Stderr, "Plan format version: %s\n", plan.FormatVersion)
		fmt.Fprintf(os.Stderr, "Terraform version: %s\n", plan.TerraformVersion)
		fmt.Fprintf(os.Stderr, "Resource changes: %d\n", len(resourceChanges))
		fmt.Fprintf(os.Stderr, "Output format: %s\n", estimateFormatFlag)
		if estimateOutputFlag != "" {
			fmt.Fprintf(os.Stderr, "Output file: %s\n", estimateOutputFlag)
		}
	}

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

	// Calculate costs.
	result, err := calculator.Calculate(ctx, resourceChanges)
	if err != nil {
		return fmt.Errorf("failed to calculate costs: %w", err)
	}

	// Select formatter based on format flag.
	var formatter output.Formatter
	switch estimateFormatFlag {
	case "json":
		formatter = output.NewJSONFormatter()
	case "detailed":
		formatter = output.NewDetailedFormatter()
	default:
		formatter = output.NewTableFormatter()
	}

	// Determine output destination.
	var outputWriter io.Writer = os.Stdout
	if estimateOutputFlag != "" {
		file, err := os.Create(estimateOutputFlag)
		if err != nil {
			return fmt.Errorf("failed to create output file: %w", err)
		}
		defer file.Close()
		outputWriter = file
	}

	// Format and write output.
	if err := formatter.Format(outputWriter, result); err != nil {
		return fmt.Errorf("failed to format output: %w", err)
	}

	return nil
}
