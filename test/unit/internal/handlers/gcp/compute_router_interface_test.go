//go:build unit
// +build unit

package handlers_test

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/handlers/gcp"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewComputeRouterInterfaceHandler(t *testing.T) {
	handler := gcp.NewComputeRouterInterfaceHandler()

	if handler == nil {
		t.Fatal("gcp.NewComputeRouterInterfaceHandler() returned nil")
	}

	if handler.ResourceType() != "google_compute_router_interface" {
		t.Errorf("ResourceType() = %v, want google_compute_router_interface", handler.ResourceType())
	}
}

func TestComputeRouterInterfaceHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := gcp.NewComputeRouterInterfaceHandler()

	estimate, err := handler.EstimateCost(ctx, map[string]interface{}{}, lookupEngine)
	if err != nil {
		t.Fatalf("EstimateCost() error = %v", err)
	}

	if estimate.Cost != 0 {
		t.Errorf("EstimateCost() Cost = %v, want 0", estimate.Cost)
	}

	if estimate.Confidence != handlers.ConfidenceExact {
		t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, handlers.ConfidenceExact)
	}
}
