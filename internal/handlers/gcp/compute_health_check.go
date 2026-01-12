// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// ComputeHealthCheckHandler handles cost estimation for GCP ComputeHealthCheck.
// ComputeHealthChecks are free resources - they incur no cost.
type ComputeHealthCheckHandler struct {
	*handlers.BaseHandler
}

// NewComputeHealthCheckHandler creates a new ComputeHealthCheck handler.
func NewComputeHealthCheckHandler() *ComputeHealthCheckHandler {
	return &ComputeHealthCheckHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_compute_health_check",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for ComputeHealthCheck (free resource).
func (h *ComputeHealthCheckHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
