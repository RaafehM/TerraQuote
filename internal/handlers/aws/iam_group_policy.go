// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// IAMGroupPolicyHandler handles cost estimation for AWS IAM Group Policy.
// IAM Group Policies are free resources - they incur no cost.
type IAMGroupPolicyHandler struct {
	*handlers.BaseHandler
}

// NewIAMGroupPolicyHandler creates a new IAM Group Policy handler.
func NewIAMGroupPolicyHandler() *IAMGroupPolicyHandler {
	return &IAMGroupPolicyHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_iam_group_policy",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for IAM Group Policy (free resource).
func (h *IAMGroupPolicyHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
