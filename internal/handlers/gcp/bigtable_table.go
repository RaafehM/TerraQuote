// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// BigtableTableHandler handles cost estimation for Google Cloud Bigtable tables.
// Storage costs come from the Bigtable instance.
type BigtableTableHandler struct {
	*handlers.BaseHandler
}

// NewBigtableTableHandler creates a new Bigtable Table handler.
func NewBigtableTableHandler() *BigtableTableHandler {
	return &BigtableTableHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_bigtable_table",
			[]string{"instance_name", "location"},
		),
	}
}

// EstimateCost estimates the monthly cost for a Bigtable table.
// Storage costs come from the instance, so this returns a note about instance dependency.
func (h *BigtableTableHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Bigtable table storage costs are included in the Bigtable instance cost",
	}, nil
}

// UsageCostKeys returns the list of usage cost keys that this resource supports.
func (h *BigtableTableHandler) UsageCostKeys() []string {
	return []string{"storage_gb"}
}
