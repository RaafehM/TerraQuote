package sync

import (
	"fmt"
	"strings"
	"testing"

	"github.com/raafeh/terraquote/internal/pricing"
)

func TestValidatePrice_ValidPrice(t *testing.T) {
	price := pricing.Price{
		Provider: "aws",
		Service:  "ec2",
		SKU:      "t3.medium",
		Region:   "us-east-1",
		Amount:   0.0416,
		Unit:     "per hour",
	}

	errors := ValidatePrice(price)
	if len(errors) != 0 {
		t.Errorf("ValidatePrice() returned %d errors, want 0: %v", len(errors), errors)
	}
}

func TestValidatePrice_MissingProvider(t *testing.T) {
	price := pricing.Price{
		Service: "ec2",
		SKU:     "t3.medium",
		Region:  "us-east-1",
		Amount:  0.0416,
		Unit:    "per hour",
	}

	errors := ValidatePrice(price)
	if len(errors) == 0 {
		t.Error("ValidatePrice() returned no errors, want error for missing provider")
	}
}

func TestValidatePrice_InvalidProvider(t *testing.T) {
	price := pricing.Price{
		Provider: "invalid",
		Service:  "ec2",
		SKU:      "t3.medium",
		Region:   "us-east-1",
		Amount:   0.0416,
		Unit:     "per hour",
	}

	errors := ValidatePrice(price)
	if len(errors) == 0 {
		t.Error("ValidatePrice() returned no errors, want error for invalid provider")
	}
}

func TestValidatePrice_MissingService(t *testing.T) {
	price := pricing.Price{
		Provider: "aws",
		SKU:      "t3.medium",
		Region:   "us-east-1",
		Amount:   0.0416,
		Unit:     "per hour",
	}

	errors := ValidatePrice(price)
	if len(errors) == 0 {
		t.Error("ValidatePrice() returned no errors, want error for missing service")
	}
}

func TestValidatePrice_MissingSKU(t *testing.T) {
	price := pricing.Price{
		Provider: "aws",
		Service:  "ec2",
		Region:   "us-east-1",
		Amount:   0.0416,
		Unit:     "per hour",
	}

	errors := ValidatePrice(price)
	if len(errors) == 0 {
		t.Error("ValidatePrice() returned no errors, want error for missing SKU")
	}
}

func TestValidatePrice_MissingRegion(t *testing.T) {
	price := pricing.Price{
		Provider: "aws",
		Service:  "ec2",
		SKU:      "t3.medium",
		Amount:   0.0416,
		Unit:     "per hour",
	}

	errors := ValidatePrice(price)
	if len(errors) == 0 {
		t.Error("ValidatePrice() returned no errors, want error for missing region")
	}
}

func TestValidatePrice_NegativeAmount(t *testing.T) {
	price := pricing.Price{
		Provider: "aws",
		Service:  "ec2",
		SKU:      "t3.medium",
		Region:   "us-east-1",
		Amount:   -0.0416,
		Unit:     "per hour",
	}

	errors := ValidatePrice(price)
	if len(errors) == 0 {
		t.Error("ValidatePrice() returned no errors, want error for negative amount")
	}
}

func TestValidatePrice_ZeroAmount(t *testing.T) {
	price := pricing.Price{
		Provider: "aws",
		Service:  "ec2",
		SKU:      "t3.medium",
		Region:   "us-east-1",
		Amount:   0,
		Unit:     "per hour",
	}

	errors := ValidatePrice(price)
	// Zero amount is valid (free tier)
	if len(errors) != 0 {
		t.Errorf("ValidatePrice() returned errors for zero amount, want none: %v", errors)
	}
}

func TestValidatePrice_MissingUnit(t *testing.T) {
	price := pricing.Price{
		Provider: "aws",
		Service:  "ec2",
		SKU:      "t3.medium",
		Region:   "us-east-1",
		Amount:   0.0416,
	}

	errors := ValidatePrice(price)
	if len(errors) == 0 {
		t.Error("ValidatePrice() returned no errors, want error for missing unit")
	}
}

