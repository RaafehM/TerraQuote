// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// ComputeRouteHandler handles cost estimation for GCP ComputeRoute.
// ComputeRoutes are free resources - they incur no cost.
type ComputeRouteHandler struct {
	*handlers.BaseHandler
}

// NewComputeRouteHandler creates a new ComputeRoute handler.
func NewComputeRouteHandler() *ComputeRouteHandler {
	return &ComputeRouteHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_compute_route",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for ComputeRoute (free resource).
func (h *ComputeRouteHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
