package azure

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewAKSClusterHandler(t *testing.T) {
	handler := NewAKSClusterHandler()

	if handler == nil {
		t.Fatal("NewAKSClusterHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_kubernetes_cluster" {
		t.Errorf("ResourceType() = %v, want azurerm_kubernetes_cluster", handler.ResourceType())
	}
}

func TestNewAKSNodePoolHandler(t *testing.T) {
	handler := NewAKSNodePoolHandler()

	if handler == nil {
		t.Fatal("NewAKSNodePoolHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_kubernetes_cluster_node_pool" {
		t.Errorf("ResourceType() = %v, want azurerm_kubernetes_cluster_node_pool", handler.ResourceType())
	}
}

func TestAKSHandler_EstimateCost_Cluster(t *testing.T) {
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

	handler := NewAKSClusterHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "AKS cluster with location",
			resourceConfig: map[string]interface{}{
				"name":     "test-cluster",
				"location": "eastus",
			},
			wantFound:      true,
			wantCost:       73.0, // Default estimate
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "AKS cluster without location (defaults to eastus)",
			resourceConfig: map[string]interface{}{
				"name": "test-cluster",
			},
			wantFound:      true,
			wantCost:       73.0,
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "AKS cluster with location in provider",
			resourceConfig: map[string]interface{}{
				"name": "test-cluster",
				"provider": map[string]interface{}{
					"location": "westus2",
				},
			},
			wantFound:      true,
			wantCost:       73.0,
			wantConfidence: handlers.ConfidenceEstimate,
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
				if estimate.Cost <= 0 {
					t.Errorf("EstimateCost() Cost = %v, want > 0", estimate.Cost)
				}
				if estimate.Cost != tt.wantCost {
					t.Errorf("EstimateCost() Cost = %v, want %v", estimate.Cost, tt.wantCost)
				}
			}

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}
		})
	}
}

func TestAKSHandler_EstimateCost_NodePool(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	defer db.Close()

	// Insert test pricing data for Azure VM.
	testPrice := pricing.Price{
		Provider: "azure",
		Service:  "vm",
		SKU:      "Standard_D2s_v3",
		Region:   "eastus",
		Amount:   0.096, // $0.096 per hour
		Unit:     "1 Hour",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := NewAKSNodePoolHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "AKS node pool with vm_size and node_count",
			resourceConfig: map[string]interface{}{
				"vm_size":    "Standard_D2s_v3",
				"node_count": 3,
				"location":   "eastus",
			},
			wantFound:      true,
			wantCost:       0.096 * 730 * 3, // 3 nodes
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "AKS node pool with min_count",
			resourceConfig: map[string]interface{}{
				"vm_size":   "Standard_D2s_v3",
				"min_count": 2,
				"location":  "eastus",
			},
			wantFound:      true,
			wantCost:       0.096 * 730 * 2, // 2 nodes
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "AKS node pool without node count (defaults to 1)",
			resourceConfig: map[string]interface{}{
				"vm_size":  "Standard_D2s_v3",
				"location": "eastus",
			},
			wantFound:      true,
			wantCost:       0.096 * 730, // 1 node
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "AKS node pool without vm_size",
			resourceConfig: map[string]interface{}{
				"node_count": 3,
				"location":   "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "AKS node pool with pricing not found",
			resourceConfig: map[string]interface{}{
				"vm_size":    "Standard_NonExistent",
				"node_count": 1,
				"location":   "eastus",
			},
			wantFound:      false,
			wantCost:       0,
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
		})
	}
}

func TestAKSHandler_extractNodeCount(t *testing.T) {
	handler := NewAKSNodePoolHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           int
	}{
		{
			name: "node_count present",
			resourceConfig: map[string]interface{}{
				"node_count": 5,
			},
			want: 5,
		},
		{
			name: "min_count present (no node_count)",
			resourceConfig: map[string]interface{}{
				"min_count": 3,
			},
			want: 3,
		},
		{
			name: "max_count present (no node_count or min_count)",
			resourceConfig: map[string]interface{}{
				"max_count": 10,
			},
			want: 10,
		},
		{
			name: "node_count takes precedence over min_count",
			resourceConfig: map[string]interface{}{
				"node_count": 5,
				"min_count":  3,
			},
			want: 5,
		},
		{
			name: "no count specified (defaults to 1)",
			resourceConfig: map[string]interface{}{
				"vm_size": "Standard_D2s_v3",
			},
			want: 1,
		},
		{
			name: "node_count as string",
			resourceConfig: map[string]interface{}{
				"node_count": "4",
			},
			want: 4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.extractNodeCount(tt.resourceConfig)
			if got != tt.want {
				t.Errorf("extractNodeCount() = %v, want %v", got, tt.want)
			}
		})
	}
}
