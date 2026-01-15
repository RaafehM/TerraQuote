// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// BigqueryIamHandler handles cost estimation for BigQuery IAM.
// BigQuery IAM bindings are free resources - they incur no cost.
type BigqueryIamHandler struct {
	*handlers.BaseHandler
}

// NewBigqueryIamHandler creates a new BigQuery IAM handler.
func NewBigqueryIamHandler() *BigqueryIamHandler {
	return &BigqueryIamHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_bigquery_dataset_iam_binding",
			[]string{"dataset_id"},
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for BigQuery IAM (free resource).
func (h *BigqueryIamHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
