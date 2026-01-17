//go:build unit
// +build unit

package estimate_test

import (
	"testing"

	"github.com/raafeh/terraquote/internal/estimate"
	"github.com/raafeh/terraquote/internal/handlers"
)

func TestCalculateConfidence(t *testing.T) {
	tests := []struct {
		name      string
		estimates []estimate.ResourceEstimate
		want      handlers.Confidence
	}{
		{
			name: "all exact",
			estimates: []estimate.ResourceEstimate{
				{Estimate: &handlers.Estimate{Confidence: handlers.ConfidenceExact}},
				{Estimate: &handlers.Estimate{Confidence: handlers.ConfidenceExact}},
			},
			want: handlers.ConfidenceExact,
		},
		{
			name: "mixed exact and estimate",
			estimates: []estimate.ResourceEstimate{
				{Estimate: &handlers.Estimate{Confidence: handlers.ConfidenceExact}},
				{Estimate: &handlers.Estimate{Confidence: handlers.ConfidenceEstimate}},
			},
			want: handlers.ConfidenceEstimate,
		},
		{
			name: "has unknown",
			estimates: []estimate.ResourceEstimate{
				{Estimate: &handlers.Estimate{Confidence: handlers.ConfidenceExact}},
				{Estimate: &handlers.Estimate{Confidence: handlers.ConfidenceUnknown}},
			},
			want: handlers.ConfidenceUnknown,
		},
		{
			name:      "empty estimates",
			estimates: []estimate.ResourceEstimate{},
			want:      handlers.ConfidenceUnknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := estimate.CalculateConfidence(tt.estimates)
			if got != tt.want {
				t.Errorf("estimate.CalculateConfidence() = %v, want %v", got, tt.want)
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
			got := estimate.AggregateConfidence(tt.confidences)
			if got != tt.want {
				t.Errorf("estimate.AggregateConfidence() = %v, want %v", got, tt.want)
			}
		})
	}
}
