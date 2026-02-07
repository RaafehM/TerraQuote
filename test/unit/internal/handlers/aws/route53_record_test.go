//go:build unit
// +build unit

package handlers_test

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/handlers/aws"
)

func TestNewRoute53RecordHandler(t *testing.T) {
	handler := aws.NewRoute53RecordHandler()

	if handler == nil {
		t.Fatal("NewRoute53RecordHandler() returned nil")
	}

	if handler.ResourceType() != "aws_route53_record" {
		t.Errorf("ResourceType() = %v, want aws_route53_record", handler.ResourceType())
	}

	// Test UsageCostKeys
	keys := handler.UsageCostKeys()
	expectedKeys := []string{"queries"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}
}

func TestRoute53RecordHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	lookupEngine, err := NewEmptyTestLookupEngine()
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := aws.NewRoute53RecordHandler()

	estimate, err := handler.EstimateCost(ctx, map[string]interface{}{}, lookupEngine)
	if err != nil {
		t.Fatalf("EstimateCost() error = %v", err)
	}

	if estimate == nil {
		t.Fatal("EstimateCost() returned nil estimate")
	}

	if estimate.Cost != 0 {
		t.Errorf("EstimateCost() Cost = %v, want 0", estimate.Cost)
	}

	if estimate.Confidence != handlers.ConfidenceExact {
		t.Errorf("EstimateCost() Confidence = %v, want ConfidenceExact", estimate.Confidence)
	}
}
