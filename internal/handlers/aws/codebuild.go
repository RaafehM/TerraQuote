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

// CodeBuildHandler handles cost estimation for AWS CodeBuild projects.
type CodeBuildHandler struct {
	*handlers.BaseHandler
}

// NewCodeBuildHandler creates a new CodeBuild handler.
func NewCodeBuildHandler() *CodeBuildHandler {
	return &CodeBuildHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_codebuild_project",
			[]string{"region", "compute_type"},
			[]string{"build_minutes"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS CodeBuild project.
// CodeBuild pricing is per build minute, based on compute type.
func (h *CodeBuildHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract compute type.
	computeType, ok := h.extractComputeType(resourceConfig)
	if !ok || computeType == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: environment.compute_type",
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
		Service:  "codebuild",
		SKU:      computeType,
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

	// Actual cost calculation requires usage data (build minutes) via usage profile.
	details := fmt.Sprintf("CodeBuild Project - Compute Type: %s, Region: %s. Provide a usage profile with --usage-profile or --usage-file to estimate build costs", computeType, region)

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

// extractComputeType extracts the compute type from the resource configuration.
func (h *CodeBuildHandler) extractComputeType(resourceConfig map[string]interface{}) (string, bool) {
	if environment, ok := resourceConfig["environment"].(map[string]interface{}); ok {
		if computeType, ok := getStringValue(environment, "compute_type"); ok && computeType != "" {
			return strings.ToUpper(computeType), true
		}
	}
	if computeType, ok := getStringValue(resourceConfig, "compute_type"); ok && computeType != "" {
		return strings.ToUpper(computeType), true
	}
	return "", false
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *CodeBuildHandler) extractRegion(resourceConfig map[string]interface{}) string {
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
