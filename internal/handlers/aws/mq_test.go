package aws

import (
	"context"
	"strings"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewMQHandler(t *testing.T) {
	handler := NewMQHandler()

	if handler == nil {
		t.Fatal("NewMQHandler() returned nil")
	}

	if handler.ResourceType() != "aws_mq_broker" {
		t.Errorf("ResourceType() = %v, want aws_mq_broker", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	expectedKeys := []string{"broker_instance_type", "engine_type", "region"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}
}

func TestMQHandler_EstimateCost(t *testing.T) {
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

	handler := NewMQHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCost       float64
		wantConfidence handlers.Confidence
		wantDetails    string
	}{
		{
			name: "valid MQ broker with host_instance_type",
			resourceConfig: map[string]interface{}{
				"host_instance_type": "mq.t3.micro",
				"engine_type":        "ActiveMQ",
				"region":             "us-east-1",
			},
			wantCost:       0.0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "pricing not found",
		},
		{
			name: "valid MQ broker with instance_type",
			resourceConfig: map[string]interface{}{
				"instance_type": "mq.t3.micro",
				"engine_type":   "RabbitMQ",
				"region":        "us-east-1",
			},
			wantCost:       0.0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "pricing not found",
		},
		{
			name: "missing instance type",
			resourceConfig: map[string]interface{}{
				"engine_type": "ActiveMQ",
				"region":      "us-east-1",
			},
			wantCost:       0.0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "missing required attribute",
		},
		{
			name: "default engine type to ActiveMQ",
			resourceConfig: map[string]interface{}{
				"host_instance_type": "mq.t3.micro",
				"region":             "us-east-1",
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

func TestMQHandler_extractInstanceType(t *testing.T) {
	handler := NewMQHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           string
		wantOk         bool
	}{
		{
			name: "host_instance_type present",
			resourceConfig: map[string]interface{}{
				"host_instance_type": "mq.t3.micro",
			},
			want:   "MQ.T3.MICRO",
			wantOk: true,
		},
		{
			name: "instance_type present",
			resourceConfig: map[string]interface{}{
				"instance_type": "mq.t3.small",
			},
			want:   "MQ.T3.SMALL",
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

func TestMQHandler_extractEngineType(t *testing.T) {
	handler := NewMQHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           string
		wantOk         bool
	}{
		{
			name: "engine_type ActiveMQ",
			resourceConfig: map[string]interface{}{
				"engine_type": "ActiveMQ",
			},
			want:   "ACTIVEMQ",
			wantOk: true,
		},
		{
			name: "engine_type RabbitMQ",
			resourceConfig: map[string]interface{}{
				"engine_type": "RabbitMQ",
			},
			want:   "RABBITMQ",
			wantOk: true,
		},
		{
			name: "engine_type with dash",
			resourceConfig: map[string]interface{}{
				"engine_type": "Active-MQ",
			},
			want:   "ACTIVE_MQ",
			wantOk: true,
		},
		{
			name:           "no engine type",
			resourceConfig: map[string]interface{}{},
			want:           "",
			wantOk:         false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotOk := handler.extractEngineType(tt.resourceConfig)
			if got != tt.want {
				t.Errorf("extractEngineType() = %v, want %v", got, tt.want)
			}
			if gotOk != tt.wantOk {
				t.Errorf("extractEngineType() ok = %v, want %v", gotOk, tt.wantOk)
			}
		})
	}
}

func TestMQHandler_extractRegion(t *testing.T) {
	handler := NewMQHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           string
	}{
		{
			name: "region in resource config",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			want: "us-east-1",
		},
		{
			name: "region in provider config",
			resourceConfig: map[string]interface{}{
				"provider": map[string]interface{}{
					"region": "us-west-2",
				},
			},
			want: "us-west-2",
		},
		{
			name:           "no region",
			resourceConfig: map[string]interface{}{},
			want:           "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.extractRegion(tt.resourceConfig)
			if got != tt.want {
				t.Errorf("extractRegion() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMQHandler_calculateMonthlyCost(t *testing.T) {
	handler := NewMQHandler()

	tests := []struct {
		name     string
		amount   float64
		unit     string
		want     float64
	}{
		{
			name:   "hourly pricing",
			amount: 0.1,
			unit:   "Hrs",
			want:   73.0,
		},
		{
			name:   "monthly pricing",
			amount: 50.0,
			unit:   "GB-Mo",
			want:   50.0,
		},
		{
			name:   "default to hourly",
			amount: 0.1,
			unit:   "unknown",
			want:   73.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.calculateMonthlyCost(tt.amount, tt.unit)
			if got != tt.want {
				t.Errorf("calculateMonthlyCost() = %v, want %v", got, tt.want)
			}
		})
	}
}
