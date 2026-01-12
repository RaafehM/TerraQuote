// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// AutoscalerHandler handles cost estimation for GCP Compute Autoscalers.
// Autoscalers themselves are free; costs come from the scaled instances.
type AutoscalerHandler struct {
	*handlers.BaseHandler
}

// NewAutoscalerHandler creates a new GCP Compute Autoscaler handler.
func NewAutoscalerHandler() *AutoscalerHandler {
	return &AutoscalerHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_compute_autoscaler",
			[]string{"target", "zone"},
		),
	}
}

// EstimateCost estimates the monthly cost for a GCP Compute Autoscaler.
// Autoscalers are free; costs are incurred by the instances they scale.
func (h *AutoscalerHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Autoscaler is free; costs come from scaled instances.
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceUnknown,
		Details:    "Autoscaler is free; costs are incurred by the instances it scales",
	}, nil
}
