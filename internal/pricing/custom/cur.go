// Package custom provides support for custom pricing overrides, enterprise discounts,
// and billing export imports to allow organizations to use negotiated rates and
// actual costs instead of list prices.
package custom

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// CURImporter imports pricing data from AWS Cost and Usage Report (CUR) CSV files.
type CURImporter struct{}

// NewCURImporter creates a new AWS CUR importer.
func NewCURImporter() *CURImporter {
	return &CURImporter{}
}

// ImportFromFile imports pricing data from an AWS CUR CSV file and generates
// a custom pricing file with the extracted pricing information.
//
// The CUR file should contain columns:
// - lineItem/ProductCode: AWS service code (e.g., "AmazonEC2")
// - lineItem/UsageType: Usage type/SKU identifier
// - pricing/unit: Billing unit (e.g., "Hrs", "GB-Mo")
// - lineItem/UnblendedCost: Cost amount
// - lineItem/UsageAmount: Usage amount
// - product/region: AWS region (e.g., "us-east-1")
//
// Returns a PricingFile with overrides extracted from the CUR.
func (i *CURImporter) ImportFromFile(filePath string) (*PricingFile, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open CUR file: %w", err)
	}
	defer file.Close()

	return i.ImportFromReader(file)
}

// ImportFromReader imports pricing data from an AWS CUR CSV reader.
func (i *CURImporter) ImportFromReader(reader io.Reader) (*PricingFile, error) {
	csvReader := csv.NewReader(reader)

	// Read header row to find column indices.
	header, err := csvReader.Read()
	if err != nil {
		return nil, fmt.Errorf("failed to read header: %w", err)
	}

	// Find column indices.
	indices := i.findColumnIndices(header)
	if indices.productCode == -1 {
		return nil, fmt.Errorf("required column 'lineItem/ProductCode' not found")
	}
	if indices.unblendedCost == -1 {
		return nil, fmt.Errorf("required column 'lineItem/UnblendedCost' not found")
	}
	if indices.usageAmount == -1 {
		return nil, fmt.Errorf("required column 'lineItem/UsageAmount' not found")
	}

	// Map to store unique pricing entries.
	// Key: provider/service/sku/region, Value: average price per unit
	pricingMap := make(map[string]*pricingEntry)

	// Read data rows.
	lineNum := 2 // Start at 2 (after header).
	for {
		record, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to read line %d: %w", lineNum, err)
		}

		// Extract pricing data from row.
		entry, err := i.extractPricingFromRow(record, indices, lineNum)
		if err != nil {
			// Log error but continue processing other rows.
			continue
		}
		if entry == nil {
			continue
		}

		// Aggregate pricing entries (average price per unit).
		key := fmt.Sprintf("%s/%s/%s/%s", entry.provider, entry.service, entry.sku, entry.region)
		if existing, ok := pricingMap[key]; ok {
			// Update average price.
			totalCost := existing.totalCost + entry.cost
			totalUsage := existing.totalUsage + entry.usage
			if totalUsage > 0 {
				existing.pricePerUnit = totalCost / totalUsage
				existing.totalCost = totalCost
				existing.totalUsage = totalUsage
			}
		} else {
			pricingMap[key] = entry
		}

		lineNum++
	}

	// Convert pricing map to PricingFile structure.
	return i.buildPricingFile(pricingMap), nil
}

// columnIndices holds the indices of required columns in the CUR CSV.
type columnIndices struct {
	productCode   int
	usageType     int
	unit          int
	unblendedCost int
	usageAmount   int
	region        int
}

// findColumnIndices finds the indices of required columns in the header.
func (i *CURImporter) findColumnIndices(header []string) columnIndices {
	indices := columnIndices{
		productCode:   -1,
		usageType:     -1,
		unit:          -1,
		unblendedCost: -1,
		usageAmount:   -1,
		region:        -1,
	}

	for idx, col := range header {
		switch col {
		case "lineItem/ProductCode":
			indices.productCode = idx
		case "lineItem/UsageType":
			indices.usageType = idx
		case "pricing/unit":
			indices.unit = idx
		case "lineItem/UnblendedCost":
			indices.unblendedCost = idx
		case "lineItem/UsageAmount":
			indices.usageAmount = idx
		case "product/region", "lineItem/AvailabilityZone":
			if indices.region == -1 {
				indices.region = idx
			}
		}
	}

	return indices
}

// pricingEntry represents a pricing entry extracted from CUR.
type pricingEntry struct {
	provider     string
	service      string
	sku          string
	region       string
	unit         string
	pricePerUnit float64
	totalCost    float64
	totalUsage   float64
	cost         float64
	usage        float64
}

