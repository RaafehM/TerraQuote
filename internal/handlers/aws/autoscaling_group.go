// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// AutoscalingGroupHandler handles cost estimation for AWS Autoscaling Group.
// Autoscaling Groups are free resources - they incur no cost (costs come from instances).
type AutoscalingGroupHandler struct {
	*handlers.BaseHandler
}

// NewAutoscalingGroupHandler creates a new Autoscaling Group handler.
func NewAutoscalingGroupHandler() *AutoscalingGroupHandler {
	return &AutoscalingGroupHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_autoscaling_group",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Autoscaling Group (free resource).
// Note: Autoscaling groups are free, but the instances they manage incur costs.
func (h *AutoscalingGroupHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost (costs from instances)",
	}, nil
}
