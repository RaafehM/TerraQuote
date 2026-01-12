// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// IAMGroupMembershipHandler handles cost estimation for AWS IAM Group Membership.
// IAM Group Memberships are free resources - they incur no cost.
type IAMGroupMembershipHandler struct {
	*handlers.BaseHandler
}

// NewIAMGroupMembershipHandler creates a new IAM Group Membership handler.
func NewIAMGroupMembershipHandler() *IAMGroupMembershipHandler {
	return &IAMGroupMembershipHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_iam_group_membership",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for IAM Group Membership (free resource).
func (h *IAMGroupMembershipHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
