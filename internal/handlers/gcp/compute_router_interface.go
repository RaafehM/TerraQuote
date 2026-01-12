// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// ComputeRouterInterfaceHandler handles cost estimation for GCP ComputeRouterInterface.
// ComputeRouterInterfaces are free resources - they incur no cost.
type ComputeRouterInterfaceHandler struct {
	*handlers.BaseHandler
}

// NewComputeRouterInterfaceHandler creates a new ComputeRouterInterface handler.
func NewComputeRouterInterfaceHandler() *ComputeRouterInterfaceHandler {
	return &ComputeRouterInterfaceHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_compute_router_interface",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for ComputeRouterInterface (free resource).
func (h *ComputeRouterInterfaceHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
