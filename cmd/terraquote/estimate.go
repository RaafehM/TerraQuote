package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/raafeh/terraquote/internal/estimate"
	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/handlers/aws"
	"github.com/raafeh/terraquote/internal/handlers/azure"
	"github.com/raafeh/terraquote/internal/handlers/gcp"
	"github.com/raafeh/terraquote/internal/output"
	"github.com/raafeh/terraquote/internal/parser"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
	"github.com/raafeh/terraquote/internal/usage"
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

	estimateFormatFlag    string
	estimateOutputFlag    string
	estimateVerboseFlag   bool
	estimateUsageProfile  string
	estimateUsageFile     string
	estimateCompareUsage  string
)

func init() {
	// Add estimate command to root.
	rootCmd.AddCommand(estimateCmd)

	// Estimate command flags.
	estimateCmd.Flags().StringVar(&estimateFormatFlag, "format", "table", "Output format (table, json, detailed)")
	estimateCmd.Flags().StringVar(&estimateOutputFlag, "output", "", "Output file path (default: stdout)")
	estimateCmd.Flags().BoolVar(&estimateVerboseFlag, "verbose", false, "Enable verbose output")
	estimateCmd.Flags().StringVar(&estimateUsageProfile, "usage-profile", "", "Usage profile (low, medium, high) for usage-based cost modeling")
	estimateCmd.Flags().StringVar(&estimateUsageFile, "usage-file", "", "Path to custom usage profile file (YAML or JSON)")
	estimateCmd.Flags().StringVar(&estimateCompareUsage, "compare-usage", "", "Compare costs across multiple usage profiles (comma-separated, e.g., low,medium,high)")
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

	// Parse usage profile if provided.
	var usageProfile *usage.Profile
	if estimateUsageFile != "" {
		// Parse custom usage file.
		parser := usage.NewParser()
		usageProfileData, err := parser.ParseFile(estimateUsageFile)
		if err != nil {
			return fmt.Errorf("failed to parse usage file: %w", err)
		}
		
		// If profile name is specified, use it; otherwise use first profile.
		if estimateUsageProfile != "" {
			profile := usageProfileData.GetProfile(estimateUsageProfile)
			if profile == nil {
				return fmt.Errorf("profile '%s' not found in usage file", estimateUsageProfile)
			}
			usageProfile = profile
		} else {
			// Use first profile in file.
			for _, profile := range usageProfileData.Profiles {
				usageProfile = profile
				break
			}
		}
	} else if estimateUsageProfile != "" {
		// Use preset profile.
		profile := usage.GetPresetProfile(estimateUsageProfile)
		if profile == nil {
			return fmt.Errorf("invalid usage profile: %s (must be one of: low, medium, high)", estimateUsageProfile)
		}
		usageProfile = profile
	}

	// Handle usage comparison if requested.
	if estimateCompareUsage != "" {
		return runUsageComparison(cmd, args, resourceChanges, registry, lookupEngine, estimateCompareUsage)
	}

	// Create calculator.
	calculator, err := estimate.NewCalculator(estimate.Config{
		Registry:     registry,
		LookupEngine: lookupEngine,
		UsageProfile: usageProfile,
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

// runUsageComparison compares costs across multiple usage profiles.
func runUsageComparison(
	cmd *cobra.Command,
	args []string,
	resourceChanges []parser.ResourceChange,
	registry *handlers.Registry,
	lookupEngine *lookup.Engine,
	profileNames string,
) error {
	// Parse profile names.
	profiles := []string{}
	for _, name := range strings.Split(profileNames, ",") {
		name = strings.TrimSpace(name)
		if name != "" {
			profiles = append(profiles, name)
		}
	}

	if len(profiles) == 0 {
		return fmt.Errorf("no profiles specified for comparison")
	}

	// Load profiles.
	profileMap := make(map[string]*usage.Profile)
	for _, profileName := range profiles {
		profile := usage.GetPresetProfile(profileName)
		if profile == nil {
			return fmt.Errorf("invalid preset profile: %s (must be one of: low, medium, high)", profileName)
		}
		profileMap[profileName] = profile
	}

	// Calculate costs for each profile.
	ctx := context.Background()
	results := make(map[string]*estimate.Result)

	for profileName, profile := range profileMap {
		calculator, err := estimate.NewCalculator(estimate.Config{
			Registry:     registry,
			LookupEngine: lookupEngine,
			UsageProfile: profile,
		})
		if err != nil {
			return fmt.Errorf("failed to create calculator for profile %s: %w", profileName, err)
		}

		result, err := calculator.Calculate(ctx, resourceChanges)
		if err != nil {
			return fmt.Errorf("failed to calculate costs for profile %s: %w", profileName, err)
		}

		results[profileName] = result
	}

	// Format comparison output.
	fmt.Fprintf(os.Stdout, "Cost Comparison by Usage Profile\n")
	fmt.Fprintf(os.Stdout, "================================\n\n")
	fmt.Fprintf(os.Stdout, "%-15s %12s %12s %12s %8s\n", "Scenario", "Fixed", "Usage", "Total", "% Usage")
	fmt.Fprintf(os.Stdout, "------------------------------------------------\n")

	for _, profileName := range profiles {
		result := results[profileName]
		fixedStr := formatCost(result.FixedCost)
		usageStr := formatCost(result.UsageCost)
		totalStr := formatCost(result.TotalCost)
		
		usagePercent := 0.0
		if result.TotalCost != 0 {
			usagePercent = (result.UsageCost / result.TotalCost) * 100
		}

		fmt.Fprintf(os.Stdout, "%-15s %12s %12s %12s %7.1f%%\n",
			strings.Title(profileName),
			fixedStr,
			usageStr,
			totalStr,
			usagePercent)
	}

	return nil
}

// formatCost formats a cost value as a currency string.
func formatCost(cost float64) string {
	if cost == 0 {
		return "$0.00"
	}
	if cost < 0 {
		return fmt.Sprintf("-$%.2f", -cost)
	}
	return fmt.Sprintf("$%.2f", cost)
}
