//go:build unit
// +build unit

package pricing_test

import (
	"errors"
	"testing"

	"github.com/raafeh/terraquote/internal/pricing"
)

func TestError_Error(t *testing.T) {
	tests := []struct {
		name    string
		err     *pricing.Error
		wantMsg string
	}{
		{
			name: "error with message",
			err: &pricing.Error{
				Type:    pricing.ErrorTypeCache,
				Message: "cache unavailable",
			},
			wantMsg: "cache unavailable",
		},
		{
			name: "error without message but with components",
			err: &pricing.Error{
				Type:     pricing.ErrorTypeNotFound,
				Provider: "aws",
				Service:  "ec2",
				SKU:      "t3.micro",
				Region:   "us-east-1",
			},
			wantMsg: "not_found error",
		},
		{
			name: "error with underlying error",
			err: &pricing.Error{
				Type:    pricing.ErrorTypeAPI,
				Message: "API error",
				Err:     errors.New("connection timeout"),
			},
			wantMsg: "API error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.err.Error()
			if got == "" {
				t.Error("pricing.Error() returned empty string")
			}
			// Just verify it's not empty and contains expected content.
			if tt.err.Message != "" && got != tt.err.Message {
				t.Errorf("pricing.Error() = %v, want %v", got, tt.err.Message)
			}
		})
	}
}

func TestError_Unwrap(t *testing.T) {
	underlying := errors.New("underlying error")
	err := &pricing.Error{
		Type:    pricing.ErrorTypeCache,
		Message: "cache error",
		Err:     underlying,
	}

	got := err.Unwrap()
	if got != underlying {
		t.Errorf("Unwrap() = %v, want %v", got, underlying)
	}

	// Test with no underlying error.
	err2 := &pricing.Error{
		Type:    pricing.ErrorTypeNotFound,
		Message: "not found",
	}
	if err2.Unwrap() != nil {
		t.Error("Unwrap() should return nil when no underlying error")
	}
}

func TestNewCacheError(t *testing.T) {
	underlying := errors.New("database connection failed")
	err := pricing.NewCacheError("aws", "ec2", "t3.micro", "us-east-1", underlying)

	if err.Type != pricing.ErrorTypeCache {
		t.Errorf("Type = %v, want %v", err.Type, pricing.ErrorTypeCache)
	}
	if err.Provider != "aws" {
		t.Errorf("Provider = %v, want aws", err.Provider)
	}
	if err.Service != "ec2" {
		t.Errorf("Service = %v, want ec2", err.Service)
	}
	if err.SKU != "t3.micro" {
		t.Errorf("SKU = %v, want t3.micro", err.SKU)
	}
	if err.Region != "us-east-1" {
		t.Errorf("Region = %v, want us-east-1", err.Region)
	}
	if err.Err != underlying {
		t.Errorf("Err = %v, want %v", err.Err, underlying)
	}
	if err.Message == "" {
		t.Error("Message should not be empty")
	}
}

func TestNewAPIError(t *testing.T) {
	underlying := errors.New("API request failed")
	err := pricing.NewAPIError("azure", "vm", "Standard_B1s", "eastus", underlying)

	if err.Type != pricing.ErrorTypeAPI {
		t.Errorf("Type = %v, want %v", err.Type, pricing.ErrorTypeAPI)
	}
	if err.Provider != "azure" {
		t.Errorf("Provider = %v, want azure", err.Provider)
	}
	if err.Message == "" {
		t.Error("Message should not be empty")
	}
}

func TestNewNotFoundError(t *testing.T) {
	err := pricing.NewNotFoundError("gcp", "compute", "n1-standard-1", "us-central1")

	if err.Type != pricing.ErrorTypeNotFound {
		t.Errorf("Type = %v, want %v", err.Type, pricing.ErrorTypeNotFound)
	}
	if err.Provider != "gcp" {
		t.Errorf("Provider = %v, want gcp", err.Provider)
	}
	if err.Message == "" {
		t.Error("Message should not be empty")
	}
}

