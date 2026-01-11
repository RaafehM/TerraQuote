package azure

import (
	"context"
	"strings"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewCosmosDBHandler(t *testing.T) {
	handler := NewCosmosDBHandler()

	if handler == nil {
		t.Fatal("NewCosmosDBHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_cosmosdb_account" {
		t.Errorf("ResourceType() = %v, want azurerm_cosmosdb_account", handler.ResourceType())
	}
}

func TestCosmosDBHandler_EstimateCost(t *testing.T) {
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

	handler := NewCosmosDBHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "Cosmos DB with kind and consistency policy",
			resourceConfig: map[string]interface{}{
				"kind": "GlobalDocumentDB",
				"consistency_policy": map[string]interface{}{
					"consistency_level": "Session",
				},
				"location": "eastus",
			},
			wantFound:      false, // Returns placeholder
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "Cosmos DB with MongoDB kind",
			resourceConfig: map[string]interface{}{
				"kind":     "MongoDB",
				"location": "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "Cosmos DB with lowercase kind",
			resourceConfig: map[string]interface{}{
				"kind":     "mongodb",
				"location": "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "Cosmos DB without kind",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "Cosmos DB with geo_location",
			resourceConfig: map[string]interface{}{
				"kind": "GlobalDocumentDB",
				"geo_location": []interface{}{
					map[string]interface{}{
						"location": "eastus",
					},
				},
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

			if estimate.Cost != tt.wantCost {
				t.Errorf("EstimateCost() Cost = %v, want %v", estimate.Cost, tt.wantCost)
			}

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}

			// Verify that details mention usage-based costs.
			if !strings.Contains(estimate.Details, "usage-based") {
				t.Errorf("EstimateCost() Details should mention usage-based costs, got: %s", estimate.Details)
			}
		})
	}
}

func TestCosmosDBHandler_extractAPIType(t *testing.T) {
	handler := NewCosmosDBHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           string
	}{
		{
			name: "GlobalDocumentDB kind",
			resourceConfig: map[string]interface{}{
				"kind": "GlobalDocumentDB",
			},
			want: "GlobalDocumentDB",
		},
		{
			name: "MongoDB kind",
			resourceConfig: map[string]interface{}{
				"kind": "MongoDB",
			},
			want: "MongoDB",
		},
		{
			name: "lowercase mongodb",
			resourceConfig: map[string]interface{}{
				"kind": "mongodb",
			},
			want: "MongoDB",
		},
		{
			name: "Table kind",
			resourceConfig: map[string]interface{}{
				"kind": "Table",
			},
			want: "Table",
		},
		{
			name: "Gremlin kind",
			resourceConfig: map[string]interface{}{
				"kind": "Gremlin",
			},
			want: "Gremlin",
		},
		{
			name: "SQL kind (normalized to GlobalDocumentDB)",
			resourceConfig: map[string]interface{}{
				"kind": "sql",
			},
			want: "GlobalDocumentDB",
		},
		{
			name: "no kind",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.extractAPIType(tt.resourceConfig)
			if got != tt.want {
				t.Errorf("extractAPIType() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCosmosDBHandler_extractConsistencyLevel(t *testing.T) {
	handler := NewCosmosDBHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           string
	}{
		{
			name: "Session consistency",
			resourceConfig: map[string]interface{}{
				"consistency_policy": map[string]interface{}{
					"consistency_level": "Session",
				},
			},
			want: "Session",
		},
		{
			name: "Eventual consistency",
			resourceConfig: map[string]interface{}{
				"consistency_policy": map[string]interface{}{
					"consistency_level": "Eventual",
				},
			},
			want: "Eventual",
		},
		{
			name: "lowercase consistency level",
			resourceConfig: map[string]interface{}{
				"consistency_policy": map[string]interface{}{
					"consistency_level": "strong",
				},
			},
			want: "Strong",
		},
		{
			name: "no consistency policy",
			resourceConfig: map[string]interface{}{
				"kind": "GlobalDocumentDB",
			},
			want: "",
		},
		{
			name: "consistency policy without level",
			resourceConfig: map[string]interface{}{
				"consistency_policy": map[string]interface{}{},
			},
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.extractConsistencyLevel(tt.resourceConfig)
			if got != tt.want {
				t.Errorf("extractConsistencyLevel() = %v, want %v", got, tt.want)
			}
		})
	}
}
