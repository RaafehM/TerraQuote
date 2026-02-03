package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/raafeh/terraquote/internal/config"
	"github.com/raafeh/terraquote/internal/estimate"
	"github.com/raafeh/terraquote/internal/github"
	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/handlers/aws"
	"github.com/raafeh/terraquote/internal/handlers/azure"
	"github.com/raafeh/terraquote/internal/handlers/gcp"
	"github.com/raafeh/terraquote/internal/output"
	"github.com/raafeh/terraquote/internal/parser"
	pricingaws "github.com/raafeh/terraquote/internal/pricing/aws"
	pricingazure "github.com/raafeh/terraquote/internal/pricing/azure"
	"github.com/raafeh/terraquote/internal/pricing/custom"
	pricinggcp "github.com/raafeh/terraquote/internal/pricing/gcp"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
	"github.com/raafeh/terraquote/internal/pricing/ondemand"
	"github.com/raafeh/terraquote/internal/threshold"
)

// GitHubEvent represents the GitHub event payload structure.
type GitHubEvent struct {
	PullRequest struct {
		Number int `json:"number"`
	} `json:"pull_request"`
}

func main() {
	ctx := context.Background()

	// Parse action inputs from environment variables.
	config, err := parseActionConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing action config: %v\n", err)
		os.Exit(1)
	}

	// Get PR number from GitHub event.
	prNumber, err := getPRNumber()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting PR number: %v\n", err)
		os.Exit(1)
	}

	// Initialize live lookup engine (no cache, direct API calls).
	lookupEngine, err := createLiveLookupEngine(ctx, config.PricingOverrideFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error initializing live lookup engine: %v\n", err)
		os.Exit(1)
	}

	// Register handlers.
	registry := handlers.NewRegistry()
	if err := registry.RegisterBatch(allHandlers()); err != nil {
		fmt.Fprintf(os.Stderr, "Error registering handlers: %v\n", err)
		os.Exit(1)
	}

	// Parse plan file.
	plan, err := parser.ParsePlanFile(config.PlanFile)
	if err != nil {
		// Post error as comment instead of failing workflow.
		postErrorComment(ctx, config, prNumber, fmt.Sprintf("Failed to parse plan file: %v", err))
		setOutput("total-cost", "0")
		setOutput("exit-code", "0")
		os.Exit(0)
	}

	// Extract resource changes.
	resourceChanges := parser.ExtractResourceChanges(plan)

	// Handle no infrastructure changes.
	if len(resourceChanges) == 0 {
		postNoChangesComment(ctx, config, prNumber)
		setOutput("total-cost", "0")
		setOutput("exit-code", "0")
		os.Exit(0)
	}

	// Create calculator.
	calculator, err := estimate.NewCalculator(estimate.Config{
		Registry:     registry,
		LookupEngine: lookupEngine,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating calculator: %v\n", err)
		os.Exit(1)
	}

	// Calculate costs.
	result, err := calculator.Calculate(ctx, resourceChanges)
	if err != nil {
		postErrorComment(ctx, config, prNumber, fmt.Sprintf("Failed to calculate costs: %v", err))
		setOutput("total-cost", "0")
		setOutput("exit-code", "0")
		os.Exit(0)
	}

	// Detect significant changes.
	changeThreshold := github.DefaultChangeThreshold()
	if config.Threshold > 0 {
		changeThreshold.AbsoluteThreshold = config.Threshold
	}
	significantChanges := github.DetectSignificantChanges(result, changeThreshold)

	// Load configuration for threshold evaluation.
	thresholdConfig, err := loadThresholdConfig(config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Failed to load threshold config: %v\n", err)
		// Continue without threshold enforcement.
	}

	// Check for override before evaluating thresholds.
	var overrideStatus *github.OverrideStatus
	if thresholdConfig != nil {
		overrideStatus, err = checkOverride(ctx, config, prNumber)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: Failed to check override: %v\n", err)
		}
	}

	// Evaluate thresholds.
	var thresholdEval *threshold.Evaluation
	if thresholdConfig != nil && (overrideStatus == nil || !overrideStatus.Approved) {
		baseline, err := loadBaseline(thresholdConfig)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: Failed to load baseline: %v\n", err)
		}

		addresses := threshold.GetResourceAddresses(result)
		environment := getEnv("INPUT_ENVIRONMENT", "")

		evaluator := threshold.NewEvaluator()
		thresholdEval, err = evaluator.EvaluateThresholds(
			result,
			thresholdConfig,
			baseline,
			environment,
			addresses,
		)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: Failed to evaluate thresholds: %v\n", err)
		}
	}

	// Generate GitHub markdown output.
	formatter := output.NewGitHubFormatter()
	formatter.SetSignificantChanges(significantChanges)

	// Add threshold status to formatter if available.
	if thresholdEval != nil {
		// Convert github.OverrideStatus to output.OverrideStatus to avoid import cycle.
		var outputOverride *output.OverrideStatus
		if overrideStatus != nil {
			outputOverride = &output.OverrideStatus{
				Approved: overrideStatus.Approved,
				Method:   overrideStatus.Method,
				Approver: overrideStatus.Approver,
				Reason:   overrideStatus.Reason,
			}
		}
		formatter.SetThresholdEvaluation(thresholdEval, outputOverride)
	}

	var markdownBuf strings.Builder
	if err := formatter.Format(&markdownBuf, result); err != nil {
		postErrorComment(ctx, config, prNumber, fmt.Sprintf("Failed to format output: %v", err))
		setOutput("total-cost", "0")
		setOutput("exit-code", "0")
		os.Exit(0)
	}

	// Post or update comment.
	if err := postComment(ctx, config, prNumber, markdownBuf.String()); err != nil {
		fmt.Fprintf(os.Stderr, "Error posting comment: %v\n", err)
		// Don't fail workflow on comment posting errors.
	}

	// Set outputs.
	setOutput("total-cost", fmt.Sprintf("%.2f", result.TotalCost))
	exitCode := determineExitCode(thresholdEval, overrideStatus)
	setOutput("exit-code", exitCode)

	// Exit with appropriate code.
	exitCodeInt := 0
	if exitCode == "1" {
		exitCodeInt = 1
	} else if exitCode == "2" {
		exitCodeInt = 2
	}
	os.Exit(exitCodeInt)
}

