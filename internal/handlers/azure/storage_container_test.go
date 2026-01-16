package azure

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewStorageContainerHandler(t *testing.T) {
	handler := NewStorageContainerHandler()

	if handler == nil {
		t.Fatal("NewStorageContainerHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_storage_container" {
		t.Errorf("ResourceType() = %v, want azurerm_storage_container", handler.ResourceType())
	}

	// Test UsageKeys
	usageKeys := handler.UsageKeys()
	expectedUsageKeys := []string{"storage_account_name", "location"}
	if len(usageKeys) != len(expectedUsageKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(usageKeys), len(expectedUsageKeys))
	}

	// Test UsageCostKeys
	usageCostKeys := handler.UsageCostKeys()
	expectedUsageCostKeys := []string{"storage_gb", "operations"}
	if len(usageCostKeys) != len(expectedUsageCostKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedUsageCostKeys))
	}
	for i, key := range usageCostKeys {
		if key != expectedUsageCostKeys[i] {
			t.Errorf("UsageCostKeys()[%d] = %v, want %v", i, key, expectedUsageCostKeys[i])
		}
	}
}

func TestStorageContainerHandler_EstimateCost(t *testing.T) {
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

	handler := NewStorageContainerHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantConfidence handlers.Confidence
	}{
		{
			name: "Storage container with location",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "Storage container with account name and tier",
			resourceConfig: map[string]interface{}{
				"location":                 "eastus",
				"storage_account_name":     "mystorageaccount",
				"account_tier":             "Standard",
				"account_replication_type": "LRS",
			},
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name:           "Storage container without location",
			resourceConfig: map[string]interface{}{},
			wantConfidence: handlers.ConfidenceUnknown,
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

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}

			// Azure Storage Container costs are 0 in MVP (requires usage-based modeling).
			if estimate.Cost != 0 {
				t.Errorf("EstimateCost() Cost = %v, want 0 (MVP placeholder)", estimate.Cost)
			}
		})
	}
}

func TestStorageContainerHandler_extractAccountTier(t *testing.T) {
	handler := NewStorageContainerHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           string
	}{
		{
			name: "default account tier",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			want: "Standard",
		},
		{
			name: "standard account tier",
			resourceConfig: map[string]interface{}{
				"account_tier": "Standard",
			},
			want: "Standard",
		},
		{
			name: "premium account tier",
			resourceConfig: map[string]interface{}{
				"account_tier": "Premium",
			},
			want: "Premium",
		},
		{
			name: "lowercase premium",
			resourceConfig: map[string]interface{}{
				"account_tier": "premium",
			},
			want: "Premium",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.extractAccountTier(tt.resourceConfig)
			if got != tt.want {
				t.Errorf("extractAccountTier() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStorageContainerHandler_extractReplicationType(t *testing.T) {
	handler := NewStorageContainerHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           string
	}{
		{
			name: "default replication type",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			want: "LRS",
		},
		{
			name: "LRS replication type",
			resourceConfig: map[string]interface{}{
				"account_replication_type": "LRS",
			},
			want: "LRS",
		},
		{
			name: "GRS replication type",
			resourceConfig: map[string]interface{}{
				"account_replication_type": "GRS",
			},
			want: "GRS",
		},
		{
			name: "lowercase lrs",
			resourceConfig: map[string]interface{}{
				"account_replication_type": "lrs",
			},
			want: "LRS",
		},
		{
			name: "invalid replication type defaults to LRS",
			resourceConfig: map[string]interface{}{
				"account_replication_type": "INVALID",
			},
			want: "LRS",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.extractReplicationType(tt.resourceConfig)
			if got != tt.want {
				t.Errorf("extractReplicationType() = %v, want %v", got, tt.want)
			}
		})
	}
}
