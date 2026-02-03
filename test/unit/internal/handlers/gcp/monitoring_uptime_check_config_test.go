//go:build unit
// +build unit

package handlers_test

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/handlers/gcp"
)

func TestNewMonitoringUptimeCheckConfigHandler(t *testing.T) {
	handler := gcp.NewMonitoringUptimeCheckConfigHandler()

	if handler == nil {
		t.Fatal("NewMonitoringUptimeCheckConfigHandler() returned nil")
	}

	if handler.ResourceType() != "google_monitoring_uptime_check_config" {
		t.Errorf("ResourceType() = %v, want google_monitoring_uptime_check_config", handler.ResourceType())
	}
}

func TestMonitoringUptimeCheckConfigHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test lookup engine.
	lookupEngine, err := NewEmptyTestLookupEngine()
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := gcp.NewMonitoringUptimeCheckConfigHandler()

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
