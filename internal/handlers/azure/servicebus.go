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

// ServiceBusNamespaceHandler handles cost estimation for Azure Service Bus Namespaces.
// Service Bus pricing depends on SKU (Basic, Standard, Premium) and operations.
type ServiceBusNamespaceHandler struct {
	*handlers.BaseHandler
}

// NewServiceBusNamespaceHandler creates a new Service Bus Namespace handler.
func NewServiceBusNamespaceHandler() *ServiceBusNamespaceHandler {
	return &ServiceBusNamespaceHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_servicebus_namespace",
			[]string{"sku", "location"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure Service Bus Namespace.
// Pricing depends on SKU:
// - Basic: $0.05 per million operations (usage-based)
// - Standard: $0.05 per million operations + messaging units (usage-based)
// - Premium: Fixed monthly price per messaging unit
func (h *ServiceBusNamespaceHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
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

	// Extract capacity (messaging units for Premium).
	capacity, _ := getIntValue(resourceConfig, "capacity")
	if capacity == 0 {
		capacity = 1 // Default to 1 messaging unit for Premium
	}

	// Basic and Standard are primarily usage-based (operations).
	if sku == "Basic" || sku == "Standard" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("Service Bus Namespace (%s): cost depends on operations (usage-based). Use --usage-profile for accurate estimation. Location: %s", sku, location),
		}, nil
	}

	// Premium has fixed pricing per messaging unit.
	// Build SKU string for lookup: Premium-{capacity}
	skuString := fmt.Sprintf("Premium-%d", capacity)

	// Build lookup request.
	req := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "service-bus",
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
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("Service Bus Namespace (Premium): cost depends on messaging units (%d) and operations (usage-based). Use --usage-profile for accurate estimation. Location: %s", capacity, location),
		}, nil
	}

	// Calculate monthly cost.
	monthlyCost := calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("Service Bus Namespace: Premium, Messaging Units: %d, Location: %s", capacity, location)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractLocation extracts the Azure location from the resource configuration.
func (h *ServiceBusNamespaceHandler) extractLocation(resourceConfig map[string]interface{}) string {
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

// ServiceBusQueueHandler handles cost estimation for Azure Service Bus Queues.
// Costs come from the namespace (operations).
type ServiceBusQueueHandler struct {
	*handlers.BaseHandler
}

// NewServiceBusQueueHandler creates a new Service Bus Queue handler.
func NewServiceBusQueueHandler() *ServiceBusQueueHandler {
	return &ServiceBusQueueHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_servicebus_queue",
			[]string{"namespace_name", "location"},
		),
	}
}

// EstimateCost returns a placeholder for Service Bus Queue.
// Costs come from the namespace (operations).
func (h *ServiceBusQueueHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location.
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default location
	}

	// Extract namespace name.
	namespaceName, _ := getStringValue(resourceConfig, "namespace_name")

	details := fmt.Sprintf("Service Bus Queue: costs come from namespace (%s). Location: %s", namespaceName, location)
	if namespaceName == "" {
		details = fmt.Sprintf("Service Bus Queue: costs come from namespace. Location: %s", location)
	}

	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceUnknown,
		Source:     lookup.SourceUnknown,
		Details:    details,
	}, nil
}

// extractLocation extracts the Azure location from the resource configuration.
func (h *ServiceBusQueueHandler) extractLocation(resourceConfig map[string]interface{}) string {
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

// ServiceBusTopicHandler handles cost estimation for Azure Service Bus Topics.
// Costs come from the namespace (operations).
type ServiceBusTopicHandler struct {
	*handlers.BaseHandler
}

// NewServiceBusTopicHandler creates a new Service Bus Topic handler.
func NewServiceBusTopicHandler() *ServiceBusTopicHandler {
	return &ServiceBusTopicHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_servicebus_topic",
			[]string{"namespace_name", "location"},
		),
	}
}

// EstimateCost returns a placeholder for Service Bus Topic.
// Costs come from the namespace (operations).
func (h *ServiceBusTopicHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location.
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default location
	}

	// Extract namespace name.
	namespaceName, _ := getStringValue(resourceConfig, "namespace_name")

	details := fmt.Sprintf("Service Bus Topic: costs come from namespace (%s). Location: %s", namespaceName, location)
	if namespaceName == "" {
		details = fmt.Sprintf("Service Bus Topic: costs come from namespace. Location: %s", location)
	}

	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceUnknown,
		Source:     lookup.SourceUnknown,
		Details:    details,
	}, nil
}

// extractLocation extracts the Azure location from the resource configuration.
func (h *ServiceBusTopicHandler) extractLocation(resourceConfig map[string]interface{}) string {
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

// ServiceBusSubscriptionHandler handles cost estimation for Azure Service Bus Subscriptions.
// Costs come from the namespace via topic (operations).
type ServiceBusSubscriptionHandler struct {
	*handlers.BaseHandler
}

// NewServiceBusSubscriptionHandler creates a new Service Bus Subscription handler.
func NewServiceBusSubscriptionHandler() *ServiceBusSubscriptionHandler {
	return &ServiceBusSubscriptionHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_servicebus_subscription",
			[]string{"topic_name", "location"},
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Service Bus Subscription.
// Costs come from the namespace via topic (operations).
func (h *ServiceBusSubscriptionHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Service Bus Subscription: no additional cost. Costs come from the namespace via topic (operations).",
	}, nil
}
