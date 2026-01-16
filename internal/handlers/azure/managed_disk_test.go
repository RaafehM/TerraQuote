package azure

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewManagedDiskHandler(t *testing.T) {
	handler := NewManagedDiskHandler()

	if handler == nil {
		t.Fatal("NewManagedDiskHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_managed_disk" {
		t.Errorf("ResourceType() = %v, want azurerm_managed_disk", handler.ResourceType())
	}

	// Test UsageKeys
	usageKeys := handler.UsageKeys()
	expectedUsageKeys := []string{"storage_account_type", "disk_size_gb", "location"}
	if len(usageKeys) != len(expectedUsageKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(usageKeys), len(expectedUsageKeys))
	}

	// Test UsageCostKeys
	usageCostKeys := handler.UsageCostKeys()
	expectedUsageCostKeys := []string{"iops"}
	if len(usageCostKeys) != len(expectedUsageCostKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedUsageCostKeys))
	}
}

func TestManagedDiskHandler_EstimateCost(t *testing.T) {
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

	handler := NewManagedDiskHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantConfidence handlers.Confidence
		wantError      bool
	}{
		{
			name: "Managed disk with all attributes",
			resourceConfig: map[string]interface{}{
				"location":             "eastus",
				"storage_account_type": "Premium_LRS",
				"disk_size_gb":         128,
			},
			wantConfidence: handlers.ConfidenceUnknown, // Will be unknown if pricing not found
			wantError:      false,
		},
		{
			name: "Managed disk without storage_account_type",
			resourceConfig: map[string]interface{}{
				"location":     "eastus",
				"disk_size_gb": 128,
			},
			wantConfidence: handlers.ConfidenceUnknown,
			wantError:      false,
		},
		{
			name: "Managed disk without disk_size_gb",
			resourceConfig: map[string]interface{}{
				"location":             "eastus",
				"storage_account_type": "Premium_LRS",
			},
			wantConfidence: handlers.ConfidenceUnknown,
			wantError:      false,
		},
		{
			name: "UltraSSD disk",
			resourceConfig: map[string]interface{}{
				"location":             "eastus",
				"storage_account_type": "UltraSSD_LRS",
				"disk_size_gb":         256,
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

func TestManagedDiskHandler_extractDiskType(t *testing.T) {
	handler := NewManagedDiskHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           string
	}{
		{
			name: "Premium_LRS",
			resourceConfig: map[string]interface{}{
				"storage_account_type": "Premium_LRS",
			},
			want: "PREMIUM_LRS",
		},
		{
			name: "Standard_LRS",
			resourceConfig: map[string]interface{}{
				"storage_account_type": "Standard_LRS",
			},
			want: "STANDARD_LRS",
		},
		{
			name: "lowercase premium_lrs",
			resourceConfig: map[string]interface{}{
				"storage_account_type": "premium_lrs",
			},
			want: "PREMIUM_LRS",
		},
		{
			name: "missing storage_account_type",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.extractDiskType(tt.resourceConfig)
			if got != tt.want {
				t.Errorf("extractDiskType() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestManagedDiskHandler_extractDiskSize(t *testing.T) {
	handler := NewManagedDiskHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           int
		wantOk         bool
	}{
		{
			name: "disk_size_gb as int",
			resourceConfig: map[string]interface{}{
				"disk_size_gb": 128,
			},
			want:   128,
			wantOk: true,
		},
		{
			name: "disk_size_gb as string",
			resourceConfig: map[string]interface{}{
				"disk_size_gb": "256",
			},
			want:   256,
			wantOk: true,
		},
		{
			name: "missing disk_size_gb",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			want:   0,
			wantOk: false,
		},
		{
			name: "invalid disk_size_gb",
			resourceConfig: map[string]interface{}{
				"disk_size_gb": "invalid",
			},
			want:   0,
			wantOk: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotOk := handler.extractDiskSize(tt.resourceConfig)
			if got != tt.want {
				t.Errorf("extractDiskSize() got = %v, want %v", got, tt.want)
			}
			if gotOk != tt.wantOk {
				t.Errorf("extractDiskSize() gotOk = %v, want %v", gotOk, tt.wantOk)
			}
		})
	}
}
