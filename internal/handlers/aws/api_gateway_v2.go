// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"
	"strings"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// APIGatewayV2Handler handles cost estimation for AWS API Gateway V2 (HTTP API and WebSocket API).
// API Gateway V2 has request/message-based pricing.
type APIGatewayV2Handler struct {
	*handlers.BaseHandler
}

// NewAPIGatewayV2Handler creates a new API Gateway V2 handler.
func NewAPIGatewayV2Handler() *APIGatewayV2Handler {
	return &APIGatewayV2Handler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_apigatewayv2_api",
			[]string{"region", "protocol_type"},
			[]string{"requests", "messages"}, // requests for HTTP, messages for WebSocket
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS API Gateway V2 API.
// Base cost is $0. Actual costs depend on request/message volume.
// HTTP API: $1.00 per million requests
// WebSocket API: $1.00 per million messages
func (h *APIGatewayV2Handler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract protocol type (HTTP or WEBSOCKET).
	protocolType := h.extractProtocolType(resourceConfig)

	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1"
	}

	// Build lookup request.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "apigateway",
		SKU:      fmt.Sprintf("v2-%s", strings.ToLower(protocolType)),
		Region:   region,
	}

	// Look up pricing (though base cost is typically $0).
	result, err := lookupEngine.Lookup(ctx, req)
	if err != nil {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceExact,
			Source:     lookup.SourceBundled,
			Details:    fmt.Sprintf("API Gateway V2 %s API - base cost is $0 (pricing: $1.00 per million %s, costs are usage-based)", protocolType, h.getUsageUnit(protocolType)),
		}, nil
	}

	// Calculate base cost (typically $0 for API Gateway V2).
	var baseCost float64
	if result.Found {
		baseCost = h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)
	} else {
		baseCost = 0 // API Gateway V2 has no base cost
	}

	details := fmt.Sprintf("API Gateway V2 %s API, Region: %s (pricing: $1.00 per million %s, costs are usage-based)", protocolType, region, h.getUsageUnit(protocolType))

	return &handlers.Estimate{
		Cost:       baseCost,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    details,
	}, nil
}

// extractProtocolType extracts the protocol type from the resource configuration.
func (h *APIGatewayV2Handler) extractProtocolType(resourceConfig map[string]interface{}) string {
	// Try protocol_type first.
	if protocolType, ok := getStringValue(resourceConfig, "protocol_type"); ok && protocolType != "" {
		return strings.ToUpper(protocolType)
	}

	// Try protocol attribute.
	if protocol, ok := getStringValue(resourceConfig, "protocol"); ok && protocol != "" {
		return strings.ToUpper(protocol)
	}

	// Default to HTTP (most common).
	return "HTTP"
}

// getUsageUnit returns the usage unit name based on protocol type.
func (h *APIGatewayV2Handler) getUsageUnit(protocolType string) string {
	if strings.ToUpper(protocolType) == "WEBSOCKET" {
		return "messages"
	}
	return "requests"
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *APIGatewayV2Handler) extractRegion(resourceConfig map[string]interface{}) string {
	if region, ok := getStringValue(resourceConfig, "region"); ok && region != "" {
		return normalizeRegion(region)
	}

	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if region, ok := getStringValue(provider, "region"); ok && region != "" {
			return normalizeRegion(region)
		}
	}

	return ""
}

// calculateMonthlyCost calculates the monthly cost based on the hourly price and unit.
func (h *APIGatewayV2Handler) calculateMonthlyCost(amount float64, unit string) float64 {
	unit = strings.ToLower(unit)

	if strings.Contains(unit, "hr") || strings.Contains(unit, "hour") {
		return amount * 730
	}

	if strings.Contains(unit, "mo") || strings.Contains(unit, "month") {
		return amount
	}

	return amount
}
