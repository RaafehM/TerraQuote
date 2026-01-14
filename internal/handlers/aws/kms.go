// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// KMSHandler handles cost estimation for AWS KMS keys.
type KMSHandler struct {
	*handlers.BaseHandler
}

// NewKMSHandler creates a new KMS handler.
func NewKMSHandler() *KMSHandler {
	return &KMSHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_kms_key",
			[]string{"region", "key_usage"},
			[]string{"api_calls"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS KMS key.
// Customer-managed keys cost $1.00 per key per month; AWS-managed keys are free.
func (h *KMSHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1"
	}

	// Determine if this is a customer-managed key or AWS-managed key.
	isCustomerManaged := h.isCustomerManagedKey(resourceConfig)

	var monthlyCost float64
	var confidence handlers.Confidence = handlers.ConfidenceExact
	var details string

	if isCustomerManaged {
		// Build lookup request for customer-managed key pricing.
		req := lookup.Request{
			Provider: pricing.ProviderAWS,
			Service:  "kms",
			SKU:      "customer-managed-key",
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
			details = fmt.Sprintf("KMS Key - Customer-managed, Region: %s ($1.00 per key/month + API call costs)", region)
		} else {
			// Default pricing: $1.00 per key per month.
			monthlyCost = 1.00
			confidence = handlers.ConfidenceEstimate
			details = fmt.Sprintf("KMS Key - Customer-managed, Region: %s (estimated $1.00 per key/month + API call costs)", region)
		}
	} else {
		// AWS-managed keys are free.
		monthlyCost = 0
		confidence = handlers.ConfidenceExact
		details = fmt.Sprintf("KMS Key - AWS-managed, Region: %s (free)", region)
	}

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     lookup.SourceUnknown,
		Details:    details,
	}, nil
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *KMSHandler) extractRegion(resourceConfig map[string]interface{}) string {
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

// isCustomerManagedKey determines if the key is customer-managed or AWS-managed.
// AWS-managed keys typically have specific prefixes or are created automatically by AWS services.
func (h *KMSHandler) isCustomerManagedKey(resourceConfig map[string]interface{}) bool {
	// Check if key_id is specified (customer-managed keys have explicit IDs).
	if keyID, ok := getStringValue(resourceConfig, "key_id"); ok && keyID != "" {
		// If key_id doesn't start with "arn:aws:kms" or is not an alias, it's likely customer-managed.
		// For simplicity, if key_id is provided, assume customer-managed.
		return true
	}

	// Check if customer_master_key_spec is specified.
	if keySpec, ok := getStringValue(resourceConfig, "customer_master_key_spec"); ok && keySpec != "" {
		// If customer_master_key_spec is specified, it's a customer-managed key.
		return true
	}

	// If no explicit customer-managed indicators, check if it's an alias.
	// Aliases can point to either customer-managed or AWS-managed keys.
	// For estimation purposes, if no explicit indication, assume customer-managed.
	return true
}
