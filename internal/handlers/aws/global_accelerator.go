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

// GlobalAcceleratorHandler handles cost estimation for AWS Global Accelerator.
// Global Accelerator has fixed hourly costs plus data transfer costs.
type GlobalAcceleratorHandler struct {
	*handlers.BaseHandler
}

// NewGlobalAcceleratorHandler creates a new Global Accelerator handler.
func NewGlobalAcceleratorHandler() *GlobalAcceleratorHandler {
	return &GlobalAcceleratorHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_globalaccelerator_accelerator",
			[]string{"region"}, // Global Accelerator is global, but we track region for consistency
			[]string{"data_transfer_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS Global Accelerator.
// It extracts the region (though Global Accelerator is global) and looks up pricing.
// Data transfer costs are handled via usage-based cost modeling.
func (h *GlobalAcceleratorHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region (Global Accelerator is global, but we track for consistency).
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1"
	}

	// Build lookup request.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "globalaccelerator",
		SKU:      "accelerator",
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
		// Provide a base estimate using standard Global Accelerator pricing.
		// Global Accelerator costs approximately $0.025 per hour = ~$18.25 per month.
		baseCost := 18.25

		return &handlers.Estimate{
			Cost:       baseCost,
			Confidence: handlers.ConfidenceEstimate,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("estimated base cost for Global Accelerator (actual cost includes data transfer)"),
		}, nil
	}

	// Calculate monthly cost based on unit.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("Global Accelerator (data transfer costs not included)")

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *GlobalAcceleratorHandler) extractRegion(resourceConfig map[string]interface{}) string {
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

// calculateMonthlyCost calculates the monthly cost based on the hourly price and unit.
func (h *GlobalAcceleratorHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	unit = strings.ToLower(unit)

	if strings.Contains(unit, "hr") || strings.Contains(unit, "hour") {
		return amount * 730
	}

	if strings.Contains(unit, "mo") || strings.Contains(unit, "month") {
		return amount
	}

	return amount * 730
}
