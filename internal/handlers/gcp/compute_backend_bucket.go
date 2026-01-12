// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// ComputeBackendBucketHandler handles cost estimation for GCP ComputeBackendBucket.
// ComputeBackendBuckets are free resources - they incur no cost.
type ComputeBackendBucketHandler struct {
	*handlers.BaseHandler
}

// NewComputeBackendBucketHandler creates a new ComputeBackendBucket handler.
func NewComputeBackendBucketHandler() *ComputeBackendBucketHandler {
	return &ComputeBackendBucketHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_compute_backend_bucket",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for ComputeBackendBucket (free resource).
func (h *ComputeBackendBucketHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
