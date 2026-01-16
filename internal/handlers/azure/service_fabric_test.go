package azure

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewServiceFabricHandler(t *testing.T) {
	handler := NewServiceFabricHandler()

	if handler == nil {
		t.Fatal("NewServiceFabricHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_service_fabric_cluster" {
		t.Errorf("ResourceType() = %v, want azurerm_service_fabric_cluster", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	expectedKeys := []string{"location"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}
}

func TestServiceFabricHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	defer db.Close()

	// Insert test pricing data for Azure VMs.
	testPrice1 := pricing.Price{
		Provider: "azure",
		Service:  "vm",
		SKU:      "Standard_D2s_v3",
		Region:   "eastus",
		Amount:   0.096, // $0.096 per hour
		Unit:     "1 Hour",
	}
	if err := db.InsertPricingEntry(testPrice1); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	testPrice2 := pricing.Price{
		Provider: "azure",
		Service:  "vm",
		SKU:      "Standard_D4s_v3",
		Region:   "eastus",
		Amount:   0.192, // $0.192 per hour
		Unit:     "1 Hour",
	}
	if err := db.InsertPricingEntry(testPrice2); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := NewServiceFabricHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "Service Fabric cluster with single node type",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
				"node_type": []interface{}{
					map[string]interface{}{
						"vm_size":           "Standard_D2s_v3",
						"vm_instance_count": 3,
					},
				},
			},
			wantFound:      true,
			wantCost:       0.096 * 730 * 3, // 3 nodes
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "Service Fabric cluster with multiple node types",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
				"node_type": []interface{}{
					map[string]interface{}{
						"vm_size":           "Standard_D2s_v3",
						"vm_instance_count": 2,
					},
					map[string]interface{}{
						"vm_size":           "Standard_D4s_v3",
						"vm_instance_count": 1,
					},
				},
			},
			wantFound:      true,
			wantCost:       (0.096 * 730 * 2) + (0.192 * 730 * 1), // 2 nodes + 1 node
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "Service Fabric cluster with single node type object (not array)",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
				"node_type": map[string]interface{}{
					"vm_size":           "Standard_D2s_v3",
					"vm_instance_count": 5,
				},
			},
			wantFound:      true,
			wantCost:       0.096 * 730 * 5, // 5 nodes
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "Service Fabric cluster with hardware_profile",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
				"node_type": []interface{}{
					map[string]interface{}{
						"hardware_profile": map[string]interface{}{
							"vm_size": "Standard_D2s_v3",
						},
						"vm_instance_count": 2,
					},
				},
			},
			wantFound:      true,
			wantCost:       0.096 * 730 * 2, // 2 nodes
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "Service Fabric cluster with instance_count (alternative field)",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
				"node_type": []interface{}{
					map[string]interface{}{
						"vm_size":        "Standard_D2s_v3",
						"instance_count": 4,
					},
				},
			},
			wantFound:      true,
			wantCost:       0.096 * 730 * 4, // 4 nodes
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "Service Fabric cluster without node count (defaults to 1)",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
				"node_type": []interface{}{
					map[string]interface{}{
						"vm_size": "Standard_D2s_v3",
					},
				},
			},
			wantFound:      true,
			wantCost:       0.096 * 730, // 1 node (default)
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "Service Fabric cluster without node_type",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "Service Fabric cluster with empty node_type",
			resourceConfig: map[string]interface{}{
				"location":  "eastus",
				"node_type": []interface{}{},
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "Service Fabric cluster with node type missing vm_size",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
				"node_type": []interface{}{
					map[string]interface{}{
						"vm_instance_count": 3,
					},
				},
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "Service Fabric cluster with pricing not found",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
				"node_type": []interface{}{
					map[string]interface{}{
						"vm_size":           "Standard_NonExistent",
						"vm_instance_count": 2,
					},
				},
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "default location when not specified",
			resourceConfig: map[string]interface{}{
				"node_type": []interface{}{
					map[string]interface{}{
						"vm_size":           "Standard_D2s_v3",
						"vm_instance_count": 2,
					},
				},
			},
			wantFound:      true,
			wantCost:       0.096 * 730 * 2,
			wantConfidence: handlers.ConfidenceExact,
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

				if estimate.Confidence != tt.wantConfidence {
					t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
				}
			}
		})
	}
}

