// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// AthenaHandler handles cost estimation for AWS Athena databases.
// Athena charges per TB of data scanned. First 10 TB scanned/month are free.
type AthenaHandler struct {
	*handlers.BaseHandler
}

// NewAthenaHandler creates a new Athena database handler.
func NewAthenaHandler() *AthenaHandler {
	return &AthenaHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_athena_database",
			[]string{"region"},
			[]string{"data_scanned_tb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS Athena database.
// It extracts region from the resource configuration.
// Note: Actual costs depend on data_scanned_tb from usage profile.
func (h *AthenaHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		// Default to us-east-1 if region cannot be determined.
		region = "us-east-1"
	}

	// Build lookup request for Athena pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "athena",
		SKU:      "query",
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

	if !result.Found {
		// Provide a base estimate using standard Athena pricing.
		// Athena: $5.00 per TB scanned (first 10 TB/month free)
		// Note: Actual cost depends on data_scanned_tb from usage profile.
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceEstimate,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("Athena Database - Region: %s. Provide a usage profile with data_scanned_tb to estimate costs. First 10 TB scanned/month are free, then $5.00 per TB", region),
		}, nil
	}

	// Athena pricing is per TB scanned, but we don't have scan amount from config.
	// Return an estimate indicating usage data is needed.
	// First 10 TB scanned/month are free, then $5.00 per TB.
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceEstimate,
		Source:     result.Source,
		Details:    fmt.Sprintf("Athena Database - Region: %s. Provide a usage profile with data_scanned_tb to estimate costs. First 10 TB scanned/month are free, then $5.00 per TB", region),
	}, nil
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *AthenaHandler) extractRegion(resourceConfig map[string]interface{}) string {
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
