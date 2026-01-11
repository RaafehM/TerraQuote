package gcp

import (
	"testing"

	"cloud.google.com/go/billing/apiv1/billingpb"
	"google.golang.org/genproto/googleapis/type/money"
)

func TestExtractPricingData_ComputeEngine(t *testing.T) {
	sku := &billingpb.Sku{
		SkuId:       "test-sku-id",
		Description: "N1 Preemptible Instance",
		Category: &billingpb.Category{
			ServiceDisplayName: "Compute Engine",
			ResourceFamily:     "Compute",
		},
		ServiceRegions: []string{"us-central1"},
		PricingInfo: []*billingpb.PricingInfo{
			{
				PricingExpression: &billingpb.PricingExpression{
					UsageUnit:            "h",
					UsageUnitDescription: "hour",
					TieredRates: []*billingpb.PricingExpression_TierRate{
						{
							StartUsageAmount: 0,
							UnitPrice: &money.Money{
								CurrencyCode: "USD",
								Units:        0,
								Nanos:        10000000, // 0.01 USD per hour
							},
						},
					},
				},
			},
		},
	}

	prices, err := ExtractPricingData(sku)
	if err != nil {
		t.Fatalf("ExtractPricingData() error = %v", err)
	}

	if len(prices) != 1 {
		t.Fatalf("ExtractPricingData() returned %d prices, want 1", len(prices))
	}

	price := prices[0]
	if price.Provider != "gcp" {
		t.Errorf("Price.Provider = %v, want gcp", price.Provider)
	}
	if price.Service != "compute" {
		t.Errorf("Price.Service = %v, want compute", price.Service)
	}
	if price.SKU != "test-sku-id" {
		t.Errorf("Price.SKU = %v, want test-sku-id", price.SKU)
	}
	if price.Region != "us-central1" {
		t.Errorf("Price.Region = %v, want us-central1", price.Region)
	}
	if price.Amount != 0.01 {
		t.Errorf("Price.Amount = %v, want 0.01", price.Amount)
	}
	if price.Unit != "per hour" {
		t.Errorf("Price.Unit = %v, want per hour", price.Unit)
	}
}

func TestExtractPricingData_Storage(t *testing.T) {
	sku := &billingpb.Sku{
		SkuId:       "storage-sku",
		Description: "Standard Storage",
		Category: &billingpb.Category{
			ServiceDisplayName: "Cloud Storage",
			ResourceFamily:     "Storage",
		},
		ServiceRegions: []string{"us"},
		PricingInfo: []*billingpb.PricingInfo{
			{
				PricingExpression: &billingpb.PricingExpression{
					UsageUnit:            "GiBy",
					UsageUnitDescription: "gibibyte",
					TieredRates: []*billingpb.PricingExpression_TierRate{
						{
							StartUsageAmount: 0,
							UnitPrice: &money.Money{
								CurrencyCode: "USD",
								Units:        0,
								Nanos:        23000000, // 0.023 USD per GiBy
							},
						},
					},
				},
			},
		},
	}

	prices, err := ExtractPricingData(sku)
	if err != nil {
		t.Fatalf("ExtractPricingData() error = %v", err)
	}

	if len(prices) != 1 {
		t.Fatalf("ExtractPricingData() returned %d prices, want 1", len(prices))
	}

	if prices[0].Service != "storage" {
		t.Errorf("Price.Service = %v, want storage", prices[0].Service)
	}
}

func TestExtractPricingData_ZeroPrice(t *testing.T) {
	sku := &billingpb.Sku{
		SkuId:       "free-sku",
		Description: "Free tier",
		Category: &billingpb.Category{
			ServiceDisplayName: "Compute Engine",
		},
		ServiceRegions: []string{"us-central1"},
		PricingInfo: []*billingpb.PricingInfo{
			{
				PricingExpression: &billingpb.PricingExpression{
					UsageUnit: "h",
					TieredRates: []*billingpb.PricingExpression_TierRate{
						{
							StartUsageAmount: 0,
							UnitPrice: &money.Money{
								CurrencyCode: "USD",
								Units:        0,
								Nanos:        0, // Free
							},
						},
					},
				},
			},
		},
	}

	prices, err := ExtractPricingData(sku)
	if err != nil {
		t.Fatalf("ExtractPricingData() error = %v", err)
	}

	// Zero prices should be skipped.
	if len(prices) != 0 {
		t.Errorf("ExtractPricingData() returned %d prices, want 0 (zero prices should be skipped)", len(prices))
	}
}

func TestExtractPricingData_NoPricingInfo(t *testing.T) {
	sku := &billingpb.Sku{
		SkuId:       "test-sku",
		Description: "Test SKU",
		Category: &billingpb.Category{
			ServiceDisplayName: "Compute Engine",
		},
		ServiceRegions: []string{"us-central1"},
		PricingInfo:    []*billingpb.PricingInfo{},
	}

	prices, err := ExtractPricingData(sku)
	if err != nil {
		t.Fatalf("ExtractPricingData() error = %v", err)
	}

	// Should return empty slice, not error.
	if len(prices) != 0 {
		t.Errorf("ExtractPricingData() returned %d prices, want 0", len(prices))
	}
}

