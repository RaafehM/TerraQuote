// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"
	"fmt"
	"strings"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// EventHubNamespaceHandler handles cost estimation for Azure Event Hub Namespaces.
// Event Hub pricing is based on throughput units and data transfer.
type EventHubNamespaceHandler struct {
	*handlers.BaseHandler
}

// NewEventHubNamespaceHandler creates a new Event Hub Namespace handler.
func NewEventHubNamespaceHandler() *EventHubNamespaceHandler {
	return &EventHubNamespaceHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_eventhub_namespace",
			[]string{"sku", "location"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure Event Hub Namespace.
// Pricing depends on SKU (Basic, Standard) and throughput units.
// Basic: Pay-per-throughput-unit
// Standard: Pay-per-throughput-unit + ingress/egress
func (h *EventHubNamespaceHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location.
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default location
	}

	// Extract SKU.
	sku, ok := getStringValue(resourceConfig, "sku")
	if !ok || sku == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: sku",
		}, nil
	}

	// Normalize SKU.
	sku = cases.Title(language.English).String(strings.ToLower(sku))

	// Extract capacity (throughput units).
	capacity, _ := getIntValue(resourceConfig, "capacity")
	if capacity == 0 {
		capacity = 1 // Default to 1 throughput unit
	}

	// Build SKU string for lookup: {sku}-{capacity}
	skuString := fmt.Sprintf("%s-%d", sku, capacity)

	// Build lookup request.
	req := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "event-hub",
		SKU:      skuString,
		Region:   location,
	}

	// Look up pricing.
	result, err := lookupEngine.Lookup(ctx, req)
	if err != nil {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("pricing lookup error: %v", err),
		}, nil
	}

	if !result.Found {
		// Event Hub pricing is primarily usage-based (throughput units + data transfer).
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("Event Hub Namespace: cost depends on throughput units (%d) and data transfer (usage-based). Use --usage-profile for accurate estimation. Location: %s", capacity, location),
		}, nil
	}

	// Calculate monthly cost.
	monthlyCost := calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("Event Hub Namespace: %s, Throughput Units: %d, Location: %s", sku, capacity, location)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractLocation extracts the Azure location from the resource configuration.
func (h *EventHubNamespaceHandler) extractLocation(resourceConfig map[string]interface{}) string {
	// Try location attribute first.
	if location, ok := getStringValue(resourceConfig, "location"); ok && location != "" {
		return normalizeLocation(location)
	}

	// Try provider config.
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if location, ok := getStringValue(provider, "location"); ok && location != "" {
			return normalizeLocation(location)
		}
	}

	return ""
}

// EventHubHandler handles cost estimation for Azure Event Hubs.
// Costs come from the namespace (throughput units + data transfer).
type EventHubHandler struct {
	*handlers.BaseHandler
}

// NewEventHubHandler creates a new Event Hub handler.
func NewEventHubHandler() *EventHubHandler {
	return &EventHubHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_eventhub",
			[]string{"namespace_name", "location"},
		),
	}
}

// EstimateCost returns a placeholder for Event Hub.
// Costs come from the namespace (throughput units + data transfer).
func (h *EventHubHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location.
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default location
	}

	// Extract namespace name.
	namespaceName, _ := getStringValue(resourceConfig, "namespace_name")

	// Extract partition count.
	partitionCount, _ := getIntValue(resourceConfig, "partition_count")

	details := fmt.Sprintf("Event Hub: costs come from namespace (%s). Partition Count: %d. Location: %s", namespaceName, partitionCount, location)
	if namespaceName == "" {
		details = fmt.Sprintf("Event Hub: costs come from namespace. Partition Count: %d. Location: %s", partitionCount, location)
	}

	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceUnknown,
		Source:     lookup.SourceUnknown,
		Details:    details,
	}, nil
}

// extractLocation extracts the Azure location from the resource configuration.
func (h *EventHubHandler) extractLocation(resourceConfig map[string]interface{}) string {
	// Try location attribute first.
	if location, ok := getStringValue(resourceConfig, "location"); ok && location != "" {
		return normalizeLocation(location)
	}

	// Try provider config.
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if location, ok := getStringValue(provider, "location"); ok && location != "" {
			return normalizeLocation(location)
		}
	}

	return ""
}
