package custom

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// AzureBillingImporter imports pricing data from Azure billing export files (CSV or JSON).
type AzureBillingImporter struct{}

// NewAzureBillingImporter creates a new Azure billing importer.
func NewAzureBillingImporter() *AzureBillingImporter {
	return &AzureBillingImporter{}
}

// ImportFromFile imports pricing data from an Azure billing export file (CSV or JSON)
// and generates a custom pricing file with the extracted pricing information.
//
// The file format is automatically detected based on the file extension.
// CSV files should contain columns: MeterId, MeterName, UnitOfMeasure, UnitPrice, ResourceLocation
// JSON files should contain an array of objects with the same fields.
//
// Returns a PricingFile with overrides extracted from the billing export.
func (i *AzureBillingImporter) ImportFromFile(filePath string) (*PricingFile, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open Azure billing file: %w", err)
	}
	defer file.Close()

	// Detect format from extension.
	if strings.HasSuffix(strings.ToLower(filePath), ".json") {
		return i.ImportFromJSONReader(file)
	}
	return i.ImportFromCSVReader(file)
}

// ImportFromCSVReader imports pricing data from an Azure billing CSV reader.
func (i *AzureBillingImporter) ImportFromCSVReader(reader io.Reader) (*PricingFile, error) {
	csvReader := csv.NewReader(reader)

	// Read header row to find column indices.
	header, err := csvReader.Read()
	if err != nil {
		return nil, fmt.Errorf("failed to read header: %w", err)
	}

	// Find column indices.
	indices := i.findCSVColumnIndices(header)
	if indices.meterID == -1 {
		return nil, fmt.Errorf("required column 'MeterId' not found")
	}
	if indices.unitPrice == -1 {
		return nil, fmt.Errorf("required column 'UnitPrice' not found")
	}

	// Map to store unique pricing entries.
	pricingMap := make(map[string]*azurePricingEntry)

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
		entry, err := i.extractPricingFromCSVRow(record, indices, lineNum)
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
	return i.buildPricingFileFromAzure(pricingMap), nil
}

// ImportFromJSONReader imports pricing data from an Azure billing JSON reader.
func (i *AzureBillingImporter) ImportFromJSONReader(reader io.Reader) (*PricingFile, error) {
	var records []map[string]interface{}
	decoder := json.NewDecoder(reader)
	if err := decoder.Decode(&records); err != nil {
		return nil, fmt.Errorf("failed to decode JSON: %w", err)
	}

	// Map to store unique pricing entries.
	pricingMap := make(map[string]*azurePricingEntry)

	// Process each record.
	for idx, record := range records {
		entry, err := i.extractPricingFromJSONRecord(record, idx+1)
		if err != nil {
			continue
		}
		if entry == nil {
			continue
		}

		// Aggregate pricing entries.
		key := fmt.Sprintf("%s/%s/%s/%s", entry.provider, entry.service, entry.sku, entry.region)
		if existing, ok := pricingMap[key]; ok {
			if entry.pricePerUnit > 0 {
				existing.pricePerUnit = entry.pricePerUnit
			}
		} else {
			pricingMap[key] = entry
		}
	}

	// Convert pricing map to PricingFile structure.
	return i.buildPricingFileFromAzure(pricingMap), nil
}

// azureCSVColumnIndices holds the indices of required columns in Azure billing CSV.
type azureCSVColumnIndices struct {
	meterID          int
	meterName        int
	unitOfMeasure    int
	unitPrice        int
	resourceLocation int
}

// findCSVColumnIndices finds the indices of required columns in the header.
func (i *AzureBillingImporter) findCSVColumnIndices(header []string) azureCSVColumnIndices {
	indices := azureCSVColumnIndices{
		meterID:          -1,
		meterName:        -1,
		unitOfMeasure:    -1,
		unitPrice:        -1,
		resourceLocation: -1,
	}

	for idx, col := range header {
		colLower := strings.ToLower(col)
		switch {
		case colLower == "meterid" || colLower == "meter_id":
			indices.meterID = idx
		case colLower == "metername" || colLower == "meter_name":
			indices.meterName = idx
		case colLower == "unitofmeasure" || colLower == "unit_of_measure":
			indices.unitOfMeasure = idx
		case colLower == "unitprice" || colLower == "unit_price":
			indices.unitPrice = idx
		case colLower == "resourcelocation" || colLower == "resource_location" || colLower == "location":
			indices.resourceLocation = idx
		}
	}

	return indices
}

// azurePricingEntry represents a pricing entry extracted from Azure billing export.
type azurePricingEntry struct {
	provider     string
	service      string
	sku          string
	region       string
	unit         string
	pricePerUnit float64
}

