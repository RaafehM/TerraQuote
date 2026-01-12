package aws

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewCloudWatchDashboardHandler(t *testing.T) {
	handler := NewCloudWatchDashboardHandler()

	if handler == nil {
		t.Fatal("NewCloudWatchDashboardHandler() returned nil")
	}

	if handler.ResourceType() != "aws_cloudwatch_dashboard" {
		t.Errorf("ResourceType() = %v, want aws_cloudwatch_dashboard", handler.ResourceType())
	}
}

func TestCloudWatchDashboardHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := NewCloudWatchDashboardHandler()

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
