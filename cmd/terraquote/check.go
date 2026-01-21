package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/raafeh/terraquote/internal/estimate"
	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/handlers/aws"
	"github.com/raafeh/terraquote/internal/handlers/azure"
	"github.com/raafeh/terraquote/internal/handlers/gcp"
	"github.com/raafeh/terraquote/internal/output"
	"github.com/raafeh/terraquote/internal/parser"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
	"github.com/raafeh/terraquote/internal/validation"
	"github.com/spf13/cobra"
)

var (
	checkCmd = &cobra.Command{
		Use:   "check [path]",
		Short: "Estimate costs from Terraform HCL files",
		Long: `Estimate infrastructure costs directly from Terraform HCL files without requiring terraform plan.

This command parses .tf files, resolves variables, and estimates costs for resources defined in the configuration.
The path can be a directory or a single .tf file.`,
		Args: cobra.MaximumNArgs(1),
		Example: `  # Estimate costs from the current directory (recursive)
  terraquote check .

  # Provide variable files for higher confidence
  terraquote check ./infra --var-file=prod.tfvars --var-file=shared.tfvars

  # Override variables inline
  terraquote check . --var="instance_type=t3.medium" --var="region=us-west-2"

  # Exclude local modules and output JSON
  terraquote check ./modules/network --exclude-modules --format json

  # Produce detailed output to a file
  terraquote check . --format detailed --output costs.txt`,
		RunE: runCheck,
	}

	checkVarFilesFlag       []string
	checkVarsFlag           []string
	checkExcludeModulesFlag bool
	checkFormatFlag         string
	checkOutputFlag         string
)

func init() {
	// Add check command to root.
	rootCmd.AddCommand(checkCmd)

	// Check command flags.
	checkCmd.Flags().StringArrayVar(&checkVarFilesFlag, "var-file", []string{}, "Path to a variable file (.tfvars)")
	checkCmd.Flags().StringArrayVar(&checkVarsFlag, "var", []string{}, "Set a variable value (format: key=value)")
	checkCmd.Flags().BoolVar(&checkExcludeModulesFlag, "exclude-modules", false, "Exclude local modules from cost estimation")
	checkCmd.Flags().StringVar(&checkFormatFlag, "format", "table", "Output format (table, json, detailed)")
	checkCmd.Flags().StringVar(&checkOutputFlag, "output", "", "Output file path (default: stdout)")
}

