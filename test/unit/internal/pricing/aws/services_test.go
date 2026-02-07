//go:build unit
// +build unit

package pricing_test

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/pricing/aws"
)

// NOTE: All Sync* tests are skipped in unit tests because they make real AWS API calls.
// Use -tags=integration to run them.

// TestSyncService tests syncing a specific service.
func TestSyncService(t *testing.T) {
	t.Skip("Skipping: this test makes real AWS API calls. Use -tags=integration to run.")
}

// TestSyncServiceMissingServiceCode tests that missing service code returns error.
func TestSyncServiceMissingServiceCode(t *testing.T) {
	ctx := context.Background()

	client, err := aws.NewClient(ctx, aws.Config{})
	if err != nil {
		if isCredentialError(err) {
			t.Skip("AWS credentials not available, skipping test")
		}
		t.Fatalf("Failed to create client: %v", err)
	}

	config := aws.ServiceSyncConfig{
		ServiceCode: "", // Missing service code
	}

	_, err = client.SyncService(ctx, config)
	if err == nil {
		t.Error("Expected error for missing service code, got nil")
	}
}

// TestSyncEC2 tests syncing EC2 pricing.
func TestSyncEC2(t *testing.T) {
	t.Skip("Skipping: this test makes real AWS API calls. Use -tags=integration to run.")
}

// TestSyncRDS tests syncing RDS pricing.
func TestSyncRDS(t *testing.T) {
	t.Skip("Skipping: this test makes real AWS API calls. Use -tags=integration to run.")
}

// TestSyncS3 tests syncing S3 pricing.
func TestSyncS3(t *testing.T) {
	t.Skip("Skipping: this test makes real AWS API calls. Use -tags=integration to run.")
}

// TestSyncEBS tests syncing EBS pricing.
func TestSyncEBS(t *testing.T) {
	t.Skip("Skipping: this test makes real AWS API calls. Use -tags=integration to run.")
}

// TestSyncELB tests syncing ELB pricing.
func TestSyncELB(t *testing.T) {
	t.Skip("Skipping: this test makes real AWS API calls. Use -tags=integration to run.")
}

// TestSyncLambda tests syncing Lambda pricing.
func TestSyncLambda(t *testing.T) {
	t.Skip("Skipping: this test makes real AWS API calls. Use -tags=integration to run.")
}

// TestSyncDynamoDB tests syncing DynamoDB pricing.
func TestSyncDynamoDB(t *testing.T) {
	t.Skip("Skipping: this test makes real AWS API calls. Use -tags=integration to run.")
}

// TestSyncAllServices tests syncing all services.
func TestSyncAllServices(t *testing.T) {
	t.Skip("Skipping: this test makes many AWS API calls. Use -tags=integration to run.")
}

// TestServiceSyncConfig tests ServiceSyncConfig structure.
func TestServiceSyncConfig(t *testing.T) {
	config := aws.ServiceSyncConfig{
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
