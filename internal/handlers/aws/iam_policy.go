// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// IAMPolicyHandler handles cost estimation for AWS IAM Policy.
// IAM Policies are free resources - they incur no cost.
type IAMPolicyHandler struct {
	*handlers.BaseHandler
}

// NewIAMPolicyHandler creates a new IAM Policy handler.
func NewIAMPolicyHandler() *IAMPolicyHandler {
	return &IAMPolicyHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_iam_policy",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for IAM Policy (free resource).
func (h *IAMPolicyHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
