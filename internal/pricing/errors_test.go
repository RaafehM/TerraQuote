package pricing

import (
	"errors"
	"testing"
)

func TestPricingError_Error(t *testing.T) {
	tests := []struct {
		name    string
		err     *PricingError
		wantMsg string
	}{
		{
			name: "error with message",
			err: &PricingError{
				Type:    ErrorTypeCache,
				Message: "cache unavailable",
			},
			wantMsg: "cache unavailable",
		},
		{
			name: "error without message but with components",
			err: &PricingError{
				Type:     ErrorTypeNotFound,
				Provider: "aws",
				Service:  "ec2",
				SKU:      "t3.micro",
				Region:   "us-east-1",
			},
			wantMsg: "not_found error",
		},
		{
			name: "error with underlying error",
			err: &PricingError{
				Type:    ErrorTypeAPI,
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
				t.Error("Error() returned empty string")
			}
			// Just verify it's not empty and contains expected content.
			if tt.err.Message != "" && got != tt.err.Message {
				t.Errorf("Error() = %v, want %v", got, tt.err.Message)
			}
		})
	}
}

func TestPricingError_Unwrap(t *testing.T) {
	underlying := errors.New("underlying error")
	err := &PricingError{
		Type:    ErrorTypeCache,
		Message: "cache error",
		Err:     underlying,
	}

	got := err.Unwrap()
	if got != underlying {
		t.Errorf("Unwrap() = %v, want %v", got, underlying)
	}

	// Test with no underlying error.
	err2 := &PricingError{
		Type:    ErrorTypeNotFound,
		Message: "not found",
	}
	if err2.Unwrap() != nil {
		t.Error("Unwrap() should return nil when no underlying error")
	}
}

func TestNewCacheError(t *testing.T) {
	underlying := errors.New("database connection failed")
	err := NewCacheError("aws", "ec2", "t3.micro", "us-east-1", underlying)

	if err.Type != ErrorTypeCache {
		t.Errorf("Type = %v, want %v", err.Type, ErrorTypeCache)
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
	err := NewAPIError("azure", "vm", "Standard_B1s", "eastus", underlying)

	if err.Type != ErrorTypeAPI {
		t.Errorf("Type = %v, want %v", err.Type, ErrorTypeAPI)
	}
	if err.Provider != "azure" {
		t.Errorf("Provider = %v, want azure", err.Provider)
	}
	if err.Message == "" {
		t.Error("Message should not be empty")
	}
}

func TestNewNotFoundError(t *testing.T) {
	err := NewNotFoundError("gcp", "compute", "n1-standard-1", "us-central1")

	if err.Type != ErrorTypeNotFound {
		t.Errorf("Type = %v, want %v", err.Type, ErrorTypeNotFound)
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
	err := NewValidationError("provider must be one of: aws, azure, gcp", underlying)

	if err.Type != ErrorTypeValidation {
		t.Errorf("Type = %v, want %v", err.Type, ErrorTypeValidation)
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
			err:  NewCacheError("aws", "ec2", "t3.micro", "us-east-1", nil),
			want: true,
		},
		{
			name: "API error",
			err:  NewAPIError("aws", "ec2", "t3.micro", "us-east-1", nil),
			want: false,
		},
		{
			name: "not found error",
			err:  NewNotFoundError("aws", "ec2", "t3.micro", "us-east-1"),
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
			got := IsCacheError(tt.err)
			if got != tt.want {
				t.Errorf("IsCacheError() = %v, want %v", got, tt.want)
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
			err:  NewAPIError("aws", "ec2", "t3.micro", "us-east-1", nil),
			want: true,
		},
		{
			name: "cache error",
			err:  NewCacheError("aws", "ec2", "t3.micro", "us-east-1", nil),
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
			got := IsAPIError(tt.err)
			if got != tt.want {
				t.Errorf("IsAPIError() = %v, want %v", got, tt.want)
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
			err:  NewNotFoundError("aws", "ec2", "t3.micro", "us-east-1"),
			want: true,
		},
		{
			name: "cache error",
			err:  NewCacheError("aws", "ec2", "t3.micro", "us-east-1", nil),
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
			got := IsNotFoundError(tt.err)
			if got != tt.want {
				t.Errorf("IsNotFoundError() = %v, want %v", got, tt.want)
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
			err:  NewValidationError("invalid provider", nil),
			want: true,
		},
		{
			name: "cache error",
			err:  NewCacheError("aws", "ec2", "t3.micro", "us-east-1", nil),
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
			got := IsValidationError(tt.err)
			if got != tt.want {
				t.Errorf("IsValidationError() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetErrorType(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want ErrorType
	}{
		{
			name: "cache error",
			err:  NewCacheError("aws", "ec2", "t3.micro", "us-east-1", nil),
			want: ErrorTypeCache,
		},
		{
			name: "API error",
			err:  NewAPIError("aws", "ec2", "t3.micro", "us-east-1", nil),
			want: ErrorTypeAPI,
		},
		{
			name: "not found error",
			err:  NewNotFoundError("aws", "ec2", "t3.micro", "us-east-1"),
			want: ErrorTypeNotFound,
		},
		{
			name: "validation error",
			err:  NewValidationError("invalid", nil),
			want: ErrorTypeValidation,
		},
		{
			name: "nil error",
			err:  nil,
			want: ErrorTypeUnknown,
		},
		{
			name: "non-pricing error",
			err:  errors.New("some other error"),
			want: ErrorTypeUnknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetErrorType(tt.err)
			if got != tt.want {
				t.Errorf("GetErrorType() = %v, want %v", got, tt.want)
			}
		})
	}
}
