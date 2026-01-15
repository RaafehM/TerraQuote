// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// SpannerDatabaseHandler handles cost estimation for Google Cloud Spanner databases.
// Storage costs come from the Spanner instance.
type SpannerDatabaseHandler struct {
	*handlers.BaseHandler
}

// NewSpannerDatabaseHandler creates a new Spanner Database handler.
func NewSpannerDatabaseHandler() *SpannerDatabaseHandler {
	return &SpannerDatabaseHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_spanner_database",
			[]string{"instance", "region"},
		),
	}
}

// EstimateCost estimates the monthly cost for a Spanner database.
// Storage costs come from the instance, so this returns a note about instance dependency.
func (h *SpannerDatabaseHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Spanner database storage costs are included in the Spanner instance cost",
	}, nil
}

// UsageCostKeys returns the list of usage cost keys that this resource supports.
func (h *SpannerDatabaseHandler) UsageCostKeys() []string {
	return []string{"storage_gb"}
}
