// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// ComputeRouterPeerHandler handles cost estimation for GCP ComputeRouterPeer.
// ComputeRouterPeers are free resources - they incur no cost.
type ComputeRouterPeerHandler struct {
	*handlers.BaseHandler
}

// NewComputeRouterPeerHandler creates a new ComputeRouterPeer handler.
func NewComputeRouterPeerHandler() *ComputeRouterPeerHandler {
	return &ComputeRouterPeerHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_compute_router_peer",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for ComputeRouterPeer (free resource).
func (h *ComputeRouterPeerHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
