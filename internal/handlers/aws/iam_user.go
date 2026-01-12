// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// IAMUserHandler handles cost estimation for AWS IAM User.
// IAM Users are free resources - they incur no cost.
type IAMUserHandler struct {
	*handlers.BaseHandler
}

// NewIAMUserHandler creates a new IAM User handler.
func NewIAMUserHandler() *IAMUserHandler {
	return &IAMUserHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_iam_user",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for IAM User (free resource).
func (h *IAMUserHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
