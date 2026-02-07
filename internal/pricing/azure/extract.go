// Package azure provides Azure Retail Prices API integration for terraquote.
package azure

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/raafeh/terraquote/internal/pricing"
)

// PriceItem represents a single pricing item from the Azure Retail Prices API.
type PriceItem struct {
	CurrencyCode         string  `json:"currencyCode"`
	TierMinimumUnits     float64 `json:"tierMinimumUnits"`
	RetailPrice          float64 `json:"retailPrice"`
	UnitPrice            float64 `json:"unitPrice"`
	ArmRegionName        string  `json:"armRegionName"`
	Location             string  `json:"location"`
	EffectiveStartDate   string  `json:"effectiveStartDate"`
	MeterID              string  `json:"meterId"`
	MeterName            string  `json:"meterName"`
	ProductID            string  `json:"productId"`
	SKUID                string  `json:"skuId"`
	ProductName          string  `json:"productName"`
	SKUName              string  `json:"skuName"`
	ServiceName          string  `json:"serviceName"`
	ServiceID            string  `json:"serviceId"`
	ServiceFamily        string  `json:"serviceFamily"`
	UnitOfMeasure        string  `json:"unitOfMeasure"`
	Type                 string  `json:"type"`
	IsPrimaryMeterRegion bool    `json:"isPrimaryMeterRegion"`
	ArmSKUName           string  `json:"armSkuName"`
}

// PriceResponse represents the response from Azure Retail Prices API.
type PriceResponse struct {
	BillingCurrency    string      `json:"BillingCurrency"`
	CustomerEntityID   string      `json:"CustomerEntityId"`
	CustomerEntityType string      `json:"CustomerEntityType"`
	Items              []PriceItem `json:"Items"`
	NextPageLink       string      `json:"NextPageLink"`
	Count              int         `json:"Count"`
}

// ExtractPricingData extracts pricing information from Azure Retail Prices API response.
// This parses the JSON response from the Azure Retail Prices API and normalizes.
// the pricing data into our standard Price format. The function handles multiple
// price items in a single response and filters out zero prices.
//
// Returns a slice of Price structs, one for each valid price item found.
// Zero prices are filtered out as they typically represent free tiers or included services.
func ExtractPricingData(responseJSON string) ([]pricing.Price, error) {
	var response PriceResponse
	if err := json.Unmarshal([]byte(responseJSON), &response); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response JSON: %w", err)
	}

	var prices []pricing.Price

	for _, item := range response.Items {
		price, err := extractPriceFromItem(item)
		if err != nil {
			// Log error but continue processing other items.
			continue
		}
		if price != nil {
			prices = append(prices, *price)
		}
	}

	return prices, nil
}

// extractPriceFromItem extracts a Price from a PriceItem.
// This normalizes Azure-specific pricing data into our standard Price format,.
// handling service name normalization, region mapping, and SKU identification.
//
// The function uses retail price if available, falling back to unit price.
// Zero prices are skipped as they represent free tiers or included services.
func extractPriceFromItem(item PriceItem) (*pricing.Price, error) {
	// Skip if no price available (free tier or included service).
	if item.RetailPrice == 0 && item.UnitPrice == 0 {
		return nil, nil
	}

	// Use retail price if available, otherwise fall back to unit price.
	// Retail price is the standard pricing, unit price is a fallback for some item types.
	priceAmount := item.RetailPrice
	if priceAmount == 0 {
		priceAmount = item.UnitPrice
	}

	// Skip zero prices (often used for free tiers or included services).
	if priceAmount == 0 {
		return nil, nil
	}

	// Extract service name and normalize.
	service := normalizeServiceName(item.ServiceName)
	if service == "" {
		// Try to derive from service family if service name is missing.
		service = normalizeServiceFamily(item.ServiceFamily)
	}

	// Extract SKU.
	// For Virtual Machines, prefer ArmSKUName (e.g., "Standard_B1s") as this matches
	// what Terraform uses in the vm_size attribute. SKUName is human-readable (e.g., "B1S Standard")
	// which doesn't match the Terraform config.
	sku := item.ArmSKUName
	if sku == "" {
		sku = item.SKUName
	}
	if sku == "" {
		sku = item.MeterName
	}
	if sku == "" {
		// Fallback to product name or meter ID.
		if item.ProductName != "" {
			sku = item.ProductName
		} else if item.MeterID != "" {
			sku = item.MeterID
		} else {
			return nil, fmt.Errorf("missing SKU information")
		}
	}

	// Extract region and normalize.
	region := normalizeRegion(item.ArmRegionName)
	if region == "" {
		region = normalizeLocation(item.Location)
	}
	if region == "" {
		// Some items may not have a region (global services).
		region = "global"
	}

	// Extract unit.
	unit := item.UnitOfMeasure
	if unit == "" {
		unit = "per unit"
	}

	// Only process Consumption type for now (Reservation pricing can be added later).
	if item.Type != "" && item.Type != "Consumption" {
		// Skip non-consumption pricing for now.
		return nil, nil
	}

	return &pricing.Price{
		Provider: "azure",
		Service:  service,
		SKU:      sku,
		Region:   region,
		Amount:   priceAmount,
		Unit:     unit,
	}, nil
}

