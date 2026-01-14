// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// AppStreamHandler handles cost estimation for AWS AppStream fleets.
type AppStreamHandler struct {
	*handlers.BaseHandler
}

// NewAppStreamHandler creates a new AppStream handler.
func NewAppStreamHandler() *AppStreamHandler {
	return &AppStreamHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_appstream_fleet",
			[]string{"instance_type", "region"},
			[]string{"instance_hours"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS AppStream fleet.
// AppStream pricing is per instance per hour, based on instance type.
func (h *AppStreamHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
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

	// Build lookup request.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "appstream",
		SKU:      instanceType,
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

	// Actual cost calculation requires usage data (instance hours) via usage profile.
	details := fmt.Sprintf("AppStream Fleet - Instance Type: %s, Region: %s. Provide a usage profile with --usage-profile or --usage-file to estimate instance costs", instanceType, region)

	if !result.Found {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    details,
		}, nil
	}

	// Return placeholder estimate (requires usage data).
	return &handlers.Estimate{
		Cost:       0, // Placeholder - requires usage data
		Confidence: handlers.ConfidenceUnknown,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *AppStreamHandler) extractRegion(resourceConfig map[string]interface{}) string {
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
