package aws

import (
	"context"
	"strings"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewMSKHandler(t *testing.T) {
	handler := NewMSKHandler()

	if handler == nil {
		t.Fatal("NewMSKHandler() returned nil")
	}

	if handler.ResourceType() != "aws_msk_cluster" {
		t.Errorf("ResourceType() = %v, want aws_msk_cluster", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	expectedKeys := []string{"instance_type", "broker_count", "region"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}

	usageCostKeys := handler.UsageCostKeys()
	expectedUsageCostKeys := []string{"storage_gb"}
	if len(usageCostKeys) != len(expectedUsageCostKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedUsageCostKeys))
	}
}

func TestMSKHandler_EstimateCost(t *testing.T) {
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

	handler := NewMSKHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCost       float64
		wantConfidence handlers.Confidence
		wantDetails    string
	}{
		{
			name: "valid MSK cluster with broker_node_group_info",
			resourceConfig: map[string]interface{}{
				"broker_node_group_info": map[string]interface{}{
					"instance_type":   "kafka.m5.large",
					"broker_count":    3,
					"ebs_volume_size": 100,
				},
				"region": "us-east-1",
			},
			wantCost:       0.0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "pricing not found",
		},
		{
			name: "missing instance type",
			resourceConfig: map[string]interface{}{
				"broker_node_group_info": map[string]interface{}{
					"broker_count": 2,
				},
				"region": "us-east-1",
			},
			wantCost:       0.0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "missing required attribute",
		},
		{
			name: "default broker count to 1",
			resourceConfig: map[string]interface{}{
				"broker_node_group_info": map[string]interface{}{
					"instance_type": "kafka.m5.large",
				},
				"region": "us-east-1",
			},
			wantCost:       0.0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "pricing not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			estimate, err := handler.EstimateCost(ctx, tt.resourceConfig, lookupEngine)
			if err != nil {
				t.Fatalf("EstimateCost() error = %v", err)
			}

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}

			if !strings.Contains(estimate.Details, tt.wantDetails) && tt.wantDetails != "" {
				t.Errorf("EstimateCost() Details = %v, want containing %v", estimate.Details, tt.wantDetails)
			}
		})
	}
}

func TestMSKHandler_extractInstanceType(t *testing.T) {
	handler := NewMSKHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           string
		wantOk         bool
	}{
		{
			name: "instance type in broker_node_group_info",
			resourceConfig: map[string]interface{}{
				"broker_node_group_info": map[string]interface{}{
					"instance_type": "kafka.m5.large",
				},
			},
			want:   "kafka.m5.large",
			wantOk: true,
		},
		{
			name: "instance type directly",
			resourceConfig: map[string]interface{}{
				"instance_type": "kafka.m5.xlarge",
			},
			want:   "kafka.m5.xlarge",
			wantOk: true,
		},
		{
			name:           "no instance type",
			resourceConfig: map[string]interface{}{},
			want:           "",
			wantOk:         false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotOk := handler.extractInstanceType(tt.resourceConfig)
			if got != tt.want {
				t.Errorf("extractInstanceType() = %v, want %v", got, tt.want)
			}
			if gotOk != tt.wantOk {
				t.Errorf("extractInstanceType() ok = %v, want %v", gotOk, tt.wantOk)
			}
		})
	}
}

func TestMSKHandler_extractBrokerCount(t *testing.T) {
	handler := NewMSKHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           int
		wantOk         bool
	}{
		{
			name: "broker_count in broker_node_group_info",
			resourceConfig: map[string]interface{}{
				"broker_node_group_info": map[string]interface{}{
					"broker_count": 3,
				},
			},
			want:   3,
			wantOk: true,
		},
		{
			name: "number_of_broker_nodes",
			resourceConfig: map[string]interface{}{
				"number_of_broker_nodes": 5,
			},
			want:   5,
			wantOk: true,
		},
		{
			name: "broker_count directly",
			resourceConfig: map[string]interface{}{
				"broker_count": 2,
			},
			want:   2,
			wantOk: true,
		},
		{
			name:           "no broker count",
			resourceConfig: map[string]interface{}{},
			want:           0,
			wantOk:         false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotOk := handler.extractBrokerCount(tt.resourceConfig)
			if got != tt.want {
				t.Errorf("extractBrokerCount() = %v, want %v", got, tt.want)
			}
			if gotOk != tt.wantOk {
				t.Errorf("extractBrokerCount() ok = %v, want %v", gotOk, tt.wantOk)
			}
		})
	}
}
