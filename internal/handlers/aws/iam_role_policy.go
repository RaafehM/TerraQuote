// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// IAMRolePolicyHandler handles cost estimation for AWS IAM Role Policy.
// IAM Role Policies are free resources - they incur no cost.
type IAMRolePolicyHandler struct {
	*handlers.BaseHandler
}

// NewIAMRolePolicyHandler creates a new IAM Role Policy handler.
func NewIAMRolePolicyHandler() *IAMRolePolicyHandler {
	return &IAMRolePolicyHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_iam_role_policy",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for IAM Role Policy (free resource).
func (h *IAMRolePolicyHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
