// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// SQLUserHandler handles cost estimation for GCP SQLUser.
// SQLUsers are free resources - they incur no cost.
type SQLUserHandler struct {
	*handlers.BaseHandler
}

// NewSQLUserHandler creates a new SQLUser handler.
func NewSQLUserHandler() *SQLUserHandler {
	return &SQLUserHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_sql_user",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for SQLUser (free resource).
func (h *SQLUserHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
