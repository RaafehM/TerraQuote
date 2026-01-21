package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"

	"github.com/raafeh/terraquote/internal/config"
	"github.com/raafeh/terraquote/internal/estimate"
	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/handlers/aws"
	"github.com/raafeh/terraquote/internal/handlers/azure"
	"github.com/raafeh/terraquote/internal/handlers/gcp"
	"github.com/raafeh/terraquote/internal/logging"
	"github.com/raafeh/terraquote/internal/output"
	"github.com/raafeh/terraquote/internal/parser"
	pricingaws "github.com/raafeh/terraquote/internal/pricing/aws"
	pricingazure "github.com/raafeh/terraquote/internal/pricing/azure"
	"github.com/raafeh/terraquote/internal/pricing/custom"
	pricinggcp "github.com/raafeh/terraquote/internal/pricing/gcp"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
	"github.com/raafeh/terraquote/internal/pricing/ondemand"
	"github.com/raafeh/terraquote/internal/threshold"
	"github.com/raafeh/terraquote/internal/usage"
	"github.com/raafeh/terraquote/internal/validation"
	"github.com/spf13/cobra"
)

var (
	estimateCmd = &cobra.Command{
		Use:   "estimate [plan-file]",
		Short: "Estimate costs from a Terraform plan using live API pricing",
		Long: `Estimate infrastructure costs from a Terraform plan JSON file using live cloud provider APIs.

This command parses a Terraform plan JSON file (generated with 'terraform show -json plan.out')
and estimates the monthly cost impact of the planned infrastructure changes by querying
cloud provider pricing APIs directly (AWS, Azure, GCP).

The plan file should be a JSON file containing Terraform plan output in the standard format.

The estimate command uses live API calls to get real-time pricing data. Cloud provider
credentials are required (AWS credentials, GCP_PROJECT_ID for GCP, Azure uses public API).
If credentials are not available for a provider, that provider's pricing will be unavailable
but estimation will continue with available providers.

Use --verbose to see detailed step-by-step logging of the estimation process, including
resource processing, API calls, response parsing, and returned prices.`,
		Args: cobra.ExactArgs(1),
		Example: `  # Generate a Terraform plan JSON and estimate costs
  terraform plan -out=plan.out
  terraform show -json plan.out > plan.json
  terraquote estimate plan.json

  # Use usage-based cost modeling with presets or custom files
  terraquote estimate plan.json --usage-profile high
  terraquote estimate plan.json --usage-file usage.yaml --usage-profile production

  # Compare scenarios across multiple usage profiles
  terraquote estimate plan.json --compare-usage low,medium,high

  # Platform-friendly output for CI systems
  terraquote estimate plan.json --format github --output summary.md

  # Apply cost thresholds with fail/warn behavior
  terraquote estimate plan.json --threshold-monthly 500 --threshold-action warn
  terraquote estimate plan.json --threshold-percentage 15 --threshold-baseline baseline.json

  # Use custom pricing overrides
  terraquote estimate plan.json --pricing-override discounts.yaml

  # Enable verbose output to see detailed API call logging
  terraquote estimate plan.json --verbose`,
		RunE: runEstimate,
	}

	estimateFormatFlag          string
	estimateOutputFlag          string
	estimateVerboseFlag         bool
	estimateUsageProfile        string
	estimateUsageFile           string
	estimateCompareUsage        string
	estimateThresholdMonthly    float64
	estimateThresholdPercentage float64
	estimateThresholdAction     string
	estimateThresholdBaseline   string
	estimateEnvironment         string
	estimateOfflineFlag         bool
	estimatePricingOverride     string
)

