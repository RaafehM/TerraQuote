// Package sync provides pricing data synchronization orchestration for terraquote.
package sync

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/raafeh/terraquote/internal/pricing"
)

// ValidationError represents a validation error for a pricing entry.
// This provides structured error information that can be used to identify.
// which field failed validation and why, making it easier to fix invalid data.
type ValidationError struct {
	// Field is the name of the field that failed validation (e.g., "provider", "amount").
	Field string

	// Message describes why the validation failed.
	Message string

	// Value is the actual value that failed validation (for debugging).
	Value interface{}
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error for field %s: %s (value: %v)", e.Field, e.Message, e.Value)
}

// ValidatePrice validates a pricing entry according to provider-specific rules.
// This performs comprehensive validation including:
//   - Provider must be one of: aws, azure, gcp
//   - Service name format validation
//   - SKU format validation (provider-specific patterns)
//   - Region format validation (provider-specific patterns)
//   - Amount must be non-negative and reasonable
//   - Unit must be present and reasonable length
//
// Returns a slice of validation errors. An empty slice indicates the price is valid.
// Multiple errors can be returned if multiple fields fail validation.
func ValidatePrice(price pricing.Price) []error {
	var errors []error

	// Validate provider.
	if err := validateProvider(price.Provider); err != nil {
		errors = append(errors, err)
	}

	// Validate service.
	if err := validateService(price.Service); err != nil {
		errors = append(errors, err)
	}

	// Validate SKU.
	if err := ValidateSKU(price.Provider, price.SKU); err != nil {
		errors = append(errors, err)
	}

	// Validate region.
	if err := ValidateRegion(price.Provider, price.Region); err != nil {
		errors = append(errors, err)
	}

	// Validate amount.
	if err := validateAmount(price.Amount); err != nil {
		errors = append(errors, err)
	}

	// Validate unit.
	if err := validateUnit(price.Unit); err != nil {
		errors = append(errors, err)
	}

	return errors
}

