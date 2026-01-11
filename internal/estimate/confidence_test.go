package estimate

import (
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
)

func TestCalculateConfidence(t *testing.T) {
	tests := []struct {
		name      string
		estimates []ResourceEstimate
		want      handlers.Confidence
	}{
		{
			name: "all exact",
			estimates: []ResourceEstimate{
				{Estimate: &handlers.Estimate{Confidence: handlers.ConfidenceExact}},
				{Estimate: &handlers.Estimate{Confidence: handlers.ConfidenceExact}},
			},
			want: handlers.ConfidenceExact,
		},
		{
			name: "mixed exact and estimate",
			estimates: []ResourceEstimate{
				{Estimate: &handlers.Estimate{Confidence: handlers.ConfidenceExact}},
				{Estimate: &handlers.Estimate{Confidence: handlers.ConfidenceEstimate}},
			},
			want: handlers.ConfidenceEstimate,
		},
		{
			name: "has unknown",
			estimates: []ResourceEstimate{
				{Estimate: &handlers.Estimate{Confidence: handlers.ConfidenceExact}},
				{Estimate: &handlers.Estimate{Confidence: handlers.ConfidenceUnknown}},
			},
			want: handlers.ConfidenceUnknown,
		},
		{
			name:      "empty estimates",
			estimates: []ResourceEstimate{},
			want:      handlers.ConfidenceUnknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalculateConfidence(tt.estimates)
			if got != tt.want {
				t.Errorf("CalculateConfidence() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAggregateConfidence(t *testing.T) {
	tests := []struct {
		name        string
		confidences []handlers.Confidence
		want        handlers.Confidence
	}{
		{
			name:        "all exact",
			confidences: []handlers.Confidence{handlers.ConfidenceExact, handlers.ConfidenceExact},
			want:        handlers.ConfidenceExact,
		},
		{
			name:        "mixed exact and estimate",
			confidences: []handlers.Confidence{handlers.ConfidenceExact, handlers.ConfidenceEstimate},
			want:        handlers.ConfidenceEstimate,
		},
		{
			name:        "has unknown",
			confidences: []handlers.Confidence{handlers.ConfidenceExact, handlers.ConfidenceUnknown},
			want:        handlers.ConfidenceUnknown,
		},
		{
			name:        "empty confidences",
			confidences: []handlers.Confidence{},
			want:        handlers.ConfidenceUnknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := AggregateConfidence(tt.confidences)
			if got != tt.want {
				t.Errorf("AggregateConfidence() = %v, want %v", got, tt.want)
			}
		})
	}
}
