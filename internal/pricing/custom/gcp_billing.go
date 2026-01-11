package custom

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// GCPBillingImporter imports pricing data from GCP billing export files (CSV).
type GCPBillingImporter struct{}

// NewGCPBillingImporter creates a new GCP billing importer.
func NewGCPBillingImporter() *GCPBillingImporter {
	return &GCPBillingImporter{}
}

// ImportFromFile imports pricing data from a GCP billing export CSV file
// and generates a custom pricing file with the extracted pricing information.
//
// The CSV file should contain columns:
// - sku.id: GCP SKU identifier
// - sku.description: SKU description
// - pricing.unit_price: Price per unit
// - pricing.currency: Currency code (USD expected)
// - location.region: GCP region
//
// Returns a PricingFile with overrides extracted from the billing export.
func (i *GCPBillingImporter) ImportFromFile(filePath string) (*PricingFile, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open GCP billing file: %w", err)
	}
	defer file.Close()

	return i.ImportFromCSVReader(file)
}

// ImportFromCSVReader imports pricing data from a GCP billing CSV reader.
func (i *GCPBillingImporter) ImportFromCSVReader(reader io.Reader) (*PricingFile, error) {
	csvReader := csv.NewReader(reader)

	// Read header row to find column indices.
	header, err := csvReader.Read()
	if err != nil {
		return nil, fmt.Errorf("failed to read header: %w", err)
	}

	// Find column indices.
	indices := i.findColumnIndices(header)
	if indices.skuID == -1 {
		return nil, fmt.Errorf("required column 'sku.id' or 'sku_id' not found")
	}
	if indices.unitPrice == -1 {
		return nil, fmt.Errorf("required column 'pricing.unit_price' or 'unit_price' not found")
	}

	// Map to store unique pricing entries.
	pricingMap := make(map[string]*gcpPricingEntry)

	// Read data rows.
	lineNum := 2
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

		// Aggregate pricing entries.
		key := fmt.Sprintf("%s/%s/%s/%s", entry.provider, entry.service, entry.sku, entry.region)
		if existing, ok := pricingMap[key]; ok {
			// Update average price if needed.
			if entry.pricePerUnit > 0 {
				existing.pricePerUnit = entry.pricePerUnit
			}
		} else {
			pricingMap[key] = entry
		}

		lineNum++
	}

	// Convert pricing map to PricingFile structure.
	return i.buildPricingFileFromGCP(pricingMap), nil
}

// gcpColumnIndices holds the indices of required columns in GCP billing CSV.
type gcpColumnIndices struct {
	skuID        int
	skuDesc      int
	unitPrice    int
	currency     int
	region       int
}

// findColumnIndices finds the indices of required columns in the header.
func (i *GCPBillingImporter) findColumnIndices(header []string) gcpColumnIndices {
	indices := gcpColumnIndices{
		skuID:     -1,
		skuDesc:   -1,
		unitPrice: -1,
		currency:  -1,
		region:    -1,
	}

	for idx, col := range header {
		colLower := strings.ToLower(col)
		switch {
		case colLower == "sku.id" || colLower == "sku_id":
			indices.skuID = idx
		case colLower == "sku.description" || colLower == "sku_desc" || colLower == "sku_description":
			indices.skuDesc = idx
		case colLower == "pricing.unit_price" || colLower == "unit_price" || colLower == "pricing_unit_price":
			indices.unitPrice = idx
		case colLower == "pricing.currency" || colLower == "currency":
			indices.currency = idx
		case colLower == "location.region" || colLower == "region" || colLower == "location_region":
			indices.region = idx
		}
	}

	return indices
}

// gcpPricingEntry represents a pricing entry extracted from GCP billing export.
type gcpPricingEntry struct {
	provider     string
	service      string
	sku          string
	region       string
	unit         string
	pricePerUnit float64
}

