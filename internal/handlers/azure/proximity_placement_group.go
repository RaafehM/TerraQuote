// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// ProximityPlacementGroupHandler handles cost estimation for Azure Proximity Placement Group.
// Proximity Placement Groups are free resources - they incur no cost.
type ProximityPlacementGroupHandler struct {
	*handlers.BaseHandler
}

// NewProximityPlacementGroupHandler creates a new Proximity Placement Group handler.
func NewProximityPlacementGroupHandler() *ProximityPlacementGroupHandler {
	return &ProximityPlacementGroupHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_proximity_placement_group",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Proximity Placement Group (free resource).
func (h *ProximityPlacementGroupHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
