// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// WorkSpacesHandler handles cost estimation for AWS WorkSpaces workspaces.
type WorkSpacesHandler struct {
	*handlers.BaseHandler
}

// NewWorkSpacesHandler creates a new WorkSpaces handler.
func NewWorkSpacesHandler() *WorkSpacesHandler {
	return &WorkSpacesHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_workspaces_workspace",
			[]string{"bundle_id", "region"},
			[]string{"user_hours"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS WorkSpaces workspace.
// WorkSpaces pricing is per workspace per hour, based on bundle ID.
func (h *WorkSpacesHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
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
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "workspaces",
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

	// Actual cost calculation requires usage data (user hours) via usage profile.
	details := fmt.Sprintf("WorkSpaces Workspace - Bundle ID: %s, Region: %s. Provide a usage profile with --usage-profile or --usage-file to estimate workspace costs", bundleID, region)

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
func (h *WorkSpacesHandler) extractRegion(resourceConfig map[string]interface{}) string {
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
