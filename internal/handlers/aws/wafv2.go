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

// WAFv2Handler handles cost estimation for AWS WAFv2 Web ACLs.
type WAFv2Handler struct {
	*handlers.BaseHandler
}

// NewWAFv2Handler creates a new WAFv2 handler.
func NewWAFv2Handler() *WAFv2Handler {
	return &WAFv2Handler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_wafv2_web_acl",
			[]string{"region", "scope"},
			[]string{"requests"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS WAFv2 Web ACL.
// CloudFront scope: $1.00 per million requests.
// Regional scope: $1.00 per million requests + $5.00 per web ACL per month.
func (h *WAFv2Handler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1"
	}

	// Extract scope (CLOUDFRONT or REGIONAL).
	scope := h.extractScope(resourceConfig)
	if scope == "" {
		// Default to REGIONAL if not specified.
		scope = "REGIONAL"
	}

	// Build lookup request.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "wafv2",
		SKU:      fmt.Sprintf("web-acl-%s", strings.ToLower(scope)),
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

	var monthlyCost float64
	var confidence handlers.Confidence = handlers.ConfidenceEstimate
	var details string

	if strings.ToUpper(scope) == "CLOUDFRONT" {
		// CloudFront scope: $1.00 per million requests (no monthly fee).
		monthlyCost = 0
		details = fmt.Sprintf("WAFv2 Web ACL - CloudFront scope, Region: %s ($1.00 per million requests, no monthly fee)", region)
	} else {
		// Regional scope: $5.00 per web ACL per month + $1.00 per million requests.
		if result.Found {
			monthlyCost = result.Price.Amount
			confidence = handlers.ConfidenceExact
			if result.Source == lookup.SourceUnknown {
				confidence = handlers.ConfidenceUnknown
			}
		} else {
			// Default pricing: $5.00 per web ACL per month.
			monthlyCost = 5.00
		}
		details = fmt.Sprintf("WAFv2 Web ACL - Regional scope, Region: %s ($5.00 per web ACL/month + $1.00 per million requests)", region)
	}

	// Actual request costs require usage data via usage profile.
	details += ". Provide a usage profile with --usage-profile or --usage-file to estimate request costs"

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *WAFv2Handler) extractRegion(resourceConfig map[string]interface{}) string {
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

// extractScope extracts the scope from the resource configuration.
func (h *WAFv2Handler) extractScope(resourceConfig map[string]interface{}) string {
	// Try scope attribute.
	if scope, ok := getStringValue(resourceConfig, "scope"); ok && scope != "" {
		return strings.ToUpper(scope)
	}

	return ""
}
