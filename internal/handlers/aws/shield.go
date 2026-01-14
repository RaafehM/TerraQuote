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

// ShieldHandler handles cost estimation for AWS Shield protection.
type ShieldHandler struct {
	*handlers.BaseHandler
}

// NewShieldHandler creates a new Shield handler.
func NewShieldHandler() *ShieldHandler {
	return &ShieldHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_shield_protection",
			[]string{"region"},
		),
	}
}

// EstimateCost estimates the monthly cost for AWS Shield protection.
// Shield Standard is free; Shield Advanced costs $3,000/month + data transfer costs.
func (h *ShieldHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1"
	}

	// Determine protection type (Standard or Advanced).
	protectionType := h.extractProtectionType(resourceConfig)
	if protectionType == "" {
		// Default to Standard if not specified.
		protectionType = "STANDARD"
	}

	var monthlyCost float64
	var confidence handlers.Confidence = handlers.ConfidenceExact
	var details string

	if strings.ToUpper(protectionType) == "ADVANCED" {
		// Build lookup request for Shield Advanced pricing.
		req := lookup.Request{
			Provider: pricing.ProviderAWS,
			Service:  "shield",
			SKU:      "advanced",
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

		if result.Found {
			monthlyCost = result.Price.Amount
			confidence = handlers.ConfidenceExact
			if result.Source == lookup.SourceUnknown {
				confidence = handlers.ConfidenceUnknown
			}
			details = fmt.Sprintf("Shield Advanced - Region: %s ($3,000/month + data transfer costs)", region)
		} else {
			// Default pricing: $3,000 per month.
			monthlyCost = 3000.00
			confidence = handlers.ConfidenceEstimate
			details = fmt.Sprintf("Shield Advanced - Region: %s (estimated $3,000/month + data transfer costs)", region)
		}
	} else {
		// Shield Standard is free.
		monthlyCost = 0
		confidence = handlers.ConfidenceExact
		details = fmt.Sprintf("Shield Standard - Region: %s (free)", region)
	}

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     lookup.SourceUnknown,
		Details:    details,
	}, nil
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *ShieldHandler) extractRegion(resourceConfig map[string]interface{}) string {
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

// extractProtectionType extracts the protection type from the resource configuration.
func (h *ShieldHandler) extractProtectionType(resourceConfig map[string]interface{}) string {
	// Try protection_type attribute.
	if protectionType, ok := getStringValue(resourceConfig, "protection_type"); ok && protectionType != "" {
		return strings.ToUpper(protectionType)
	}

	// Try name attribute (might indicate Advanced).
	if name, ok := getStringValue(resourceConfig, "name"); ok && name != "" {
		if strings.Contains(strings.ToLower(name), "advanced") {
			return "ADVANCED"
		}
	}

	return ""
}
