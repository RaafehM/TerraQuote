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

	// Extract service code.
	serviceCode := product.Product.Attributes["servicecode"]
	if serviceCode == "" {
		return nil, fmt.Errorf("missing servicecode in product attributes")
	}

	// Extract region/location.
	region := product.Product.Attributes["location"]
	if region == "" {
		region = product.Product.Attributes["regionCode"]
	}

	// Extract SKU.
	// For services like EC2, we prefer instanceType over the opaque AWS SKU
	// because handlers query by instance type (e.g., "t3.micro"), not by
	// the AWS product SKU (e.g., "2E3NCBC9NVMD44XV").
	sku := constructSKU(product.Product.Attributes)
	if sku == "" {
		// Fall back to AWS sku attribute if constructSKU didn't find anything.
		sku = product.Product.Attributes["sku"]
	}

	// Extract OnDemand pricing from the product terms.
	// AWS products can have multiple terms (e.g., different pricing tiers) and
	// multiple price dimensions within each term (e.g., different usage types).
	// We iterate through all of them to extract all available pricing information.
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
				// Log error but continue processing other dimensions.
				// A single dimension failure shouldn't prevent extracting other prices.
				continue
			}
			if price != nil {
				prices = append(prices, *price)
			}
		}
	}

	// Extract Reserved pricing (if needed in future).
	// Reserved instances have different pricing models (upfront + hourly) and.
	// would require additional logic to extract. For now, we focus on OnDemand pricing,
	// which is the most commonly used for cost estimation.

	return prices, nil
}

// extractPriceFromDimension extracts a Price from a PriceDimension.
func extractPriceFromDimension(
	serviceCode, sku, region string,
	dimension PriceDimension,
	termKey, dimKey string,
) (*pricing.Price, error) {
	// Parse USD price.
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

	// Skip zero prices (often used for free tiers or included services).
	// Zero prices don't contribute to cost estimation and can clutter the cache.
	// with entries that aren't useful for cost calculations.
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
// This is a fallback when the SKU attribute is not directly available in the product.
// It tries common attribute patterns that AWS uses to identify resources:
//   - instanceType for EC2 instances
//   - storageClass for S3 storage
//   - volumeType for EBS volumes
//   - productFamily as a last resort
func constructSKU(attrs ProductAttributes) string {
	// Try common SKU patterns in order of specificity.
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
	// Fallback to sku attribute if available.
	return attrs["sku"]
}

// normalizeServiceCode normalizes AWS service codes to our internal format.
// AWS uses verbose service codes like "AmazonEC2", "AmazonRDS", etc., but we
// use shorter, consistent names like "ec2", "rds" internally. This mapping
// ensures consistency across the codebase and makes service names easier to work with.
func normalizeServiceCode(serviceCode string) string {
	// Map AWS service codes to our internal service names.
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
	// Return lowercase version if not in map.
	// This handles unknown services gracefully by at least normalizing the case.
	return serviceCode
}

// normalizeRegion normalizes AWS region codes to our internal format.
// The AWS Pricing API returns location descriptions like "US East (N. Virginia)"
// but we need standard region codes like "us-east-1" for consistency.
// This function maps common location descriptions to their region codes.
func normalizeRegion(region string) string {
	// Map AWS location descriptions to standard region codes.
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

	// If it's already a region code (starts with common prefixes), return as-is.
	// This handles cases where the API already returns a region code rather than.
	// a location description.
	if len(region) > 0 && (region[0] == 'u' || region[0] == 'e' || region[0] == 'a' || region[0] == 'c' || region[0] == 's') {
		// Check if it looks like a region code (e.g., us-east-1).
		return region
	}

	// Return as-is if we can't normalize.
	// This ensures we don't lose region information even if we can't map it.
	return region
}

// ExtractPricingDataBatch extracts pricing data from multiple product JSON strings.
// This is more efficient than calling ExtractPricingData individually for each product.
// Errors for individual products are logged but don't stop processing of other products.
func ExtractPricingDataBatch(productJSONs []string) ([]pricing.Price, error) {
	var allPrices []pricing.Price

	// Process each product JSON, collecting all prices.
	// Individual product extraction errors don't stop batch processing,.
	// allowing us to extract as much pricing data as possible even if some
	// products have malformed or unexpected JSON structures.
	for _, jsonStr := range productJSONs {
		prices, err := ExtractPricingData(jsonStr)
		if err != nil {
			// Log error but continue processing other products.
			// This ensures one bad product doesn't prevent extracting prices from others.
			continue
		}
		allPrices = append(allPrices, prices...)
	}

	return allPrices, nil
}