func TestExtractPricingData_GlobalRegion(t *testing.T) {
	sku := &billingpb.Sku{
		SkuId:       "global-sku",
		Description: "Global service",
		Category: &billingpb.Category{
			ServiceDisplayName: "Cloud Storage",
		},
		ServiceRegions: []string{}, // No regions = global
		PricingInfo: []*billingpb.PricingInfo{
			{
				PricingExpression: &billingpb.PricingExpression{
					UsageUnit: "h",
					TieredRates: []*billingpb.PricingExpression_TierRate{
						{
							StartUsageAmount: 0,
							UnitPrice: &money.Money{
								CurrencyCode: "USD",
								Units:        0,
								Nanos:        10000000,
							},
						},
					},
				},
			},
		},
	}

	prices, err := ExtractPricingData(sku)
	if err != nil {
		t.Fatalf("ExtractPricingData() error = %v", err)
	}

	if len(prices) != 1 {
		t.Fatalf("ExtractPricingData() returned %d prices, want 1", len(prices))
	}

	if prices[0].Region != "global" {
		t.Errorf("Price.Region = %v, want global", prices[0].Region)
	}
}

func TestExtractPricingDataBatch(t *testing.T) {
	skus := []*billingpb.Sku{
		{
			SkuId:       "sku1",
			Description: "SKU 1",
			Category: &billingpb.Category{
				ServiceDisplayName: "Compute Engine",
			},
			ServiceRegions: []string{"us-central1"},
			PricingInfo: []*billingpb.PricingInfo{
				{
					PricingExpression: &billingpb.PricingExpression{
						UsageUnit: "h",
						TieredRates: []*billingpb.PricingExpression_TierRate{
							{
								StartUsageAmount: 0,
								UnitPrice: &money.Money{
									CurrencyCode: "USD",
									Units:        0,
									Nanos:        10000000,
								},
							},
						},
					},
				},
			},
		},
		{
			SkuId:       "sku2",
			Description: "SKU 2",
			Category: &billingpb.Category{
				ServiceDisplayName: "Cloud Storage",
			},
			ServiceRegions: []string{"us"},
			PricingInfo: []*billingpb.PricingInfo{
				{
					PricingExpression: &billingpb.PricingExpression{
						UsageUnit: "GiBy",
						TieredRates: []*billingpb.PricingExpression_TierRate{
							{
								StartUsageAmount: 0,
								UnitPrice: &money.Money{
									CurrencyCode: "USD",
									Units:        0,
									Nanos:        23000000,
								},
							},
						},
					},
				},
			},
		},
	}

	prices, err := ExtractPricingDataBatch(skus)
	if err != nil {
		t.Fatalf("ExtractPricingDataBatch() error = %v", err)
	}

	if len(prices) != 2 {
		t.Fatalf("ExtractPricingDataBatch() returned %d prices, want 2", len(prices))
	}
}

func TestNormalizeServiceID(t *testing.T) {
	tests := []struct {
		name     string
		category *billingpb.Category
		expected string
	}{
		{
			"Compute Engine",
			&billingpb.Category{
				ServiceDisplayName: "Compute Engine",
				ResourceFamily:     "Compute",
			},
			"compute",
		},
		{
			"Cloud Storage",
			&billingpb.Category{
				ServiceDisplayName: "Cloud Storage",
				ResourceFamily:     "Storage",
			},
			"storage",
		},
		{
			"Unknown Service",
			&billingpb.Category{
				ServiceDisplayName: "Unknown Service",
			},
			"unknownservice",
		},
		{
			"Nil Category",
			nil,
			"",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := normalizeServiceID(tt.category)
			if result != tt.expected {
				t.Errorf("normalizeServiceID() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestNormalizeRegion(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"us-central1", "us-central1", "us-central1"},
		{"US-CENTRAL1", "US-CENTRAL1", "us-central1"},
		{"europe-west1", "europe-west1", "europe-west1"},
		{"Empty", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := normalizeRegion(tt.input)
			if result != tt.expected {
				t.Errorf("normalizeRegion(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestNormalizeUsageUnit(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"hour", "h", "per hour"},
		{"gibibyte", "GiBy", "per gibibyte"},
		{"byte", "By", "per byte"},
		{"minute", "m", "per minute"},
		{"request", "request", "per request"},
		{"unknown", "unknown", "unknown"},
		{"Empty", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := normalizeUsageUnit(tt.input)
			if result != tt.expected {
				t.Errorf("normalizeUsageUnit(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestExtractPricingData_NilSKU(t *testing.T) {
	_, err := ExtractPricingData(nil)
	if err == nil {
		t.Error("ExtractPricingData() error = nil, want error for nil SKU")
	}
}

func TestExtractPricingData_ServiceIDFallback(t *testing.T) {
	sku := &billingpb.Sku{
		Name:           "services/6F81-5844-456A/skus/test-sku",
		SkuId:          "test-sku",
		Description:    "Test SKU",
		Category:       nil, // No category
		ServiceRegions: []string{"us-central1"},
		PricingInfo: []*billingpb.PricingInfo{
			{
				PricingExpression: &billingpb.PricingExpression{
					UsageUnit: "h",
					TieredRates: []*billingpb.PricingExpression_TierRate{
						{
							StartUsageAmount: 0,
							UnitPrice: &money.Money{
								CurrencyCode: "USD",
								Units:        0,
								Nanos:        10000000,
							},
						},
					},
				},
			},
		},
	}

	prices, err := ExtractPricingData(sku)
	if err != nil {
		t.Fatalf("ExtractPricingData() error = %v", err)
	}

	if len(prices) != 1 {
		t.Fatalf("ExtractPricingData() returned %d prices, want 1", len(prices))
	}

	// Service should be derived from SKU name when category is nil.
	if prices[0].Service != "compute" {
		t.Errorf("Price.Service = %v, want compute (from SKU name)", prices[0].Service)
	}
}
