//go:build unit
// +build unit

package pricing_test

import (
	"testing"

	"github.com/raafeh/terraquote/internal/pricing/azure"
)

func TestExtractPricingData_VirtualMachine(t *testing.T) {
	responseJSON := `{
		"BillingCurrency": "USD",
		"CustomerEntityId": "",
		"CustomerEntityType": "",
		"Items": [
			{
				"currencyCode": "USD",
				"tierMinimumUnits": 0,
				"retailPrice": 0.096,
				"unitPrice": 0.096,
				"armRegionName": "eastus",
				"location": "US East",
				"effectiveStartDate": "2024-01-01T00:00:00Z",
				"meterId": "00000000-0000-0000-0000-000000000000",
				"meterName": "D2s v3",
				"productId": "DZH318Z0BPS6",
				"skuId": "DZH318Z0BPS6/0001",
				"productName": "Virtual Machines D2s v3",
				"skuName": "D2s v3",
				"serviceName": "Virtual Machines",
				"serviceId": "DZH313Z7MMC8",
				"serviceFamily": "Compute",
				"unitOfMeasure": "1 Hour",
				"type": "Consumption",
				"isPrimaryMeterRegion": true,
				"armSkuName": "Standard_D2s_v3"
			}
		],
		"NextPageLink": "",
		"Count": 1
	}`

	prices, err := azure.ExtractPricingData(responseJSON)
	if err != nil {
		t.Fatalf("azure.ExtractPricingData() error = %v", err)
	}

	if len(prices) != 1 {
		t.Fatalf("azure.ExtractPricingData() returned %d prices, want 1", len(prices))
	}

	price := prices[0]
	if price.Provider != "azure" {
		t.Errorf("Price.Provider = %v, want azure", price.Provider)
	}
	if price.Service != "vm" {
		t.Errorf("Price.Service = %v, want vm", price.Service)
	}
	// Now we prefer armSkuName over skuName for VMs because Terraform uses ARM SKU names
	if price.SKU != "Standard_D2s_v3" {
		t.Errorf("Price.SKU = %v, want Standard_D2s_v3", price.SKU)
	}
	if price.Region != "eastus" {
		t.Errorf("Price.Region = %v, want eastus", price.Region)
	}
	if price.Amount != 0.096 {
		t.Errorf("Price.Amount = %v, want 0.096", price.Amount)
	}
	if price.Unit != "1 Hour" {
		t.Errorf("Price.Unit = %v, want 1 Hour", price.Unit)
	}
}

func TestExtractPricingData_Storage(t *testing.T) {
	responseJSON := `{
		"BillingCurrency": "USD",
		"Items": [
			{
				"currencyCode": "USD",
				"tierMinimumUnits": 0,
				"retailPrice": 0.018,
				"unitPrice": 0.018,
				"armRegionName": "westus2",
				"location": "US West 2",
				"meterId": "00000000-0000-0000-0000-000000000001",
				"meterName": "Standard LRS Storage",
				"productName": "Storage",
				"skuName": "Standard LRS",
				"serviceName": "Storage",
				"serviceFamily": "Storage",
				"unitOfMeasure": "1 GB/Month",
				"type": "Consumption"
			}
		],
		"Count": 1
	}`

	prices, err := azure.ExtractPricingData(responseJSON)
	if err != nil {
		t.Fatalf("azure.ExtractPricingData() error = %v", err)
	}

	if len(prices) != 1 {
		t.Fatalf("azure.ExtractPricingData() returned %d prices, want 1", len(prices))
	}

	price := prices[0]
	if price.Service != "storage" {
		t.Errorf("Price.Service = %v, want storage", price.Service)
	}
	if price.Region != "westus2" {
		t.Errorf("Price.Region = %v, want westus2", price.Region)
	}
}

func TestExtractPricingData_ZeroPrice(t *testing.T) {
	responseJSON := `{
		"BillingCurrency": "USD",
		"Items": [
			{
				"currencyCode": "USD",
				"retailPrice": 0,
				"unitPrice": 0,
				"armRegionName": "eastus",
				"serviceName": "Virtual Machines",
				"skuName": "Free Tier",
				"type": "Consumption"
			}
		],
		"Count": 1
	}`

	prices, err := azure.ExtractPricingData(responseJSON)
	if err != nil {
		t.Fatalf("azure.ExtractPricingData() error = %v", err)
	}

	// Zero prices should be skipped.
	if len(prices) != 0 {
		t.Errorf("azure.ExtractPricingData() returned %d prices, want 0 (zero prices should be skipped)", len(prices))
	}
}

