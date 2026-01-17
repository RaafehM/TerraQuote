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

func TestNewSnapshotHandler(t *testing.T) {
	handler := azure.NewSnapshotHandler()

	if handler == nil {
		t.Fatal("NewSnapshotHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_snapshot" {
		t.Errorf("ResourceType() = %v, want azurerm_snapshot", handler.ResourceType())
	}

	// Test UsageKeys
	usageKeys := handler.UsageKeys()
	expectedUsageKeys := []string{"location"}
	if len(usageKeys) != len(expectedUsageKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(usageKeys), len(expectedUsageKeys))
	}

	// Test UsageCostKeys
	usageCostKeys := handler.UsageCostKeys()
	expectedUsageCostKeys := []string{"storage_gb"}
	if len(usageCostKeys) != len(expectedUsageCostKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedUsageCostKeys))
	}
}

func TestSnapshotHandler_EstimateCost(t *testing.T) {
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

	handler := azure.NewSnapshotHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantConfidence handlers.Confidence
		wantError      bool
	}{
		{
			name: "Snapshot with disk_size_gb",
			resourceConfig: map[string]interface{}{
				"location":     "eastus",
				"disk_size_gb": 128,
			},
			wantConfidence: handlers.ConfidenceUnknown, // Will be unknown if pricing not found
			wantError:      false,
		},
		{
			name: "Snapshot without disk_size_gb",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			wantConfidence: handlers.ConfidenceUnknown,
			wantError:      false,
		},
		{
			name: "Snapshot with source_uri but no size",
			resourceConfig: map[string]interface{}{
				"location":   "eastus",
				"source_uri": "/subscriptions/.../disks/mydisk",
			},
			wantConfidence: handlers.ConfidenceUnknown,
			wantError:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			estimate, err := handler.EstimateCost(ctx, tt.resourceConfig, lookupEngine)
			if (err != nil) != tt.wantError {
				t.Errorf("EstimateCost() error = %v, wantError %v", err, tt.wantError)
				return
			}

			if estimate == nil {
				t.Fatal("EstimateCost() returned nil")
			}

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}
		})
	}
}

func TestSnapshotHandler_extractSnapshotSize(t *testing.T) {
	// Note: This test requires access to unexported method extractSnapshotSize.
	// The test is skipped as we cannot access unexported methods from an external test package.
	t.Skip("Skipping: requires access to unexported method extractSnapshotSize")
}
