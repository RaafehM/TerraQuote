// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// PostgreSQLDatabaseHandler handles cost estimation for Azure PostgreSQL Databases.
// PostgreSQL databases are included with the server and incur no additional cost.
type PostgreSQLDatabaseHandler struct {
	*handlers.BaseHandler
}

// NewPostgreSQLDatabaseHandler creates a new PostgreSQL Database handler.
func NewPostgreSQLDatabaseHandler() *PostgreSQLDatabaseHandler {
	return &PostgreSQLDatabaseHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_postgresql_database",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for PostgreSQL Database (included with server).
func (h *PostgreSQLDatabaseHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "PostgreSQL Database is included with server - no additional cost",
	}, nil
}
