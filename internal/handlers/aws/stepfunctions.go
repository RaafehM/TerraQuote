// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// StepFunctionsHandler handles cost estimation for AWS Step Functions state machines.
// Step Functions charges per state transition. The first 4,000 transitions/month are free.
type StepFunctionsHandler struct {
	*handlers.BaseHandler
}

// NewStepFunctionsHandler creates a new Step Functions handler.
func NewStepFunctionsHandler() *StepFunctionsHandler {
	return &StepFunctionsHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_sfn_state_machine",
			[]string{"region"},
			[]string{"state_transitions"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS Step Functions state machine.
// It extracts the region from the resource configuration.
// Note: Actual costs depend on state_transitions from usage profile.
// First 4,000 transitions/month are free.
func (h *StepFunctionsHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		// Default to us-east-1 if region cannot be determined.
		region = "us-east-1"
	}

	// Build lookup request for Step Functions pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "stepfunctions",
		SKU:      "state-transition",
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
		// Provide a base estimate using standard Step Functions pricing.
		// Step Functions: $0.025 per 1,000 state transitions after free tier
		// First 4,000 transitions/month are free
		details := fmt.Sprintf("Step Functions State Machine - Region: %s. Note: First 4,000 transitions/month are free. Provide a usage profile with state_transitions to estimate costs", region)

		return &handlers.Estimate{
			Cost:       0, // Placeholder - requires usage data
			Confidence: handlers.ConfidenceEstimate,
			Source:     lookup.SourceUnknown,
			Details:    details,
		}, nil
	}

	// Note: Actual cost requires state_transitions from usage profile.
	details := fmt.Sprintf("Step Functions State Machine - Region: %s. First 4,000 transitions/month are free. Provide a usage profile with state_transitions to estimate costs", region)

	return &handlers.Estimate{
		Cost:       0, // Placeholder - requires usage data
		Confidence: handlers.ConfidenceEstimate,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *StepFunctionsHandler) extractRegion(resourceConfig map[string]interface{}) string {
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
