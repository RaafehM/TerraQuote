// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// PollyHandler handles cost estimation for AWS Polly voices.
type PollyHandler struct {
	*handlers.BaseHandler
}

// NewPollyHandler creates a new Polly handler.
func NewPollyHandler() *PollyHandler {
	return &PollyHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_polly_voice",
			[]string{"region"},
			[]string{"characters"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS Polly voice.
// Polly pricing is per character synthesized.
func (h *PollyHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1"
	}

	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "polly",
		SKU:      "character",
		Region:   region,
	}

	result, err := lookupEngine.Lookup(ctx, req)
	if err != nil {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("pricing lookup error: %v", err),
		}, nil
	}

	details := fmt.Sprintf("Polly Voice - Region: %s. Provide a usage profile with --usage-profile or --usage-file to estimate character synthesis costs", region)

	if !result.Found {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    details,
		}, nil
	}

	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceUnknown,
		Source:     result.Source,
		Details:    details,
	}, nil
}

func (h *PollyHandler) extractRegion(resourceConfig map[string]interface{}) string {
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
