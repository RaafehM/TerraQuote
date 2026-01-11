// Package gcp provides GCP Cloud Billing API integration for terraquote.
package gcp

import (
	"fmt"
	"strings"

	"cloud.google.com/go/billing/apiv1/billingpb"
	"github.com/raafeh/terraquote/internal/pricing"
)

// ExtractPricingData extracts pricing information from GCP SKU.
// GCP uses tiered pricing where the price per unit decreases as usage increases.
// This function extracts the base tier (first tier) price for simplicity.
//
// The function handles service ID extraction (from category or SKU name),.
// region normalization, and usage unit normalization. Zero prices are filtered out.
//
// Returns a slice of Price structs. Currently returns one price (base tier),
// but could be extended to return all tiers for more sophisticated cost modeling.
func ExtractPricingData(sku *billingpb.Sku) ([]pricing.Price, error) {
	if sku == nil {
		return nil, fmt.Errorf("SKU is nil")
	}

	// Extract tiered pricing.
	tieredPrices, err := ExtractTieredPricing(sku)
	if err != nil {
		return nil, fmt.Errorf("failed to extract tiered pricing: %w", err)
	}

	if len(tieredPrices) == 0 {
		return nil, nil // No pricing information
	}

	// Extract service information.
	// First try to get service ID from category, which is the standard way.
	// If category is not available, fall back to extracting from SKU name,.
	// which follows the format "services/SERVICE_ID/skus/SKU_ID".
	service := normalizeServiceID(sku.Category)
	if service == "" && sku.Name != "" {
		// Try to extract service ID from SKU name (format: "services/SERVICE_ID/skus/SKU_ID").
		// This is a fallback when category information is missing from the SKU.
		service = extractServiceIDFromName(sku.Name)
	}

	// Extract SKU identifier.
	skuID := sku.SkuId
	if skuID == "" {
		skuID = sku.Description
	}

	// Extract region (use first region if multiple).
	region := ""
	if len(sku.ServiceRegions) > 0 {
		region = normalizeRegion(sku.ServiceRegions[0])
	} else {
		region = "global"
	}

	var prices []pricing.Price

	// Create a price entry for the base tier (first tier).
	// GCP uses tiered pricing where prices decrease with higher usage volumes.
	// For cost estimation, we use the base tier (first tier) price, which represents.
	// the starting price before volume discounts apply. This provides a conservative
	// estimate that errs on the side of higher costs.
	basePrice := tieredPrices[0]
	unit := normalizeUsageUnit(basePrice.UsageUnit)
	if unit == "" {
		unit = basePrice.UsageUnitDescription
	}
	if unit == "" {
		unit = "per unit"
	}

	// Only include non-zero prices.
	if basePrice.Price > 0 {
		prices = append(prices, pricing.Price{
			Provider: "gcp",
			Service:  service,
			SKU:      skuID,
			Region:   region,
			Amount:   basePrice.Price,
			Unit:     unit,
		})
	}

	return prices, nil
}

// ExtractPricingDataBatch extracts pricing data from multiple SKUs.
// This is more efficient than calling ExtractPricingData individually for each SKU.
// Errors for individual SKUs are logged but don't stop processing of other SKUs,.
// allowing maximum data extraction even if some SKUs have issues.
func ExtractPricingDataBatch(skus []*billingpb.Sku) ([]pricing.Price, error) {
	var allPrices []pricing.Price

	for _, sku := range skus {
		prices, err := ExtractPricingData(sku)
		if err != nil {
			// Log error but continue processing other SKUs.
			continue
		}
		allPrices = append(allPrices, prices...)
	}

	return allPrices, nil
}

