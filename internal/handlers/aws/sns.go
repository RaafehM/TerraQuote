// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// SNSHandler handles cost estimation for AWS SNS topics.
// SNS charges per message published. The first 1M requests/month are free.
type SNSHandler struct {
	*handlers.BaseHandler
}

// NewSNSHandler creates a new SNS handler.
func NewSNSHandler() *SNSHandler {
	return &SNSHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_sns_topic",
			[]string{"region"},
			[]string{"messages"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS SNS topic.
// It extracts the region from the resource configuration.
// Note: Actual costs depend on messages from usage profile.
// First 1M requests/month are free.
func (h *SNSHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		// Default to us-east-1 if region cannot be determined.
		region = "us-east-1"
	}

	// Build lookup request for SNS pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "sns",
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

	details := fmt.Sprintf("SNS Topic - Region: %s. First 1M requests/month are free. Provide a usage profile with messages to estimate costs", region)

	if !result.Found {
		return &handlers.Estimate{
			Cost:       0, // Placeholder - requires usage data
			Confidence: handlers.ConfidenceEstimate,
			Source:     lookup.SourceUnknown,
			Details:    details,
		}, nil
	}

	return &handlers.Estimate{
		Cost:       0, // Placeholder - requires usage data
		Confidence: handlers.ConfidenceEstimate,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *SNSHandler) extractRegion(resourceConfig map[string]interface{}) string {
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
