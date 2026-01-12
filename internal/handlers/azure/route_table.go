// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// RouteTableHandler handles cost estimation for Azure Route Table.
// Route Tables are free resources - they incur no cost.
type RouteTableHandler struct {
	*handlers.BaseHandler
}

// NewRouteTableHandler creates a new Route Table handler.
func NewRouteTableHandler() *RouteTableHandler {
	return &RouteTableHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_route_table",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Route Table (free resource).
func (h *RouteTableHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
