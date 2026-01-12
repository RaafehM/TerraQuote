// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// RouteHandler handles cost estimation for AWS Route.
// Routes are free resources - they incur no cost.
type RouteHandler struct {
	*handlers.BaseHandler
}

// NewRouteHandler creates a new Route handler.
func NewRouteHandler() *RouteHandler {
	return &RouteHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_route",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Route (free resource).
func (h *RouteHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