// normalizeServiceName normalizes Azure service names to our internal format.
func normalizeServiceName(serviceName string) string {
	if serviceName == "" {
		return ""
	}

	// Map Azure service names to our internal service codes.
	serviceMap := map[string]string{
		"Virtual Machines":                       "vm",
		"Storage":                                "storage",
		"SQL Database":                           "sql",
		"Azure Cosmos DB":                        "cosmosdb",
		"Azure Kubernetes Service":               "aks",
		"App Service":                            "appservice",
		"Azure Functions":                        "functions",
		"Azure Container Instances":              "aci",
		"Azure Container Registry":               "acr",
		"Azure Load Balancer":                    "loadbalancer",
		"Azure Application Gateway":              "appgateway",
		"Azure VPN Gateway":                      "vpngateway",
		"Azure ExpressRoute":                     "expressroute",
		"Azure CDN":                              "cdn",
		"Azure DNS":                              "dns",
		"Azure Traffic Manager":                  "trafficmanager",
		"Azure Front Door":                       "frontdoor",
		"Azure Firewall":                         "firewall",
		"Azure Key Vault":                        "keyvault",
		"Azure Monitor":                          "monitor",
		"Azure Log Analytics":                    "loganalytics",
		"Azure Backup":                           "backup",
		"Azure Site Recovery":                    "siterecovery",
		"Azure Active Directory":                 "aad",
		"Azure Active Directory B2C":             "aadb2c",
		"Azure Active Directory Domain Services": "aadds",
	}

	// Check exact match first.
	if normalized, ok := serviceMap[serviceName]; ok {
		return normalized
	}

	// Check case-insensitive match.
	for key, value := range serviceMap {
		if key == serviceName {
			return value
		}
	}

	// Return lowercase version if not in map.
	return strings.ToLower(strings.ReplaceAll(serviceName, " ", ""))
}

// normalizeServiceFamily normalizes Azure service families to service codes.
func normalizeServiceFamily(serviceFamily string) string {
	if serviceFamily == "" {
		return ""
	}

	familyMap := map[string]string{
		"Compute":               "vm",
		"Storage":               "storage",
		"Databases":             "sql",
		"Networking":            "network",
		"Security":              "security",
		"Analytics":             "analytics",
		"AI + Machine Learning": "ai",
		"Integration":           "integration",
		"IoT":                   "iot",
		"Developer Tools":       "devtools",
	}

	if normalized, ok := familyMap[serviceFamily]; ok {
		return normalized
	}

	return strings.ToLower(strings.ReplaceAll(serviceFamily, " ", ""))
}

// normalizeRegion normalizes Azure region codes to our internal format.
func normalizeRegion(region string) string {
	if region == "" {
		return ""
	}

	// Azure region codes are already in standard format (e.g., "eastus", "westus2")
	// Just return as-is, but ensure lowercase.
	return strings.ToLower(region)
}

// normalizeLocation normalizes Azure location descriptions to region codes.
func normalizeLocation(location string) string {
	if location == "" {
		return ""
	}

	// Map location descriptions to region codes.
	locationMap := map[string]string{
		"US East":              "eastus",
		"US East 2":            "eastus2",
		"US West":              "westus",
		"US West 2":            "westus2",
		"US Central":           "centralus",
		"US North Central":     "northcentralus",
		"US South Central":     "southcentralus",
		"US West Central":      "westcentralus",
		"Canada East":          "canadaeast",
		"Canada Central":       "canadacentral",
		"UK South":             "uksouth",
		"UK West":              "ukwest",
		"West Europe":          "westeurope",
		"North Europe":         "northeurope",
		"France Central":       "francecentral",
		"France South":         "francesouth",
		"Germany West Central": "germanywestcentral",
		"Germany North":        "germanynorth",
		"Switzerland North":    "switzerlandnorth",
		"Switzerland West":     "switzerlandwest",
		"Norway East":          "norwayeast",
		"Norway West":          "norwaywest",
		"UAE North":            "uaenorth",
		"UAE Central":          "uaecentral",
		"South Africa North":   "southafricanorth",
		"South Africa West":    "southafricawest",
		"Japan East":           "japaneast",
		"Japan West":           "japanwest",
		"Korea Central":        "koreacentral",
		"Korea South":          "koreasouth",
		"India Central":        "indiacentral",
		"India South":          "indiasouth",
		"India West":           "indiawest",
		"Southeast Asia":       "southeastasia",
		"East Asia":            "eastasia",
		"Australia East":       "australiaeast",
		"Australia Southeast":  "australiasoutheast",
		"Australia Central":    "australiacentral",
		"Australia Central 2":  "australiacentral2",
		"Brazil South":         "brazilsouth",
		"Brazil Southeast":     "brazilsoutheast",
	}

	if normalized, ok := locationMap[location]; ok {
		return normalized
	}

	// If it looks like a region code already, return as-is.
	if len(location) > 0 && (location[0] >= 'a' && location[0] <= 'z') {
		return strings.ToLower(location)
	}

	return ""
}

// ExtractPricingDataBatch extracts pricing data from multiple response JSON strings.
func ExtractPricingDataBatch(responseJSONs []string) ([]pricing.Price, error) {
	var allPrices []pricing.Price

	for _, jsonStr := range responseJSONs {
		prices, err := ExtractPricingData(jsonStr)
		if err != nil {
			// Log error but continue processing other responses.
			continue
		}
		allPrices = append(allPrices, prices...)
	}

	return allPrices, nil
}
