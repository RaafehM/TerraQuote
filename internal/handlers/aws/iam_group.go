// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// IAMGroupHandler handles cost estimation for AWS IAM Group.
// IAM Groups are free resources - they incur no cost.
type IAMGroupHandler struct {
	*handlers.BaseHandler
}

// NewIAMGroupHandler creates a new IAM Group handler.
func NewIAMGroupHandler() *IAMGroupHandler {
	return &IAMGroupHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_iam_group",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for IAM Group (free resource).
func (h *IAMGroupHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
