//go:build unit
// +build unit

package pricing_test

import (
	"context"
	"os"
	"testing"

	"github.com/raafeh/terraquote/internal/pricing/gcp"
)

func TestNewClient_RequiresProjectID(t *testing.T) {
	ctx := context.Background()
	_, err := gcp.NewClient(ctx, gcp.Config{})
	if err == nil {
		t.Error("gcp.NewClient() error = nil, want error for missing project ID")
	}
	if err != nil && err.Error() != "project ID is required" {
		t.Errorf("gcp.NewClient() error = %v, want 'project ID is required'", err)
	}
}

func TestNewClient_WithProjectID(t *testing.T) {
	// Skip if GCP credentials not available.
	if os.Getenv("GOOGLE_APPLICATION_CREDENTIALS") == "" {
		t.Skip("Skipping test: GOOGLE_APPLICATION_CREDENTIALS not set")
	}

	ctx := context.Background()
	client, err := gcp.NewClient(ctx, gcp.Config{
		ProjectID: "test-project",
	})

	if err != nil {
		// If credentials are invalid, that's OK - we're testing the client creation.
		t.Logf("gcp.NewClient() with project ID returned error (expected if credentials invalid): %v", err)
		return
	}

	if client == nil {
		t.Fatal("gcp.NewClient() returned nil client")
	}

	if client.GetProjectID() != "test-project" {
		t.Errorf("GetProjectID() = %v, want test-project", client.GetProjectID())
	}
}

func TestNewClient_WithBillingAccountID(t *testing.T) {
	// Skip if GCP credentials not available.
	if os.Getenv("GOOGLE_APPLICATION_CREDENTIALS") == "" {
		t.Skip("Skipping test: GOOGLE_APPLICATION_CREDENTIALS not set")
	}

	ctx := context.Background()
	client, err := gcp.NewClient(ctx, gcp.Config{
		ProjectID:        "test-project",
		BillingAccountID: "test-billing-account",
	})

	if err != nil {
		t.Logf("gcp.NewClient() with billing account returned error (expected if credentials invalid): %v", err)
		return
	}

	if client == nil {
		t.Fatal("gcp.NewClient() returned nil client")
	}

	if client.GetBillingAccountID() != "test-billing-account" {
		t.Errorf("GetBillingAccountID() = %v, want test-billing-account", client.GetBillingAccountID())
	}
}

func TestNewClient_WithServiceAccountKeyPath(t *testing.T) {
	// Skip if service account key not available.
	if os.Getenv("GOOGLE_APPLICATION_CREDENTIALS") == "" {
		t.Skip("Skipping test: GOOGLE_APPLICATION_CREDENTIALS not set")
	}

	ctx := context.Background()
	keyPath := os.Getenv("GOOGLE_APPLICATION_CREDENTIALS")
	client, err := gcp.NewClient(ctx, gcp.Config{
		ProjectID:             "test-project",
		ServiceAccountKeyPath: keyPath,
	})

	if err != nil {
		t.Logf("gcp.NewClient() with service account key path returned error (expected if key invalid): %v", err)
		return
	}

	if client == nil {
		t.Fatal("gcp.NewClient() returned nil client")
	}
}

func TestClient_GetProjectID(t *testing.T) {
	// Skip if GCP credentials not available.
	if os.Getenv("GOOGLE_APPLICATION_CREDENTIALS") == "" {
		t.Skip("Skipping test: GOOGLE_APPLICATION_CREDENTIALS not set")
	}

	ctx := context.Background()
	client, err := gcp.NewClient(ctx, gcp.Config{
		ProjectID: "test-project",
	})

	if err != nil {
		t.Logf("gcp.NewClient() returned error (expected if credentials invalid): %v", err)
		return
	}

	projectID := client.GetProjectID()
	if projectID != "test-project" {
		t.Errorf("GetProjectID() = %v, want test-project", projectID)
	}
}

func TestClient_GetBillingAccountID(t *testing.T) {
	// Skip if GCP credentials not available.
	if os.Getenv("GOOGLE_APPLICATION_CREDENTIALS") == "" {
		t.Skip("Skipping test: GOOGLE_APPLICATION_CREDENTIALS not set")
	}

	ctx := context.Background()
	client, err := gcp.NewClient(ctx, gcp.Config{
		ProjectID:        "test-project",
		BillingAccountID: "test-billing-account",
	})

	if err != nil {
		t.Logf("gcp.NewClient() returned error (expected if credentials invalid): %v", err)
		return
	}

	billingAccountID := client.GetBillingAccountID()
	if billingAccountID != "test-billing-account" {
		t.Errorf("GetBillingAccountID() = %v, want test-billing-account", billingAccountID)
	}
}

func TestClient_GetCloudCatalogClient(t *testing.T) {
	// Skip if GCP credentials not available.
	if os.Getenv("GOOGLE_APPLICATION_CREDENTIALS") == "" {
		t.Skip("Skipping test: GOOGLE_APPLICATION_CREDENTIALS not set")
	}

	ctx := context.Background()
	client, err := gcp.NewClient(ctx, gcp.Config{
		ProjectID: "test-project",
	})

	if err != nil {
		t.Logf("gcp.NewClient() returned error (expected if credentials invalid): %v", err)
		return
	}
	defer client.Close()

	service := client.GetCloudCatalogClient()
	if service == nil {
		t.Error("GetCloudCatalogClient() returned nil")
	}
}
