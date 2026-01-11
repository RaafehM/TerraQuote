// Package pricing provides error types and utilities for pricing-related operations.
// This package defines structured error types that help distinguish between different.
// kinds of pricing errors (cache errors, API errors, missing data, etc.) and provides
// utilities for handling these errors gracefully.
package pricing

import (
	"fmt"
)

// PricingError represents an error that occurred during a pricing operation.
// It provides context about what went wrong and where the error originated.
type PricingError struct {
	// Type indicates the category of error (cache, API, validation, etc.).
	Type ErrorType

	// Provider is the cloud provider involved in the error (if applicable).
	Provider string

	// Service is the service name involved in the error (if applicable).
	Service string

	// SKU is the SKU identifier involved in the error (if applicable).
	SKU string

	// Region is the region involved in the error (if applicable).
	Region string

	// Message is a human-readable error message.
	Message string

	// Err is the underlying error (if any).
	Err error
}

// ErrorType categorizes pricing errors.
type ErrorType string

const (
	// ErrorTypeCache indicates a cache-related error (e.g., cache unavailable, query failed).
	ErrorTypeCache ErrorType = "cache"

	// ErrorTypeAPI indicates an API-related error (e.g., API unavailable, query failed).
	ErrorTypeAPI ErrorType = "api"

	// ErrorTypeNotFound indicates that pricing data was not found.
	ErrorTypeNotFound ErrorType = "not_found"

	// ErrorTypeValidation indicates a validation error (e.g., invalid provider, missing required fields).
	ErrorTypeValidation ErrorType = "validation"

	// ErrorTypeUnknown indicates an unknown or unexpected error.
	ErrorTypeUnknown ErrorType = "unknown"
)

// Error returns the error message.
func (e *PricingError) Error() string {
	if e.Message != "" {
		return e.Message
	}

	// Build message from components.
	parts := []string{string(e.Type) + " error"}
	if e.Provider != "" {
		parts = append(parts, fmt.Sprintf("provider=%s", e.Provider))
	}
	if e.Service != "" {
		parts = append(parts, fmt.Sprintf("service=%s", e.Service))
	}
	if e.SKU != "" {
		parts = append(parts, fmt.Sprintf("sku=%s", e.SKU))
	}
	if e.Region != "" {
		parts = append(parts, fmt.Sprintf("region=%s", e.Region))
	}
	if e.Err != nil {
		parts = append(parts, fmt.Sprintf("underlying=%v", e.Err))
	}

	return fmt.Sprintf("%s", parts)
}

// Unwrap returns the underlying error.
func (e *PricingError) Unwrap() error {
	return e.Err
}

// NewCacheError creates a new cache-related pricing error.
func NewCacheError(provider, service, sku, region string, err error) *PricingError {
	return &PricingError{
		Type:     ErrorTypeCache,
		Provider: provider,
		Service:  service,
		SKU:      sku,
		Region:   region,
		Message:  fmt.Sprintf("cache error for %s/%s/%s in %s: %v", provider, service, sku, region, err),
		Err:      err,
	}
}

// NewAPIError creates a new API-related pricing error.
func NewAPIError(provider, service, sku, region string, err error) *PricingError {
	return &PricingError{
		Type:     ErrorTypeAPI,
		Provider: provider,
		Service:  service,
		SKU:      sku,
		Region:   region,
		Message:  fmt.Sprintf("API error for %s/%s/%s in %s: %v", provider, service, sku, region, err),
		Err:      err,
	}
}

// NewNotFoundError creates a new not-found pricing error.
func NewNotFoundError(provider, service, sku, region string) *PricingError {
	return &PricingError{
		Type:     ErrorTypeNotFound,
		Provider: provider,
		Service:  service,
		SKU:      sku,
		Region:   region,
		Message:  fmt.Sprintf("pricing not found for %s/%s/%s in %s", provider, service, sku, region),
	}
}

// NewValidationError creates a new validation pricing error.
func NewValidationError(message string, err error) *PricingError {
	return &PricingError{
		Type:    ErrorTypeValidation,
		Message: message,
		Err:     err,
	}
}

// IsCacheError checks if an error is a cache-related pricing error.
func IsCacheError(err error) bool {
	if err == nil {
		return false
	}
	if pe, ok := err.(*PricingError); ok {
		return pe.Type == ErrorTypeCache
	}
	return false
}

// IsAPIError checks if an error is an API-related pricing error.
func IsAPIError(err error) bool {
	if err == nil {
		return false
	}
	if pe, ok := err.(*PricingError); ok {
		return pe.Type == ErrorTypeAPI
	}
	return false
}

// IsNotFoundError checks if an error is a not-found pricing error.
func IsNotFoundError(err error) bool {
	if err == nil {
		return false
	}
	if pe, ok := err.(*PricingError); ok {
		return pe.Type == ErrorTypeNotFound
	}
	return false
}

// IsValidationError checks if an error is a validation pricing error.
func IsValidationError(err error) bool {
	if err == nil {
		return false
	}
	if pe, ok := err.(*PricingError); ok {
		return pe.Type == ErrorTypeValidation
	}
	return false
}

// GetErrorType returns the error type of a pricing error, or ErrorTypeUnknown if not a pricing error.
func GetErrorType(err error) ErrorType {
	if err == nil {
		return ErrorTypeUnknown
	}
	if pe, ok := err.(*PricingError); ok {
		return pe.Type
	}
	return ErrorTypeUnknown
}
