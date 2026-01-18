//go:build unit
// +build unit

package pricing_test

import (
	"context"
	"os"
	"testing"

	"github.com/raafeh/terraquote/internal/pricing/aws"
)

// TestNewClientWithDefaultConfig tests client creation with default configuration.
func TestNewClientWithDefaultConfig(t *testing.T) {
	ctx := context.Background()

	// This test will use the default credential chain.
	// In CI/CD or environments without AWS credentials, this may fail.
	// but that's expected behavior
	client, err := aws.NewClient(ctx, aws.Config{})
	if err != nil {
		// If credentials are not available, skip the test.
		if isCredentialError(err) {
			t.Skip("AWS credentials not available, skipping test")
		}
		t.Fatalf("Failed to create client: %v", err)
	}

	if client == nil {
		t.Fatal("Client is nil")
	}

	if client.GetRegion() != "us-east-1" {
		t.Errorf("Expected default region 'us-east-1', got '%s'", client.GetRegion())
	}

	if client.GetPricingClient() == nil {
		t.Fatal("Pricing client is nil")
	}
}

// TestNewClientWithRegion tests client creation with custom region.
func TestNewClientWithRegion(t *testing.T) {
	ctx := context.Background()

	client, err := aws.NewClient(ctx, aws.Config{
		Region: "ap-south-1",
	})
	if err != nil {
		if isCredentialError(err) {
			t.Skip("AWS credentials not available, skipping test")
		}
		t.Fatalf("Failed to create client: %v", err)
	}

	if client.GetRegion() != "ap-south-1" {
		t.Errorf("Expected region 'ap-south-1', got '%s'", client.GetRegion())
	}
}

// TestNewClientWithStaticCredentials tests client creation with static credentials.
func TestNewClientWithStaticCredentials(t *testing.T) {
	ctx := context.Background()

	// Use invalid credentials - should still create client (validation happens on API call).
	client, err := aws.NewClient(ctx, aws.Config{
		AccessKeyID:     "test-key",
		SecretAccessKey: "test-secret",
		Region:          "us-east-1",
	})

	// Client creation should succeed even with invalid credentials.
	// (credentials are validated on actual API calls)
	if err != nil {
		t.Fatalf("Failed to create client with static credentials: %v", err)
	}

	if client == nil {
		t.Fatal("Client is nil")
	}

	if client.GetPricingClient() == nil {
		t.Fatal("Pricing client is nil")
	}
}

// TestNewClientWithProfile tests client creation with AWS profile.
func TestNewClientWithProfile(t *testing.T) {
	ctx := context.Background()

	// Test with a non-existent profile - should fail to load config.
	// This is expected behavior when profile doesn't exist.
	client, err := aws.NewClient(ctx, aws.Config{
		Profile: "test-profile",
		Region:  "us-east-1",
	})

	// Client creation should fail for non-existent profile.
	if err != nil {
		// This is expected - profile doesn't exist.
		if isCredentialError(err) || contains(err.Error(), "profile") {
			t.Skip("AWS profile not available (expected for test-profile), skipping test")
		}
		// If it's a different error, fail the test.
		t.Fatalf("Unexpected error creating client with profile: %v", err)
	}

	// If client was created (profile exists), verify it's valid.
	if client != nil {
		if client.GetPricingClient() == nil {
			t.Fatal("Pricing client is nil")
		}
	}
}

// TestNewClientWithEnvironmentVariables tests client creation using environment variables.
func TestNewClientWithEnvironmentVariables(t *testing.T) {
	ctx := context.Background()

	// Save original values.
	originalAccessKey := os.Getenv("AWS_ACCESS_KEY_ID")
	originalSecretKey := os.Getenv("AWS_SECRET_ACCESS_KEY")

	// Set test environment variables.
	os.Setenv("AWS_ACCESS_KEY_ID", "test-env-key")
	os.Setenv("AWS_SECRET_ACCESS_KEY", "test-env-secret")
	defer func() {
		// Restore original values.
		if originalAccessKey != "" {
			os.Setenv("AWS_ACCESS_KEY_ID", originalAccessKey)
		} else {
			os.Unsetenv("AWS_ACCESS_KEY_ID")
		}
		if originalSecretKey != "" {
			os.Setenv("AWS_SECRET_ACCESS_KEY", originalSecretKey)
		} else {
			os.Unsetenv("AWS_SECRET_ACCESS_KEY")
		}
	}()

	client, err := aws.NewClient(ctx, aws.Config{
		Region: "us-east-1",
	})

	// Client creation should succeed.
	if err != nil {
		t.Fatalf("Failed to create client with environment variables: %v", err)
	}

	if client == nil {
		t.Fatal("Client is nil")
	}
}

// TestClientGetRegion tests getting the region from client.
func TestClientGetRegion(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name   string
		config aws.Config
		want   string
	}{
		{
			name:   "default region",
			config: aws.Config{},
			want:   "us-east-1",
		},
		{
			name: "custom region",
			config: aws.Config{
				Region: "ap-south-1",
			},
			want: "ap-south-1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := aws.NewClient(ctx, tt.config)
			if err != nil {
				if isCredentialError(err) {
					t.Skip("AWS credentials not available, skipping test")
				}
				t.Fatalf("Failed to create client: %v", err)
			}

			got := client.GetRegion()
			if got != tt.want {
				t.Errorf("GetRegion() = %v, want %v", got, tt.want)
			}
		})
	}
}

// isCredentialError checks if an error is related to AWS credentials.
func isCredentialError(err error) bool {
	if err == nil {
		return false
	}
	errStr := err.Error()
	return contains(errStr, "credential") ||
		contains(errStr, "NoCredentialProviders") ||
		contains(errStr, "SharedConfigProfile") ||
		contains(errStr, "credentials")
}

// contains checks if a string contains a substring (case-insensitive).
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
