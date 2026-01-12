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

// NATGatewayHandler handles cost estimation for AWS NAT Gateway.
// NAT Gateway has fixed hourly costs plus data transfer costs.
type NATGatewayHandler struct {
	*handlers.BaseHandler
}

// NewNATGatewayHandler creates a new NAT Gateway handler.
func NewNATGatewayHandler() *NATGatewayHandler {
	return &NATGatewayHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_nat_gateway",
			[]string{"region"},
			[]string{"data_processed_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS NAT Gateway.
// It extracts the region from the resource configuration and looks up pricing.
// Data transfer costs are handled via usage-based cost modeling.
func (h *NATGatewayHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		// Default to us-east-1 if region cannot be determined.
		region = "us-east-1"
	}

	// Build lookup request.
	// AWS NAT Gateway pricing uses service="natgateway", SKU="nat-gateway", Region=region.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "natgateway",
		SKU:      "nat-gateway",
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
		// Provide a base estimate using standard NAT Gateway pricing.
		// NAT Gateway costs approximately $0.045 per hour = ~$32.85 per month.
		baseCost := 32.85

		return &handlers.Estimate{
			Cost:       baseCost,
			Confidence: handlers.ConfidenceEstimate,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("estimated base cost for NAT Gateway in %s (actual cost includes data transfer)", region),
		}, nil
	}

	// Calculate monthly cost based on unit.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("NAT Gateway, Region: %s (data transfer costs not included)", region)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *NATGatewayHandler) extractRegion(resourceConfig map[string]interface{}) string {
	// Try region attribute first.
	if region, ok := getStringValue(resourceConfig, "region"); ok && region != "" {
		return normalizeRegion(region)
	}

	// Try subnet (extract region from subnet).
	if subnetID, ok := getStringValue(resourceConfig, "subnet_id"); ok && subnetID != "" {
		// Subnet IDs don't directly contain region, but we can try availability zone.
		if az, ok := getStringValue(resourceConfig, "availability_zone"); ok && az != "" {
			az = strings.TrimSpace(az)
			lastDash := strings.LastIndex(az, "-")
			if lastDash > 0 {
				for i := lastDash + 1; i < len(az); i++ {
					if az[i] < '0' || az[i] > '9' {
						return az[:i]
					}
				}
				return az
			}
			parts := strings.Split(az, "-")
			if len(parts) >= 3 {
				return strings.Join(parts[:3], "-")
			}
		}
	}

	// Try provider config.
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if region, ok := getStringValue(provider, "region"); ok && region != "" {
			return normalizeRegion(region)
		}
	}

	return ""
}

// calculateMonthlyCost calculates the monthly cost based on the hourly price and unit.
func (h *NATGatewayHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	unit = strings.ToLower(unit)

	// Handle hourly pricing (most common for NAT Gateway).
	if strings.Contains(unit, "hr") || strings.Contains(unit, "hour") {
		return amount * 730
	}

	// Handle monthly pricing.
	if strings.Contains(unit, "mo") || strings.Contains(unit, "month") {
		return amount
	}

	// Default: assume hourly.
	return amount * 730
}