// extractPricingFromRow extracts pricing information from a CSV row.
func (i *CURImporter) extractPricingFromRow(record []string, indices columnIndices, lineNum int) (*pricingEntry, error) {
	// Get required fields.
	if indices.productCode >= len(record) {
		return nil, fmt.Errorf("line %d: productCode column out of range", lineNum)
	}
	productCode := record[indices.productCode]
	if productCode == "" {
		return nil, nil // Skip empty rows.
	}

	// Parse cost.
	var cost float64
	if indices.unblendedCost < len(record) && record[indices.unblendedCost] != "" {
		parsed, err := strconv.ParseFloat(record[indices.unblendedCost], 64)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid cost value: %w", lineNum, err)
		}
		cost = parsed
	}

	// Parse usage amount.
	var usage float64
	if indices.usageAmount < len(record) && record[indices.usageAmount] != "" {
		parsed, err := strconv.ParseFloat(record[indices.usageAmount], 64)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid usage amount: %w", lineNum, err)
		}
		usage = parsed
	}

	// Skip zero cost or zero usage entries.
	if cost == 0 || usage == 0 {
		return nil, nil
	}

	// Calculate price per unit.
	pricePerUnit := cost / usage

	// Extract service name (normalize product code).
	service := i.normalizeServiceName(productCode)

	// Extract SKU from usage type.
	sku := ""
	if indices.usageType < len(record) {
		sku = i.extractSKUFromUsageType(record[indices.usageType], service)
	}

	// Extract unit.
	unit := "Hrs" // Default.
	if indices.unit < len(record) && record[indices.unit] != "" {
		unit = record[indices.unit]
	}

	// Extract region.
	region := "us-east-1" // Default.
	if indices.region < len(record) && record[indices.region] != "" {
		region = i.normalizeRegion(record[indices.region])
	}

	return &pricingEntry{
		provider:     "aws",
		service:      service,
		sku:          sku,
		region:       region,
		unit:         unit,
		pricePerUnit: pricePerUnit,
		totalCost:    cost,
		totalUsage:   usage,
		cost:         cost,
		usage:        usage,
	}, nil
}

// normalizeServiceName normalizes AWS product code to service name.
func (i *CURImporter) normalizeServiceName(productCode string) string {
	// Map common AWS product codes to service names.
	serviceMap := map[string]string{
		"AmazonEC2":         "ec2",
		"AmazonRDS":         "rds",
		"AmazonS3":          "s3",
		"AmazonEBS":         "ebs",
		"AWSLambda":         "lambda",
		"AmazonDynamoDB":    "dynamodb",
		"AmazonCloudFront":  "cloudfront",
		"AmazonElastiCache": "elasticache",
		"AmazonVPC":         "vpc",
		"AmazonRoute53":     "route53",
	}

	if service, ok := serviceMap[productCode]; ok {
		return service
	}

	// Default: convert to lowercase and remove "Amazon" prefix.
	service := strings.ToLower(productCode)
	service = strings.TrimPrefix(service, "amazon")
	return service
}

// extractSKUFromUsageType extracts SKU from AWS usage type.
func (i *CURImporter) extractSKUFromUsageType(usageType, service string) string {
	if usageType == "" {
		return ""
	}

	// For EC2 and RDS, usage type often contains instance type (e.g., "BoxUsage:t3.micro", "InstanceUsage:db.t3.micro").
	if service == "ec2" || service == "rds" {
		parts := strings.Split(usageType, ":")
		if len(parts) > 1 {
			return strings.ToLower(parts[len(parts)-1])
		}
		// Try to extract instance type from usage type.
		if strings.Contains(usageType, "BoxUsage") || strings.Contains(usageType, "InstanceUsage") {
			parts := strings.Split(usageType, ".")
			if len(parts) > 0 {
				return strings.ToLower(parts[len(parts)-1])
			}
		}
	}

	// For other services, use usage type as-is (normalized).
	return strings.ToLower(usageType)
}

// normalizeRegion normalizes AWS region format.
func (i *CURImporter) normalizeRegion(region string) string {
	// Remove availability zone suffix if present (e.g., "us-east-1a" -> "us-east-1").
	if len(region) > 0 && region[len(region)-1] >= 'a' && region[len(region)-1] <= 'z' {
		region = region[:len(region)-1]
	}
	return region
}

// buildPricingFile converts the pricing map to a PricingFile structure.
func (i *CURImporter) buildPricingFile(pricingMap map[string]*pricingEntry) *PricingFile {
	file := &PricingFile{
		Overrides: make(map[string]map[string][]Override),
	}

	// Group entries by provider and service.
	for _, entry := range pricingMap {
		if entry.sku == "" {
			continue // Skip entries without SKU.
		}

		// Initialize provider map if needed.
		if file.Overrides[entry.provider] == nil {
			file.Overrides[entry.provider] = make(map[string][]Override)
		}

		// Initialize service map if needed.
		if file.Overrides[entry.provider][entry.service] == nil {
			file.Overrides[entry.provider][entry.service] = []Override{}
		}

		// Add override.
		override := Override{
			SKU:    entry.sku,
			Region: entry.region,
			Price:  entry.pricePerUnit,
			Unit:   entry.unit,
		}

		file.Overrides[entry.provider][entry.service] = append(
			file.Overrides[entry.provider][entry.service],
			override,
		)
	}

	return file
}
