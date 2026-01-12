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

// LightsailHandler handles cost estimation for AWS Lightsail instances.
// Lightsail uses bundle-based pricing (e.g., "nano_2_0", "micro_2_0").
type LightsailHandler struct {
	*handlers.BaseHandler
}

// NewLightsailHandler creates a new Lightsail handler.
func NewLightsailHandler() *LightsailHandler {
	return &LightsailHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_lightsail_instance",
			[]string{"bundle_id", "region"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS Lightsail instance.
// It extracts the bundle ID and region, then looks up Lightsail pricing.
func (h *LightsailHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract bundle ID.
	bundleID, ok := getStringValue(resourceConfig, "bundle_id")
	if !ok || bundleID == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: bundle_id",
		}, nil
	}

	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1"
	}

	// Build lookup request.
	// Lightsail pricing uses service="lightsail", SKU=bundle_id.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "lightsail",
		SKU:      bundleID,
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
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("pricing not found for bundle %s in region %s", bundleID, region),
		}, nil
	}

	// Calculate monthly cost.
	// Lightsail pricing is typically monthly, but check unit to be sure.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	details := fmt.Sprintf("Lightsail Instance: Bundle: %s, Region: %s", bundleID, region)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *LightsailHandler) extractRegion(resourceConfig map[string]interface{}) string {
	if region, ok := getStringValue(resourceConfig, "region"); ok && region != "" {
		return normalizeRegion(region)
	}

	if availabilityZone, ok := getStringValue(resourceConfig, "availability_zone"); ok && availabilityZone != "" {
		// Extract region from availability zone (e.g., "us-east-1a" -> "us-east-1").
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

// calculateMonthlyCost calculates the monthly cost based on the unit.
func (h *LightsailHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	unit = strings.ToLower(unit)

	// Lightsail pricing is typically monthly.
	if strings.Contains(unit, "mo") || strings.Contains(unit, "month") {
		return amount
	}

	// Handle hourly pricing (unlikely for Lightsail, but handle it).
	if strings.Contains(unit, "hr") || strings.Contains(unit, "hour") {
		return amount * 730
	}

	// Default: assume monthly.
	return amount
}
