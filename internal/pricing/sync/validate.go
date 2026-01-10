// Package sync provides pricing data synchronization orchestration for terraquote.
package sync

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/raafeh/terraquote/internal/pricing"
)

// ValidationError represents a validation error for a pricing entry.
type ValidationError struct {
	Field   string
	Message string
	Value   interface{}
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error for field %s: %s (value: %v)", e.Field, e.Message, e.Value)
}

// ValidatePrice validates a pricing entry.
// Returns a slice of validation errors, empty if valid.
func ValidatePrice(price pricing.Price) []error {
	var errors []error

	// Validate provider
	if err := validateProvider(price.Provider); err != nil {
		errors = append(errors, err)
	}

	// Validate service
	if err := validateService(price.Service); err != nil {
		errors = append(errors, err)
	}

	// Validate SKU
	if err := validateSKU(price.Provider, price.SKU); err != nil {
		errors = append(errors, err)
	}

	// Validate region
	if err := validateRegion(price.Provider, price.Region); err != nil {
		errors = append(errors, err)
	}

	// Validate amount
	if err := validateAmount(price.Amount); err != nil {
		errors = append(errors, err)
	}

	// Validate unit
	if err := validateUnit(price.Unit); err != nil {
		errors = append(errors, err)
	}

	return errors
}

// validateProvider validates the provider field.
func validateProvider(provider string) error {
	if provider == "" {
		return &ValidationError{
			Field:   "provider",
			Message: "provider is required",
			Value:   provider,
		}
	}

	validProviders := map[string]bool{
		"aws":   true,
		"azure": true,
		"gcp":   true,
	}

	if !validProviders[strings.ToLower(provider)] {
		return &ValidationError{
			Field:   "provider",
			Message: "invalid provider, must be one of: aws, azure, gcp",
			Value:   provider,
		}
	}

	return nil
}

// validateService validates the service field.
func validateService(service string) error {
	if service == "" {
		return &ValidationError{
			Field:   "service",
			Message: "service is required",
			Value:   service,
		}
	}

	// Service names should be alphanumeric with possible hyphens/underscores
	servicePattern := regexp.MustCompile(`^[a-z0-9_-]+$`)
	if !servicePattern.MatchString(strings.ToLower(service)) {
		return &ValidationError{
			Field:   "service",
			Message: "service name contains invalid characters",
			Value:   service,
		}
	}

	return nil
}

// validateSKU validates the SKU field based on provider.
func validateSKU(provider, sku string) error {
	if sku == "" {
		return &ValidationError{
			Field:   "sku",
			Message: "sku is required",
			Value:   sku,
		}
	}

	// Basic SKU validation - should not be empty and should have reasonable length
	if len(sku) > 256 {
		return &ValidationError{
			Field:   "sku",
			Message: "sku is too long (max 256 characters)",
			Value:   sku,
		}
	}

	// Provider-specific SKU validation
	switch strings.ToLower(provider) {
	case "aws":
		// AWS SKUs are typically alphanumeric with dots, dashes, underscores
		awsSKUPattern := regexp.MustCompile(`^[a-zA-Z0-9._-]+$`)
		if !awsSKUPattern.MatchString(sku) {
			return &ValidationError{
				Field:   "sku",
				Message: "AWS SKU format is invalid",
				Value:   sku,
			}
		}

	case "azure":
		// Azure SKUs can contain alphanumeric, spaces, dashes, underscores
		azureSKUPattern := regexp.MustCompile(`^[a-zA-Z0-9\s._-]+$`)
		if !azureSKUPattern.MatchString(sku) {
			return &ValidationError{
				Field:   "sku",
				Message: "Azure SKU format is invalid",
				Value:   sku,
			}
		}

	case "gcp":
		// GCP SKUs are typically alphanumeric with dashes
		gcpSKUPattern := regexp.MustCompile(`^[a-zA-Z0-9-]+$`)
		if !gcpSKUPattern.MatchString(sku) {
			return &ValidationError{
				Field:   "sku",
				Message: "GCP SKU format is invalid",
				Value:   sku,
			}
		}
	}

	return nil
}

