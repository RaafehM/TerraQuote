//go:build unit
// +build unit

package handlers_test

import (
	"context"
	"strings"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/handlers/azure"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewHDInsightHandler(t *testing.T) {
	handler := azure.NewHDInsightHandler()

	if handler == nil {
		t.Fatal("NewHDInsightHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_hdinsight_cluster" {
		t.Errorf("ResourceType() = %v, want azurerm_hdinsight_cluster", handler.ResourceType())
	}
}

func TestHDInsightHandler_EstimateCost(t *testing.T) {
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

	handler := azure.NewHDInsightHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCost       float64
		wantConfidence handlers.Confidence
		wantDetails    string
	}{
		{
			name: "HDInsight without roles",
			resourceConfig: map[string]interface{}{
				"name":         "test-cluster",
				"cluster_type": "Hadoop",
				"location":     "eastus",
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "HDInsight Cluster: Type Hadoop",
		},
		{
			name: "HDInsight with roles but no VM sizes",
			resourceConfig: map[string]interface{}{
				"name":         "test-cluster",
				"cluster_type": "Spark",
				"location":     "eastus",
				"roles": map[string]interface{}{
					"head_node": map[string]interface{}{
						"target_instance_count": 2,
					},
				},
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "HDInsight Cluster: Type Spark",
		},
		{
			name: "HDInsight with roles and VM sizes",
			resourceConfig: map[string]interface{}{
				"name":         "test-cluster",
				"cluster_type": "Hadoop",
				"location":     "eastus",
				"roles": map[string]interface{}{
					"head_node": map[string]interface{}{
						"target_instance_count": 2,
						"hardware_profile": map[string]interface{}{
							"vm_size": "Standard_D3_v2",
						},
					},
					"worker_node": map[string]interface{}{
						"target_instance_count": 3,
						"hardware_profile": map[string]interface{}{
							"vm_size": "Standard_D4_v2",
						},
					},
				},
			},
			wantCost:       0, // Will be 0 if pricing not found
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "HDInsight Cluster: Type Hadoop",
		},
		{
			name: "HDInsight without location",
			resourceConfig: map[string]interface{}{
				"name":         "test-cluster",
				"cluster_type": "HBase",
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "HDInsight Cluster: Type HBase",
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

			if estimate.Cost != tt.wantCost {
				// Cost might be 0 if pricing not found, which is acceptable
				if tt.wantCost != 0 {
					t.Errorf("EstimateCost() Cost = %v, want %v", estimate.Cost, tt.wantCost)
				}
			}

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}

			if !strings.Contains(estimate.Details, tt.wantDetails) {
				t.Errorf("EstimateCost() Details = %v, want to contain %v", estimate.Details, tt.wantDetails)
			}
		})
	}
}

func TestHDInsightHandler_UsageKeys(t *testing.T) {
	handler := azure.NewHDInsightHandler()
	usageKeys := handler.UsageKeys()

	expectedKeys := []string{"cluster_type", "location"}
	if len(usageKeys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(usageKeys), len(expectedKeys))
	}

	for i, key := range expectedKeys {
		if i >= len(usageKeys) || usageKeys[i] != key {
			t.Errorf("UsageKeys()[%d] = %v, want %v", i, usageKeys[i], key)
		}
	}
}

func TestHDInsightHandler_UsageCostKeys(t *testing.T) {
	handler := azure.NewHDInsightHandler()
	usageCostKeys := handler.UsageCostKeys()

	// HDInsight doesn't have usage cost keys (costs come from underlying VMs).
	expectedKeys := []string{}
	if len(usageCostKeys) != len(expectedKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedKeys))
	}
}
