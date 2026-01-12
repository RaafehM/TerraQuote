// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// MySQLDatabaseHandler handles cost estimation for Azure MySQL Databases.
// MySQL databases are included with the server and incur no additional cost.
type MySQLDatabaseHandler struct {
	*handlers.BaseHandler
}

// NewMySQLDatabaseHandler creates a new MySQL Database handler.
func NewMySQLDatabaseHandler() *MySQLDatabaseHandler {
	return &MySQLDatabaseHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_mysql_database",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for MySQL Database (included with server).
func (h *MySQLDatabaseHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "MySQL Database is included with server - no additional cost",
	}, nil
}
