package aws

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewEMRHandler(t *testing.T) {
	handler := NewEMRHandler()

	if handler == nil {
		t.Fatal("NewEMRHandler() returned nil")
	}

	if handler.ResourceType() != "aws_emr_cluster" {
		t.Errorf("ResourceType() = %v, want aws_emr_cluster", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	expectedKeys := []string{"master_instance_type", "core_instance_type", "region"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}

	// Test UsageCostKeys
	usageCostKeys := handler.UsageCostKeys()
	expectedUsageCostKeys := []string{"task_instance_hours"}
	if len(usageCostKeys) != len(expectedUsageCostKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedUsageCostKeys))
	}

	for i, key := range usageCostKeys {
		if key != expectedUsageCostKeys[i] {
			t.Errorf("UsageCostKeys()[%d] = %v, want %v", i, key, expectedUsageCostKeys[i])
		}
	}
}

func TestEMRHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := NewEMRHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid EMR cluster with master and core instances",
			resourceConfig: map[string]interface{}{
				"master_instance_type": "m5.xlarge",
				"core_instance_type":   "m5.large",
				"core_instance_count":  3,
				"region":               "us-east-1",
			},
			wantCost:       0.0, // Will be calculated (should be > 0)
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "EMR cluster with master_instance_group block",
			resourceConfig: map[string]interface{}{
				"master_instance_group": map[string]interface{}{
					"instance_type": "m5.xlarge",
				},
				"core_instance_group": map[string]interface{}{
					"instance_type":  "m5.large",
					"instance_count": 2,
				},
				"region": "us-east-1",
			},
			wantCost:       0.0,
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "EMR cluster with instance_groups array",
			resourceConfig: map[string]interface{}{
				"instance_groups": []interface{}{
					map[string]interface{}{
						"instance_role": "master",
						"instance_type": "m5.xlarge",
					},
					map[string]interface{}{
						"instance_role":  "core",
						"instance_type":  "m5.large",
						"instance_count": 4,
					},
				},
				"region": "us-east-1",
			},
			wantCost:       0.0,
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "EMR cluster with task instances",
			resourceConfig: map[string]interface{}{
				"master_instance_type": "m5.xlarge",
				"core_instance_type":   "m5.large",
				"core_instance_count":  2,
				"task_instance_type":   "m5.large",
				"task_instance_count":  2,
				"region":               "us-east-1",
			},
			wantCost:       0.0,
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "missing master_instance_type",
			resourceConfig: map[string]interface{}{
				"core_instance_type": "m5.large",
				"region":             "us-east-1",
			},
			wantCost:       0.0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "missing core_instance_type",
			resourceConfig: map[string]interface{}{
				"master_instance_type": "m5.xlarge",
				"region":               "us-east-1",
			},
			wantCost:       0.0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "missing region defaults to us-east-1",
			resourceConfig: map[string]interface{}{
				"master_instance_type": "m5.xlarge",
				"core_instance_type":   "m5.large",
				"core_instance_count":  2,
			},
			wantCost:       0.0,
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
				t.Fatal("EstimateCost() returned nil estimate")
			}

			// For valid configurations, cost should be > 0 (includes EMR surcharge)
			if tt.name != "missing master_instance_type" && tt.name != "missing core_instance_type" {
				if estimate.Cost <= 0 {
					t.Errorf("EstimateCost() Cost = %v, want > 0", estimate.Cost)
				}
			}

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}
		})
	}
}