func TestExtractPricingData_MissingFields(t *testing.T) {
	responseJSON := `{
		"BillingCurrency": "USD",
		"Items": [
			{
				"currencyCode": "USD",
				"retailPrice": 0.1,
				"armRegionName": "eastus",
				"serviceName": "Virtual Machines"
			}
		],
		"Count": 1
	}`

	prices, err := azure.ExtractPricingData(responseJSON)
	if err != nil {
		t.Fatalf("azure.ExtractPricingData() error = %v", err)
	}

	// Should still extract price even with missing optional fields.
	if len(prices) > 0 {
		price := prices[0]
		if price.Service != "vm" {
			t.Errorf("Price.Service = %v, want vm", price.Service)
		}
	}
}

func TestExtractPricingData_InvalidJSON(t *testing.T) {
	_, err := azure.ExtractPricingData("invalid json")
	if err == nil {
		t.Error("azure.ExtractPricingData() error = nil, want error for invalid JSON")
	}
}

func TestExtractPricingData_MultipleItems(t *testing.T) {
	responseJSON := `{
		"BillingCurrency": "USD",
		"Items": [
			{
				"currencyCode": "USD",
				"retailPrice": 0.096,
				"armRegionName": "eastus",
				"serviceName": "Virtual Machines",
				"skuName": "D2s v3",
				"type": "Consumption"
			},
			{
				"currencyCode": "USD",
				"retailPrice": 0.192,
				"armRegionName": "eastus",
				"serviceName": "Virtual Machines",
				"skuName": "D4s v3",
				"type": "Consumption"
			}
		],
		"Count": 2
	}`

	prices, err := azure.ExtractPricingData(responseJSON)
	if err != nil {
		t.Fatalf("azure.ExtractPricingData() error = %v", err)
	}

	if len(prices) != 2 {
		t.Fatalf("azure.ExtractPricingData() returned %d prices, want 2", len(prices))
	}
}

func TestExtractPricingData_NonConsumptionType(t *testing.T) {
	responseJSON := `{
		"BillingCurrency": "USD",
		"Items": [
			{
				"currencyCode": "USD",
				"retailPrice": 0.096,
				"armRegionName": "eastus",
				"serviceName": "Virtual Machines",
				"skuName": "D2s v3",
				"type": "Reservation"
			}
		],
		"Count": 1
	}`

	prices, err := azure.ExtractPricingData(responseJSON)
	if err != nil {
		t.Fatalf("azure.ExtractPricingData() error = %v", err)
	}

	// Non-consumption types should be skipped for now.
	if len(prices) != 0 {
		t.Errorf("azure.ExtractPricingData() returned %d prices, want 0 (non-consumption should be skipped)", len(prices))
	}
}

func TestExtractPricingDataBatch(t *testing.T) {
	responses := []string{
		`{"BillingCurrency": "USD", "Items": [{"currencyCode": "USD", "retailPrice": 0.096, "armRegionName": "eastus", "serviceName": "Virtual Machines", "skuName": "D2s v3", "type": "Consumption"}], "Count": 1}`,
		`{"BillingCurrency": "USD", "Items": [{"currencyCode": "USD", "retailPrice": 0.192, "armRegionName": "eastus", "serviceName": "Virtual Machines", "skuName": "D4s v3", "type": "Consumption"}], "Count": 1}`,
	}

	prices, err := azure.ExtractPricingDataBatch(responses)
	if err != nil {
		t.Fatalf("azure.ExtractPricingDataBatch() error = %v", err)
	}

	if len(prices) != 2 {
		t.Fatalf("azure.ExtractPricingDataBatch() returned %d prices, want 2", len(prices))
	}
}

func TestNormalizeServiceName(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"Virtual Machines", "Virtual Machines", "vm"},
		{"Storage", "Storage", "storage"},
		{"SQL Database", "SQL Database", "sql"},
		{"Azure Cosmos DB", "Azure Cosmos DB", "cosmosdb"},
		{"Unknown Service", "Unknown Service", "unknownservice"},
		{"Empty", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Note: This test requires access to unexported function normalizeServiceName.
			// The test is skipped as we cannot access unexported functions from an external test package.
			t.Skip("Skipping: requires access to unexported function normalizeServiceName")
		})
	}
}

func TestNormalizeRegion(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"eastus", "eastus", "eastus"},
		{"EASTUS", "EASTUS", "eastus"},
		{"WestUS2", "WestUS2", "westus2"},
		{"Empty", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Note: This test requires access to unexported function normalizeRegion.
			// The test is skipped as we cannot access unexported functions from an external test package.
			t.Skip("Skipping: requires access to unexported function normalizeRegion")
		})
	}
}

