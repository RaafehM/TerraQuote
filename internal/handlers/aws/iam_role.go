// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// IAMRoleHandler handles cost estimation for AWS IAM Role.
// IAM Roles are free resources - they incur no cost.
type IAMRoleHandler struct {
	*handlers.BaseHandler
}

// NewIAMRoleHandler creates a new IAM Role handler.
func NewIAMRoleHandler() *IAMRoleHandler {
	return &IAMRoleHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_iam_role",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for IAM Role (free resource).
func (h *IAMRoleHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
