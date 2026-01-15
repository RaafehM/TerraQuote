// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// SQLDatabaseHandler handles cost estimation for GCP Cloud SQL databases.
// Databases are included with Cloud SQL instance (no additional cost).
type SQLDatabaseHandler struct {
	*handlers.BaseHandler
}

// NewSQLDatabaseHandler creates a new SQL Database handler.
func NewSQLDatabaseHandler() *SQLDatabaseHandler {
	return &SQLDatabaseHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_sql_database",
			[]string{"instance", "region"},
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for SQL Database (no additional cost beyond instance).
func (h *SQLDatabaseHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Database is included with Cloud SQL instance - no additional cost",
	}, nil
}