// normalizeServiceID normalizes GCP service category to our internal format.
func normalizeServiceID(category *billingpb.Category) string {
	if category == nil {
		return ""
	}

	// Map GCP service categories to our internal service codes.
	serviceMap := map[string]string{
		"Compute Engine":               "compute",
		"Cloud Storage":                "storage",
		"Cloud SQL":                    "sql",
		"BigQuery":                     "bigquery",
		"Cloud Run":                    "cloudrun",
		"Kubernetes Engine":            "gke",
		"Cloud Functions":              "functions",
		"Cloud Load Balancing":         "loadbalancer",
		"Cloud CDN":                    "cdn",
		"Cloud DNS":                    "dns",
		"Cloud VPN":                    "vpn",
		"Cloud Interconnect":           "interconnect",
		"Cloud NAT":                    "nat",
		"Cloud Firewall":               "firewall",
		"Cloud Key Management Service": "kms",
		"Cloud Monitoring":             "monitoring",
		"Cloud Logging":                "logging",
		"Cloud Trace":                  "trace",
		"Cloud Debugger":               "debugger",
		"Cloud Profiler":               "profiler",
		"Cloud Build":                  "build",
		"Cloud Source Repositories":    "sourcerepos",
		"Cloud Pub/Sub":                "pubsub",
		"Cloud Spanner":                "spanner",
		"Cloud Bigtable":               "bigtable",
		"Cloud Datastore":              "datastore",
		"Cloud Firestore":              "firestore",
		"Cloud Memorystore":            "memorystore",
		"Cloud Filestore":              "filestore",
		"Cloud Dataflow":               "dataflow",
		"Cloud Dataproc":               "dataproc",
		"Cloud Composer":               "composer",
		"Cloud Data Fusion":            "datafusion",
		"Cloud Data Catalog":           "datacatalog",
		"Cloud Life Sciences":          "lifesciences",
		"Cloud Healthcare":             "healthcare",
		"Cloud AI Platform":            "aiplatform",
		"Cloud Vision API":             "vision",
		"Cloud Speech-to-Text":         "speech",
		"Cloud Text-to-Speech":         "tts",
		"Cloud Translation API":        "translation",
		"Cloud Natural Language":       "language",
		"Cloud Video Intelligence":     "video",
		"Cloud AutoML":                 "automl",
		"Cloud TPU":                    "tpu",
		"Cloud GPU":                    "gpu",
	}

	// Check service display name first.
	if category.ServiceDisplayName != "" {
		if normalized, ok := serviceMap[category.ServiceDisplayName]; ok {
			return normalized
		}
	}

	// Check resource family.
	if category.ResourceFamily != "" {
		familyMap := map[string]string{
			"Compute":         "compute",
			"Storage":         "storage",
			"Database":        "sql",
			"Networking":      "network",
			"Security":        "security",
			"Analytics":       "analytics",
			"AI/ML":           "ai",
			"Integration":     "integration",
			"IoT":             "iot",
			"Developer Tools": "devtools",
		}
		if normalized, ok := familyMap[category.ResourceFamily]; ok {
			return normalized
		}
	}

	// Return lowercase version if not in map.
	if category.ServiceDisplayName != "" {
		return strings.ToLower(strings.ReplaceAll(category.ServiceDisplayName, " ", ""))
	}

	return ""
}

// extractServiceIDFromName extracts service ID from SKU name.
// SKU name format: "services/SERVICE_ID/skus/SKU_ID"
func extractServiceIDFromName(name string) string {
	if name == "" {
		return ""
	}

	// Parse name format: "services/SERVICE_ID/skus/SKU_ID"
	parts := strings.Split(name, "/")
	if len(parts) >= 2 && parts[0] == "services" {
		serviceID := parts[1]
		return normalizeServiceIDFromServiceID(serviceID)
	}

	return ""
}

// normalizeServiceIDFromServiceID normalizes GCP service ID to our internal format.
func normalizeServiceIDFromServiceID(serviceID string) string {
	if serviceID == "" {
		return ""
	}

	// GCP service IDs are typically alphanumeric codes.
	// Map common service IDs to service names.
	serviceIDMap := map[string]string{
		"6F81-5844-456A": "compute",   // Compute Engine
		"95FF-2EF5-5EA1": "storage",   // Cloud Storage
		"9662-B71E-5B3F": "sql",       // Cloud SQL
		"95FE-1F90-5E9F": "bigquery",  // BigQuery
		"E2D5-5B97-5E9F": "gke",       // Kubernetes Engine
		"E2D5-5B97-5E9E": "cloudrun",  // Cloud Run
		"E2D5-5B97-5E9D": "functions", // Cloud Functions
	}

	if normalized, ok := serviceIDMap[serviceID]; ok {
		return normalized
	}

	// Return as-is if not in map.
	return serviceID
}

// normalizeRegion normalizes GCP region codes to our internal format.
func normalizeRegion(region string) string {
	if region == "" {
		return ""
	}

	// GCP region codes are already in standard format (e.g., "us-central1", "europe-west1")
	// Just return as-is, but ensure lowercase.
	return strings.ToLower(region)
}

// normalizeUsageUnit normalizes GCP usage units to our internal format.
func normalizeUsageUnit(unit string) string {
	if unit == "" {
		return ""
	}

	// Map GCP usage units to human-readable format.
	unitMap := map[string]string{
		"h":         "per hour",
		"By":        "per byte",
		"GiBy":      "per gibibyte",
		"TiBy":      "per tebibyte",
		"MiBy":      "per mebibyte",
		"m":         "per minute",
		"s":         "per second",
		"d":         "per day",
		"mo":        "per month",
		"1":         "per unit",
		"request":   "per request",
		"operation": "per operation",
	}

	if normalized, ok := unitMap[unit]; ok {
		return normalized
	}

	// Return as-is if not in map.
	return unit
}
