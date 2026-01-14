// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// CodeCommitHandler handles cost estimation for AWS CodeCommit repositories.
type CodeCommitHandler struct {
	*handlers.BaseHandler
}

// NewCodeCommitHandler creates a new CodeCommit handler.
func NewCodeCommitHandler() *CodeCommitHandler {
	return &CodeCommitHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_codecommit_repository",
			[]string{"region"},
			[]string{"users", "storage_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS CodeCommit repository.
// CodeCommit pricing is per user per month + storage costs.
func (h *CodeCommitHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1"
	}

	// Build lookup request.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "codecommit",
		SKU:      "user",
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

	// Actual cost calculation requires usage data (users, storage) via usage profile.
	details := fmt.Sprintf("CodeCommit Repository - Region: %s. Provide a usage profile with --usage-profile or --usage-file to estimate user and storage costs", region)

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
func (h *CodeCommitHandler) extractRegion(resourceConfig map[string]interface{}) string {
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
