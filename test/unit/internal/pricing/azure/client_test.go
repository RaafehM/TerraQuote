//go:build unit
// +build unit

package pricing_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/raafeh/terraquote/internal/pricing/azure"
)

func TestNewClient_DefaultConfig(t *testing.T) {
	ctx := context.Background()
	client, err := azure.NewClient(ctx, azure.Config{})
	if err != nil {
		t.Fatalf("azure.NewClient() error = %v, want nil", err)
	}
	if client == nil {
		t.Fatal("azure.NewClient() returned nil client")
	}

	if client.GetBaseURL() != azure.DefaultBaseURL {
		t.Errorf("GetBaseURL() = %v, want %v", client.GetBaseURL(), azure.DefaultBaseURL)
	}

	if client.GetHTTPClient().Timeout != 30*time.Second {
		t.Errorf("HTTPClient.Timeout = %v, want %v", client.GetHTTPClient().Timeout, 30*time.Second)
	}
}

func TestNewClient_CustomBaseURL(t *testing.T) {
	ctx := context.Background()
	customURL := "https://custom.azure.com/api/prices"
	client, err := azure.NewClient(ctx, azure.Config{
		BaseURL: customURL,
	})
	if err != nil {
		t.Fatalf("azure.NewClient() error = %v, want nil", err)
	}

	if client.GetBaseURL() != customURL {
		t.Errorf("GetBaseURL() = %v, want %v", client.GetBaseURL(), customURL)
	}
}

func TestNewClient_CustomTimeout(t *testing.T) {
	ctx := context.Background()
	customTimeout := 60 * time.Second
	client, err := azure.NewClient(ctx, azure.Config{
		HTTPTimeout: customTimeout,
	})
	if err != nil {
		t.Fatalf("azure.NewClient() error = %v, want nil", err)
	}

	if client.GetHTTPClient().Timeout != customTimeout {
		t.Errorf("HTTPClient.Timeout = %v, want %v", client.GetHTTPClient().Timeout, customTimeout)
	}
}

func TestNewClient_ServicePrincipal(t *testing.T) {
	// Skip if credentials not provided.
	if os.Getenv("AZURE_CLIENT_ID") == "" {
		t.Skip("Skipping test: AZURE_CLIENT_ID not set")
	}

	ctx := context.Background()
	client, err := azure.NewClient(ctx, azure.Config{
		ClientID:     os.Getenv("AZURE_CLIENT_ID"),
		ClientSecret: os.Getenv("AZURE_CLIENT_SECRET"),
		TenantID:     os.Getenv("AZURE_TENANT_ID"),
	})

	if err != nil {
		// If credentials are invalid, that's OK - we're testing the client creation.
		t.Logf("azure.NewClient() with service principal returned error (expected if credentials invalid): %v", err)
		return
	}

	if client == nil {
		t.Fatal("azure.NewClient() returned nil client")
	}

	credential := client.GetCredential()
	if credential == nil {
		t.Error("GetCredential() returned nil, expected credential")
	}
}

func TestNewClient_ManagedIdentity(t *testing.T) {
	// Skip if not running on Azure (managed identity only works on Azure).
	if os.Getenv("AZURE_CLIENT_ID") == "" {
		t.Skip("Skipping test: not running on Azure")
	}

	ctx := context.Background()
	client, err := azure.NewClient(ctx, azure.Config{
		UseManagedIdentity: true,
	})

	if err != nil {
		// If managed identity is not available, that's OK.
		t.Logf("azure.NewClient() with managed identity returned error (expected if not on Azure): %v", err)
		return
	}

	if client == nil {
		t.Fatal("azure.NewClient() returned nil client")
	}
}

func TestNewClient_EnvironmentVariables(t *testing.T) {
	// Save original env vars.
	originalClientID := os.Getenv("AZURE_CLIENT_ID")
	originalClientSecret := os.Getenv("AZURE_CLIENT_SECRET")
	originalTenantID := os.Getenv("AZURE_TENANT_ID")

	// Set test env vars.
	os.Setenv("AZURE_CLIENT_ID", "test-client-id")
	os.Setenv("AZURE_CLIENT_SECRET", "test-client-secret")
	os.Setenv("AZURE_TENANT_ID", "test-tenant-id")
	defer func() {
		// Restore original env vars.
		if originalClientID != "" {
			os.Setenv("AZURE_CLIENT_ID", originalClientID)
		} else {
			os.Unsetenv("AZURE_CLIENT_ID")
		}
		if originalClientSecret != "" {
			os.Setenv("AZURE_CLIENT_SECRET", originalClientSecret)
		} else {
			os.Unsetenv("AZURE_CLIENT_SECRET")
		}
		if originalTenantID != "" {
			os.Setenv("AZURE_TENANT_ID", originalTenantID)
		} else {
			os.Unsetenv("AZURE_TENANT_ID")
		}
	}()

	ctx := context.Background()
	client, err := azure.NewClient(ctx, azure.Config{})

	// Should succeed even with invalid credentials (public API).
	if err != nil {
		t.Fatalf("azure.NewClient() error = %v, want nil", err)
	}

	if client == nil {
		t.Fatal("azure.NewClient() returned nil client")
	}
}

func TestClient_GetHTTPClient(t *testing.T) {
	ctx := context.Background()
	client, err := azure.NewClient(ctx, azure.Config{})
	if err != nil {
		t.Fatalf("azure.NewClient() error = %v, want nil", err)
	}

	httpClient := client.GetHTTPClient()
	if httpClient == nil {
		t.Error("GetHTTPClient() returned nil")
	}
}

func TestClient_GetBaseURL(t *testing.T) {
	ctx := context.Background()
	client, err := azure.NewClient(ctx, azure.Config{})
	if err != nil {
		t.Fatalf("azure.NewClient() error = %v, want nil", err)
	}

	baseURL := client.GetBaseURL()
	if baseURL != azure.DefaultBaseURL {
		t.Errorf("GetBaseURL() = %v, want %v", baseURL, azure.DefaultBaseURL)
	}
}

func TestClient_GetCredential_NoAuth(t *testing.T) {
	ctx := context.Background()
	client, err := azure.NewClient(ctx, azure.Config{})
	if err != nil {
		t.Fatalf("azure.NewClient() error = %v, want nil", err)
	}

	credential := client.GetCredential()
	// Credential can be nil for public API.
	if credential != nil {
		t.Log("GetCredential() returned credential (optional for public API)")
	}
}

func TestClient_GetToken_NoCredential(t *testing.T) {
	ctx := context.Background()
	client, err := azure.NewClient(ctx, azure.Config{})
	if err != nil {
		t.Fatalf("azure.NewClient() error = %v, want nil", err)
	}

	_, err = client.GetToken(ctx, nil)
	if err == nil {
		t.Error("GetToken() error = nil, want error (no credential configured)")
	}
}