func init() {
	// Add estimate command to root.
	rootCmd.AddCommand(estimateCmd)

	// Estimate command flags.
	estimateCmd.Flags().StringVar(&estimateFormatFlag, "format", "table", "Output format (table, json, detailed)")
	estimateCmd.Flags().StringVar(&estimateOutputFlag, "output", "", "Output file path (default: stdout)")
	estimateCmd.Flags().BoolVar(&estimateVerboseFlag, "verbose", false, "Enable verbose output with detailed step-by-step logging (resource processing, API calls, parsing, prices)")
	estimateCmd.Flags().StringVar(&estimateUsageProfile, "usage-profile", "", "Usage profile (low, medium, high) for usage-based cost modeling")
	estimateCmd.Flags().StringVar(&estimateUsageFile, "usage-file", "", "Path to custom usage profile file (YAML or JSON)")
	estimateCmd.Flags().StringVar(&estimateCompareUsage, "compare-usage", "", "Compare costs across multiple usage profiles (comma-separated, e.g., low,medium,high)")
	estimateCmd.Flags().Float64Var(&estimateThresholdMonthly, "threshold-monthly", 0, "Monthly cost increase threshold in dollars")
	estimateCmd.Flags().Float64Var(&estimateThresholdPercentage, "threshold-percentage", 0, "Percentage cost increase threshold (0-100)")
	estimateCmd.Flags().StringVar(&estimateThresholdAction, "threshold-action", "", "Action when threshold exceeded: fail or warn (default: fail)")
	estimateCmd.Flags().StringVar(&estimateThresholdBaseline, "threshold-baseline", "", "Path to baseline cost file for percentage calculations")
	estimateCmd.Flags().StringVar(&estimateEnvironment, "environment", "", "Environment name for environment-specific thresholds")
	estimateCmd.Flags().BoolVar(&estimateOfflineFlag, "offline", false, "DEPRECATED: Offline mode is not applicable for estimate command (uses live API calls). This flag is ignored.")
	estimateCmd.Flags().StringVar(&estimatePricingOverride, "pricing-override", "", "Path to custom pricing file (YAML or JSON) with negotiated rates and discounts")
}

