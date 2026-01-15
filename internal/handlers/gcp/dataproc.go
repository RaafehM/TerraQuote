// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// DataprocHandler handles cost estimation for Dataproc clusters.
// Dataproc cluster costs come from underlying VMs, not the cluster resource itself.
type DataprocHandler struct {
	*handlers.BaseHandler
}

// NewDataprocHandler creates a new Dataproc handler.
func NewDataprocHandler() *DataprocHandler {
	return &DataprocHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_dataproc_cluster",
			[]string{"region", "cluster_config"},
		),
	}
}

// EstimateCost returns $0 with note that costs come from underlying VMs.
func (h *DataprocHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Dataproc cluster costs come from underlying VMs - no additional cluster cost",
	}, nil
}
