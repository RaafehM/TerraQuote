// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// ComputeNetworkHandler handles cost estimation for GCP Compute Network.
// Compute Networks are free resources - they incur no cost.
type ComputeNetworkHandler struct {
	*handlers.BaseHandler
}

// NewComputeNetworkHandler creates a new Compute Network handler.
func NewComputeNetworkHandler() *ComputeNetworkHandler {
	return &ComputeNetworkHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_compute_network",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Compute Network (free resource).
func (h *ComputeNetworkHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
