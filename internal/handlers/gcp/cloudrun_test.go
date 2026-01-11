package gcp

import (
	"context"
	"strings"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewCloudRunHandler(t *testing.T) {
	handler := NewCloudRunHandler()

	if handler == nil {
		t.Fatal("NewCloudRunHandler() returned nil")
	}

	if handler.ResourceType() != "google_cloud_run_service" {
		t.Errorf("ResourceType() = %v, want google_cloud_run_service", handler.ResourceType())
	}
}

func TestCloudRunHandler_EstimateCost(t *testing.T) {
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

	handler := NewCloudRunHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
		skipUsageCheck bool // Skip usage-based check for error cases
	}{
		{
			name: "Cloud Run with CPU and memory in template",
			resourceConfig: map[string]interface{}{
				"template": map[string]interface{}{
					"containers": []interface{}{
						map[string]interface{}{
							"resources": map[string]interface{}{
								"limits": map[string]interface{}{
									"cpu":    "1",
									"memory": "512Mi",
								},
							},
						},
					},
				},
				"location": "us-central1",
			},
			wantFound:      false, // Returns placeholder
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			skipUsageCheck: false,
		},
		{
			name: "Cloud Run with only CPU",
			resourceConfig: map[string]interface{}{
				"template": map[string]interface{}{
					"containers": []interface{}{
						map[string]interface{}{
							"resources": map[string]interface{}{
								"limits": map[string]interface{}{
									"cpu": "2",
								},
							},
						},
					},
				},
				"location": "us-central1",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			skipUsageCheck: false,
		},
		{
			name: "Cloud Run without CPU or memory",
			resourceConfig: map[string]interface{}{
				"location": "us-central1",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			skipUsageCheck: true, // Error message doesn't mention usage-based when config is missing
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

			// Verify that details mention usage-based costs (unless skipped).
			if !tt.skipUsageCheck && !strings.Contains(estimate.Details, "usage-based") {
				t.Errorf("EstimateCost() Details should mention usage-based costs, got: %s", estimate.Details)
			}
		})
	}
}

func TestCloudRunHandler_extractCPUMemory(t *testing.T) {
	handler := NewCloudRunHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCPU        string
		wantMemory     string
	}{
		{
			name: "CPU and memory in template.containers[0].resources.limits",
			resourceConfig: map[string]interface{}{
				"template": map[string]interface{}{
					"containers": []interface{}{
						map[string]interface{}{
							"resources": map[string]interface{}{
								"limits": map[string]interface{}{
									"cpu":    "1",
									"memory": "512Mi",
								},
							},
						},
					},
				},
			},
			wantCPU:    "1",
			wantMemory: "512Mi",
		},
		{
			name: "CPU and memory in template.resources.limits",
			resourceConfig: map[string]interface{}{
				"template": map[string]interface{}{
					"resources": map[string]interface{}{
						"limits": map[string]interface{}{
							"cpu":    "2",
							"memory": "1Gi",
						},
					},
				},
			},
			wantCPU:    "2",
			wantMemory: "1Gi",
		},
		{
			name: "Only CPU",
			resourceConfig: map[string]interface{}{
				"template": map[string]interface{}{
					"containers": []interface{}{
						map[string]interface{}{
							"resources": map[string]interface{}{
								"limits": map[string]interface{}{
									"cpu": "1",
								},
							},
						},
					},
				},
			},
			wantCPU:    "1",
			wantMemory: "",
		},
		{
			name: "No template",
			resourceConfig: map[string]interface{}{
				"location": "us-central1",
			},
			wantCPU:    "",
			wantMemory: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cpu, memory := handler.extractCPUMemory(tt.resourceConfig)
			if cpu != tt.wantCPU {
				t.Errorf("extractCPUMemory() cpu = %v, want %v", cpu, tt.wantCPU)
			}
			if memory != tt.wantMemory {
				t.Errorf("extractCPUMemory() memory = %v, want %v", memory, tt.wantMemory)
			}
		})
	}
}