func TestServiceFabricHandler_extractNodeTypes(t *testing.T) {
	handler := NewServiceFabricHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCount      int
		wantOK         bool
	}{
		{
			name: "node_type as array",
			resourceConfig: map[string]interface{}{
				"node_type": []interface{}{
					map[string]interface{}{
						"vm_size":           "Standard_D2s_v3",
						"vm_instance_count": 2,
					},
					map[string]interface{}{
						"vm_size":           "Standard_D4s_v3",
						"vm_instance_count": 1,
					},
				},
			},
			wantCount: 2,
			wantOK:    true,
		},
		{
			name: "node_type as single object",
			resourceConfig: map[string]interface{}{
				"node_type": map[string]interface{}{
					"vm_size":           "Standard_D2s_v3",
					"vm_instance_count": 3,
				},
			},
			wantCount: 1,
			wantOK:    true,
		},
		{
			name: "node_type missing",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			wantCount: 0,
			wantOK:    false,
		},
		{
			name: "node_type with empty array",
			resourceConfig: map[string]interface{}{
				"node_type": []interface{}{},
			},
			wantCount: 0,
			wantOK:    false,
		},
		{
			name: "node_type with missing vm_size",
			resourceConfig: map[string]interface{}{
				"node_type": []interface{}{
					map[string]interface{}{
						"vm_instance_count": 2,
					},
				},
			},
			wantCount: 0,
			wantOK:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := handler.extractNodeTypes(tt.resourceConfig)
			if ok != tt.wantOK {
				t.Errorf("extractNodeTypes() ok = %v, want %v", ok, tt.wantOK)
			}
			if len(got) != tt.wantCount {
				t.Errorf("extractNodeTypes() count = %v, want %v", len(got), tt.wantCount)
			}
		})
	}
}

func TestServiceFabricHandler_parseNodeType(t *testing.T) {
	handler := NewServiceFabricHandler()

	tests := []struct {
		name      string
		nodeType  map[string]interface{}
		wantSize  string
		wantCount int
	}{
		{
			name: "vm_size and vm_instance_count",
			nodeType: map[string]interface{}{
				"vm_size":           "Standard_D2s_v3",
				"vm_instance_count": 5,
			},
			wantSize:  "Standard_D2s_v3",
			wantCount: 5,
		},
		{
			name: "vm_size and instance_count",
			nodeType: map[string]interface{}{
				"vm_size":        "Standard_D2s_v3",
				"instance_count": 3,
			},
			wantSize:  "Standard_D2s_v3",
			wantCount: 3,
		},
		{
			name: "vm_size and count",
			nodeType: map[string]interface{}{
				"vm_size": "Standard_D2s_v3",
				"count":   2,
			},
			wantSize:  "Standard_D2s_v3",
			wantCount: 2,
		},
		{
			name: "hardware_profile with vm_size",
			nodeType: map[string]interface{}{
				"hardware_profile": map[string]interface{}{
					"vm_size": "Standard_D2s_v3",
				},
				"vm_instance_count": 4,
			},
			wantSize:  "Standard_D2s_v3",
			wantCount: 4,
		},
		{
			name: "no count specified (defaults to 1)",
			nodeType: map[string]interface{}{
				"vm_size": "Standard_D2s_v3",
			},
			wantSize:  "Standard_D2s_v3",
			wantCount: 1,
		},
		{
			name: "no vm_size",
			nodeType: map[string]interface{}{
				"vm_instance_count": 3,
			},
			wantSize:  "",
			wantCount: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.parseNodeType(tt.nodeType)
			if got.VMSize != tt.wantSize {
				t.Errorf("parseNodeType() VMSize = %v, want %v", got.VMSize, tt.wantSize)
			}
			if got.InstanceCount != tt.wantCount {
				t.Errorf("parseNodeType() InstanceCount = %v, want %v", got.InstanceCount, tt.wantCount)
			}
		})
	}
}

func TestServiceFabricHandler_extractLocation(t *testing.T) {
	handler := NewServiceFabricHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           string
	}{
		{
			name: "location from location attribute",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			want: "eastus",
		},
		{
			name: "location from provider config",
			resourceConfig: map[string]interface{}{
				"provider": map[string]interface{}{
					"location": "westus2",
				},
			},
			want: "westus2",
		},
		{
			name: "no location specified",
			resourceConfig: map[string]interface{}{
				"node_type": []interface{}{},
			},
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.extractLocation(tt.resourceConfig)
			if got != tt.want {
				t.Errorf("extractLocation() = %v, want %v", got, tt.want)
			}
		})
	}
}
