// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// CloudWatchLogsHandler handles cost estimation for AWS CloudWatch Log Groups.
type CloudWatchLogsHandler struct {
	*handlers.BaseHandler
}

// NewCloudWatchLogsHandler creates a new CloudWatch Logs handler.
func NewCloudWatchLogsHandler() *CloudWatchLogsHandler {
	return &CloudWatchLogsHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_cloudwatch_log_group",
			[]string{"region"},
			[]string{"ingestion_gb", "storage_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS CloudWatch Log Group.
// CloudWatch Logs pricing includes ingestion (first 5 GB/month free) and storage costs.
func (h *CloudWatchLogsHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1"
	}

	// Build lookup request for ingestion pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "logs",
		SKU:      "ingestion",
		Region:   region,
	}

	// Look up pricing.
	result, err := lookupEngine.Lookup(ctx, req)
	if err != nil {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("pricing lookup error: %v", err),
		}, nil
	}

	// CloudWatch Logs has a free tier (first 5 GB ingestion/month).
	// Actual cost calculation requires usage data via usage profile.
	details := fmt.Sprintf("CloudWatch Log Group - Region: %s. Note: First 5 GB ingestion/month is free. Provide a usage profile with --usage-profile or --usage-file to estimate ingestion and storage costs", region)

	if !result.Found {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    details,
		}, nil
	}

	// Return placeholder estimate (requires usage data).
	return &handlers.Estimate{
		Cost:       0, // Placeholder - requires usage data
		Confidence: handlers.ConfidenceUnknown,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *CloudWatchLogsHandler) extractRegion(resourceConfig map[string]interface{}) string {
	// Try region attribute first.
	if region, ok := getStringValue(resourceConfig, "region"); ok && region != "" {
		return normalizeRegion(region)
	}

	// Try provider config.
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if region, ok := getStringValue(provider, "region"); ok && region != "" {
			return normalizeRegion(region)
		}
	}

	return ""
}
