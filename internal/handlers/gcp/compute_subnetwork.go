// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// ComputeSubnetworkHandler handles cost estimation for GCP ComputeSubnetwork.
// ComputeSubnetworks are free resources - they incur no cost.
type ComputeSubnetworkHandler struct {
	*handlers.BaseHandler
}

// NewComputeSubnetworkHandler creates a new ComputeSubnetwork handler.
func NewComputeSubnetworkHandler() *ComputeSubnetworkHandler {
	return &ComputeSubnetworkHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_compute_subnetwork",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for ComputeSubnetwork (free resource).
func (h *ComputeSubnetworkHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
