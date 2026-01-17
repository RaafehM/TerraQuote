//go:build unit
// +build unit

package handlers_test

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/handlers/azure"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewCDNEndpointHandler(t *testing.T) {
	handler := azure.NewCDNEndpointHandler()

	if handler == nil {
		t.Fatal("azure.NewCDNEndpointHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_cdn_endpoint" {
		t.Errorf("ResourceType() = %v, want azurerm_cdn_endpoint", handler.ResourceType())
	}

	usageCostKeys := handler.UsageCostKeys()
	if len(usageCostKeys) != 1 {
		t.Errorf("UsageCostKeys() length = %v, want 1", len(usageCostKeys))
	}
	if usageCostKeys[0] != "data_transfer_gb" {
		t.Errorf("UsageCostKeys()[0] = %v, want data_transfer_gb", usageCostKeys[0])
	}
}

func TestCDNEndpointHandler_EstimateCost(t *testing.T) {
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

	handler := azure.NewCDNEndpointHandler()

	estimate, err := handler.EstimateCost(ctx, map[string]interface{}{}, lookupEngine)
	if err != nil {
		t.Fatalf("EstimateCost() error = %v", err)
	}

	if estimate == nil {
		t.Fatal("EstimateCost() returned nil estimate")
	}

	if estimate.Cost != 0 {
		t.Errorf("Cost = %v, want 0", estimate.Cost)
	}

	if estimate.Confidence != handlers.ConfidenceExact {
		t.Errorf("Confidence = %v, want ConfidenceExact", estimate.Confidence)
	}
}