func TestEMRHandler_extractMasterInstanceType(t *testing.T) {
	handler := NewEMRHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantType       string
		wantOk         bool
	}{
		{
			name: "master_instance_type as direct attribute",
			resourceConfig: map[string]interface{}{
				"master_instance_type": "m5.xlarge",
			},
			wantType: "m5.xlarge",
			wantOk:   true,
		},
		{
			name: "master_instance_type from master_instance_group",
			resourceConfig: map[string]interface{}{
				"master_instance_group": map[string]interface{}{
					"instance_type": "m5.2xlarge",
				},
			},
			wantType: "m5.2xlarge",
			wantOk:   true,
		},
		{
			name: "master_instance_type from instance_groups array",
			resourceConfig: map[string]interface{}{
				"instance_groups": []interface{}{
					map[string]interface{}{
						"instance_role": "master",
						"instance_type": "m5.xlarge",
					},
				},
			},
			wantType: "m5.xlarge",
			wantOk:   true,
		},
		{
			name: "missing master instance type",
			resourceConfig: map[string]interface{}{
				"core_instance_type": "m5.large",
			},
			wantType: "",
			wantOk:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := handler.extractMasterInstanceType(tt.resourceConfig)
			if got != tt.wantType || ok != tt.wantOk {
				t.Errorf("extractMasterInstanceType() = (%v, %v), want (%v, %v)", got, ok, tt.wantType, tt.wantOk)
			}
		})
	}
}

func TestEMRHandler_extractCoreInstanceTypeAndCount(t *testing.T) {
	handler := NewEMRHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantType       string
		wantCount      int
	}{
		{
			name: "core_instance_type and count as direct attributes",
			resourceConfig: map[string]interface{}{
				"core_instance_type":  "m5.large",
				"core_instance_count": 3,
			},
			wantType:  "m5.large",
			wantCount: 3,
		},
		{
			name: "core_instance_type from core_instance_group",
			resourceConfig: map[string]interface{}{
				"core_instance_group": map[string]interface{}{
					"instance_type":  "m5.xlarge",
					"instance_count": 2,
				},
			},
			wantType:  "m5.xlarge",
			wantCount: 2,
		},
		{
			name: "core_instance_type from instance_groups array",
			resourceConfig: map[string]interface{}{
				"instance_groups": []interface{}{
					map[string]interface{}{
						"instance_role":  "core",
						"instance_type":  "m5.large",
						"instance_count": 4,
					},
				},
			},
			wantType:  "m5.large",
			wantCount: 4,
		},
		{
			name: "default count to 1 when not specified",
			resourceConfig: map[string]interface{}{
				"core_instance_type": "m5.large",
			},
			wantType:  "m5.large",
			wantCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotType, gotCount := handler.extractCoreInstanceTypeAndCount(tt.resourceConfig)
			if gotType != tt.wantType || gotCount != tt.wantCount {
				t.Errorf("extractCoreInstanceTypeAndCount() = (%v, %v), want (%v, %v)", gotType, gotCount, tt.wantType, tt.wantCount)
			}
		})
	}
}

func TestEMRHandler_extractTaskInstanceTypeAndCount(t *testing.T) {
	handler := NewEMRHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantType       string
		wantCount      int
	}{
		{
			name: "task_instance_type and count as direct attributes",
			resourceConfig: map[string]interface{}{
				"task_instance_type":  "m5.large",
				"task_instance_count": 2,
			},
			wantType:  "m5.large",
			wantCount: 2,
		},
		{
			name: "task_instance_type from task_instance_group",
			resourceConfig: map[string]interface{}{
				"task_instance_group": map[string]interface{}{
					"instance_type":  "m5.xlarge",
					"instance_count": 3,
				},
			},
			wantType:  "m5.xlarge",
			wantCount: 3,
		},
		{
			name: "task_instance_type from instance_groups array",
			resourceConfig: map[string]interface{}{
				"instance_groups": []interface{}{
					map[string]interface{}{
						"instance_role":  "task",
						"instance_type":  "m5.large",
						"instance_count": 5,
					},
				},
			},
			wantType:  "m5.large",
			wantCount: 5,
		},
		{
			name: "no task instances",
			resourceConfig: map[string]interface{}{
				"core_instance_type": "m5.large",
			},
			wantType:  "",
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotType, gotCount := handler.extractTaskInstanceTypeAndCount(tt.resourceConfig)
			if gotType != tt.wantType || gotCount != tt.wantCount {
				t.Errorf("extractTaskInstanceTypeAndCount() = (%v, %v), want (%v, %v)", gotType, gotCount, tt.wantType, tt.wantCount)
			}
		})
	}
}
