// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// AmplifyHandler handles cost estimation for AWS Amplify apps.
type AmplifyHandler struct {
	*handlers.BaseHandler
}

// NewAmplifyHandler creates a new Amplify handler.
func NewAmplifyHandler() *AmplifyHandler {
	return &AmplifyHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_amplify_app",
			[]string{"region"},
			[]string{"build_minutes", "hosting_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS Amplify app.
// Amplify pricing includes build minutes and hosting costs.
func (h *AmplifyHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1"
	}

	// Build lookup request.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "amplify",
		SKU:      "build-minute",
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

	// Actual cost calculation requires usage data (build minutes, hosting GB) via usage profile.
	details := fmt.Sprintf("Amplify App - Region: %s. Provide a usage profile with --usage-profile or --usage-file to estimate build and hosting costs", region)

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
func (h *AmplifyHandler) extractRegion(resourceConfig map[string]interface{}) string {
	if region, ok := getStringValue(resourceConfig, "region"); ok && region != "" {
		return normalizeRegion(region)
	}
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if region, ok := getStringValue(provider, "region"); ok && region != "" {
			return normalizeRegion(region)
		}
	}
	return ""
}