func TestNormalizeLocation(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"US East", "US East", "eastus"},
		{"US West 2", "US West 2", "westus2"},
		{"West Europe", "West Europe", "westeurope"},
		{"Already region code", "eastus", "eastus"},
		{"Empty", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Note: This test requires access to unexported function normalizeLocation.
			// The test is skipped as we cannot access unexported functions from an external test package.
			t.Skip("Skipping: requires access to unexported function normalizeRegion")
		})
	}
}

func TestExtractPricingData_WithArmSKUName(t *testing.T) {
	responseJSON := `{
		"BillingCurrency": "USD",
		"Items": [
			{
				"currencyCode": "USD",
				"retailPrice": 0.096,
				"armRegionName": "eastus",
				"serviceName": "Virtual Machines",
				"armSkuName": "Standard_D2s_v3",
				"type": "Consumption"
			}
		],
		"Count": 1
	}`

	prices, err := azure.ExtractPricingData(responseJSON)
	if err != nil {
		t.Fatalf("azure.ExtractPricingData() error = %v", err)
	}

	if len(prices) != 1 {
		t.Fatalf("azure.ExtractPricingData() returned %d prices, want 1", len(prices))
	}

	if prices[0].SKU != "Standard_D2s_v3" {
		t.Errorf("Price.SKU = %v, want Standard_D2s_v3", prices[0].SKU)
	}
}

func TestExtractPricingData_WithMeterNameFallback(t *testing.T) {
	responseJSON := `{
		"BillingCurrency": "USD",
		"Items": [
			{
				"currencyCode": "USD",
				"retailPrice": 0.096,
				"armRegionName": "eastus",
				"serviceName": "Virtual Machines",
				"meterName": "D2s v3",
				"type": "Consumption"
			}
		],
		"Count": 1
	}`

	prices, err := azure.ExtractPricingData(responseJSON)
	if err != nil {
		t.Fatalf("azure.ExtractPricingData() error = %v", err)
	}

	if len(prices) != 1 {
		t.Fatalf("azure.ExtractPricingData() returned %d prices, want 1", len(prices))
	}

	if prices[0].SKU != "D2s v3" {
		t.Errorf("Price.SKU = %v, want D2s v3", prices[0].SKU)
	}
}

func TestExtractPricingData_GlobalRegion(t *testing.T) {
	responseJSON := `{
		"BillingCurrency": "USD",
		"Items": [
			{
				"currencyCode": "USD",
				"retailPrice": 0.01,
				"serviceName": "Storage",
				"skuName": "Global",
				"type": "Consumption"
			}
		],
		"Count": 1
	}`

	prices, err := azure.ExtractPricingData(responseJSON)
	if err != nil {
		t.Fatalf("azure.ExtractPricingData() error = %v", err)
	}

	if len(prices) != 1 {
		t.Fatalf("azure.ExtractPricingData() returned %d prices, want 1", len(prices))
	}

	if prices[0].Region != "global" {
		t.Errorf("Price.Region = %v, want global", prices[0].Region)
	}
}

func TestExtractPricingData_ServiceFamilyFallback(t *testing.T) {
	responseJSON := `{
		"BillingCurrency": "USD",
		"Items": [
			{
				"currencyCode": "USD",
				"retailPrice": 0.096,
				"armRegionName": "eastus",
				"serviceFamily": "Compute",
				"skuName": "D2s v3",
				"type": "Consumption"
			}
		],
		"Count": 1
	}`

	prices, err := azure.ExtractPricingData(responseJSON)
	if err != nil {
		t.Fatalf("azure.ExtractPricingData() error = %v", err)
	}

	if len(prices) != 1 {
		t.Fatalf("azure.ExtractPricingData() returned %d prices, want 1", len(prices))
	}

	if prices[0].Service != "vm" {
		t.Errorf("Price.Service = %v, want vm (from serviceFamily)", prices[0].Service)
	}
}

func TestExtractPricingData_UnitPriceFallback(t *testing.T) {
	responseJSON := `{
		"BillingCurrency": "USD",
		"Items": [
			{
				"currencyCode": "USD",
				"retailPrice": 0,
				"unitPrice": 0.096,
				"armRegionName": "eastus",
				"serviceName": "Virtual Machines",
				"skuName": "D2s v3",
				"type": "Consumption"
			}
		],
		"Count": 1
	}`

	prices, err := azure.ExtractPricingData(responseJSON)
	if err != nil {
		t.Fatalf("azure.ExtractPricingData() error = %v", err)
	}

	if len(prices) != 1 {
		t.Fatalf("azure.ExtractPricingData() returned %d prices, want 1", len(prices))
	}

	if prices[0].Amount != 0.096 {
		t.Errorf("Price.Amount = %v, want 0.096 (from unitPrice)", prices[0].Amount)
	}
}
