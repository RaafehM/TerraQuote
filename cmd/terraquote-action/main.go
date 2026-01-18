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
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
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

	// Initialize database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error initializing pricing cache: %v\n", err)
		os.Exit(1)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		db.Close() // Close DB before exiting
		fmt.Fprintf(os.Stderr, "Error creating lookup engine: %v\n", err)
		os.Exit(1)
	}
	//nolint:gocritic // exitAfterDefer: os.Exit is used throughout main function, defer is for normal exit path
	defer db.Close()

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
		gcp.NewStorageHandler(),
		gcp.NewGKEClusterHandler(),
		gcp.NewGKENodePoolHandler(),
		gcp.NewCloudRunHandler(),
		gcp.NewCloudSQLHandler(),
		gcp.NewBigQueryHandler(),
	}
	if err := registry.RegisterBatch(allHandlers); err != nil {
		db.Close() // Close DB before exiting
		fmt.Fprintf(os.Stderr, "Error registering handlers: %v\n", err)
		//nolint:gocritic // exitAfterDefer: os.Exit is used throughout main function, defer is for normal exit path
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

// ActionConfig holds the action configuration.
type ActionConfig struct {
	PlanFile        string
	GitHubToken     string
	Format          string
	Threshold       float64
	PricingCacheURL string
	CommentID       string
	Repository      string
	ConfigFile      string
	Environment     string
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

	config.PricingCacheURL = getEnv("INPUT_PRICING_CACHE_URL", "")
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
