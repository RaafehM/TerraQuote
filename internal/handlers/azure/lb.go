// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"
	"fmt"
	"strings"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// LoadBalancerHandler handles cost estimation for Azure Load Balancers.
// Basic SKU is free, Standard SKU costs $0.025/hour + data processed.
type LoadBalancerHandler struct {
	*handlers.BaseHandler
}

// NewLoadBalancerHandler creates a new Load Balancer handler.
func NewLoadBalancerHandler() *LoadBalancerHandler {
	return &LoadBalancerHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"azurerm_lb",
			[]string{"sku", "location"},
			[]string{"data_processed_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure Load Balancer.
// Basic SKU is free, Standard SKU costs $0.025/hour + data processed.
func (h *LoadBalancerHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location.
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default location
	}

	// Extract SKU (Basic or Standard).
	sku := h.extractSKU(resourceConfig)

	// Basic SKU is free.
	if strings.EqualFold(sku, "Basic") {
		details := fmt.Sprintf("Load Balancer - SKU: Basic, Location: %s. Basic SKU is free", location)
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceExact,
			Source:     lookup.SourceBundled,
			Details:    details,
		}, nil
	}

	// Standard SKU pricing: $0.025/hour
	// Build lookup request for Load Balancer pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "load-balancer",
		SKU:      "Standard",
		Region:   location,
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
		// Fallback to known pricing: $0.025/hour for Standard SKU
		hourlyRate := 0.025
		monthlyCost := calculateMonthlyCost(hourlyRate, "1 Hour")

		details := fmt.Sprintf("Load Balancer - SKU: Standard, Location: %s. Using fallback pricing: $0.025/hour. Data processed costs require usage-based modeling (data_processed_gb). Provide a usage profile with --usage-profile or --usage-file", location)
		return &handlers.Estimate{
			Cost:       monthlyCost,
			Confidence: handlers.ConfidenceEstimate,
			Source:     lookup.SourceBundled,
			Details:    details,
		}, nil
	}

	// Calculate monthly cost.
	monthlyCost := calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	details := fmt.Sprintf("Load Balancer - SKU: Standard, Location: %s. Base cost only - data processed costs require usage-based modeling (data_processed_gb). Provide a usage profile with --usage-profile or --usage-file", location)

	confidence := handlers.ConfidenceEstimate
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractLocation extracts the Azure location (region) from the resource configuration.
func (h *LoadBalancerHandler) extractLocation(resourceConfig map[string]interface{}) string {
	if location, ok := getStringValue(resourceConfig, "location"); ok && location != "" {
		return normalizeLocation(location)
	}
	return ""
}

// extractSKU extracts the SKU from the resource configuration.
// Defaults to "Basic" if not specified.
func (h *LoadBalancerHandler) extractSKU(resourceConfig map[string]interface{}) string {
	if sku, ok := getStringValue(resourceConfig, "sku"); ok && sku != "" {
		sku = cases.Title(language.English).String(strings.ToLower(sku))
		if sku == "Standard" || sku == "Basic" {
			return sku
		}
	}

	// Default to Basic.
	return "Basic"
}
