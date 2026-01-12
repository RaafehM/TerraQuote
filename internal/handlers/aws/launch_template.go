// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// LaunchTemplateHandler handles cost estimation for AWS Launch Template.
// Launch Templates are free resources - they incur no cost (costs come from instances).
type LaunchTemplateHandler struct {
	*handlers.BaseHandler
}

// NewLaunchTemplateHandler creates a new Launch Template handler.
func NewLaunchTemplateHandler() *LaunchTemplateHandler {
	return &LaunchTemplateHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_launch_template",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Launch Template (free resource).
// Note: Launch templates are free, but the instances they launch incur costs.
func (h *LaunchTemplateHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost (costs from instances)",
	}, nil
}
