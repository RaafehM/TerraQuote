// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// CodePipelineHandler handles cost estimation for AWS CodePipeline pipelines.
type CodePipelineHandler struct {
	*handlers.BaseHandler
}

// NewCodePipelineHandler creates a new CodePipeline handler.
func NewCodePipelineHandler() *CodePipelineHandler {
	return &CodePipelineHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_codepipeline",
			[]string{"region"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS CodePipeline.
// CodePipeline charges per active pipeline per month (first active pipeline is free).
func (h *CodePipelineHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1"
	}

	// Build lookup request.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "codepipeline",
		SKU:      "pipeline",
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

	var monthlyCost float64
	var confidence handlers.Confidence = handlers.ConfidenceEstimate
	var details string

	if result.Found {
		monthlyCost = result.Price.Amount
		confidence = handlers.ConfidenceExact
		if result.Source == lookup.SourceUnknown {
			confidence = handlers.ConfidenceUnknown
		}
		details = fmt.Sprintf("CodePipeline - Region: %s ($1.00 per active pipeline/month, first pipeline is free)", region)
	} else {
		// Default pricing: $1.00 per active pipeline per month (first is free).
		monthlyCost = 1.00
		details = fmt.Sprintf("CodePipeline - Region: %s (estimated $1.00 per active pipeline/month, first pipeline is free)", region)
	}

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *CodePipelineHandler) extractRegion(resourceConfig map[string]interface{}) string {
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
