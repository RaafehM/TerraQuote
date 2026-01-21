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

func TestNewComputeRegionTargetHTTPProxyHandler(t *testing.T) {
	handler := gcp.NewComputeRegionTargetHTTPProxyHandler()

	if handler == nil {
		t.Fatal("gcp.NewComputeRegionTargetHTTPProxyHandler() returned nil")
	}

	if handler.ResourceType() != "google_compute_region_target_http_proxy" {
		t.Errorf("ResourceType() = %v, want google_compute_region_target_http_proxy", handler.ResourceType())
	}
}

func TestComputeRegionTargetHTTPProxyHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := gcp.NewComputeRegionTargetHTTPProxyHandler()

	estimate, err := handler.EstimateCost(ctx, map[string]interface{}{}, lookupEngine)
	if err != nil {
		t.Fatalf("EstimateCost() error = %v", err)
	}

	// Pricing may not be found, so cost should be 0 and confidence should be Unknown
	if estimate.Cost != 0 {
		t.Errorf("EstimateCost() Cost = %v, want 0", estimate.Cost)
	}

	if estimate.Confidence != handlers.ConfidenceUnknown {
		t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, handlers.ConfidenceUnknown)
	}
}
