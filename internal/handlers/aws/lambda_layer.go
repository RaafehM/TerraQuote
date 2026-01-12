// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"
	"strconv"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// LambdaLayerHandler handles cost estimation for AWS Lambda layers.
// Lambda layers are charged based on storage size. The cost is calculated
// as layer_size_gb × price_per_gb_month.
type LambdaLayerHandler struct {
	*handlers.BaseHandler
}

// NewLambdaLayerHandler creates a new Lambda Layer handler.
func NewLambdaLayerHandler() *LambdaLayerHandler {
	return &LambdaLayerHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_lambda_layer_version",
			[]string{"region"},
			[]string{"storage_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS Lambda layer.
// It extracts the layer size and region from the resource configuration.
// Note: Layer size is typically not directly available in Terraform config,
// so this handler returns a placeholder estimate that requires usage data.
func (h *LambdaLayerHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		// Default to us-east-1 if region cannot be determined.
		region = "us-east-1"
	}

	// Try to extract layer size from various possible attributes.
	layerSizeGB, ok := h.extractLayerSize(resourceConfig)
	if !ok {
		// Layer size is typically not available in Terraform config.
		// Return an estimate indicating usage data is needed.
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceEstimate,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("Lambda Layer - Region: %s. Layer size not available in config. Provide a usage profile with storage_gb to estimate costs", region),
		}, nil
	}

	// Build lookup request for Lambda layer storage pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "lambda",
		SKU:      "layer-storage",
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
		// Provide a base estimate using standard Lambda layer pricing.
		// Lambda layers: $0.10 per GB per month
		baseCost := layerSizeGB * 0.10

		return &handlers.Estimate{
			Cost:       baseCost,
			Confidence: handlers.ConfidenceEstimate,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("estimated cost for %.2f GB layer storage in %s (using standard pricing: $0.10/GB/month)", layerSizeGB, region),
		}, nil
	}

	// Calculate monthly cost based on unit.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit, layerSizeGB)

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("Lambda Layer - Size: %.2f GB, Region: %s", layerSizeGB, region)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractLayerSize extracts the layer size in GB from the resource configuration.
// Layer size is typically not directly available, but we can try to estimate
// from compatible_runtimes or other attributes.
func (h *LambdaLayerHandler) extractLayerSize(resourceConfig map[string]interface{}) (float64, bool) {
	// Try "layer_size" or "size" attribute.
	if size, ok := getStringValue(resourceConfig, "layer_size"); ok {
		if sizeFloat, err := strconv.ParseFloat(size, 64); err == nil && sizeFloat > 0 {
			return sizeFloat, true
		}
	}

	if size, ok := getStringValue(resourceConfig, "size"); ok {
		if sizeFloat, err := strconv.ParseFloat(size, 64); err == nil && sizeFloat > 0 {
			return sizeFloat, true
		}
	}

	// Try numeric value directly.
	if size, ok := resourceConfig["layer_size"]; ok {
		switch v := size.(type) {
		case float64:
			if v > 0 {
				return v, true
			}
		case int:
			if v > 0 {
				return float64(v), true
			}
		case int64:
			if v > 0 {
				return float64(v), true
			}
		}
	}

	return 0, false
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *LambdaLayerHandler) extractRegion(resourceConfig map[string]interface{}) string {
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

// calculateMonthlyCost calculates the monthly cost for Lambda layer storage.
func (h *LambdaLayerHandler) calculateMonthlyCost(amount float64, unit string, layerSizeGB float64) float64 {
	// Handle per GB-month pricing (standard Lambda layer pricing).
	if unit == "GB-Mo" || unit == "GB-Month" || unit == "GB/Month" {
		return amount * layerSizeGB
	}

	// Default: assume per GB-month.
	return amount * layerSizeGB
}
