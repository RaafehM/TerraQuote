// Package gcp provides GCP Cloud Billing API integration for terraquote.
package gcp

import (
	"context"
	"fmt"

	"cloud.google.com/go/billing/apiv1/billingpb"
)

// SKUFilter holds filtering criteria for SKU queries.
type SKUFilter struct {
	// ServiceID filters by service ID (e.g., "6F81-5844-456A" for Compute Engine).
	ServiceID string

	// Category filters by SKU category (e.g., "Compute", "Storage", "Network").
	Category string

	// Region filters by region (e.g., "us-central1", "europe-west1").
	Region string

	// UsageType filters by usage type (e.g., "OnDemand", "Preemptible").
	UsageType string
}

// ListSKUsWithFilter lists SKUs matching the filter criteria.
func (c *Client) ListSKUsWithFilter(ctx context.Context, filter SKUFilter) ([]*billingpb.Sku, error) {
	var allSKUs []*billingpb.Sku

	if filter.ServiceID != "" {
		// List SKUs for specific service.
		skus, err := c.ListSKUs(ctx, filter.ServiceID)
		if err != nil {
			return nil, fmt.Errorf("failed to list SKUs for service %s: %w", filter.ServiceID, err)
		}
		allSKUs = skus
	} else {
		// List SKUs for all services.
		skus, err := c.ListAllSKUs(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to list all SKUs: %w", err)
		}
		allSKUs = skus
	}

	// Apply filters.
	var filteredSKUs []*billingpb.Sku
	for _, sku := range allSKUs {
		if matchesFilter(sku, filter) {
			filteredSKUs = append(filteredSKUs, sku)
		}
	}

	return filteredSKUs, nil
}

// matchesFilter checks if a SKU matches the filter criteria.
func matchesFilter(sku *billingpb.Sku, filter SKUFilter) bool {
	// Filter by category.
	if filter.Category != "" {
		if sku.Category == nil || sku.Category.ServiceDisplayName != filter.Category {
			// Also check service family.
			if sku.Category == nil || sku.Category.ResourceFamily != filter.Category {
				return false
			}
		}
	}

	// Filter by region.
	if filter.Region != "" {
		regionMatch := false
		for _, region := range sku.ServiceRegions {
			if region == filter.Region {
				regionMatch = true
				break
			}
		}
		if !regionMatch {
			return false
		}
	}

	// Filter by usage type.
	if filter.UsageType != "" {
		usageTypeMatch := false
		for _, pricingInfo := range sku.PricingInfo {
			if pricingInfo.PricingExpression != nil {
				for _, tier := range pricingInfo.PricingExpression.TieredRates {
					if tier.UnitPrice != nil {
						// Check usage unit for usage type hints.
						// This is a simplified check - actual usage type might be in other fields.
						if pricingInfo.PricingExpression.UsageUnit == filter.UsageType {
							usageTypeMatch = true
							break
						}
					}
				}
			}
		}
		// Also check SKU description for usage type keywords.
		if !usageTypeMatch && filter.UsageType != "" {
			// Check if description contains usage type keywords.
			if containsUsageType(sku.Description, filter.UsageType) {
				usageTypeMatch = true
			}
		}
		if filter.UsageType != "" && !usageTypeMatch {
			return false
		}
	}

	return true
}

// containsUsageType checks if the description contains usage type keywords.
func containsUsageType(description, usageType string) bool {
	// Simple keyword matching.
	keywords := map[string][]string{
		"OnDemand":     {"on-demand", "on demand", "standard"},
		"Preemptible":  {"preemptible", "preempt", "spot"},
		"Committed":    {"committed", "reserved", "contract"},
		"SustainedUse": {"sustained use", "sustained-use"},
	}

	if keywords, ok := keywords[usageType]; ok {
		lowerDesc := toLower(description)
		for _, keyword := range keywords {
			if contains(lowerDesc, toLower(keyword)) {
				return true
			}
		}
	}

	return false
}

// ExtractTieredPricing extracts tiered pricing information from a SKU.
// GCP uses tiered pricing where the price per unit decreases as usage increases.
func ExtractTieredPricing(sku *billingpb.Sku) ([]TieredPrice, error) {
	var tieredPrices []TieredPrice

	for _, pricingInfo := range sku.PricingInfo {
		if pricingInfo.PricingExpression == nil {
			continue
		}

		usageUnit := pricingInfo.PricingExpression.UsageUnit
		usageUnitDescription := pricingInfo.PricingExpression.UsageUnitDescription

		for _, tier := range pricingInfo.PricingExpression.TieredRates {
			if tier.UnitPrice == nil {
				continue
			}

			// Extract price.
			price := float64(tier.UnitPrice.Units)
			currency := "USD"
			if tier.UnitPrice.CurrencyCode != "" {
				currency = tier.UnitPrice.CurrencyCode
			}
			// Add nanos (nanoseconds as decimal part).
			if tier.UnitPrice.Nanos != 0 {
				price += float64(tier.UnitPrice.Nanos) / 1e9
			}

			// Extract tier start amount.
			startAmount := 0.0
			if tier.StartUsageAmount != 0 {
				startAmount = tier.StartUsageAmount
			}

			tieredPrices = append(tieredPrices, TieredPrice{
				StartUsageAmount:     startAmount,
				Price:                price,
				Currency:             currency,
				UsageUnit:            usageUnit,
				UsageUnitDescription: usageUnitDescription,
			})
		}
	}

	return tieredPrices, nil
}

// TieredPrice represents a single tier in GCP's tiered pricing model.
type TieredPrice struct {
	// StartUsageAmount is the usage amount at which this tier starts.
	StartUsageAmount float64

	// Price is the price per unit for this tier.
	Price float64

	// Currency is the currency code (e.g., "USD").
	Currency string

	// UsageUnit is the unit of usage (e.g., "GiBy", "h", "By").
	UsageUnit string

	// UsageUnitDescription is a human-readable description of the usage unit.
	UsageUnitDescription string
}

// GetBasePrice returns the base price (first tier price) for a SKU.
// This is useful for simple pricing lookups.
func GetBasePrice(sku *billingpb.Sku) (float64, string, error) {
	tieredPrices, err := ExtractTieredPricing(sku)
	if err != nil {
		return 0, "", fmt.Errorf("failed to extract tiered pricing: %w", err)
	}

	if len(tieredPrices) == 0 {
		return 0, "", fmt.Errorf("no pricing information found")
	}

	// Return the first tier price (base price).
	basePrice := tieredPrices[0]
	return basePrice.Price, basePrice.Currency, nil
}

// GetRegionalPricing extracts pricing for a specific region.
// GCP SKUs can have different pricing in different regions.
func GetRegionalPricing(sku *billingpb.Sku, region string) ([]TieredPrice, error) {
	// Check if SKU is available in the specified region.
	regionMatch := false
	for _, skuRegion := range sku.ServiceRegions {
		if skuRegion == region {
			regionMatch = true
			break
		}
	}

	if !regionMatch {
		return nil, fmt.Errorf("SKU %s is not available in region %s", sku.SkuId, region)
	}

	// Extract tiered pricing (pricing is the same across regions for most SKUs,.
	// but some SKUs may have region-specific pricing)
	return ExtractTieredPricing(sku)
}

// Helper functions for string operations.
func toLower(s string) string {
	// Simple lowercase conversion.
	result := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			result[i] = c + ('a' - 'A')
		} else {
			result[i] = c
		}
	}
	return string(result)
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || findSubstring(s, substr))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
