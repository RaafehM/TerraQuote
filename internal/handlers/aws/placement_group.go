// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// PlacementGroupHandler handles cost estimation for AWS Placement Group.
// Placement Groups are free resources - they incur no cost.
type PlacementGroupHandler struct {
	*handlers.BaseHandler
}

// NewPlacementGroupHandler creates a new Placement Group handler.
func NewPlacementGroupHandler() *PlacementGroupHandler {
	return &PlacementGroupHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_placement_group",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Placement Group (free resource).
func (h *PlacementGroupHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
