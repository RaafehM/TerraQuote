package examples

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
)

// Example of a table-driven handler test.
func TestExampleHandler(t *testing.T) {
	handler := NewExampleHandler()

	tests := []struct {
		name    string
		cfg     map[string]interface{}
		wantErr bool
	}{
		{"basic", map[string]interface{}{"instance_type": "t3.micro", "region": "us-east-1"}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := handler.EstimateCost(context.Background(), tt.cfg, nil)
			if tt.wantErr && err == nil {
				t.Fatalf("expected error")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != nil && got.Confidence == handlers.ConfidenceUnknown {
				t.Fatalf("expected non-unknown confidence")
			}
		})
	}
}