// runCheck executes the check command.
func runCheck(cmd *cobra.Command, args []string) error {
	applyOutputDefaults(cmd, &checkFormatFlag, &checkOutputFlag)

	// Determine path (default to current directory).
	path := "."
	if len(args) > 0 {
		path = args[0]
	}

	// Validate and sanitize path.
	validatedPath, err := validation.ValidateFilePathAllowAbsolute(path)
	if err != nil {
		return fmt.Errorf("invalid path: %w", err)
	}

	// Validate path exists.
	info, err := os.Stat(validatedPath)
	if os.IsNotExist(err) {
		return fmt.Errorf("path not found: %s", validatedPath)
	}

	// Use validated path for further operations.
	path = validatedPath

	// Determine if path is file or directory.
	var hclFiles []*hcl.File
	var diags hcl.Diagnostics
	if info.IsDir() {
		hclFiles, diags = parser.ParseHCLDirectory(path)
	} else {
		file, fileDiags := parser.ParseHCLFile(path)
		if file != nil {
			hclFiles = []*hcl.File{file}
		}
		diags = fileDiags
	}

	if diags != nil && diags.HasErrors() {
		// Show warnings but continue.
		for _, diag := range diags {
			if diag.Severity == hcl.DiagError {
				fmt.Fprintf(os.Stderr, "Warning: %s\n", diag.Summary)
			}
		}
	}

	if len(hclFiles) == 0 {
		return fmt.Errorf("no HCL files found at path: %s", path)
	}

	// Parse variable declarations.
	decls, err := parser.ParseVariableDeclarations(hclFiles)
	if err != nil {
		return fmt.Errorf("failed to parse variable declarations: %w", err)
	}

	// Parse variable files.
	varFiles, err := parser.ReadVariableFiles(checkVarFilesFlag)
	if err != nil {
		return fmt.Errorf("failed to read variable files: %w", err)
	}

	// Parse command-line variable overrides.
	overrides := make(map[string]interface{})
	for _, varFlag := range checkVarsFlag {
		parts := strings.SplitN(varFlag, "=", 2)
		if len(parts) != 2 {
			return fmt.Errorf("invalid variable format: %s (expected key=value)", varFlag)
		}
		overrides[parts[0]] = parts[1]
	}

	// Create variable resolver.
	resolver := parser.NewVariableResolver(decls, varFiles, overrides)

	// Resolve variables.
	resolvedVars, unresolvedVars := resolver.ResolveVariables()
	if len(unresolvedVars) > 0 {
		fmt.Fprintf(os.Stderr, "Warning: %d unresolved variables: %v\n", len(unresolvedVars), unresolvedVars)
	}

	// Create evaluator.
	evaluator := parser.NewEvalContext(resolvedVars)

	// Convert HCL to resource changes.
	resourceChanges, warnings, err := parser.ConvertHCLToResourceChanges(hclFiles, resolver, evaluator)
	if err != nil {
		return fmt.Errorf("failed to convert HCL to resource changes: %w", err)
	}

	// Process modules if not excluded.
	if !checkExcludeModulesFlag {
		// Determine base directory for module resolution.
		baseDir := path
		if !info.IsDir() {
			baseDir = filepath.Dir(path)
		}

		// Process modules recursively.
		moduleResourceChanges, moduleWarnings, err := parser.ProcessModulesRecursively(
			hclFiles,
			baseDir,
			"", // Root level, no prefix
			resolver,
			evaluator,
			nil, // Visited map will be created internally
		)
		if err != nil {
			// Log error but continue with direct resources.
			warnings = append(warnings, fmt.Sprintf("failed to process modules: %v", err))
		} else {
			// Append module resources to main resource changes.
			resourceChanges = append(resourceChanges, moduleResourceChanges...)
			warnings = append(warnings, moduleWarnings...)
		}
	}

	// Show warnings.
	for _, warning := range warnings {
		fmt.Fprintf(os.Stderr, "Warning: %s\n", warning)
	}

	if len(resourceChanges) == 0 {
		fmt.Println("No resources found in HCL files.")
		return nil
	}

	// Initialize database and lookup engine.
	ctx := context.Background()
	db, err := cache.NewDB(dbConfigFromAppConfig())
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
		aws.NewKinesisAnalyticsV2Handler(),
		aws.NewDynamoDBHandler(),
		aws.NewEMRHandler(),
		aws.NewGlueHandler(),
		aws.NewGlueCrawlerHandler(),
		aws.NewAthenaHandler(),
		aws.NewAthenaWorkgroupHandler(),
		aws.NewQuickSightHandler(),
		aws.NewELBHandler(),
		aws.NewCLBHandler(),
		aws.NewCloudFrontHandler(),
		aws.NewEKSClusterHandler(),
		aws.NewEKSNodeGroupHandler(),
		aws.NewEKSFargateProfileHandler(),
		aws.NewECRHandler(),
		aws.NewECRLifecyclePolicyHandler(),
		// Phase 8: Messaging & Integration
		aws.NewMQHandler(),
		aws.NewMSKHandler(),
		aws.NewAppSyncHandler(),
		aws.NewAppSyncResolverHandler(),
		// Phase 9: Monitoring & Logging
		aws.NewCloudWatchLogsHandler(),
		aws.NewCloudWatchAlarmHandler(),
		aws.NewCloudWatchInsightsHandler(),
		// Phase 10: Security & Identity
		aws.NewSecretsManagerHandler(),
		aws.NewKMSHandler(),
		aws.NewKMSAliasHandler(),
		aws.NewWAFHandler(),
		aws.NewWAFv2Handler(),
		aws.NewShieldHandler(),
		// Phase 11: AI/ML Services
		aws.NewSageMakerHandler(),
		aws.NewSageMakerTrainingHandler(),
		aws.NewSageMakerEndpointHandler(),
		aws.NewComprehendHandler(),
		aws.NewRekognitionHandler(),
		aws.NewTranscribeHandler(),
		aws.NewPollyHandler(),
		// Phase 12: Developer Tools
		aws.NewCodeBuildHandler(),
		aws.NewCodePipelineHandler(),
		aws.NewCodeCommitHandler(),
		aws.NewAmplifyHandler(),
		// Phase 13: Other Services
		aws.NewWorkSpacesHandler(),
		aws.NewAppStreamHandler(),
		aws.NewBackupPlanHandler(),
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
		azure.NewPublicIPHandler(),
		azure.NewLoadBalancerHandler(),
		azure.NewApplicationGatewayHandler(),
		azure.NewFrontDoorHandler(),
		azure.NewCDNProfileHandler(),
		azure.NewCDNEndpointHandler(),
		azure.NewTrafficManagerHandler(),
		azure.NewVirtualNetworkGatewayHandler(),
		azure.NewVPNGatewayHandler(),
		azure.NewExpressRouteHandler(),
		azure.NewNATGatewayHandler(),
		// Azure AI/ML handlers.
		azure.NewCognitiveAccountHandler(),
		azure.NewMachineLearningWorkspaceHandler(),
		azure.NewSearchServiceHandler(),
		// Azure Security & Identity handlers.
		azure.NewKeyVaultHandler(),
		azure.NewKeyVaultSecretHandler(),
		azure.NewKeyVaultCertificateHandler(),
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
		gcp.NewComputeTemplateHandler(),
		gcp.NewInstanceGroupHandler(),
		gcp.NewAutoscalerHandler(),
		gcp.NewComputeDiskHandler(),
		gcp.NewComputeSnapshotHandler(),
		gcp.NewStorageHandler(),
		gcp.NewGKEClusterHandler(),
		gcp.NewGKENodePoolHandler(),
		gcp.NewCloudRunHandler(),
		gcp.NewCloudSQLHandler(),
		gcp.NewBigQueryHandler(),
		// Plan 2: Storage handlers.
		gcp.NewStorageObjectHandler(),
		// Plan 3: Database handlers.
		gcp.NewSQLDatabaseHandler(),
		gcp.NewSQLUserHandler(),
		gcp.NewSQLSSLCertHandler(),
		gcp.NewSpannerHandler(),
		gcp.NewSpannerDatabaseHandler(),
		gcp.NewFirestoreHandler(),
		gcp.NewDatastoreIndexHandler(),
		gcp.NewBigtableHandler(),
		gcp.NewBigtableTableHandler(),
		gcp.NewRedisHandler(),
		// Plan 4: Networking handlers.
		gcp.NewComputeNetworkHandler(),
		gcp.NewComputeAddressHandler(),
		gcp.NewComputeGlobalAddressHandler(),
		gcp.NewComputeForwardingRuleHandler(),
		gcp.NewComputeBackendHandler(),
		gcp.NewComputeUrlMapHandler(),
		gcp.NewComputeHttpsProxyHandler(),
		gcp.NewComputeTargetHttpProxyHandler(),
		gcp.NewComputeRegionTargetHttpProxyHandler(),
		gcp.NewComputeGlobalForwardingRuleHandler(),
		gcp.NewDnsHandler(),
		gcp.NewDnsRecordHandler(),
		gcp.NewComputeVpnHandler(),
		gcp.NewComputeRouterHandler(),
		gcp.NewComputeRouterNatHandler(),
		// Plan 5: Serverless handlers.
		gcp.NewCloudfunctionsHandler(),
		gcp.NewCloudfunctions2Handler(),
		gcp.NewCloudSchedulerHandler(),
		gcp.NewPubsubHandler(),
		gcp.NewPubsubSubscriptionHandler(),
		gcp.NewCloudTasksHandler(),
		gcp.NewCloudEndpointsHandler(),
		// Plan 6: Analytics handlers.
		gcp.NewBigqueryDatasetHandler(),
		gcp.NewBigqueryTableHandler(),
		gcp.NewBigqueryJobHandler(),
		gcp.NewBigqueryIamHandler(),
		gcp.NewDataflowHandler(),
		gcp.NewDataprocHandler(),
		gcp.NewDataprocJobHandler(),
		gcp.NewBigtableClusterHandler(),
		// Plan 7: Container handlers.
		gcp.NewArtifactRegistryHandler(),
		// Plan 8: Monitoring handlers.
		gcp.NewLoggingSinkHandler(),
		gcp.NewLoggingMetricHandler(),
		gcp.NewMonitoringAlertHandler(),
		// Plan 9: AI/ML handlers.
		gcp.NewVertexAiHandler(),
		gcp.NewVertexAiModelHandler(),
		gcp.NewVertexAiEndpointHandler(),
		gcp.NewMlEngineHandler(),
		// Plan 10: Developer Tools handlers.
		gcp.NewCloudBuildHandler(),
		gcp.NewCloudBuildWorkerHandler(),
		// Plan 11: Other Services handlers.
		gcp.NewCloudIotHandler(),
		gcp.NewComposerHandler(),
		gcp.NewApigeeHandler(),
		gcp.NewApigeeEnvironmentHandler(),
		// Plan 12: IAM and Identity handlers.
		gcp.NewServiceAccountHandler(),
		gcp.NewServiceAccountKeyHandler(),
		gcp.NewProjectIAMBindingHandler(),
		gcp.NewProjectIAMCustomRoleHandler(),
		// Plan 13: Security and Secrets handlers.
		gcp.NewSecretManagerSecretVersionHandler(),
		gcp.NewSecretManagerSecretIAMBindingHandler(),
		// Terraform provider resources.
		handlers.NewNullResourceHandler(),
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

	// Calculate confidence.
	confidence := parser.CalculateHCLConfidence(resourceChanges, unresolvedVars)

	// Update result confidence if needed.
	if result.Confidence < confidence {
		result.Confidence = confidence
	}

	// Select formatter based on format flag.
	var formatter output.Formatter
	switch checkFormatFlag {
	case "json":
		formatter = output.NewJSONFormatter()
	case "detailed":
		formatter = output.NewDetailedFormatter()
	default:
		formatter = output.NewTableFormatter()
	}

	// Determine output destination.
	var outputWriter io.Writer = os.Stdout
	if checkOutputFlag != "" {
		file, err := os.Create(checkOutputFlag)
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
