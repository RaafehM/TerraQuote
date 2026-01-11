// Package custom provides support for custom pricing overrides, enterprise discounts,
// and billing export imports to allow organizations to use negotiated rates and
// actual costs instead of list prices.
package custom

import (
	"time"
)

// PricingFile represents the structure of a custom pricing file (YAML or JSON).
type PricingFile struct {
	// Overrides contains custom pricing overrides for specific SKUs.
	Overrides map[string]map[string][]Override `yaml:"overrides" json:"overrides"`

	// EnterpriseDiscounts contains percentage discounts applied at the service level.
	EnterpriseDiscounts map[string]map[string]float64 `yaml:"enterprise_discounts" json:"enterprise_discounts"`

	// PartnerPricing contains partner/reseller pricing configuration.
	PartnerPricing *PartnerPricing `yaml:"partner_pricing" json:"partner_pricing"`
}

// Override represents a custom pricing override for a specific SKU.
type Override struct {
	// SKU is the SKU identifier (e.g., "t3.medium", "Standard_D2s_v3").
	SKU string `yaml:"sku" json:"sku"`

	// Region is the region identifier (e.g., "us-east-1", "eastus").
	// Use "*" to apply to all regions.
	Region string `yaml:"region" json:"region"`

	// Price is the custom price amount in USD.
	Price float64 `yaml:"price" json:"price"`

	// Unit is the billing unit (e.g., "Hrs", "GB-Mo", "Requests").
	Unit string `yaml:"unit" json:"unit"`

	// EffectiveDate is the date when this override becomes effective (optional).
	EffectiveDate *time.Time `yaml:"effective_date,omitempty" json:"effective_date,omitempty"`

	// ExpiryDate is the date when this override expires (optional).
	ExpiryDate *time.Time `yaml:"expiry_date,omitempty" json:"expiry_date,omitempty"`

	// PricingSchedule contains time-based pricing schedules (optional).
	// If present, this takes precedence over Price.
	PricingSchedule []PricingScheduleEntry `yaml:"pricing_schedule,omitempty" json:"pricing_schedule,omitempty"`
}

// PricingScheduleEntry represents a time-based pricing schedule entry.
type PricingScheduleEntry struct {
	// Start is the start date for this pricing period.
	Start time.Time `yaml:"start" json:"start"`

	// End is the end date for this pricing period (optional).
	// If not set, the pricing applies indefinitely from Start.
	End *time.Time `yaml:"end,omitempty" json:"end,omitempty"`

	// Price is the price amount for this period.
	Price float64 `yaml:"price" json:"price"`
}

// PartnerPricing represents partner/reseller pricing configuration.
type PartnerPricing struct {
	// Provider is the cloud provider (aws, azure, gcp).
	Provider string `yaml:"provider" json:"provider"`

	// Partner is the partner/reseller name.
	Partner string `yaml:"partner" json:"partner"`

	// Discounts contains service-level discounts through the partner.
	Discounts map[string]float64 `yaml:"discounts" json:"discounts"`

	// Overrides contains partner-specific pricing overrides.
	Overrides []Override `yaml:"overrides,omitempty" json:"overrides,omitempty"`
}
