package gcp

import (
	"testing"

	"cloud.google.com/go/billing/apiv1/billingpb"
	"google.golang.org/genproto/googleapis/type/money"
)

func TestExtractTieredPricing_SimpleSKU(t *testing.T) {
	sku := &billingpb.Sku{
		SkuId:       "test-sku",
		Description: "Test SKU",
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
								Nanos:        100000000, // 0.10 USD
							},
						},
					},
				},
			},
		},
	}

	tieredPrices, err := ExtractTieredPricing(sku)
	if err != nil {
		t.Fatalf("ExtractTieredPricing() error = %v", err)
	}

	if len(tieredPrices) != 1 {
		t.Fatalf("ExtractTieredPricing() returned %d tiers, want 1", len(tieredPrices))
	}

	price := tieredPrices[0]
	if price.Price != 0.1 {
		t.Errorf("TieredPrice.Price = %v, want 0.1", price.Price)
	}
	if price.Currency != "USD" {
		t.Errorf("TieredPrice.Currency = %v, want USD", price.Currency)
	}
	if price.UsageUnit != "h" {
		t.Errorf("TieredPrice.UsageUnit = %v, want h", price.UsageUnit)
	}
}

func TestExtractTieredPricing_MultipleTiers(t *testing.T) {
	sku := &billingpb.Sku{
		SkuId:       "test-sku",
		Description: "Test SKU with multiple tiers",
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
								Nanos:        23000000, // 0.023 USD
							},
						},
						{
							StartUsageAmount: 100,
							UnitPrice: &money.Money{
								CurrencyCode: "USD",
								Units:        0,
								Nanos:        20000000, // 0.020 USD
							},
						},
					},
				},
			},
		},
	}

	tieredPrices, err := ExtractTieredPricing(sku)
	if err != nil {
		t.Fatalf("ExtractTieredPricing() error = %v", err)
	}

	if len(tieredPrices) != 2 {
		t.Fatalf("ExtractTieredPricing() returned %d tiers, want 2", len(tieredPrices))
	}

	if tieredPrices[0].Price != 0.023 {
		t.Errorf("First tier price = %v, want 0.023", tieredPrices[0].Price)
	}
	if tieredPrices[1].Price != 0.020 {
		t.Errorf("Second tier price = %v, want 0.020", tieredPrices[1].Price)
	}
	if tieredPrices[1].StartUsageAmount != 100 {
		t.Errorf("Second tier start amount = %v, want 100", tieredPrices[1].StartUsageAmount)
	}
}

func TestExtractTieredPricing_NoPricingInfo(t *testing.T) {
	sku := &billingpb.Sku{
		SkuId:       "test-sku",
		Description: "Test SKU without pricing",
		PricingInfo: []*billingpb.PricingInfo{},
	}

	tieredPrices, err := ExtractTieredPricing(sku)
	if err != nil {
		t.Fatalf("ExtractTieredPricing() error = %v", err)
	}

	if len(tieredPrices) != 0 {
		t.Errorf("ExtractTieredPricing() returned %d tiers, want 0", len(tieredPrices))
	}
}

func TestGetBasePrice(t *testing.T) {
	sku := &billingpb.Sku{
		SkuId:       "test-sku",
		Description: "Test SKU",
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
								Nanos:        100000000, // 0.10 USD
							},
						},
					},
				},
			},
		},
	}

	price, currency, err := GetBasePrice(sku)
	if err != nil {
		t.Fatalf("GetBasePrice() error = %v", err)
	}

	if price != 0.1 {
		t.Errorf("GetBasePrice() price = %v, want 0.1", price)
	}
	if currency != "USD" {
		t.Errorf("GetBasePrice() currency = %v, want USD", currency)
	}
}

func TestGetBasePrice_NoPricing(t *testing.T) {
	sku := &billingpb.Sku{
		SkuId:       "test-sku",
		Description: "Test SKU without pricing",
		PricingInfo: []*billingpb.PricingInfo{},
	}

	_, _, err := GetBasePrice(sku)
	if err == nil {
		t.Error("GetBasePrice() error = nil, want error for no pricing")
	}
}

func TestGetRegionalPricing_ValidRegion(t *testing.T) {
	sku := &billingpb.Sku{
		SkuId:          "test-sku",
		Description:    "Test SKU",
		ServiceRegions: []string{"us-central1", "us-east1"},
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
								Nanos:        100000000,
							},
						},
					},
				},
			},
		},
	}

	tieredPrices, err := GetRegionalPricing(sku, "us-central1")
	if err != nil {
		t.Fatalf("GetRegionalPricing() error = %v", err)
	}

	if len(tieredPrices) != 1 {
		t.Fatalf("GetRegionalPricing() returned %d tiers, want 1", len(tieredPrices))
	}
}

func TestGetRegionalPricing_InvalidRegion(t *testing.T) {
	sku := &billingpb.Sku{
		SkuId:          "test-sku",
		Description:    "Test SKU",
		ServiceRegions: []string{"us-central1", "us-east1"},
		PricingInfo:    []*billingpb.PricingInfo{},
	}

	_, err := GetRegionalPricing(sku, "invalid-region")
	if err == nil {
		t.Error("GetRegionalPricing() error = nil, want error for invalid region")
	}
}

func TestMatchesFilter_ByCategory(t *testing.T) {
	sku := &billingpb.Sku{
		SkuId:       "test-sku",
		Description: "Test SKU",
		Category: &billingpb.Category{
			ServiceDisplayName: "Compute Engine",
			ResourceFamily:     "Compute",
		},
	}

	filter := SKUFilter{
		Category: "Compute",
	}

	if !matchesFilter(sku, filter) {
		t.Error("matchesFilter() = false, want true for matching category")
	}

	filter.Category = "Storage"
	if matchesFilter(sku, filter) {
		t.Error("matchesFilter() = true, want false for non-matching category")
	}
}

func TestMatchesFilter_ByRegion(t *testing.T) {
	sku := &billingpb.Sku{
		SkuId:          "test-sku",
		Description:    "Test SKU",
		ServiceRegions: []string{"us-central1", "us-east1"},
	}

	filter := SKUFilter{
		Region: "us-central1",
	}

	if !matchesFilter(sku, filter) {
		t.Error("matchesFilter() = false, want true for matching region")
	}

	filter.Region = "invalid-region"
	if matchesFilter(sku, filter) {
		t.Error("matchesFilter() = true, want false for non-matching region")
	}
}

func TestContainsUsageType(t *testing.T) {
	tests := []struct {
		name        string
		description string
		usageType   string
		want        bool
	}{
		{"OnDemand", "Standard instance on-demand pricing", "OnDemand", true},
		{"Preemptible", "Preemptible VM instance", "Preemptible", true},
		{"Committed", "Committed use discount", "Committed", true},
		{"No match", "Some other description", "OnDemand", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := containsUsageType(tt.description, tt.usageType)
			if result != tt.want {
				t.Errorf("containsUsageType(%q, %q) = %v, want %v", tt.description, tt.usageType, result, tt.want)
			}
		})
	}
}
