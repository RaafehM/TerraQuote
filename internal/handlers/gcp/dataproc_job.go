// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// DataprocJobHandler handles cost estimation for Dataproc jobs.
// Dataproc job costs come from the cluster VMs, not the job resource itself.
type DataprocJobHandler struct {
	*handlers.BaseHandler
}

// NewDataprocJobHandler creates a new Dataproc Job handler.
func NewDataprocJobHandler() *DataprocJobHandler {
	return &DataprocJobHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_dataproc_job",
			[]string{"region"},
		),
	}
}

// EstimateCost returns $0 with note that costs come from cluster.
func (h *DataprocJobHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Dataproc job costs come from the cluster VMs - no additional job cost",
	}, nil
}
