package pricing

import (
	"testing"
)

// TestProviderConstants validates that provider constants are defined correctly.
func TestProviderConstants(t *testing.T) {
	tests := []struct {
		name     string
		provider Provider
		want     string
	}{
		{
			name:     "AWS provider",
			provider: ProviderAWS,
			want:     "aws",
		},
		{
			name:     "Azure provider",
			provider: ProviderAzure,
			want:     "azure",
		},
		{
			name:     "GCP provider",
			provider: ProviderGCP,
			want:     "gcp",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.provider) != tt.want {
				t.Errorf("Provider = %v, want %v", tt.provider, tt.want)
			}
		})
	}
}

// TestPriceStructure validates that the Price struct can be created.
func TestPriceStructure(t *testing.T) {
	price := Price{
		Provider: "aws",
		Service:  "ec2",
		SKU:      "t3.medium",
		Region:   "us-east-1",
		Amount:   0.0416,
		Unit:     "per hour",
	}

	if price.Provider != "aws" {
		t.Errorf("Price.Provider = %v, want aws", price.Provider)
	}
	if price.Service != "ec2" {
		t.Errorf("Price.Service = %v, want ec2", price.Service)
	}
	if price.Amount != 0.0416 {
		t.Errorf("Price.Amount = %v, want 0.0416", price.Amount)
	}
}

// TestPackageStructure validates that the package structure is correct.
func TestPackageStructure(t *testing.T) {
	// If this test runs, the package structure is valid.
	// This ensures the directory structure and package organization is correct.
}
