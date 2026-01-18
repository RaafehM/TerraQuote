//go:build unit
// +build unit

package handlers_test

import (
	"context"
	"strings"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/handlers/azure"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewServiceBusNamespaceHandler(t *testing.T) {
	handler := azure.NewServiceBusNamespaceHandler()

	if handler == nil {
		t.Fatal("NewServiceBusNamespaceHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_servicebus_namespace" {
		t.Errorf("ResourceType() = %v, want azurerm_servicebus_namespace", handler.ResourceType())
	}
}

func TestNewServiceBusQueueHandler(t *testing.T) {
	handler := azure.NewServiceBusQueueHandler()

	if handler == nil {
		t.Fatal("NewServiceBusQueueHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_servicebus_queue" {
		t.Errorf("ResourceType() = %v, want azurerm_servicebus_queue", handler.ResourceType())
	}
}

func TestNewServiceBusTopicHandler(t *testing.T) {
	handler := azure.NewServiceBusTopicHandler()

	if handler == nil {
		t.Fatal("NewServiceBusTopicHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_servicebus_topic" {
		t.Errorf("ResourceType() = %v, want azurerm_servicebus_topic", handler.ResourceType())
	}
}

func TestNewServiceBusSubscriptionHandler(t *testing.T) {
	handler := azure.NewServiceBusSubscriptionHandler()

	if handler == nil {
		t.Fatal("NewServiceBusSubscriptionHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_servicebus_subscription" {
		t.Errorf("ResourceType() = %v, want azurerm_servicebus_subscription", handler.ResourceType())
	}
}

func TestServiceBusNamespaceHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	defer db.Close()

	// Insert test pricing data for Service Bus Premium.
	testPrice := pricing.Price{
		Provider: "azure",
		Service:  "service-bus",
		SKU:      "Premium-1",
		Region:   "eastus",
		Amount:   0.677, // $0.677 per hour
		Unit:     "1 Hour",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := azure.NewServiceBusNamespaceHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
		wantDetails    string
	}{
		{
			name: "Service Bus Namespace with Basic SKU",
			resourceConfig: map[string]interface{}{
				"sku":      "Basic",
				"location": "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "Service Bus Namespace (Basic): cost depends on operations (usage-based). Use --usage-profile for accurate estimation. Location: eastus",
		},
		{
			name: "Service Bus Namespace with Standard SKU",
			resourceConfig: map[string]interface{}{
				"sku":      "Standard",
				"location": "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "Service Bus Namespace (Standard): cost depends on operations (usage-based). Use --usage-profile for accurate estimation. Location: eastus",
		},
		{
			name: "Service Bus Namespace with Premium SKU",
			resourceConfig: map[string]interface{}{
				"sku":      "Premium",
				"capacity": 1,
				"location": "eastus",
			},
			wantFound:      true,
			wantCost:       0.677 * 730, // Monthly cost
			wantConfidence: handlers.ConfidenceExact,
			wantDetails:    "Service Bus Namespace: Premium, Messaging Units: 1, Location: eastus",
		},
		{
			name: "Service Bus Namespace with Premium SKU without capacity (defaults to 1)",
			resourceConfig: map[string]interface{}{
				"sku":      "Premium",
				"location": "eastus",
			},
			wantFound:      true,
			wantCost:       0.677 * 730,
			wantConfidence: handlers.ConfidenceExact,
			wantDetails:    "Service Bus Namespace: Premium, Messaging Units: 1, Location: eastus",
		},
		{
			name: "Service Bus Namespace without SKU",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "missing required attribute: sku",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			estimate, err := handler.EstimateCost(ctx, tt.resourceConfig, lookupEngine)
			if err != nil {
				t.Fatalf("EstimateCost() error = %v", err)
			}

			if estimate == nil {
				t.Fatal("EstimateCost() returned nil")
			}

			if (estimate.Cost > 0) != tt.wantFound {
				t.Errorf("EstimateCost() found = %v, want %v", estimate.Cost > 0, tt.wantFound)
			}

			if tt.wantFound {
				// Allow small floating point differences.
				if estimate.Cost < tt.wantCost*0.99 || estimate.Cost > tt.wantCost*1.01 {
					t.Errorf("EstimateCost() Cost = %v, want approximately %v", estimate.Cost, tt.wantCost)
				}
			}

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}

			if !strings.Contains(estimate.Details, tt.wantDetails) {
				t.Errorf("EstimateCost() Details = %v, want to contain %v", estimate.Details, tt.wantDetails)
			}
		})
	}
}

func TestServiceBusQueueHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	defer db.Close()

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := azure.NewServiceBusQueueHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCost       float64
		wantConfidence handlers.Confidence
		wantDetails    string
	}{
		{
			name: "Service Bus Queue with namespace",
			resourceConfig: map[string]interface{}{
				"namespace_name": "mynamespace",
				"location":       "eastus",
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "Service Bus Queue: costs come from namespace (mynamespace). Location: eastus",
		},
		{
			name: "Service Bus Queue without namespace",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "Service Bus Queue: costs come from namespace. Location: eastus",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			estimate, err := handler.EstimateCost(ctx, tt.resourceConfig, lookupEngine)
			if err != nil {
				t.Fatalf("EstimateCost() error = %v", err)
			}

			if estimate == nil {
				t.Fatal("EstimateCost() returned nil")
			}

			if estimate.Cost != tt.wantCost {
				t.Errorf("EstimateCost() Cost = %v, want %v", estimate.Cost, tt.wantCost)
			}

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}

			if !strings.Contains(estimate.Details, tt.wantDetails) {
				t.Errorf("EstimateCost() Details = %v, want to contain %v", estimate.Details, tt.wantDetails)
			}
		})
	}
}

func TestServiceBusTopicHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	defer db.Close()

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := azure.NewServiceBusTopicHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCost       float64
		wantConfidence handlers.Confidence
		wantDetails    string
	}{
		{
			name: "Service Bus Topic with namespace",
			resourceConfig: map[string]interface{}{
				"namespace_name": "mynamespace",
				"location":       "eastus",
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "Service Bus Topic: costs come from namespace (mynamespace). Location: eastus",
		},
		{
			name: "Service Bus Topic without namespace",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "Service Bus Topic: costs come from namespace. Location: eastus",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			estimate, err := handler.EstimateCost(ctx, tt.resourceConfig, lookupEngine)
			if err != nil {
				t.Fatalf("EstimateCost() error = %v", err)
			}

			if estimate == nil {
				t.Fatal("EstimateCost() returned nil")
			}

			if estimate.Cost != tt.wantCost {
				t.Errorf("EstimateCost() Cost = %v, want %v", estimate.Cost, tt.wantCost)
			}

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}

			if !strings.Contains(estimate.Details, tt.wantDetails) {
				t.Errorf("EstimateCost() Details = %v, want to contain %v", estimate.Details, tt.wantDetails)
			}
		})
	}
}

func TestServiceBusSubscriptionHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	defer db.Close()

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := azure.NewServiceBusSubscriptionHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCost       float64
		wantConfidence handlers.Confidence
		wantDetails    string
	}{
		{
			name: "Service Bus Subscription",
			resourceConfig: map[string]interface{}{
				"topic_name": "mytopic",
				"location":   "eastus",
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceExact,
			wantDetails:    "Service Bus Subscription: no additional cost. Costs come from the namespace via topic (operations).",
		},
		{
			name: "Service Bus Subscription without topic",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceExact,
			wantDetails:    "Service Bus Subscription: no additional cost. Costs come from the namespace via topic (operations).",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			estimate, err := handler.EstimateCost(ctx, tt.resourceConfig, lookupEngine)
			if err != nil {
				t.Fatalf("EstimateCost() error = %v", err)
			}

			if estimate == nil {
				t.Fatal("EstimateCost() returned nil")
			}

			if estimate.Cost != tt.wantCost {
				t.Errorf("EstimateCost() Cost = %v, want %v", estimate.Cost, tt.wantCost)
			}

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}

			if !strings.Contains(estimate.Details, tt.wantDetails) {
				t.Errorf("EstimateCost() Details = %v, want to contain %v", estimate.Details, tt.wantDetails)
			}
		})
	}
}