func TestNewValidationError(t *testing.T) {
	underlying := errors.New("invalid provider")
	err := pricing.NewValidationError("provider must be one of: aws, azure, gcp", underlying)

	if err.Type != pricing.ErrorTypeValidation {
		t.Errorf("Type = %v, want %v", err.Type, pricing.ErrorTypeValidation)
	}
	if err.Message != "provider must be one of: aws, azure, gcp" {
		t.Errorf("Message = %v, want validation message", err.Message)
	}
}

func TestIsCacheError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{
			name: "cache error",
			err:  pricing.NewCacheError("aws", "ec2", "t3.micro", "us-east-1", nil),
			want: true,
		},
		{
			name: "API error",
			err:  pricing.NewAPIError("aws", "ec2", "t3.micro", "us-east-1", nil),
			want: false,
		},
		{
			name: "not found error",
			err:  pricing.NewNotFoundError("aws", "ec2", "t3.micro", "us-east-1"),
			want: false,
		},
		{
			name: "nil error",
			err:  nil,
			want: false,
		},
		{
			name: "non-pricing error",
			err:  errors.New("some other error"),
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := pricing.IsCacheError(tt.err)
			if got != tt.want {
				t.Errorf("pricing.IsCacheError() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsAPIError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{
			name: "API error",
			err:  pricing.NewAPIError("aws", "ec2", "t3.micro", "us-east-1", nil),
			want: true,
		},
		{
			name: "cache error",
			err:  pricing.NewCacheError("aws", "ec2", "t3.micro", "us-east-1", nil),
			want: false,
		},
		{
			name: "nil error",
			err:  nil,
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := pricing.IsAPIError(tt.err)
			if got != tt.want {
				t.Errorf("pricing.IsAPIError() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsNotFoundError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{
			name: "not found error",
			err:  pricing.NewNotFoundError("aws", "ec2", "t3.micro", "us-east-1"),
			want: true,
		},
		{
			name: "cache error",
			err:  pricing.NewCacheError("aws", "ec2", "t3.micro", "us-east-1", nil),
			want: false,
		},
		{
			name: "nil error",
			err:  nil,
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := pricing.IsNotFoundError(tt.err)
			if got != tt.want {
				t.Errorf("pricing.IsNotFoundError() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsValidationError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{
			name: "validation error",
			err:  pricing.NewValidationError("invalid provider", nil),
			want: true,
		},
		{
			name: "cache error",
			err:  pricing.NewCacheError("aws", "ec2", "t3.micro", "us-east-1", nil),
			want: false,
		},
		{
			name: "nil error",
			err:  nil,
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := pricing.IsValidationError(tt.err)
			if got != tt.want {
				t.Errorf("pricing.IsValidationError() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetErrorType(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want pricing.ErrorType
	}{
		{
			name: "cache error",
			err:  pricing.NewCacheError("aws", "ec2", "t3.micro", "us-east-1", nil),
			want: pricing.ErrorTypeCache,
		},
		{
			name: "API error",
			err:  pricing.NewAPIError("aws", "ec2", "t3.micro", "us-east-1", nil),
			want: pricing.ErrorTypeAPI,
		},
		{
			name: "not found error",
			err:  pricing.NewNotFoundError("aws", "ec2", "t3.micro", "us-east-1"),
			want: pricing.ErrorTypeNotFound,
		},
		{
			name: "validation error",
			err:  pricing.NewValidationError("invalid", nil),
			want: pricing.ErrorTypeValidation,
		},
		{
			name: "nil error",
			err:  nil,
			want: pricing.ErrorTypeUnknown,
		},
		{
			name: "non-pricing error",
			err:  errors.New("some other error"),
			want: pricing.ErrorTypeUnknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := pricing.GetErrorType(tt.err)
			if got != tt.want {
				t.Errorf("pricing.GetErrorType() = %v, want %v", got, tt.want)
			}
		})
	}
}
