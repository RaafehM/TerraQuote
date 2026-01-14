// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// AppSyncHandler handles cost estimation for AWS AppSync GraphQL APIs.
type AppSyncHandler struct {
	*handlers.BaseHandler
}

// NewAppSyncHandler creates a new AppSync handler.
func NewAppSyncHandler() *AppSyncHandler {
	return &AppSyncHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_appsync_graphql_api",
			[]string{"region"},
			[]string{"requests"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS AppSync GraphQL API.
// AppSync pricing is request-based with a free tier (first 250,000 requests/month).
func (h *AppSyncHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1"
	}

	// Build lookup request.
	// AWS AppSync pricing uses service="appsync", SKU="request", Region=region.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "appsync",
		SKU:      "request",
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

	// AppSync has a free tier (first 250,000 requests/month).
	// Actual cost calculation requires usage data via usage profile.
	details := fmt.Sprintf("AppSync GraphQL API - Region: %s. Note: First 250,000 requests/month are free. Provide a usage profile with --usage-profile or --usage-file to estimate request costs", region)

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
func (h *AppSyncHandler) extractRegion(resourceConfig map[string]interface{}) string {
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
