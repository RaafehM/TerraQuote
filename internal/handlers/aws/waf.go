// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// WAFHandler handles cost estimation for AWS WAF (Web Application Firewall) Classic Web ACLs.
type WAFHandler struct {
	*handlers.BaseHandler
}

// NewWAFHandler creates a new WAF handler.
func NewWAFHandler() *WAFHandler {
	return &WAFHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_waf_web_acl",
			[]string{"region"},
			[]string{"requests"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS WAF Classic Web ACL.
// WAF Classic charges per web ACL per month + per million requests.
func (h *WAFHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1"
	}

	// Build lookup request.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "waf",
		SKU:      "web-acl",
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

	// Actual cost calculation requires usage data via usage profile.
	details := fmt.Sprintf("WAF Classic Web ACL - Region: %s. Provide a usage profile with --usage-profile or --usage-file to estimate request costs", region)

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
func (h *WAFHandler) extractRegion(resourceConfig map[string]interface{}) string {
	// Try region attribute first.
	if region, ok := getStringValue(resourceConfig, "region"); ok && region != "" {
		return normalizeRegion(region)
	}

	// Try provider config.
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if region, ok := getStringValue(provider, "region"); ok && region != "" {
			return normalizeRegion(region)
		}
	}

	return ""
}
