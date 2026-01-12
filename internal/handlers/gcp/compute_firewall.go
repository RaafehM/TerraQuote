// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// ComputeFirewallHandler handles cost estimation for GCP ComputeFirewall.
// ComputeFirewalls are free resources - they incur no cost.
type ComputeFirewallHandler struct {
	*handlers.BaseHandler
}

// NewComputeFirewallHandler creates a new ComputeFirewall handler.
func NewComputeFirewallHandler() *ComputeFirewallHandler {
	return &ComputeFirewallHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_compute_firewall",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for ComputeFirewall (free resource).
func (h *ComputeFirewallHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