// extractPricingFromCSVRow extracts pricing information from a CSV row.
func (i *AzureBillingImporter) extractPricingFromCSVRow(record []string, indices azureCSVColumnIndices, lineNum int) (*azurePricingEntry, error) {
	// Get MeterId.
	if indices.meterID >= len(record) {
		return nil, fmt.Errorf("line %d: meterID column out of range", lineNum)
	}
	meterID := record[indices.meterID]
	if meterID == "" {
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

	// Extract service name from meter name or meter ID.
	service := "virtual_machines" // Default
	meterName := ""
	if indices.meterName < len(record) {
		meterName = record[indices.meterName]
	}
	service = i.normalizeAzureService(meterName, meterID)

	// Extract SKU from meter name or meter ID.
	sku := i.extractAzureSKU(meterName, meterID, service)

	// Extract unit.
	unit := "Hrs" // Default
	if indices.unitOfMeasure < len(record) && record[indices.unitOfMeasure] != "" {
		unit = record[indices.unitOfMeasure]
	}

	// Extract region.
	region := "eastus" // Default
	if indices.resourceLocation < len(record) && record[indices.resourceLocation] != "" {
		region = i.normalizeAzureRegion(record[indices.resourceLocation])
	}

	return &azurePricingEntry{
		provider:     "azure",
		service:      service,
		sku:          sku,
		region:       region,
		unit:         unit,
		pricePerUnit: pricePerUnit,
	}, nil
}

// extractPricingFromJSONRecord extracts pricing information from a JSON record.
func (i *AzureBillingImporter) extractPricingFromJSONRecord(record map[string]interface{}, lineNum int) (*azurePricingEntry, error) {
	// Get MeterId.
	meterID, ok := getStringField(record, "MeterId", "meter_id", "meterId")
	if !ok || meterID == "" {
		return nil, nil // Skip empty rows
	}

	// Parse unit price.
	pricePerUnit, err := getFloatField(record, "UnitPrice", "unit_price", "unitPrice")
	if err != nil || pricePerUnit == 0 {
		return nil, nil
	}

	// Extract service name.
	meterName, _ := getStringField(record, "MeterName", "meter_name", "meterName")
	service := i.normalizeAzureService(meterName, meterID)

	// Extract SKU.
	sku := i.extractAzureSKU(meterName, meterID, service)

	// Extract unit.
	unit := "Hrs" // Default
	if unitStr, ok := getStringField(record, "UnitOfMeasure", "unit_of_measure", "unitOfMeasure"); ok {
		unit = unitStr
	}

	// Extract region.
	region := "eastus" // Default
	if regionStr, ok := getStringField(record, "ResourceLocation", "resource_location", "location"); ok {
		region = i.normalizeAzureRegion(regionStr)
	}

	return &azurePricingEntry{
		provider:     "azure",
		service:      service,
		sku:          sku,
		region:       region,
		unit:         unit,
		pricePerUnit: pricePerUnit,
	}, nil
}

// normalizeAzureService normalizes Azure meter name/ID to service name.
func (i *AzureBillingImporter) normalizeAzureService(meterName, meterID string) string {
	// Try to extract service from meter name.
	text := strings.ToLower(meterName)
	if text == "" {
		text = strings.ToLower(meterID)
	}

	// Common Azure service patterns.
	if strings.Contains(text, "virtual machine") || strings.Contains(text, "vm") {
		return "virtual_machines"
	}
	if strings.Contains(text, "storage") {
		return "storage"
	}
	if strings.Contains(text, "sql") || strings.Contains(text, "database") {
		return "sql_database"
	}
	if strings.Contains(text, "cosmos") {
		return "cosmos_db"
	}
	if strings.Contains(text, "app service") || strings.Contains(text, "web app") {
		return "app_service"
	}
	if strings.Contains(text, "kubernetes") || strings.Contains(text, "aks") {
		return "aks"
	}

	// Default.
	return "virtual_machines"
}

// extractAzureSKU extracts SKU from Azure meter name or ID.
func (i *AzureBillingImporter) extractAzureSKU(meterName, meterID, service string) string {
	// Try to extract SKU from meter name.
	text := meterName
	if text == "" {
		text = meterID
	}

	// For VMs, try to extract instance size (e.g., "Standard_D2s_v3").
	if service == "virtual_machines" {
		// Look for common VM size patterns.
		parts := strings.Fields(text)
		for _, part := range parts {
			if strings.HasPrefix(part, "Standard_") || strings.HasPrefix(part, "Basic_") {
				return part
			}
		}
	}

	// Use meter ID as SKU if no better option.
	if meterID != "" {
		return meterID
	}

	return text
}

// normalizeAzureRegion normalizes Azure region format.
func (i *AzureBillingImporter) normalizeAzureRegion(region string) string {
	// Azure regions are typically lowercase (e.g., "eastus", "westus2").
	return strings.ToLower(strings.TrimSpace(region))
}

// buildPricingFileFromAzure converts the pricing map to a PricingFile structure.
func (i *AzureBillingImporter) buildPricingFileFromAzure(pricingMap map[string]*azurePricingEntry) *PricingFile {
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

// Helper functions for JSON field extraction.
func getStringField(record map[string]interface{}, keys ...string) (string, bool) {
	for _, key := range keys {
		if val, ok := record[key]; ok {
			if str, ok := val.(string); ok {
				return str, true
			}
		}
		// Try case-insensitive match.
		for k, v := range record {
			if strings.EqualFold(k, key) {
				if str, ok := v.(string); ok {
					return str, true
				}
			}
		}
	}
	return "", false
}

func getFloatField(record map[string]interface{}, keys ...string) (float64, error) {
	for _, key := range keys {
		if val, ok := record[key]; ok {
			switch v := val.(type) {
			case float64:
				return v, nil
			case string:
				return strconv.ParseFloat(v, 64)
			}
		}
		// Try case-insensitive match.
		for k, v := range record {
			if strings.EqualFold(k, key) {
				switch val := v.(type) {
				case float64:
					return val, nil
				case string:
					return strconv.ParseFloat(val, 64)
				}
			}
		}
	}
	return 0, fmt.Errorf("field not found")
}