// validateProvider validates the provider field.
// The provider must be one of the supported cloud providers: aws, azure, or gcp.
// Case-insensitive matching is used for flexibility.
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
// Service names should be alphanumeric with possible hyphens and underscores.
// This ensures service names follow a consistent format across all providers.
func validateService(service string) error {
	if service == "" {
		return &ValidationError{
			Field:   "service",
			Message: "service is required",
			Value:   service,
		}
	}

	// Service names should be alphanumeric with possible hyphens/underscores.
	// This pattern ensures consistency and prevents injection of special characters.
	// that could cause issues in queries or file paths.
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

// ValidateSKU validates the SKU field based on provider-specific patterns.
// Each cloud provider has different SKU naming conventions:
//   - AWS: Alphanumeric with dots, dashes, underscores (e.g., "t3.medium", "gp3")
//   - Azure: Alphanumeric with spaces, dashes, underscores (e.g., "Standard_D2s_v3")
//   - GCP: Alphanumeric with dashes (e.g., "n1-standard-1")
//
// The validation ensures SKUs match the expected format for their provider.
// This function is exported for testing purposes.
func ValidateSKU(provider, sku string) error {
	if sku == "" {
		return &ValidationError{
			Field:   "sku",
			Message: "sku is required",
			Value:   sku,
		}
	}

	// Basic SKU validation: must not be empty and must have reasonable length.
	// The 256 character limit prevents excessively long SKU values that could indicate.
	// data corruption or incorrect extraction from API responses.
	if len(sku) > 256 {
		return &ValidationError{
			Field:   "sku",
			Message: "sku is too long (max 256 characters)",
			Value:   sku,
		}
	}

	// Provider-specific SKU validation using regex patterns that match each provider's conventions.
	switch strings.ToLower(provider) {
	case "aws":
		// AWS SKUs are typically alphanumeric with dots, dashes, underscores.
		// Examples: "t3.medium", "gp3", "io1", "st1"
		awsSKUPattern := regexp.MustCompile(`^[a-zA-Z0-9._-]+$`)
		if !awsSKUPattern.MatchString(sku) {
			return &ValidationError{
				Field:   "sku",
				Message: "AWS SKU format is invalid",
				Value:   sku,
			}
		}

	case "azure":
		// Azure SKUs can contain alphanumeric, spaces, dashes, underscores.
		// Examples: "Standard_D2s_v3", "Premium_LRS", "Hot"
		azureSKUPattern := regexp.MustCompile(`^[a-zA-Z0-9\s._-]+$`)
		if !azureSKUPattern.MatchString(sku) {
			return &ValidationError{
				Field:   "sku",
				Message: "Azure SKU format is invalid",
				Value:   sku,
			}
		}

	case "gcp":
		// GCP SKUs are typically alphanumeric with dashes.
		// Examples: "n1-standard-1", "pd-standard", "network-egress"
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

// ValidateRegion validates the region field based on provider-specific patterns.
// Each cloud provider has different region naming conventions:
//   - AWS: Format "us-east-1", "eu-west-1" (country-code-location-number)
//   - Azure: Format "eastus", "westus2" (location + optional number, no dashes)
//   - GCP: Format "us-central1", "europe-west1" (location-location-number)
//
// The special value "global" is valid for all providers and indicates a global service.
// This function is exported for testing purposes.
func ValidateRegion(provider, region string) error {
	if region == "" {
		return &ValidationError{
			Field:   "region",
			Message: "region is required",
			Value:   region,
		}
	}

	// Special case: "global" is valid for all providers.
	// Some services (like CDN, DNS) are global and don't have region-specific pricing.
	if region == "global" {
		return nil
	}

	// Provider-specific region validation using regex patterns.
	switch strings.ToLower(provider) {
	case "aws":
		// AWS regions follow the pattern: {country-code}-{location}-{number}
		// Examples: "us-east-1", "eu-west-1", "ap-southeast-2"
		awsRegionPattern := regexp.MustCompile(`^[a-z]{2}-[a-z]+-\d+$`)
		if !awsRegionPattern.MatchString(strings.ToLower(region)) {
			return &ValidationError{
				Field:   "region",
				Message: "AWS region format is invalid (expected format: us-east-1)",
				Value:   region,
			}
		}

	case "azure":
		// Azure regions are typically lowercase alphanumeric without dashes.
		// Examples: "eastus", "westus2", "northeurope"
		azureRegionPattern := regexp.MustCompile(`^[a-z0-9]+$`)
		if !azureRegionPattern.MatchString(strings.ToLower(region)) {
			return &ValidationError{
				Field:   "region",
				Message: "Azure region format is invalid (expected format: eastus)",
				Value:   region,
			}
		}

	case "gcp":
		// GCP regions follow the pattern: {location}-{location}{number}
		// Examples: "us-central1", "europe-west1", "asia-southeast1"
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
// The amount must be non-negative and within a reasonable maximum to prevent.
// data corruption issues. It also checks for NaN and Infinity values which
// indicate calculation errors or invalid data.
func validateAmount(amount float64) error {
	if amount < 0 {
		return &ValidationError{
			Field:   "amount",
			Message: "price amount must be non-negative",
			Value:   amount,
		}
	}

	// Check for reasonable maximum to prevent data corruption.
	// The 1,000,000 limit is arbitrary but catches obvious errors (e.g., missing decimal point).
	// Real cloud pricing rarely exceeds this for per-unit costs.
	if amount > 1000000 {
		return &ValidationError{
			Field:   "amount",
			Message: "price amount is unreasonably large (max 1,000,000)",
			Value:   amount,
		}
	}

	// Check for NaN (Not a Number) using the property that NaN != NaN.
	// NaN values indicate calculation errors or invalid floating-point operations.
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
// The unit must be present and have a reasonable length. Units describe what
// the price amount represents (e.g., "Hrs" for hourly, "GB-Mo" for per GB-month).
func validateUnit(unit string) error {
	if unit == "" {
		return &ValidationError{
			Field:   "unit",
			Message: "unit is required",
			Value:   unit,
		}
	}

	// Unit should have reasonable length to prevent data corruption.
	// Most units are short (e.g., "Hrs", "GB-Mo", "per unit"), so 100 characters
	// is more than sufficient while catching potential errors.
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
// This is more efficient than calling ValidatePrice individually for each entry,.
// and provides a comprehensive report of all validation errors in the batch.
//
// Returns a map where keys are indices into the prices slice, and values are.
// slices of validation errors for that entry. An empty map indicates all entries are valid.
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
// This is a convenience function for quickly determining if a batch validation.
// found any issues without needing to check the map length.
func HasValidationErrors(errors map[int][]error) bool {
	return len(errors) > 0
}

// FormatValidationErrors formats validation errors for display.
// This creates a human-readable report of all validation errors in a batch,.
// making it easy to identify and fix data quality issues.
//
// The format includes the entry index and all errors for that entry,.
// making it clear which entries need to be corrected.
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
