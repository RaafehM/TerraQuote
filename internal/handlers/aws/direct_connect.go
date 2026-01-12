// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// DirectConnectHandler handles cost estimation for AWS Direct Connect.
// Direct Connect has fixed port costs plus data transfer costs.
type DirectConnectHandler struct {
	*handlers.BaseHandler
}

// NewDirectConnectHandler creates a new Direct Connect handler.
func NewDirectConnectHandler() *DirectConnectHandler {
	return &DirectConnectHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_dx_connection",
			[]string{"port_speed", "region"},
			[]string{"data_transfer_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS Direct Connect connection.
// It extracts the port speed and region from the resource configuration.
func (h *DirectConnectHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract bandwidth/port speed.
	bandwidth := h.extractBandwidth(resourceConfig)

	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1"
	}

	// Build lookup request.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "directconnect",
		SKU:      bandwidth,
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
		// Provide a base estimate using standard Direct Connect pricing.
		// Direct Connect costs vary by port speed:
		// 1Gbps: ~$300/month, 10Gbps: ~$3000/month
		baseCost := h.estimateBaseCost(bandwidth)

		return &handlers.Estimate{
			Cost:       baseCost,
			Confidence: handlers.ConfidenceEstimate,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("estimated base cost for Direct Connect (%s) in %s (actual cost includes data transfer)", bandwidth, region),
		}, nil
	}

	// Calculate monthly cost based on unit.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("Direct Connect (%s), Region: %s (data transfer costs not included)", bandwidth, region)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractBandwidth extracts the port speed/bandwidth from the resource configuration.
func (h *DirectConnectHandler) extractBandwidth(resourceConfig map[string]interface{}) string {
	// Try bandwidth first.
	if bandwidth, ok := getStringValue(resourceConfig, "bandwidth"); ok && bandwidth != "" {
		return bandwidth
	}

	// Try port_speed.
	if portSpeed, ok := getStringValue(resourceConfig, "port_speed"); ok && portSpeed != "" {
		return portSpeed
	}

	// Try speed attribute.
	if speed, ok := getStringValue(resourceConfig, "speed"); ok && speed != "" {
		return speed
	}

	// Default to 1Gbps.
	return "1Gbps"
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *DirectConnectHandler) extractRegion(resourceConfig map[string]interface{}) string {
	if region, ok := getStringValue(resourceConfig, "region"); ok && region != "" {
		return normalizeRegion(region)
	}

	if location, ok := getStringValue(resourceConfig, "location"); ok && location != "" {
		// Location might contain region info, but it's usually a location code.
		// We'll try to extract region if possible.
		return normalizeRegion(location)
	}

	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if region, ok := getStringValue(provider, "region"); ok && region != "" {
			return normalizeRegion(region)
		}
	}

	return ""
}

// estimateBaseCost estimates the base cost based on bandwidth.
func (h *DirectConnectHandler) estimateBaseCost(bandwidth string) float64 {
	// Parse bandwidth string to extract numeric value.
	bandwidth = strings.ToLower(strings.TrimSpace(bandwidth))

	// Extract numeric value.
	var gbps float64 = 1 // Default to 1Gbps
	if strings.Contains(bandwidth, "10") || strings.Contains(bandwidth, "ten") {
		gbps = 10
	} else if strings.Contains(bandwidth, "100") {
		gbps = 100
	} else {
		// Try to extract number from string.
		for _, part := range strings.Fields(bandwidth) {
			if val, err := strconv.ParseFloat(part, 64); err == nil {
				gbps = val
				break
			}
		}
	}

	// Base pricing: ~$300/month per Gbps (simplified).
	return gbps * 300
}

// calculateMonthlyCost calculates the monthly cost based on the hourly price and unit.
func (h *DirectConnectHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	unit = strings.ToLower(unit)

	if strings.Contains(unit, "hr") || strings.Contains(unit, "hour") {
		return amount * 730
	}

	if strings.Contains(unit, "mo") || strings.Contains(unit, "month") {
		return amount
	}

	return amount * 730
}
