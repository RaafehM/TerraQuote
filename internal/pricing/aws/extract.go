// Package aws provides AWS Pricing API integration for terraquote.
package aws

import (
	"encoding/json"
	"fmt"

	"github.com/raafeh/terraquote/internal/pricing"
)

// ProductAttributes represents the attributes section of an AWS Pricing API product.
type ProductAttributes map[string]string

// PriceDimension represents a price dimension in AWS Pricing API.
type PriceDimension struct {
	Unit         string `json:"unit"`
	PricePerUnit struct {
		USD string `json:"USD"`
	} `json:"pricePerUnit"`
}

// Terms represents the terms section of an AWS Pricing API product.
type Terms struct {
	OnDemand map[string]struct {
		PriceDimensions map[string]PriceDimension `json:"priceDimensions"`
	} `json:"OnDemand"`
	Reserved map[string]struct {
		PriceDimensions map[string]PriceDimension `json:"priceDimensions"`
	} `json:"Reserved"`
}

// ProductJSON represents the structure of an AWS Pricing API product JSON.
type ProductJSON struct {
	Product struct {
		Attributes ProductAttributes `json:"attributes"`
	} `json:"product"`
	Terms Terms `json:"terms"`
}

// ExtractPricingData extracts pricing information from AWS Pricing API product JSON.
// Returns a slice of Price structs, one for each price dimension found.
func ExtractPricingData(productJSON string) ([]pricing.Price, error) {
	var product ProductJSON
	if err := json.Unmarshal([]byte(productJSON), &product); err != nil {
		return nil, fmt.Errorf("failed to unmarshal product JSON: %w", err)
	}

	var prices []pricing.Price

	// Extract service code
	serviceCode := product.Product.Attributes["servicecode"]
	if serviceCode == "" {
		return nil, fmt.Errorf("missing servicecode in product attributes")
	}

	// Extract region/location
	region := product.Product.Attributes["location"]
	if region == "" {
		region = product.Product.Attributes["regionCode"]
	}

	// Extract SKU
	sku := product.Product.Attributes["sku"]
	if sku == "" {
		// Try to construct SKU from other attributes
		sku = constructSKU(product.Product.Attributes)
	}

	// Extract OnDemand pricing
	for termKey, term := range product.Terms.OnDemand {
		for dimKey, dimension := range term.PriceDimensions {
			price, err := extractPriceFromDimension(
				serviceCode,
				sku,
				region,
				dimension,
				termKey,
				dimKey,
			)
			if err != nil {
				// Log error but continue processing other dimensions
				continue
			}
			if price != nil {
				prices = append(prices, *price)
			}
		}
	}

	// Extract Reserved pricing (if needed in future)
	// For now, we focus on OnDemand pricing

	return prices, nil
}

// extractPriceFromDimension extracts a Price from a PriceDimension.
func extractPriceFromDimension(
	serviceCode, sku, region string,
	dimension PriceDimension,
	termKey, dimKey string,
) (*pricing.Price, error) {
	// Parse USD price
	if dimension.PricePerUnit.USD == "" {
		return nil, nil // No price available
	}

	var priceAmount float64
	if _, err := fmt.Sscanf(dimension.PricePerUnit.USD, "%f", &priceAmount); err != nil {
		// Try parsing as "0.0000000000" format
		if dimension.PricePerUnit.USD == "0" || dimension.PricePerUnit.USD == "0.0000000000" {
			priceAmount = 0
		} else {
			return nil, fmt.Errorf("failed to parse price: %w", err)
		}
	}

	// Skip zero prices (often used for free tiers or included services)
	if priceAmount == 0 {
		return nil, nil
	}

	unit := dimension.Unit
	if unit == "" {
		unit = "per unit"
	}

	return &pricing.Price{
		Provider: "aws",
		Service:  normalizeServiceCode(serviceCode),
		SKU:      sku,
		Region:   normalizeRegion(region),
		Amount:   priceAmount,
		Unit:     unit,
	}, nil
}

// constructSKU attempts to construct a SKU from product attributes.
func constructSKU(attrs ProductAttributes) string {
	// Try common SKU patterns
	if instanceType := attrs["instanceType"]; instanceType != "" {
		return instanceType
	}
	if storageClass := attrs["storageClass"]; storageClass != "" {
		return storageClass
	}
	if volumeType := attrs["volumeType"]; volumeType != "" {
		return volumeType
	}
	if productFamily := attrs["productFamily"]; productFamily != "" {
		return productFamily
	}
	// Fallback to sku attribute if available
	return attrs["sku"]
}

// normalizeServiceCode normalizes AWS service codes to our internal format.
func normalizeServiceCode(serviceCode string) string {
	// Map AWS service codes to our internal service names
	serviceMap := map[string]string{
		"AmazonEC2":        "ec2",
		"AmazonRDS":        "rds",
		"AmazonS3":         "s3",
		"AmazonEBS":        "ebs",
		"AmazonELB":        "elb",
		"AmazonVPC":        "vpc",
		"AmazonLambda":     "lambda",
		"AWSDynamoDB":      "dynamodb",
		"AmazonCloudWatch": "cloudwatch",
	}

	if normalized, ok := serviceMap[serviceCode]; ok {
		return normalized
	}
	// Return lowercase version if not in map
	return serviceCode
}

// normalizeRegion normalizes AWS region codes to our internal format.
func normalizeRegion(region string) string {
	// AWS Pricing API returns location descriptions like "US East (N. Virginia)"
	// We need to map these to region codes
	regionMap := map[string]string{
		"US East (N. Virginia)":     "us-east-1",
		"US East (Ohio)":            "us-east-2",
		"US West (N. California)":   "us-west-1",
		"US West (Oregon)":          "us-west-2",
		"EU (Ireland)":              "eu-west-1",
		"EU (London)":               "eu-west-2",
		"EU (Frankfurt)":            "eu-central-1",
		"Asia Pacific (Tokyo)":      "ap-northeast-1",
		"Asia Pacific (Singapore)":  "ap-southeast-1",
		"Asia Pacific (Sydney)":     "ap-southeast-2",
		"Asia Pacific (Mumbai)":     "ap-south-1",
		"South America (São Paulo)": "sa-east-1",
		"Canada (Central)":          "ca-central-1",
	}

	if normalized, ok := regionMap[region]; ok {
		return normalized
	}

	// If it's already a region code, return as-is
	if len(region) > 0 && (region[0] == 'u' || region[0] == 'e' || region[0] == 'a' || region[0] == 'c' || region[0] == 's') {
		// Check if it looks like a region code (e.g., us-east-1)
		return region
	}

	// Return as-is if we can't normalize
	return region
}

// ExtractPricingDataBatch extracts pricing data from multiple product JSON strings.
func ExtractPricingDataBatch(productJSONs []string) ([]pricing.Price, error) {
	var allPrices []pricing.Price

	for _, jsonStr := range productJSONs {
		prices, err := ExtractPricingData(jsonStr)
		if err != nil {
			// Log error but continue processing other products
			continue
		}
		allPrices = append(allPrices, prices...)
	}

	return allPrices, nil
}
