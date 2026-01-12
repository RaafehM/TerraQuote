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

// VPNHandler handles cost estimation for AWS VPN Connection.
// VPN has fixed hourly costs plus data transfer costs.
type VPNHandler struct {
	*handlers.BaseHandler
}

// NewVPNHandler creates a new VPN handler.
func NewVPNHandler() *VPNHandler {
	return &VPNHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_vpn_connection",
			[]string{"vpn_type", "region"},
			[]string{"data_transfer_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS VPN Connection.
// It extracts the VPN type and region from the resource configuration.
func (h *VPNHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract VPN type.
	vpnType := h.extractVPNType(resourceConfig)

	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1"
	}

	// Build lookup request.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "vpn",
		SKU:      vpnType,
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
		// Provide a base estimate using standard VPN pricing.
		// VPN connections cost approximately $0.05 per hour = ~$36.50 per month.
		baseCost := 36.50

		return &handlers.Estimate{
			Cost:       baseCost,
			Confidence: handlers.ConfidenceEstimate,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("estimated base cost for VPN connection (type: %s) in %s (actual cost includes data transfer)", vpnType, region),
		}, nil
	}

	// Calculate monthly cost based on unit.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("VPN Connection (type: %s), Region: %s (data transfer costs not included)", vpnType, region)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractVPNType extracts the VPN type from the resource configuration.
func (h *VPNHandler) extractVPNType(resourceConfig map[string]interface{}) string {
	// Try type attribute first.
	if vpnType, ok := getStringValue(resourceConfig, "type"); ok && vpnType != "" {
		return vpnType
	}

	// Try vpn_type attribute.
	if vpnType, ok := getStringValue(resourceConfig, "vpn_type"); ok && vpnType != "" {
		return vpnType
	}

	// Default to ipsec.1 (most common).
	return "ipsec.1"
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *VPNHandler) extractRegion(resourceConfig map[string]interface{}) string {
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
func (h *VPNHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	unit = strings.ToLower(unit)

	if strings.Contains(unit, "hr") || strings.Contains(unit, "hour") {
		return amount * 730
	}

	if strings.Contains(unit, "mo") || strings.Contains(unit, "month") {
		return amount
	}

	return amount * 730
}
