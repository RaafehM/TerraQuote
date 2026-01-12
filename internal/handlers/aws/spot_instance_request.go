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

// SpotInstanceRequestHandler handles cost estimation for AWS Spot Instance requests.
type SpotInstanceRequestHandler struct {
	*handlers.BaseHandler
}

// NewSpotInstanceRequestHandler creates a new Spot Instance request handler.
func NewSpotInstanceRequestHandler() *SpotInstanceRequestHandler {
	return &SpotInstanceRequestHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_spot_instance_request",
			[]string{"instance_type", "region", "availability_zone"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS Spot Instance request.
// It extracts the instance type, region, and spot price (if provided).
// If spot price is not provided, it uses on-demand pricing as an estimate.
func (h *SpotInstanceRequestHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract instance type.
	instanceType, ok := getStringValue(resourceConfig, "instance_type")
	if !ok || instanceType == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: instance_type",
		}, nil
	}

	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1"
	}

	// Extract spot price if provided.
	var spotPrice float64
	var hasSpotPrice bool
	if spotPriceStr, ok := getStringValue(resourceConfig, "spot_price"); ok && spotPriceStr != "" {
		// Try to parse as float.
		if price, err := parseFloat(spotPriceStr); err == nil {
			spotPrice = price
			hasSpotPrice = true
		}
	}

	// Build lookup request for on-demand pricing (used as fallback or estimate).
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "ec2",
		SKU:      instanceType,
		Region:   region,
	}

	// Look up on-demand pricing.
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
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("pricing not found for instance type %s in region %s", instanceType, region),
		}, nil
	}

	// Use spot price if provided, otherwise use on-demand as estimate.
	var hourlyPrice float64
	var confidence handlers.Confidence
	var details string

	if hasSpotPrice {
		hourlyPrice = spotPrice
		confidence = handlers.ConfidenceEstimate
		details = fmt.Sprintf("Spot Instance: %s, Region: %s, Spot Price: $%.4f/hour (user-specified)", instanceType, region, spotPrice)
	} else {
		// Use on-demand pricing as an estimate (spot prices are typically 50-90% of on-demand).
		hourlyPrice = result.Price.Amount
		confidence = handlers.ConfidenceEstimate
		details = fmt.Sprintf("Spot Instance: %s, Region: %s, Estimated Spot Price: $%.4f/hour (using on-demand pricing as estimate; actual spot prices vary)", instanceType, region, hourlyPrice)
	}

	// Calculate monthly cost.
	monthlyCost := h.calculateMonthlyCost(hourlyPrice, result.Price.Unit)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *SpotInstanceRequestHandler) extractRegion(resourceConfig map[string]interface{}) string {
	if region, ok := getStringValue(resourceConfig, "region"); ok && region != "" {
		return normalizeRegion(region)
	}

	if availabilityZone, ok := getStringValue(resourceConfig, "availability_zone"); ok && availabilityZone != "" {
		az := strings.TrimSpace(availabilityZone)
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

	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if region, ok := getStringValue(provider, "region"); ok && region != "" {
			return normalizeRegion(region)
		}
	}

	return ""
}

// calculateMonthlyCost calculates the monthly cost based on hourly pricing.
func (h *SpotInstanceRequestHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	unit = strings.ToLower(unit)

	if strings.Contains(unit, "hr") || strings.Contains(unit, "hour") {
		return amount * 730
	}

	if strings.Contains(unit, "mo") || strings.Contains(unit, "month") {
		return amount
	}

	return amount * 730
}

// parseFloat parses a string to a float64.
func parseFloat(s string) (float64, error) {
	// Remove any currency symbols or whitespace.
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "$")
	s = strings.TrimSpace(s)

	// Use standard parsing.
	var result float64
	_, err := fmt.Sscanf(s, "%f", &result)
	return result, err
}
