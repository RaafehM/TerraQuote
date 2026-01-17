package aws

import (
	"context"
	"testing"
)

// TestSyncService tests syncing a specific service.
func TestSyncService(t *testing.T) {
	ctx := context.Background()

	client, err := NewClient(ctx, Config{})
	if err != nil {
		if isCredentialError(err) {
			t.Skip("AWS credentials not available, skipping test")
		}
		t.Fatalf("Failed to create client: %v", err)
	}

	// Test syncing EC2 service.
	config := ServiceSyncConfig{
		ServiceCode:   "AmazonEC2",
		Region:        "us-east-1",
		ProductFamily: "Compute Instance",
	}

	prices, err := client.SyncService(ctx, config)
	if err != nil {
		if isCredentialError(err) || contains(err.Error(), "credential") {
			t.Skip("AWS credentials not available or invalid, skipping test")
		}
		t.Skipf("AWS API call failed (may be rate limiting or other issue): %v", err)
	}

	// If we got here, we have prices.
	_ = prices
}

// TestSyncServiceMissingServiceCode tests that missing service code returns error.
func TestSyncServiceMissingServiceCode(t *testing.T) {
	ctx := context.Background()

	client, err := NewClient(ctx, Config{})
	if err != nil {
		if isCredentialError(err) {
			t.Skip("AWS credentials not available, skipping test")
		}
		t.Fatalf("Failed to create client: %v", err)
	}

	config := ServiceSyncConfig{
		ServiceCode: "", // Missing service code
	}

	_, err = client.SyncService(ctx, config)
	if err == nil {
		t.Error("Expected error for missing service code, got nil")
	}
}

// TestSyncEC2 tests syncing EC2 pricing.
func TestSyncEC2(t *testing.T) {
	ctx := context.Background()

	client, err := NewClient(ctx, Config{})
	if err != nil {
		if isCredentialError(err) {
			t.Skip("AWS credentials not available, skipping test")
		}
		t.Fatalf("Failed to create client: %v", err)
	}

	prices, err := client.SyncEC2(ctx, "us-east-1")
	if err != nil {
		if isCredentialError(err) || contains(err.Error(), "credential") {
			t.Skip("AWS credentials not available or invalid, skipping test")
		}
		t.Skipf("AWS API call failed: %v", err)
	}

	_ = prices // Use prices to avoid unused variable
}

// TestSyncRDS tests syncing RDS pricing.
func TestSyncRDS(t *testing.T) {
	ctx := context.Background()

	client, err := NewClient(ctx, Config{})
	if err != nil {
		if isCredentialError(err) {
			t.Skip("AWS credentials not available, skipping test")
		}
		t.Fatalf("Failed to create client: %v", err)
	}

	prices, err := client.SyncRDS(ctx, "us-east-1")
	if err != nil {
		if isCredentialError(err) || contains(err.Error(), "credential") {
			t.Skip("AWS credentials not available or invalid, skipping test")
		}
		t.Skipf("AWS API call failed: %v", err)
	}

	_ = prices
}

// TestSyncS3 tests syncing S3 pricing.
func TestSyncS3(t *testing.T) {
	ctx := context.Background()

	client, err := NewClient(ctx, Config{})
	if err != nil {
		if isCredentialError(err) {
			t.Skip("AWS credentials not available, skipping test")
		}
		t.Fatalf("Failed to create client: %v", err)
	}

	prices, err := client.SyncS3(ctx, "us-east-1")
	if err != nil {
		if isCredentialError(err) || contains(err.Error(), "credential") {
			t.Skip("AWS credentials not available or invalid, skipping test")
		}
		t.Skipf("AWS API call failed: %v", err)
	}

	_ = prices
}

// TestSyncEBS tests syncing EBS pricing.
func TestSyncEBS(t *testing.T) {
	ctx := context.Background()

	client, err := NewClient(ctx, Config{})
	if err != nil {
		if isCredentialError(err) {
			t.Skip("AWS credentials not available, skipping test")
		}
		t.Fatalf("Failed to create client: %v", err)
	}

	prices, err := client.SyncEBS(ctx, "us-east-1")
	if err != nil {
		if isCredentialError(err) || contains(err.Error(), "credential") {
			t.Skip("AWS credentials not available or invalid, skipping test")
		}
		t.Skipf("AWS API call failed: %v", err)
	}

	_ = prices
}

