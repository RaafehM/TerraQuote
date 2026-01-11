// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"
	"strings"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// CloudFrontHandler handles cost estimation for AWS CloudFront distributions.
// Note: This handler estimates base distribution costs only. Data transfer costs
// will be handled in US-1.4 (Usage-Based Cost Modeling).
type CloudFrontHandler struct {
	*handlers.BaseHandler
}

// NewCloudFrontHandler creates a new CloudFront handler.
func NewCloudFrontHandler() *CloudFrontHandler {
	return &CloudFrontHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_cloudfront_distribution",
			[]string{"region"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS CloudFront distribution.
// It extracts the distribution configuration and region from the resource configuration.
// This provides a base cost estimate; actual costs depend heavily on data transfer.
func (h *CloudFrontHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region (CloudFront is global, but pricing may vary by origin region).
	region := h.extractRegion(resourceConfig)
	if region == "" {
		// Default to us-east-1 if region cannot be determined.
		region = "us-east-1"
	}

	// Build lookup request.
	// AWS CloudFront pricing uses service="cloudfront", SKU="distribution", Region=region.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "cloudfront",
		SKU:      "distribution",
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
		// CloudFront distributions themselves have no base cost.
		// All costs are usage-based (data transfer, requests).
		// Return an estimate indicating this limitation.
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceEstimate,
			Source:     lookup.SourceUnknown,
			Details:    "CloudFront distributions have no base cost; all costs are usage-based (data transfer, requests)",
		}, nil
	}

	// Calculate monthly cost based on unit.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("CloudFront Distribution, Region: %s (base cost only; data transfer costs not included)", region)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *CloudFrontHandler) extractRegion(resourceConfig map[string]interface{}) string {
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

// calculateMonthlyCost calculates the monthly cost for CloudFront.
// CloudFront pricing is typically per month or per request.
func (h *CloudFrontHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	unit = strings.ToLower(unit)

	// Handle monthly pricing.
	if strings.Contains(unit, "mo") || strings.Contains(unit, "month") {
		return amount
	}

	// Handle hourly pricing.
	if strings.Contains(unit, "hr") || strings.Contains(unit, "hour") {
		return amount * 730
	}

	// Default: assume monthly.
	return amount
}