// extractPricingFromRow extracts pricing information from a CSV row.
func (i *GCPBillingImporter) extractPricingFromRow(record []string, indices gcpColumnIndices, lineNum int) (*gcpPricingEntry, error) {
	// Get SKU ID.
	if indices.skuID >= len(record) {
		return nil, fmt.Errorf("line %d: skuID column out of range", lineNum)
	}
	skuID := record[indices.skuID]
	if skuID == "" {
		return nil, nil // Skip empty rows
	}

	// Parse unit price.
	var pricePerUnit float64
	if indices.unitPrice < len(record) && record[indices.unitPrice] != "" {
		parsed, err := strconv.ParseFloat(record[indices.unitPrice], 64)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid unit price: %w", lineNum, err)
		}
		pricePerUnit = parsed
	}

	// Skip zero price entries.
	if pricePerUnit == 0 {
		return nil, nil
	}

	// Check currency (should be USD).
	if indices.currency < len(record) && record[indices.currency] != "" {
		currency := strings.ToUpper(record[indices.currency])
		if currency != "USD" {
			// Skip non-USD entries for now.
			return nil, nil
		}
	}

	// Extract service name from SKU description or SKU ID.
	skuDesc := ""
	if indices.skuDesc < len(record) {
		skuDesc = record[indices.skuDesc]
	}
	service := i.normalizeGCPService(skuDesc, skuID)

	// Extract SKU from SKU ID or description.
	sku := i.extractGCPSKU(skuID, skuDesc, service)

	// Extract unit (default to "Hrs" for compute, "GB-Mo" for storage).
	unit := "Hrs" // Default
	if strings.Contains(strings.ToLower(skuDesc), "storage") || strings.Contains(strings.ToLower(skuDesc), "gb") {
		unit = "GB-Mo"
	}

	// Extract region.
	region := "us-central1" // Default
	if indices.region < len(record) && record[indices.region] != "" {
		region = i.normalizeGCPRegion(record[indices.region])
	}

	return &gcpPricingEntry{
		provider:     "gcp",
		service:      service,
		sku:          sku,
		region:       region,
		unit:         unit,
		pricePerUnit: pricePerUnit,
	}, nil
}

// normalizeGCPService normalizes GCP SKU description/ID to service name.
func (i *GCPBillingImporter) normalizeGCPService(skuDesc, skuID string) string {
	// Try to extract service from SKU description.
	text := strings.ToLower(skuDesc)
	if text == "" {
		text = strings.ToLower(skuID)
	}

	// Common GCP service patterns (check more specific first).
	if strings.Contains(text, "bigquery") {
		return "bigquery"
	}
	if strings.Contains(text, "cloud sql") || strings.Contains(text, "sql") {
		return "cloud_sql"
	}
	if strings.Contains(text, "kubernetes") || strings.Contains(text, "gke") {
		return "gke"
	}
	if strings.Contains(text, "cloud run") {
		return "cloud_run"
	}
	if strings.Contains(text, "cloud storage") || (strings.Contains(text, "storage") && !strings.Contains(text, "bigquery")) {
		return "storage"
	}
	if strings.Contains(text, "compute engine") || strings.Contains(text, "instance") {
		return "compute_engine"
	}

	// Default.
	return "compute_engine"
}

// extractGCPSKU extracts SKU from GCP SKU ID or description.
func (i *GCPBillingImporter) extractGCPSKU(skuID, skuDesc, service string) string {
	// For compute engine, try to extract machine type from SKU ID.
	if service == "compute_engine" {
		// GCP SKU IDs often contain machine type (e.g., "E2-1-2-30" for e2-standard-2).
		// Try to extract from SKU description first.
		if skuDesc != "" {
			// Look for machine type patterns in description.
			parts := strings.Fields(skuDesc)
			for _, part := range parts {
				if strings.Contains(part, "standard") || strings.Contains(part, "highmem") || strings.Contains(part, "highcpu") {
					// Try to construct machine type.
					if strings.Contains(part, "standard") {
						return "n1-standard-1" // Default, could be improved with better parsing
					}
				}
			}
		}
	}

	// Use SKU ID as SKU if no better option.
	if skuID != "" {
		return skuID
	}

	return skuDesc
}

// normalizeGCPRegion normalizes GCP region format.
func (i *GCPBillingImporter) normalizeGCPRegion(region string) string {
	// GCP regions are typically lowercase (e.g., "us-central1", "europe-west1").
	return strings.ToLower(strings.TrimSpace(region))
}

// buildPricingFileFromGCP converts the pricing map to a PricingFile structure.
func (i *GCPBillingImporter) buildPricingFileFromGCP(pricingMap map[string]*gcpPricingEntry) *PricingFile {
	file := &PricingFile{
		Overrides: make(map[string]map[string][]Override),
	}

	// Group entries by provider and service.
	for _, entry := range pricingMap {
		if entry.sku == "" {
			continue // Skip entries without SKU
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