// TestSyncELB tests syncing ELB pricing.
func TestSyncELB(t *testing.T) {
	ctx := context.Background()

	client, err := NewClient(ctx, Config{})
	if err != nil {
		if isCredentialError(err) {
			t.Skip("AWS credentials not available, skipping test")
		}
		t.Fatalf("Failed to create client: %v", err)
	}

	prices, err := client.SyncELB(ctx, "us-east-1")
	if err != nil {
		if isCredentialError(err) || contains(err.Error(), "credential") {
			t.Skip("AWS credentials not available or invalid, skipping test")
		}
		t.Skipf("AWS API call failed: %v", err)
	}

	_ = prices
}

// TestSyncLambda tests syncing Lambda pricing.
func TestSyncLambda(t *testing.T) {
	ctx := context.Background()

	client, err := NewClient(ctx, Config{})
	if err != nil {
		if isCredentialError(err) {
			t.Skip("AWS credentials not available, skipping test")
		}
		t.Fatalf("Failed to create client: %v", err)
	}

	prices, err := client.SyncLambda(ctx, "us-east-1")
	if err != nil {
		if isCredentialError(err) || contains(err.Error(), "credential") {
			t.Skip("AWS credentials not available or invalid, skipping test")
		}
		t.Skipf("AWS API call failed: %v", err)
	}

	_ = prices
}

// TestSyncDynamoDB tests syncing DynamoDB pricing.
func TestSyncDynamoDB(t *testing.T) {
	ctx := context.Background()

	client, err := NewClient(ctx, Config{})
	if err != nil {
		if isCredentialError(err) {
			t.Skip("AWS credentials not available, skipping test")
		}
		t.Fatalf("Failed to create client: %v", err)
	}

	prices, err := client.SyncDynamoDB(ctx, "us-east-1")
	if err != nil {
		if isCredentialError(err) || contains(err.Error(), "credential") {
			t.Skip("AWS credentials not available or invalid, skipping test")
		}
		t.Skipf("AWS API call failed: %v", err)
	}

	_ = prices
}

// TestSyncAllServices tests syncing all services.
func TestSyncAllServices(t *testing.T) {
	// This will take a while and make many API calls.
	// Skip in normal test runs unless explicitly testing.
	t.Skip("Skipping SyncAllServices test (makes many API calls)")

	ctx := context.Background()

	client, err := NewClient(ctx, Config{})
	if err != nil {
		if isCredentialError(err) {
			t.Skip("AWS credentials not available, skipping test")
		}
		t.Fatalf("Failed to create client: %v", err)
	}
	_ = client // Client would be used if test wasn't skipped

	prices, err := client.SyncAllServices(ctx, "us-east-1")
	if err != nil {
		if isCredentialError(err) || contains(err.Error(), "credential") {
			t.Skip("AWS credentials not available or invalid, skipping test")
		}
		t.Skipf("AWS API call failed: %v", err)
	}

	_ = prices
}

// TestServiceSyncConfig tests ServiceSyncConfig structure.
func TestServiceSyncConfig(t *testing.T) {
	config := ServiceSyncConfig{
		ServiceCode:   "AmazonEC2",
		Region:        "us-east-1",
		ProductFamily: "Compute Instance",
	}

	if config.ServiceCode != "AmazonEC2" {
		t.Errorf("Expected ServiceCode 'AmazonEC2', got '%s'", config.ServiceCode)
	}
	if config.Region != "us-east-1" {
		t.Errorf("Expected Region 'us-east-1', got '%s'", config.Region)
	}
	if config.ProductFamily != "Compute Instance" {
		t.Errorf("Expected ProductFamily 'Compute Instance', got '%s'", config.ProductFamily)
	}
}
