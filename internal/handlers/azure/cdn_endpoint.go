// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// CDNEndpointHandler handles cost estimation for Azure CDN Endpoints.
// CDN Endpoints have no additional cost - costs come from the CDN Profile (data transfer).
type CDNEndpointHandler struct {
	*handlers.BaseHandler
}

// NewCDNEndpointHandler creates a new CDN Endpoint handler.
func NewCDNEndpointHandler() *CDNEndpointHandler {
	return &CDNEndpointHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"azurerm_cdn_endpoint",
			[]string{},
			[]string{"data_transfer_gb"},
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for CDN Endpoint.
// Costs come from the CDN Profile (data transfer), not the endpoint itself.
func (h *CDNEndpointHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "CDN Endpoint has no additional cost - costs come from the CDN Profile (data_transfer_gb)",
	}, nil
}