// runEstimate executes the estimate command.
// This command parses a Terraform plan JSON file and estimates infrastructure costs.
// The implementation will be completed in later phases as the parser and estimation.
// engine are developed.
func runEstimate(cmd *cobra.Command, args []string) error {
	planFile := args[0]

	// Apply config defaults.
	applyOutputDefaults(cmd, &estimateFormatFlag, &estimateOutputFlag)
	applyUsageDefaults(cmd, &estimateUsageProfile, &estimateUsageFile)
	applyPricingDefaults(cmd, &estimatePricingOverride)
	applyThresholdDefaults(cmd, estimateEnvironment, planFile, &estimateThresholdMonthly, &estimateThresholdPercentage, &estimateThresholdAction, &estimateThresholdBaseline)

	// Validate and sanitize plan file path.
	validatedPath, err := validation.ValidateFilePathAllowAbsolute(planFile)
	if err != nil {
		return fmt.Errorf("invalid plan file path: %w", err)
	}

	// Validate file exists and is a regular file.
	if err := validation.ValidateFileExists(validatedPath); err != nil {
		return fmt.Errorf("plan file validation failed: %w", err)
	}

	// Use validated path for further operations.
	planFile = validatedPath

	// Validate format flag.
	validFormats := map[string]bool{
		"table":        true,
		"json":         true,
		"detailed":     true,
		"github":       true,
		"gitlab":       true,
		"azure-devops": true,
		"bitbucket":    true,
		"jenkins":      true,
		"auto":         true,
	}
	if !validFormats[estimateFormatFlag] {
		return fmt.Errorf("invalid format: %s (must be one of: table, json, detailed, github, gitlab, azure-devops, bitbucket, jenkins, auto)", estimateFormatFlag)
	}

	// Parse plan file.
	plan, err := parser.ParsePlanFile(planFile)
	if err != nil {
		return fmt.Errorf("failed to parse plan: %w", err)
	}

	// Extract resource changes.
	resourceChanges := parser.ExtractResourceChanges(plan)

	if estimateVerboseFlag {
		logger := globalLogger.With("plan_file", planFile)
		logger.Info("parsing_plan_file",
			"format_version", plan.FormatVersion,
			"terraform_version", plan.TerraformVersion,
			"resource_changes", len(resourceChanges),
			"output_format", estimateFormatFlag,
			"output_file", estimateOutputFlag,
		)
	}

	// Initialize API clients and live lookup engine.
	ctx := context.Background()

	// Warn if offline flag is set (not applicable for live API mode).
	if estimateOfflineFlag {
		if estimateVerboseFlag {
			globalLogger.Warn("offline_flag_ignored", "reason", "estimate command uses live API calls, offline mode not applicable")
		}
		fmt.Fprintf(os.Stderr, "Warning: --offline flag is not applicable for estimate command (uses live API calls)\n")
	}

	// Create API clients for providers.
	// Each provider uses its own authentication mechanism:
	//   - AWS: Uses AWS SDK default credential chain (env vars, IAM role, ~/.aws/credentials)
	//   - Azure: Public API (no auth required), but supports authentication for extensibility
	//   - GCP: Requires GCP_PROJECT_ID environment variable and uses Application Default Credentials
	//
	// If a client fails to create, it's skipped (with a warning in verbose mode).
	// This allows partial estimation when some providers aren't configured.
	var awsClient *pricingaws.Client
	var azureClient *pricingazure.Client
	var gcpClient *pricinggcp.Client

	// Create AWS client.
	awsCfg := pricingaws.Config{}
	awsClientInstance, err := pricingaws.NewClient(ctx, awsCfg)
	if err != nil {
		if estimateVerboseFlag {
			globalLogger.Warn("aws_client_creation_failed", "error", err.Error())
		}
		fmt.Fprintf(os.Stderr, "Warning: Failed to create AWS client: %v (AWS pricing will be unavailable)\n", err)
	} else {
		awsClient = awsClientInstance
		if estimateVerboseFlag {
			globalLogger.Info("aws_client_created")
		}
	}

	// Create Azure client (public API, no auth required).
	azureCfg := pricingazure.Config{}
	azureClientInstance, err := pricingazure.NewClient(ctx, azureCfg)
	if err != nil {
		if estimateVerboseFlag {
			globalLogger.Warn("azure_client_creation_failed", "error", err.Error())
		}
		fmt.Fprintf(os.Stderr, "Warning: Failed to create Azure client: %v (Azure pricing will be unavailable)\n", err)
	} else {
		azureClient = azureClientInstance
		if estimateVerboseFlag {
			globalLogger.Info("azure_client_created")
		}
	}

	// Create GCP client (requires GCP_PROJECT_ID).
	projectID := os.Getenv("GCP_PROJECT_ID")
	if projectID == "" {
		if estimateVerboseFlag {
			globalLogger.Warn("gcp_client_skipped", "reason", "GCP_PROJECT_ID not set")
		}
		fmt.Fprintf(os.Stderr, "Warning: GCP_PROJECT_ID not set, skipping GCP client (GCP pricing will be unavailable)\n")
	} else {
		gcpCfg := pricinggcp.Config{ProjectID: projectID}
		gcpClientInstance, err := pricinggcp.NewClient(ctx, gcpCfg)
		if err != nil {
			if estimateVerboseFlag {
				globalLogger.Warn("gcp_client_creation_failed", "error", err.Error())
			}
			fmt.Fprintf(os.Stderr, "Warning: Failed to create GCP client: %v (GCP pricing will be unavailable)\n", err)
		} else {
			gcpClient = gcpClientInstance
			defer gcpClientInstance.Close() // GCP client needs explicit cleanup
			if estimateVerboseFlag {
				globalLogger.Info("gcp_client_created", "project_id", projectID)
			}
		}
	}

	// Check if we have at least one provider client.
	if awsClient == nil && azureClient == nil && gcpClient == nil {
		return fmt.Errorf("no cloud provider clients available - please configure credentials for at least one provider (AWS, Azure, or GCP)")
	}

	// Create on-demand query backends.
	var backends []ondemand.QueryBackend
	if awsClient != nil {
		backends = append(backends, ondemand.NewAWSBackend(awsClient))
	}
	if azureClient != nil {
		backends = append(backends, ondemand.NewAzureBackend(azureClient))
	}
	if gcpClient != nil {
		backends = append(backends, ondemand.NewGCPBackend(gcpClient))
	}

	// Create query engine (no cache - live API only).
	queryEngine := ondemand.NewQueryEngine(backends, nil) // nil cache = no caching

	// Load custom pricing if provided.
	var customPricingFile *custom.PricingFile
	if estimatePricingOverride != "" {
		if _, err := os.Stat(estimatePricingOverride); os.IsNotExist(err) {
			return fmt.Errorf("custom pricing file not found: %s", estimatePricingOverride)
		}

		parser := custom.NewParser()
		customPricingFile, err = parser.ParseFile(estimatePricingOverride)
		if err != nil {
			return fmt.Errorf("failed to parse custom pricing file: %w", err)
		}

		if estimateVerboseFlag {
			globalLogger.Info("custom_pricing_loaded", "file", estimatePricingOverride)
		}
	}

	// Create live lookup engine.
	var logger logging.Logger
	if estimateVerboseFlag {
		logger = globalLogger
	}

	lookupEngine, err := lookup.NewLiveEngine(lookup.LiveConfig{
		QueryEngine:       queryEngine,
		CustomPricingFile: customPricingFile,
		Logger:            logger,
		Verbose:           estimateVerboseFlag,
	})
	if err != nil {
		return fmt.Errorf("failed to create live lookup engine: %w", err)
	}

	if estimateVerboseFlag {
		globalLogger.Info("live_lookup_engine_created",
			"providers", fmt.Sprintf("aws=%v,azure=%v,gcp=%v", awsClient != nil, azureClient != nil, gcpClient != nil),
		)
	}

	// Register handlers.
	registry := handlers.NewRegistry()
	allHandlers := []handlers.ResourceHandler{
		// AWS handlers.
		aws.NewEC2Handler(),
		aws.NewEC2FleetHandler(),
		aws.NewSpotInstanceRequestHandler(),
		aws.NewECSClusterHandler(),
		aws.NewECSServiceHandler(),
		aws.NewECSTaskDefinitionHandler(),
		aws.NewFargateHandler(),
		aws.NewBatchComputeEnvironmentHandler(),
		aws.NewBatchJobQueueHandler(),
		aws.NewLightsailHandler(),
		aws.NewLightsailDatabaseHandler(),
		aws.NewS3Handler(),
		aws.NewRDSHandler(),
		aws.NewRDSClusterHandler(),
		aws.NewRDSClusterInstanceHandler(),
		aws.NewDynamoDBGlobalTableHandler(),
		aws.NewElastiCacheHandler(),
		aws.NewElastiCacheReplicationGroupHandler(),
		aws.NewRedshiftHandler(),
		aws.NewDocumentDBHandler(),
		aws.NewDocumentDBInstanceHandler(),
		aws.NewNeptuneHandler(),
		aws.NewNeptuneInstanceHandler(),
		aws.NewOpenSearchHandler(),
		aws.NewEBSHandler(),
		aws.NewEBSSnapshotHandler(),
		aws.NewEFSHandler(),
		aws.NewFSxLustreHandler(),
		aws.NewFSxWindowsHandler(),
		aws.NewFSxONTAPHandler(),
		aws.NewFSxOpenZFSHandler(),
		aws.NewGlacierHandler(),
		aws.NewBackupHandler(),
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
		aws.NewNATGatewayHandler(),
		aws.NewVPCEndpointHandler(),
		aws.NewVPCPeeringHandler(),
		aws.NewVPNHandler(),
		aws.NewDirectConnectHandler(),
		aws.NewAPIGatewayHandler(),
		aws.NewAPIGatewayV2Handler(),
		aws.NewAPIGatewayStageHandler(),
		aws.NewRoute53ZoneHandler(),
		aws.NewRoute53RecordHandler(),
		aws.NewGlobalAcceleratorHandler(),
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
		// AWS free resource handlers.
		aws.NewVPCHandler(),
		aws.NewSubnetHandler(),
		aws.NewInternetGatewayHandler(),
		aws.NewRouteTableHandler(),
		aws.NewRouteHandler(),
		aws.NewRouteTableAssociationHandler(),
		aws.NewNetworkACLHandler(),
		aws.NewNetworkACLRuleHandler(),
		aws.NewVPCDHCPOptionsHandler(),
		aws.NewVPCDHCPOptionsAssociationHandler(),
		aws.NewVPCPeeringConnectionHandler(),
		aws.NewVPCPeeringConnectionAccepterHandler(),
		aws.NewNetworkInterfaceHandler(),
		aws.NewSecurityGroupHandler(),
		aws.NewSecurityGroupRuleHandler(),
		aws.NewKeyPairHandler(),
		aws.NewIAMRoleHandler(),
		aws.NewIAMRolePolicyHandler(),
		aws.NewIAMRolePolicyAttachmentHandler(),
		aws.NewIAMPolicyHandler(),
		aws.NewIAMUserHandler(),
		aws.NewIAMUserPolicyHandler(),
		aws.NewIAMUserPolicyAttachmentHandler(),
		aws.NewIAMGroupHandler(),
		aws.NewIAMGroupPolicyHandler(),
		aws.NewIAMGroupPolicyAttachmentHandler(),
		aws.NewIAMGroupMembershipHandler(),
		aws.NewIAMInstanceProfileHandler(),
		aws.NewIAMOpenIDConnectProviderHandler(),
		aws.NewIAMSAMLProviderHandler(),
		aws.NewResourceGroupsGroupHandler(),
		aws.NewCloudWatchDashboardHandler(),
		aws.NewCloudWatchLogStreamHandler(),
		aws.NewLaunchConfigurationHandler(),
		aws.NewLaunchTemplateHandler(),
		aws.NewAutoscalingGroupHandler(),
		aws.NewPlacementGroupHandler(),
		// Azure handlers.
		azure.NewVMHandler(),
		azure.NewVMSSHandler(),
		azure.NewLinuxVMHandler(),
		azure.NewWindowsVMHandler(),
		azure.NewContainerGroupHandler(),
		azure.NewBatchAccountHandler(),
		azure.NewBatchPoolHandler(),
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
		// Azure Analytics & Big Data handlers.
		azure.NewDataFactoryHandler(),
		azure.NewDatabricksHandler(),
		azure.NewSynapseHandler(),
		azure.NewHDInsightHandler(),
		azure.NewStreamAnalyticsHandler(),
		// Azure Container & Orchestration handlers.
		azure.NewContainerRegistryHandler(),
		azure.NewServiceFabricHandler(),
		// Azure free resource handlers.
		azure.NewVirtualNetworkHandler(),
		azure.NewSubnetHandler(),
		azure.NewNetworkSecurityGroupHandler(),
		azure.NewNetworkSecurityRuleHandler(),
		azure.NewNetworkInterfaceHandler(),
		azure.NewRouteTableHandler(),
		azure.NewRouteHandler(),
		azure.NewNetworkWatcherHandler(),
		azure.NewRoleAssignmentHandler(),
		azure.NewRoleDefinitionHandler(),
		azure.NewUserAssignedIdentityHandler(),
		azure.NewResourceGroupHandler(),
		azure.NewManagementLockHandler(),
		azure.NewMonitorActionGroupHandler(),
		azure.NewMonitorMetricAlertHandler(),
		azure.NewLogAnalyticsHandler(),
		azure.NewApplicationInsightsHandler(),
		// Azure AI/ML handlers.
		azure.NewCognitiveAccountHandler(),
		azure.NewMachineLearningWorkspaceHandler(),
		azure.NewSearchServiceHandler(),
		azure.NewAvailabilitySetHandler(),
		azure.NewProximityPlacementGroupHandler(),
		// Azure Security & Identity handlers.
		azure.NewKeyVaultHandler(),
		azure.NewKeyVaultSecretHandler(),
		azure.NewKeyVaultCertificateHandler(),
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
		// GCP free resource handlers.
		gcp.NewComputeNetworkHandler(),
		gcp.NewComputeSubnetworkHandler(),
		gcp.NewComputeFirewallHandler(),
		gcp.NewComputeRouteHandler(),
		gcp.NewComputeRouterInterfaceHandler(),
		gcp.NewComputeRouterPeerHandler(),
		gcp.NewProjectIAMBindingHandler(),
		gcp.NewProjectIAMMemberHandler(),
		gcp.NewProjectIAMPolicyHandler(),
		gcp.NewServiceAccountHandler(),
		gcp.NewServiceAccountKeyHandler(),
		gcp.NewServiceAccountIAMBindingHandler(),
		gcp.NewServiceAccountIAMMemberHandler(),
		gcp.NewServiceAccountIAMPolicyHandler(),
		gcp.NewOrganizationIAMBindingHandler(),
		gcp.NewOrganizationIAMMemberHandler(),
		gcp.NewFolderIAMBindingHandler(),
		gcp.NewFolderIAMMemberHandler(),
		gcp.NewProjectHandler(),
		gcp.NewFolderHandler(),
		gcp.NewOrganizationHandler(),
		gcp.NewProjectMetadataHandler(),
		gcp.NewMonitoringNotificationChannelHandler(),
		gcp.NewMonitoringUptimeCheckConfigHandler(),
		gcp.NewComputeHealthCheckHandler(),
		gcp.NewComputeBackendBucketHandler(),
		// Plan 2: Storage handlers.
		gcp.NewStorageObjectHandler(),
		// Plan 3: Database handlers.
		gcp.NewSQLDatabaseHandler(),
		gcp.NewSpannerHandler(),
		gcp.NewSpannerDatabaseHandler(),
		gcp.NewFirestoreHandler(),
		gcp.NewDatastoreIndexHandler(),
		gcp.NewBigtableHandler(),
		gcp.NewBigtableTableHandler(),
		gcp.NewRedisHandler(),
		// Plan 4: Networking handlers.
		gcp.NewComputeAddressHandler(),
		gcp.NewComputeForwardingRuleHandler(),
		gcp.NewComputeBackendHandler(),
		gcp.NewComputeUrlMapHandler(),
		gcp.NewComputeHttpsProxyHandler(),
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
	if estimateVerboseFlag {
		globalLogger.Info("creating_cost_calculator",
			"resource_count", len(resourceChanges),
			"usage_profile", usageProfile != nil,
		)
	}
	calculator, err := estimate.NewCalculator(estimate.Config{
		Registry:     registry,
		LookupEngine: lookupEngine,
		UsageProfile: usageProfile,
	})
	if err != nil {
		return fmt.Errorf("failed to create calculator: %w", err)
	}

	// Calculate costs.
	if estimateVerboseFlag {
		globalLogger.Info("starting_cost_calculation",
			"resource_count", len(resourceChanges),
		)
	}
	result, err := calculator.Calculate(ctx, resourceChanges)
	if err != nil {
		return fmt.Errorf("failed to calculate costs: %w", err)
	}
	if estimateVerboseFlag {
		globalLogger.Info("cost_calculation_complete",
			"total_cost", result.TotalCost,
			"fixed_cost", result.FixedCost,
			"usage_cost", result.UsageCost,
			"resource_estimates", len(result.ResourceEstimates),
		)
	}

	// Select formatter based on format flag.
	var formatter output.Formatter
	switch estimateFormatFlag {
	case "json":
		formatter = output.NewJSONFormatter()
	case "detailed":
		formatter = output.NewDetailedFormatter()
	case "github":
		formatter = output.NewGitHubFormatter()
	case "gitlab":
		formatter = output.NewGitLabFormatter()
	case "azure-devops":
		formatter = output.NewAzureDevOpsFormatter()
	case "bitbucket":
		formatter = output.NewBitbucketFormatter()
	case "jenkins":
		formatter = output.NewJenkinsFormatter()
	case "auto":
		// Auto-detect platform and use appropriate formatter.
		unifiedFormatter, detectedPlatform, err := output.GetFormatterAuto()
		if err != nil {
			return fmt.Errorf("failed to auto-detect platform formatter: %w", err)
		}
		if estimateVerboseFlag {
			fmt.Fprintf(os.Stderr, "Auto-detected platform: %s\n", detectedPlatform)
		}
		// Use the unified formatter which wraps the platform-specific formatter.
		formatter = unifiedFormatter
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

	// Evaluate thresholds if configured.
	if err := evaluateThresholds(result, resourceChanges); err != nil {
		return err
	}

	return nil
}

// evaluateThresholds evaluates cost thresholds and exits with appropriate code if exceeded.
func evaluateThresholds(result *estimate.Result, resourceChanges []parser.ResourceChange) error {
	// Load configuration (empty string will search for config files).
	cfg, err := config.LoadConfig("")
	if err != nil {
		// Config file not found is OK - just use defaults.
		if !os.IsNotExist(err) {
			return fmt.Errorf("failed to load config: %w", err)
		}
		cfg = &config.Config{
			Thresholds: config.ThresholdConfig{
				Environments: make(map[string]config.ThresholdRule),
				Paths:        make(map[string]config.ThresholdRule),
			},
		}
	}

	// Apply CLI flag overrides to default threshold.
	if estimateThresholdMonthly > 0 {
		cfg.Thresholds.Default.MonthlyIncrease = estimateThresholdMonthly
	}
	if estimateThresholdPercentage > 0 {
		cfg.Thresholds.Default.PercentageIncrease = estimateThresholdPercentage
	}
	if estimateThresholdAction != "" {
		if estimateThresholdAction != "fail" && estimateThresholdAction != "warn" {
			return fmt.Errorf("invalid threshold-action: %s (must be 'fail' or 'warn')", estimateThresholdAction)
		}
		cfg.Thresholds.Default.Action = estimateThresholdAction
	}
	if estimateThresholdBaseline != "" {
		cfg.Thresholds.Default.BaselineFile = estimateThresholdBaseline
	}

	// If no thresholds configured, skip evaluation.
	if cfg.Thresholds.Default.MonthlyIncrease == 0 &&
		cfg.Thresholds.Default.PercentageIncrease == 0 &&
		len(cfg.Thresholds.Environments) == 0 &&
		len(cfg.Thresholds.Paths) == 0 {
		return nil
	}

	// Load baseline if needed.
	var baseline *threshold.Baseline
	if cfg.Thresholds.Default.BaselineFile != "" {
		baseline, err = threshold.LoadBaseline(cfg.Thresholds.Default.BaselineFile)
		if err != nil {
			return fmt.Errorf("failed to load baseline: %w", err)
		}
	}

	// Get resource addresses for path matching.
	addresses := threshold.GetResourceAddresses(result)

	// Evaluate thresholds.
	evaluator := threshold.NewEvaluator()
	eval, err := evaluator.EvaluateThresholds(
		result,
		&cfg.Thresholds,
		baseline,
		estimateEnvironment,
		addresses,
	)
	if err != nil {
		return fmt.Errorf("failed to evaluate thresholds: %w", err)
	}

	// Print threshold evaluation results.
	if eval.Exceeded {
		printThresholdExceeded(eval)
		if eval.Action == "fail" {
			os.Exit(1)
		}
	} else if estimateVerboseFlag {
		fmt.Fprintf(os.Stderr, "✓ Cost within thresholds\n")
	}

	return nil
}

// printThresholdExceeded prints threshold exceeded information.
func printThresholdExceeded(eval *threshold.Evaluation) {
	fmt.Fprintf(os.Stderr, "\n")
	if eval.Action == "fail" {
		fmt.Fprintf(os.Stderr, "❌ Cost Threshold Exceeded\n\n")
	} else {
		fmt.Fprintf(os.Stderr, "⚠️  Cost Threshold Warning\n\n")
	}

	details := eval.Details

	// Print monthly threshold info.
	if eval.Rule.MonthlyIncrease > 0 {
		fmt.Fprintf(os.Stderr, "Monthly Cost Change: %s\n", formatCost(details.MonthlyCostChange))
		fmt.Fprintf(os.Stderr, "Threshold: %s\n", formatCost(eval.Rule.MonthlyIncrease))
		if details.MonthlyExceeded {
			fmt.Fprintf(os.Stderr, "Exceeded by: %s\n", formatCost(details.MonthlyExceededBy))
		}
		fmt.Fprintf(os.Stderr, "\n")
	}

	// Print percentage threshold info.
	if eval.Rule.PercentageIncrease > 0 && details.BaselineCost > 0 {
		fmt.Fprintf(os.Stderr, "Current Monthly Cost: %s\n", formatCost(details.BaselineCost))
		fmt.Fprintf(os.Stderr, "Proposed Monthly Cost: %s\n", formatCost(details.BaselineCost+details.MonthlyCostChange))
		fmt.Fprintf(os.Stderr, "Increase: %s (%.1f%%)\n", formatCost(details.MonthlyCostChange), details.PercentageChange)
		fmt.Fprintf(os.Stderr, "Threshold: %.1f%%\n", eval.Rule.PercentageIncrease)
		if details.PercentageExceeded {
			fmt.Fprintf(os.Stderr, "Exceeded by: %.1f percentage points\n", details.PercentageExceededBy)
		}
		fmt.Fprintf(os.Stderr, "\n")
	}

	// Print matched rule info.
	if eval.MatchedPath != "" {
		fmt.Fprintf(os.Stderr, "Matched path pattern: %s\n", eval.MatchedPath)
	}
	if eval.MatchedEnvironment != "" {
		fmt.Fprintf(os.Stderr, "Matched environment: %s\n", eval.MatchedEnvironment)
	}

	// Print action.
	fmt.Fprintf(os.Stderr, "Action: %s", eval.Action)
	if eval.Action == "fail" {
		fmt.Fprintf(os.Stderr, " (CI/CD check will fail)\n")
	} else {
		fmt.Fprintf(os.Stderr, " (warning only)\n")
	}
	fmt.Fprintf(os.Stderr, "\n")
}

// runUsageComparison compares costs across multiple usage profiles.
func runUsageComparison(
	cmd *cobra.Command,
	args []string,
	resourceChanges []parser.ResourceChange,
	registry *handlers.Registry,
	lookupEngine lookup.Engine,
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
			cases.Title(language.English).String(profileName),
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