// createLiveLookupEngine creates a live lookup engine that queries cloud provider APIs directly.
// No cache or sync is used. Requires at least one provider to be configured.
func createLiveLookupEngine(ctx context.Context, pricingOverrideFile string) (lookup.Engine, error) {
	var awsClient *pricingaws.Client
	var azureClient *pricingazure.Client
	var gcpClient *pricinggcp.Client

	// AWS: default credential chain.
	if c, err := pricingaws.NewClient(ctx, pricingaws.Config{}); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Failed to create AWS client: %v (AWS pricing will be unavailable)\n", err)
	} else {
		awsClient = c
	}

	// Azure: public API (no auth required).
	if c, err := pricingazure.NewClient(ctx, pricingazure.Config{}); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Failed to create Azure client: %v (Azure pricing will be unavailable)\n", err)
	} else {
		azureClient = c
	}

	// GCP: requires GCP_PROJECT_ID and Application Default Credentials.
	if projectID := os.Getenv("GCP_PROJECT_ID"); projectID == "" {
		fmt.Fprintf(os.Stderr, "Warning: GCP_PROJECT_ID not set, skipping GCP client (GCP pricing will be unavailable)\n")
	} else if c, err := pricinggcp.NewClient(ctx, pricinggcp.Config{ProjectID: projectID}); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Failed to create GCP client: %v (GCP pricing will be unavailable)\n", err)
	} else {
		gcpClient = c
	}

	if awsClient == nil && azureClient == nil && gcpClient == nil {
		return nil, fmt.Errorf("no cloud provider clients available - configure credentials for at least one provider (AWS, Azure, or GCP with GCP_PROJECT_ID)")
	}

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

	queryEngine := ondemand.NewQueryEngine(backends, nil) // nil cache = live API only

	// Load custom pricing if provided.
	var customPricingFile *custom.PricingFile
	if pricingOverrideFile != "" {
		if _, err := os.Stat(pricingOverrideFile); err == nil {
			parser := custom.NewParser()
			customPricingFile, err = parser.ParseFile(pricingOverrideFile)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Warning: Failed to parse custom pricing file: %v\n", err)
			}
		}
	}

	engine, err := lookup.NewLiveEngine(lookup.LiveConfig{
		QueryEngine:       queryEngine,
		CustomPricingFile: customPricingFile,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create live lookup engine: %w", err)
	}

	return engine, nil
}

// ActionConfig holds the action configuration.
type ActionConfig struct {
	PlanFile            string
	GitHubToken         string
	Format              string
	Threshold           float64
	PricingOverrideFile string
	CommentID           string
	Repository          string
	ConfigFile          string
	Environment         string
}

