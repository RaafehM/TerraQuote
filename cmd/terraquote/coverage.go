package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/handlers/aws"
	"github.com/raafeh/terraquote/internal/handlers/azure"
	"github.com/raafeh/terraquote/internal/handlers/gcp"
	"github.com/raafeh/terraquote/internal/parser"
	"github.com/spf13/cobra"
)

var (
	coverageCmd = &cobra.Command{
		Use:   "coverage [plan-file]",
		Short: "Generate resource handler coverage report",
		Long: `Analyze a Terraform plan and generate a coverage report showing which resources are supported by handlers.

This command parses a Terraform plan JSON file and tracks which resource types have handlers
available for cost estimation. It generates a report showing coverage statistics including
supported and unsupported resource types, coverage percentage, and provider breakdown.`,
		Args: cobra.ExactArgs(1),
		RunE: runCoverage,
	}

	coverageFormatFlag string
	coverageOutputFlag string
)

func init() {
	rootCmd.AddCommand(coverageCmd)
	coverageCmd.Flags().StringVar(&coverageFormatFlag, "format", "table", "Output format (table, json)")
	coverageCmd.Flags().StringVar(&coverageOutputFlag, "output", "", "Output file path (default: stdout)")
}

// runCoverage executes the coverage command.
// This command parses a Terraform plan and generates a coverage report showing
// which resources are supported by handlers.
func runCoverage(cmd *cobra.Command, args []string) error {
	planFile := args[0]

	// Apply config defaults.
	applyOutputDefaults(cmd, &coverageFormatFlag, &coverageOutputFlag)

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

	// Register all handlers (same as in estimate.go).
	registry := handlers.NewRegistry()
	allHandlers := []handlers.ResourceHandler{
		// AWS handlers.
		aws.NewEC2Handler(),
		aws.NewS3Handler(),
		aws.NewRDSHandler(),
		aws.NewEBSHandler(),
		aws.NewLambdaHandler(),
		aws.NewLambdaLayerHandler(),
		aws.NewStepFunctionsHandler(),
		aws.NewEventBridgeHandler(),
		aws.NewEventBridgeBusHandler(),
		aws.NewSNSHandler(),
		aws.NewSNSSubscriptionHandler(),
		aws.NewSQSHandler(),
		aws.NewKinesisHandler(),
		aws.NewKinesisFirehoseHandler(),
		aws.NewKinesisAnalyticsHandler(),
		aws.NewDynamoDBHandler(),
		aws.NewELBHandler(),
		aws.NewCLBHandler(),
		aws.NewCloudFrontHandler(),
		aws.NewEKSClusterHandler(),
		aws.NewEKSNodeGroupHandler(),
		aws.NewEKSFargateProfileHandler(),
		aws.NewECRHandler(),
		aws.NewECRLifecyclePolicyHandler(),
		// Azure handlers.
		azure.NewVMHandler(),
		azure.NewStorageHandler(),
		azure.NewStorageContainerHandler(),
		azure.NewStorageTableHandler(),
		azure.NewStorageQueueHandler(),
		azure.NewStorageShareHandler(),
		azure.NewManagedDiskHandler(),
		azure.NewSnapshotHandler(),
		azure.NewAKSClusterHandler(),
		azure.NewAKSNodePoolHandler(),
		azure.NewAppServicePlanHandler(),
		azure.NewAppServiceHandler(),
		azure.NewFunctionAppHandler(),
		azure.NewLinuxWebAppHandler(),
		azure.NewWindowsWebAppHandler(),
		azure.NewSpringCloudHandler(),
		azure.NewLogicAppHandler(),
		azure.NewEventGridTopicHandler(),
		azure.NewEventGridSubscriptionHandler(),
		azure.NewEventHubNamespaceHandler(),
		azure.NewEventHubHandler(),
		azure.NewServiceBusNamespaceHandler(),
		azure.NewServiceBusQueueHandler(),
		azure.NewServiceBusTopicHandler(),
		azure.NewServiceBusSubscriptionHandler(),
		azure.NewMSSQLDatabaseHandler(),
		azure.NewSQLDatabaseHandler(),
		azure.NewCosmosDBHandler(),
		azure.NewPostgreSQLServerHandler(),
		azure.NewPostgreSQLDatabaseHandler(),
		azure.NewMySQLServerHandler(),
		azure.NewMySQLDatabaseHandler(),
		azure.NewCosmosDBSQLDatabaseHandler(),
		azure.NewCosmosDBContainerHandler(),
		azure.NewRedisCacheHandler(),
		azure.NewMariaDBServerHandler(),
		// Azure Analytics & Big Data handlers.
		azure.NewDataFactoryHandler(),
		azure.NewDatabricksHandler(),
		azure.NewSynapseHandler(),
		azure.NewHDInsightHandler(),
		azure.NewStreamAnalyticsHandler(),
		// Azure Container & Orchestration handlers.
		azure.NewContainerRegistryHandler(),
		azure.NewServiceFabricHandler(),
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

	// Create coverage tracker.
	tracker := handlers.NewCoverageTracker()

	// Track each resource.
	for _, change := range resourceChanges {
		resourceType := change.Type
		_, supported := registry.Get(resourceType)
		tracker.TrackResource(resourceType, supported)
	}

	// Generate report.
	report := tracker.GenerateReport()

	// Determine output destination.
	var output io.Writer = os.Stdout
	if coverageOutputFlag != "" {
		file, err := os.Create(coverageOutputFlag)
		if err != nil {
			return fmt.Errorf("failed to create output file: %w", err)
		}
		defer file.Close()
		output = file
	}

	// Format and write output.
	if coverageFormatFlag == "json" {
		// JSON output.
		encoder := json.NewEncoder(output)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(report); err != nil {
			return fmt.Errorf("failed to encode JSON: %w", err)
		}
	} else {
		// Table output (default).
		formatted := handlers.FormatReport(report)
		if _, err := fmt.Fprint(output, formatted); err != nil {
			return fmt.Errorf("failed to write output: %w", err)
		}
	}

	return nil
}
