// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// SQLSSLCertHandler handles cost estimation for GCP SQLSSLCert.
// SQLSSLCerts are free resources - they incur no cost.
type SQLSSLCertHandler struct {
	*handlers.BaseHandler
}

// NewSQLSSLCertHandler creates a new SQLSSLCert handler.
func NewSQLSSLCertHandler() *SQLSSLCertHandler {
	return &SQLSSLCertHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_sql_ssl_cert",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for SQLSSLCert (free resource).
func (h *SQLSSLCertHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