// validateRegion validates the region field based on provider.
func validateRegion(provider, region string) error {
	if region == "" {
		return &ValidationError{
			Field:   "region",
			Message: "region is required",
			Value:   region,
		}
	}

	// Special case: "global" is valid for all providers
	if region == "global" {
		return nil
	}

	// Provider-specific region validation
	switch strings.ToLower(provider) {
	case "aws":
		// AWS regions: us-east-1, eu-west-1, etc.
		awsRegionPattern := regexp.MustCompile(`^[a-z]{2}-[a-z]+-\d+$`)
		if !awsRegionPattern.MatchString(strings.ToLower(region)) {
			return &ValidationError{
				Field:   "region",
				Message: "AWS region format is invalid (expected format: us-east-1)",
				Value:   region,
			}
		}

	case "azure":
		// Azure regions: eastus, westus2, etc.
		azureRegionPattern := regexp.MustCompile(`^[a-z0-9]+$`)
		if !azureRegionPattern.MatchString(strings.ToLower(region)) {
			return &ValidationError{
				Field:   "region",
				Message: "Azure region format is invalid (expected format: eastus)",
				Value:   region,
			}
		}

	case "gcp":
		// GCP regions: us-central1, europe-west1, etc.
		gcpRegionPattern := regexp.MustCompile(`^[a-z]+-[a-z]+\d+$`)
		if !gcpRegionPattern.MatchString(strings.ToLower(region)) {
			return &ValidationError{
				Field:   "region",
				Message: "GCP region format is invalid (expected format: us-central1)",
				Value:   region,
			}
		}
	}

	return nil
}

// validateAmount validates the price amount.
func validateAmount(amount float64) error {
	if amount < 0 {
		return &ValidationError{
			Field:   "amount",
			Message: "price amount must be non-negative",
			Value:   amount,
		}
	}

	// Check for reasonable maximum (prevent data corruption)
	if amount > 1000000 {
		return &ValidationError{
			Field:   "amount",
			Message: "price amount is unreasonably large (max 1,000,000)",
			Value:   amount,
		}
	}

	// Check for NaN or Infinity
	if amount != amount { // NaN check
		return &ValidationError{
			Field:   "amount",
			Message: "price amount is NaN",
			Value:   amount,
		}
	}

	return nil
}

// validateUnit validates the unit field.
func validateUnit(unit string) error {
	if unit == "" {
		return &ValidationError{
			Field:   "unit",
			Message: "unit is required",
			Value:   unit,
		}
	}

	// Unit should have reasonable length
	if len(unit) > 100 {
		return &ValidationError{
			Field:   "unit",
			Message: "unit is too long (max 100 characters)",
			Value:   unit,
		}
	}

	return nil
}

// ValidatePriceBatch validates a batch of pricing entries.
// Returns a map of index to validation errors.
func ValidatePriceBatch(prices []pricing.Price) map[int][]error {
	errors := make(map[int][]error)

	for i, price := range prices {
		priceErrors := ValidatePrice(price)
		if len(priceErrors) > 0 {
			errors[i] = priceErrors
		}
	}

	return errors
}

// HasValidationErrors checks if there are any validation errors in a batch.
func HasValidationErrors(errors map[int][]error) bool {
	return len(errors) > 0
}

// FormatValidationErrors formats validation errors for display.
func FormatValidationErrors(errors map[int][]error) string {
	if len(errors) == 0 {
		return "No validation errors"
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Validation errors found in %d entries:\n", len(errors)))

	for index, errs := range errors {
		sb.WriteString(fmt.Sprintf("  Entry %d:\n", index))
		for _, err := range errs {
			sb.WriteString(fmt.Sprintf("    - %s\n", err.Error()))
		}
	}

	return sb.String()
}