// parseActionConfig parses action inputs from environment variables.
func parseActionConfig() (*ActionConfig, error) {
	config := &ActionConfig{}

	// Required inputs.
	config.PlanFile = getEnv("INPUT_PLAN_FILE", "")
	if config.PlanFile == "" {
		return nil, fmt.Errorf("plan-file input is required")
	}

	config.GitHubToken = getEnv("INPUT_GITHUB_TOKEN", "")
	if config.GitHubToken == "" {
		// Try GITHUB_TOKEN as fallback.
		config.GitHubToken = getEnv("GITHUB_TOKEN", "")
		if config.GitHubToken == "" {
			return nil, fmt.Errorf("github-token input is required")
		}
	}

	// Optional inputs.
	config.Format = getEnv("INPUT_FORMAT", "github")
	config.Repository = getEnv("GITHUB_REPOSITORY", "")

	// Parse threshold.
	thresholdStr := getEnv("INPUT_THRESHOLD", "")
	if thresholdStr != "" {
		threshold, err := strconv.ParseFloat(thresholdStr, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid threshold: %w", err)
		}
		config.Threshold = threshold
	}

	config.PricingOverrideFile = getEnv("INPUT_PRICING_OVERRIDE", "")
	config.CommentID = getEnv("INPUT_COMMENT_ID", "")
	config.ConfigFile = getEnv("INPUT_CONFIG_FILE", "")
	config.Environment = getEnv("INPUT_ENVIRONMENT", "")

	return config, nil
}

// loadThresholdConfig loads threshold configuration from file or environment.
func loadThresholdConfig(actionConfig *ActionConfig) (*config.ThresholdConfig, error) {
	// Try to load from config file.
	cfg, err := config.LoadConfig(actionConfig.ConfigFile)
	if err != nil {
		// If file not found, create empty config.
		if os.IsNotExist(err) {
			cfg = &config.Config{
				Thresholds: config.ThresholdConfig{
					Environments: make(map[string]config.ThresholdRule),
					Paths:        make(map[string]config.ThresholdRule),
				},
			}
		} else {
			return nil, fmt.Errorf("failed to load config: %w", err)
		}
	}

	// Apply legacy threshold input as override.
	if actionConfig.Threshold > 0 {
		cfg.Thresholds.Default.MonthlyIncrease = actionConfig.Threshold
		if cfg.Thresholds.Default.Action == "" {
			cfg.Thresholds.Default.Action = "fail"
		}
	}

	// If no thresholds configured, return nil.
	if cfg.Thresholds.Default.MonthlyIncrease == 0 &&
		cfg.Thresholds.Default.PercentageIncrease == 0 &&
		len(cfg.Thresholds.Environments) == 0 &&
		len(cfg.Thresholds.Paths) == 0 {
		return nil, nil
	}

	return &cfg.Thresholds, nil
}

// loadBaseline loads baseline cost if configured.
func loadBaseline(thresholdConfig *config.ThresholdConfig) (*threshold.Baseline, error) {
	if thresholdConfig.Default.BaselineFile == "" {
		return nil, nil
	}

	baseline, err := threshold.LoadBaseline(thresholdConfig.Default.BaselineFile)
	if err != nil {
		return nil, fmt.Errorf("failed to load baseline: %w", err)
	}

	return baseline, nil
}