func TestValidateSKU_AWS(t *testing.T) {
	tests := []struct {
		name    string
		sku     string
		wantErr bool
	}{
		{"Valid AWS SKU", "t3.medium", false},
		{"Valid AWS SKU with dash", "Standard-D2s-v3", false},
		{"Invalid AWS SKU with space", "t3 medium", true},
		{"Empty SKU", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateSKU("aws", tt.sku)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateSKU() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateSKU_Azure(t *testing.T) {
	tests := []struct {
		name    string
		sku     string
		wantErr bool
	}{
		{"Valid Azure SKU", "Standard_D2s_v3", false},
		{"Valid Azure SKU with space", "D2s v3", false},
		{"Empty SKU", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateSKU("azure", tt.sku)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateSKU() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateSKU_GCP(t *testing.T) {
	tests := []struct {
		name    string
		sku     string
		wantErr bool
	}{
		{"Valid GCP SKU", "n1-standard-1", false},
		{"Valid GCP SKU with dash", "D041-B8A1-6E0B", false},
		{"Invalid GCP SKU with space", "n1 standard 1", true},
		{"Empty SKU", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateSKU("gcp", tt.sku)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateSKU() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateRegion_AWS(t *testing.T) {
	tests := []struct {
		name    string
		region  string
		wantErr bool
	}{
		{"Valid AWS region", "us-east-1", false},
		{"Valid AWS region", "eu-west-1", false},
		{"Invalid AWS region", "invalid", true},
		{"Global region", "global", false},
		{"Empty region", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRegion("aws", tt.region)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateRegion() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateRegion_Azure(t *testing.T) {
	tests := []struct {
		name    string
		region  string
		wantErr bool
	}{
		{"Valid Azure region", "eastus", false},
		{"Valid Azure region", "westus2", false},
		{"Invalid Azure region", "us-east-1", true},
		{"Global region", "global", false},
		{"Empty region", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRegion("azure", tt.region)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateRegion() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateRegion_GCP(t *testing.T) {
	tests := []struct {
		name    string
		region  string
		wantErr bool
	}{
		{"Valid GCP region", "us-central1", false},
		{"Valid GCP region", "europe-west1", false},
		{"Invalid GCP region", "us-east-1", true},
		{"Global region", "global", false},
		{"Empty region", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRegion("gcp", tt.region)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateRegion() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateAmount(t *testing.T) {
	tests := []struct {
		name    string
		amount  float64
		wantErr bool
	}{
		{"Valid amount", 0.0416, false},
		{"Zero amount", 0, false},
		{"Large amount", 1000, false},
		{"Negative amount", -0.0416, true},
		{"Very large amount", 2000000, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateAmount(tt.amount)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateAmount() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidatePriceBatch(t *testing.T) {
	prices := []pricing.Price{
		{
			Provider: "aws",
			Service:  "ec2",
			SKU:      "t3.medium",
			Region:   "us-east-1",
			Amount:   0.0416,
			Unit:     "per hour",
		},
		{
			Provider: "aws",
			Service:  "ec2",
			SKU:      "t3.large",
			Region:   "us-east-1",
			Amount:   0.0832,
			Unit:     "per hour",
		},
		{
			Provider: "invalid",
			Service:  "ec2",
			SKU:      "t3.xlarge",
			Region:   "us-east-1",
			Amount:   0.1664,
			Unit:     "per hour",
		},
	}

	errors := ValidatePriceBatch(prices)
	if len(errors) == 0 {
		t.Error("ValidatePriceBatch() returned no errors, want errors for invalid entry")
	}

	if len(errors) != 1 {
		t.Errorf("ValidatePriceBatch() returned errors for %d entries, want 1", len(errors))
	}

	if _, ok := errors[2]; !ok {
		t.Error("ValidatePriceBatch() should have error for entry at index 2")
	}
}

func TestHasValidationErrors(t *testing.T) {
	tests := []struct {
		name    string
		errors  map[int][]error
		want    bool
	}{
		{"No errors", map[int][]error{}, false},
		{"Has errors", map[int][]error{0: {fmt.Errorf("test error")}}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := HasValidationErrors(tt.errors)
			if result != tt.want {
				t.Errorf("HasValidationErrors() = %v, want %v", result, tt.want)
			}
		})
	}
}

func TestFormatValidationErrors(t *testing.T) {
	errors := map[int][]error{
		0: {&ValidationError{Field: "provider", Message: "invalid provider", Value: "invalid"}},
		1: {&ValidationError{Field: "amount", Message: "negative amount", Value: -1.0}},
	}

	formatted := FormatValidationErrors(errors)
	if formatted == "" {
		t.Error("FormatValidationErrors() returned empty string, want formatted errors")
	}

	if !strings.Contains(formatted, "Entry 0") {
		t.Error("FormatValidationErrors() missing entry 0")
	}
	if !strings.Contains(formatted, "Entry 1") {
		t.Error("FormatValidationErrors() missing entry 1")
	}
}

func TestValidationError_Error(t *testing.T) {
	err := &ValidationError{
		Field:   "provider",
		Message: "invalid provider",
		Value:   "invalid",
	}

	errorMsg := err.Error()
	if errorMsg == "" {
		t.Error("ValidationError.Error() returned empty string")
	}

	if !strings.Contains(errorMsg, "provider") {
		t.Error("ValidationError.Error() missing field name")
	}
	if !strings.Contains(errorMsg, "invalid provider") {
		t.Error("ValidationError.Error() missing message")
	}
}
