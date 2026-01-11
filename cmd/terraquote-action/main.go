package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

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
	defer db.Close()

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating lookup engine: %v\n", err)
		os.Exit(1)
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
	threshold := github.DefaultChangeThreshold()
	if config.Threshold > 0 {
		threshold.AbsoluteThreshold = config.Threshold
	}
	significantChanges := github.DetectSignificantChanges(result, threshold)

	// Generate GitHub markdown output.
	formatter := output.NewGitHubFormatter()
	formatter.SetSignificantChanges(significantChanges)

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
	exitCode := "0"
	if config.Threshold > 0 && result.TotalCost > config.Threshold {
		exitCode = "1"
	}
	setOutput("exit-code", exitCode)

	os.Exit(0)
}

// ActionConfig holds the action configuration.
type ActionConfig struct {
	PlanFile         string
	GitHubToken      string
	Format           string
	Threshold        float64
	PricingCacheURL  string
	CommentID        string
	Repository       string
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

	return config, nil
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

	file, err := os.OpenFile(outputFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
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