// checkOverride checks if threshold override is approved.
func checkOverride(ctx context.Context, actionConfig *ActionConfig, prNumber int) (*github.OverrideStatus, error) {
	// Parse repository.
	owner, repo, err := github.ParseRepository(actionConfig.Repository)
	if err != nil {
		return nil, fmt.Errorf("failed to parse repository: %w", err)
	}

	// Create GitHub client.
	client, err := github.NewClient(ctx, github.Config{
		Token: actionConfig.GitHubToken,
		Owner: owner,
		Repo:  repo,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create GitHub client: %w", err)
	}

	// Check override.
	overrideService := github.NewOverrideService(client)
	status, err := overrideService.CheckOverride(ctx, prNumber)
	if err != nil {
		return nil, fmt.Errorf("failed to check override: %w", err)
	}

	return status, nil
}

// determineExitCode determines the exit code based on threshold evaluation and override status.
func determineExitCode(eval *threshold.Evaluation, override *github.OverrideStatus) string {
	// If override is approved, always pass.
	if override != nil && override.Approved {
		return "0"
	}

	// If no threshold evaluation, pass.
	if eval == nil {
		return "0"
	}

	// If threshold exceeded and action is fail, return 1.
	if eval.Exceeded && eval.Action == "fail" {
		return "1"
	}

	// Otherwise pass (warn or within threshold).
	return "0"
}

// getPRNumber extracts the PR number from GitHub event.
func getPRNumber() (int, error) {
	eventPath := getEnv("GITHUB_EVENT_PATH", "")
	if eventPath == "" {
		return 0, fmt.Errorf("GITHUB_EVENT_PATH not set")
	}

	eventFile, err := os.Open(eventPath)
	if err != nil {
		return 0, fmt.Errorf("failed to open event file: %w", err)
	}
	defer eventFile.Close()

	var event GitHubEvent
	if err := json.NewDecoder(eventFile).Decode(&event); err != nil {
		return 0, fmt.Errorf("failed to decode event: %w", err)
	}

	if event.PullRequest.Number == 0 {
		return 0, fmt.Errorf("PR number not found in event")
	}

	return event.PullRequest.Number, nil
}

// postComment posts or updates a PR comment.
func postComment(ctx context.Context, config *ActionConfig, prNumber int, body string) error {
	// Parse repository.
	owner, repo, err := github.ParseRepository(config.Repository)
	if err != nil {
		return fmt.Errorf("failed to parse repository: %w", err)
	}

	// Create GitHub client.
	client, err := github.NewClient(ctx, github.Config{
		Token: config.GitHubToken,
		Owner: owner,
		Repo:  repo,
	})
	if err != nil {
		return fmt.Errorf("failed to create GitHub client: %w", err)
	}

	// Create comment service.
	commentService := github.NewCommentService(client)

	// Use retry with backoff for comment operations.
	retryConfig := github.DefaultRetryConfig()
	err = github.RetryWithBackoff(ctx, retryConfig, func(ctx context.Context) error {
		_, err := commentService.CreateOrUpdateComment(ctx, prNumber, body)
		if err != nil {
			// Check if it's a rate limit error - retry will handle it.
			return err
		}
		return nil
	})

	if err != nil {
		return fmt.Errorf("failed to post comment: %w", err)
	}

	return nil
}

// postErrorComment posts an error message as a comment.
func postErrorComment(ctx context.Context, config *ActionConfig, prNumber int, errorMsg string) {
	body := fmt.Sprintf("## ❌ Cost Estimate Error\n\n%s\n\nPlease check the workflow logs for more details.", errorMsg)
	if err := postComment(ctx, config, prNumber, body); err != nil {
		fmt.Fprintf(os.Stderr, "Error posting error comment: %v\n", err)
	}
}

// postNoChangesComment posts a message when no infrastructure changes are detected.
func postNoChangesComment(ctx context.Context, config *ActionConfig, prNumber int) {
	body := "## 💰 Cost Estimate\n\n**No infrastructure changes detected in this PR.**\n\nThis PR contains only code changes (variables, outputs, etc.) with no resource modifications."
	if err := postComment(ctx, config, prNumber, body); err != nil {
		fmt.Fprintf(os.Stderr, "Error posting no changes comment: %v\n", err)
	}
}

// setOutput sets a GitHub Actions output.
func setOutput(name, value string) {
	outputFile := getEnv("GITHUB_OUTPUT", "")
	if outputFile == "" {
		return
	}

	file, err := os.OpenFile(outputFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening output file: %v\n", err)
		return
	}
	defer file.Close()

	fmt.Fprintf(file, "%s=%s\n", name, value)
}

// getEnv gets an environment variable with a default value.
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// allHandlers returns all available resource handlers (AWS, Azure, GCP, null_resource).
// This mirrors cmd/terraquote/handlers.go to ensure consistent handler registration.
func allHandlers() []handlers.ResourceHandler {
	return []handlers.ResourceHandler{
		// AWS handlers (billable and free).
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
		aws.NewDynamoDBHandler(),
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
		aws.NewEMRHandler(),
		aws.NewGlueHandler(),
		aws.NewGlueCrawlerHandler(),
		aws.NewAthenaHandler(),
		aws.NewAthenaWorkgroupHandler(),
		aws.NewQuickSightHandler(),
		aws.NewELBHandler(),
		aws.NewCLBHandler(),
		aws.NewInternetGatewayHandler(),
		aws.NewNATGatewayHandler(),
		aws.NewCloudFrontHandler(),
		aws.NewEKSClusterHandler(),
		aws.NewEKSNodeGroupHandler(),
		aws.NewEKSFargateProfileHandler(),
		aws.NewECRHandler(),
		aws.NewECRLifecyclePolicyHandler(),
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
		aws.NewMQHandler(),
		aws.NewMSKHandler(),
		aws.NewAppSyncHandler(),
		aws.NewAppSyncResolverHandler(),
		aws.NewCloudWatchLogsHandler(),
		aws.NewCloudWatchAlarmHandler(),
		aws.NewCloudWatchInsightsHandler(),
		aws.NewSecretsManagerHandler(),
		aws.NewKMSHandler(),
		aws.NewKMSAliasHandler(),
		aws.NewWAFHandler(),
		aws.NewWAFv2Handler(),
		aws.NewShieldHandler(),
		aws.NewSageMakerHandler(),
		aws.NewSageMakerTrainingHandler(),
		aws.NewSageMakerEndpointHandler(),
		aws.NewComprehendHandler(),
		aws.NewRekognitionHandler(),
		aws.NewTranscribeHandler(),
		aws.NewPollyHandler(),
		aws.NewCodeBuildHandler(),
		aws.NewCodePipelineHandler(),
		aws.NewCodeCommitHandler(),
		aws.NewAmplifyHandler(),
		aws.NewWorkSpacesHandler(),
		aws.NewAppStreamHandler(),
		aws.NewBackupPlanHandler(),
		// AWS free / networking.
		aws.NewVPCHandler(),
		aws.NewSubnetHandler(),
		aws.NewDefaultVPCHandler(),
		aws.NewDefaultSubnetHandler(),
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
		azure.NewDataFactoryHandler(),
		azure.NewDatabricksHandler(),
		azure.NewSynapseHandler(),
		azure.NewHDInsightHandler(),
		azure.NewStreamAnalyticsHandler(),
		azure.NewContainerRegistryHandler(),
		azure.NewServiceFabricHandler(),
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
		azure.NewCognitiveAccountHandler(),
		azure.NewMachineLearningWorkspaceHandler(),
		azure.NewSearchServiceHandler(),
		azure.NewAvailabilitySetHandler(),
		azure.NewProximityPlacementGroupHandler(),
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
		gcp.NewComputeNetworkHandler(),
		gcp.NewComputeSubnetworkHandler(),
		gcp.NewComputeFirewallHandler(),
		gcp.NewComputeRouteHandler(),
		gcp.NewComputeRouterInterfaceHandler(),
		gcp.NewComputeRouterPeerHandler(),
		gcp.NewProjectIAMBindingHandler(),
		gcp.NewProjectIAMMemberHandler(),
		gcp.NewProjectIAMPolicyHandler(),
		gcp.NewProjectIAMCustomRoleHandler(),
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
		gcp.NewStorageObjectHandler(),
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
		gcp.NewComputeAddressHandler(),
		gcp.NewComputeGlobalAddressHandler(),
		gcp.NewComputeForwardingRuleHandler(),
		gcp.NewComputeBackendHandler(),
		gcp.NewComputeUrlMapHandler(),
		gcp.NewComputeHttpsProxyHandler(),
		gcp.NewComputeTargetHTTPProxyHandler(),
		gcp.NewComputeRegionTargetHTTPProxyHandler(),
		gcp.NewComputeGlobalForwardingRuleHandler(),
		gcp.NewDnsHandler(),
		gcp.NewDnsRecordHandler(),
		gcp.NewComputeVpnHandler(),
		gcp.NewComputeRouterHandler(),
		gcp.NewComputeRouterNatHandler(),
		gcp.NewCloudfunctionsHandler(),
		gcp.NewCloudfunctions2Handler(),
		gcp.NewCloudSchedulerHandler(),
		gcp.NewPubsubHandler(),
		gcp.NewPubsubSubscriptionHandler(),
		gcp.NewCloudTasksHandler(),
		gcp.NewCloudEndpointsHandler(),
		gcp.NewBigqueryDatasetHandler(),
		gcp.NewBigqueryTableHandler(),
		gcp.NewBigqueryJobHandler(),
		gcp.NewBigqueryIamHandler(),
		gcp.NewDataflowHandler(),
		gcp.NewDataprocHandler(),
		gcp.NewDataprocJobHandler(),
		gcp.NewBigtableClusterHandler(),
		gcp.NewArtifactRegistryHandler(),
		gcp.NewLoggingSinkHandler(),
		gcp.NewLoggingMetricHandler(),
		gcp.NewMonitoringAlertHandler(),
		gcp.NewVertexAiHandler(),
		gcp.NewVertexAiModelHandler(),
		gcp.NewVertexAiEndpointHandler(),
		gcp.NewMlEngineHandler(),
		gcp.NewCloudBuildHandler(),
		gcp.NewCloudBuildWorkerHandler(),
		gcp.NewCloudIotHandler(),
		gcp.NewComposerHandler(),
		gcp.NewApigeeHandler(),
		gcp.NewApigeeEnvironmentHandler(),
		gcp.NewSecretManagerSecretVersionHandler(),
		gcp.NewSecretManagerSecretIAMBindingHandler(),
		// Terraform provider resources.
		handlers.NewNullResourceHandler(),
	}
}

