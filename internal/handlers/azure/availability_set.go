// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// AvailabilitySetHandler handles cost estimation for Azure Availability Set.
// Availability Sets are free resources - they incur no cost.
type AvailabilitySetHandler struct {
	*handlers.BaseHandler
}

// NewAvailabilitySetHandler creates a new Availability Set handler.
func NewAvailabilitySetHandler() *AvailabilitySetHandler {
	return &AvailabilitySetHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_availability_set",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Availability Set (free resource).
func (h *AvailabilitySetHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
