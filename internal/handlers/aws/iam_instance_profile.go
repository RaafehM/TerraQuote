// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// IAMInstanceProfileHandler handles cost estimation for AWS IAM Instance Profile.
// IAM Instance Profiles are free resources - they incur no cost.
type IAMInstanceProfileHandler struct {
	*handlers.BaseHandler
}

// NewIAMInstanceProfileHandler creates a new IAM Instance Profile handler.
func NewIAMInstanceProfileHandler() *IAMInstanceProfileHandler {
	return &IAMInstanceProfileHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_iam_instance_profile",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for IAM Instance Profile (free resource).
func (h *IAMInstanceProfileHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
