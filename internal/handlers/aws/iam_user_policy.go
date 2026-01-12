// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// IAMUserPolicyHandler handles cost estimation for AWS IAM User Policy.
// IAM User Policies are free resources - they incur no cost.
type IAMUserPolicyHandler struct {
	*handlers.BaseHandler
}

// NewIAMUserPolicyHandler creates a new IAM User Policy handler.
func NewIAMUserPolicyHandler() *IAMUserPolicyHandler {
	return &IAMUserPolicyHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_iam_user_policy",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for IAM User Policy (free resource).
func (h *IAMUserPolicyHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
