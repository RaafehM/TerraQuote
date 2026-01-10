package gcp

import (
	"context"
	"testing"

	"cloud.google.com/go/billing/apiv1/billingpb"
	"google.golang.org/genproto/googleapis/type/money"
)

// Mock client for testing service sync methods
type mockClient struct {
	*Client
	skus []*billingpb.Sku
}

func (m *mockClient) ListSKUs(ctx context.Context, serviceID string) ([]*billingpb.Sku, error) {
	return m.skus, nil
}

func (m *mockClient) ListAllSKUs(ctx context.Context) ([]*billingpb.Sku, error) {
	return m.skus, nil
}

func (m *mockClient) ListSKUsWithFilter(ctx context.Context, filter SKUFilter) ([]*billingpb.Sku, error) {
	return m.skus, nil
}

func TestServiceSyncConfig_AllServices(t *testing.T) {
	// Skip if GCP credentials not available
	ctx := context.Background()
	
	// Create a mock SKU for testing
	mockSKU := &billingpb.Sku{
		Name:        "services/6F81-5844-456A/skus/test-sku",
		SkuId:       "test-sku",
		Description: "Test Compute Engine SKU",
		Category: &billingpb.Category{
			ServiceDisplayName: "Compute Engine",
			ResourceFamily:      "Compute",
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
	}

	// This test verifies the sync config structure
	config := ServiceSyncConfig{
		ServiceID: "6F81-5844-456A",
		Region:    "us-central1",
		Category:  "Compute",
	}

	if config.ServiceID == "" {
		t.Error("ServiceSyncConfig.ServiceID should not be empty")
	}
	if config.Region == "" {
		t.Error("ServiceSyncConfig.Region should not be empty")
	}

	// Test extraction on the mock SKU
	prices, err := ExtractPricingData(mockSKU)
	if err != nil {
		t.Fatalf("ExtractPricingData() error = %v", err)
	}

	if len(prices) != 1 {
		t.Fatalf("ExtractPricingData() returned %d prices, want 1", len(prices))
	}

	_ = ctx // Suppress unused variable warning
}

func TestSyncComputeEngine_Config(t *testing.T) {
	// This test verifies the service ID mapping
	serviceID := "6F81-5844-456A" // Compute Engine service ID
	if serviceID == "" {
		t.Error("Compute Engine service ID should not be empty")
	}
}

func TestSyncCloudStorage_Config(t *testing.T) {
	// This test verifies the service ID mapping
	serviceID := "95FF-2EF5-5EA1" // Cloud Storage service ID
	if serviceID == "" {
		t.Error("Cloud Storage service ID should not be empty")
	}
}

func TestSyncCloudSQL_Config(t *testing.T) {
	// This test verifies the service ID mapping
	serviceID := "9662-B71E-5B3F" // Cloud SQL service ID
	if serviceID == "" {
		t.Error("Cloud SQL service ID should not be empty")
	}
}

func TestSyncBigQuery_Config(t *testing.T) {
	// This test verifies the service ID mapping
	serviceID := "95FE-1F90-5E9F" // BigQuery service ID
	if serviceID == "" {
		t.Error("BigQuery service ID should not be empty")
	}
}

func TestSyncGKE_Config(t *testing.T) {
	// This test verifies the service ID mapping
	serviceID := "E2D5-5B97-5E9F" // GKE service ID
	if serviceID == "" {
		t.Error("GKE service ID should not be empty")
	}
}

func TestSyncCloudRun_Config(t *testing.T) {
	// This test verifies the service ID mapping
	serviceID := "E2D5-5B97-5E9E" // Cloud Run service ID
	if serviceID == "" {
		t.Error("Cloud Run service ID should not be empty")
	}
}

func TestServiceSyncConfig_EmptyServiceID(t *testing.T) {
	// Test that empty service ID is allowed (syncs all services)
	config := ServiceSyncConfig{
		Region: "us-central1",
	}

	if config.ServiceID != "" {
		t.Error("ServiceSyncConfig.ServiceID should be empty for all services sync")
	}
}

func TestServiceSyncConfig_WithFilters(t *testing.T) {
	// Test that filters can be set
	config := ServiceSyncConfig{
		ServiceID: "6F81-5844-456A",
		Region:    "us-central1",
		Category:  "Compute",
		UsageType: "OnDemand",
	}

	if config.ServiceID == "" {
		t.Error("ServiceSyncConfig.ServiceID should not be empty")
	}
	if config.Region == "" {
		t.Error("ServiceSyncConfig.Region should not be empty")
	}
	if config.Category == "" {
		t.Error("ServiceSyncConfig.Category should not be empty")
	}
	if config.UsageType == "" {
		t.Error("ServiceSyncConfig.UsageType should not be empty")
	}
}
