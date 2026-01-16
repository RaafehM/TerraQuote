// Package integration provides integration test helpers and utilities.
package integration

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/raafeh/terraquote/internal/pricing/cache"
)

// TestHelper provides utilities for integration tests.
type TestHelper struct {
	// TempDir is a temporary directory for test files.
	TempDir string

	// CacheDB is a test pricing cache database.
	CacheDB *cache.DB

	// Cleanup functions to run after tests.
	cleanup []func()
}

// NewTestHelper creates a new test helper with a temporary directory and cache.
func NewTestHelper(t *testing.T) *TestHelper {
	tmpDir := t.TempDir()

	// Create cache database in temp directory.
	cachePath := filepath.Join(tmpDir, "pricing.db")
	db, err := cache.NewDB(cache.Config{DBPath: cachePath})
	if err != nil {
		t.Fatalf("failed to create test cache: %v", err)
	}

	helper := &TestHelper{
		TempDir: tmpDir,
		CacheDB: db,
		cleanup: []func(){},
	}

	// Register cleanup.
	helper.RegisterCleanup(func() {
		db.Close()
	})

	return helper
}

// RegisterCleanup registers a cleanup function to run after tests.
func (h *TestHelper) RegisterCleanup(fn func()) {
	h.cleanup = append(h.cleanup, fn)
}

// Cleanup runs all registered cleanup functions.
func (h *TestHelper) Cleanup() {
	for _, fn := range h.cleanup {
		fn()
	}
}

// CreateTestPlanFile creates a test Terraform plan JSON file.
func (h *TestHelper) CreateTestPlanFile(t *testing.T, filename string, content string) string {
	filePath := filepath.Join(h.TempDir, filename)
	if err := os.WriteFile(filePath, []byte(content), 0o600); err != nil {
		t.Fatalf("failed to create test plan file: %v", err)
	}
	return filePath
}

// CreateTestConfigFile creates a test configuration file.
func (h *TestHelper) CreateTestConfigFile(t *testing.T, filename string, content string) string {
	filePath := filepath.Join(h.TempDir, filename)
	if err := os.WriteFile(filePath, []byte(content), 0o600); err != nil {
		t.Fatalf("failed to create test config file: %v", err)
	}
	return filePath
}

// GetContext returns a test context.
func (h *TestHelper) GetContext() context.Context {
	return context.Background()
}

// MinimalPlanJSON returns a minimal valid Terraform plan JSON for testing.
func MinimalPlanJSON() string {
	return `{
		"format_version": "0.2",
		"terraform_version": "1.0.0",
		"resource_changes": [
			{
				"address": "aws_instance.test",
				"type": "aws_instance",
				"name": "test",
				"change": {
					"actions": ["create"],
					"before": null,
					"after": {
						"instance_type": "t3.micro",
						"ami": "ami-12345"
					}
				}
			}
		]
	}`
}

// PlanWithMultipleResources returns a plan JSON with multiple resources.
func PlanWithMultipleResources() string {
	return `{
		"format_version": "0.2",
		"terraform_version": "1.0.0",
		"resource_changes": [
			{
				"address": "aws_instance.web",
				"type": "aws_instance",
				"name": "web",
				"change": {
					"actions": ["create"],
					"after": {
						"instance_type": "t3.medium"
					}
				}
			},
			{
				"address": "aws_s3_bucket.data",
				"type": "aws_s3_bucket",
				"name": "data",
				"change": {
					"actions": ["create"],
					"after": {}
				}
			}
		]
	}`
}

// SkipIfNoCredentials skips the test if cloud provider credentials are not available.
func SkipIfNoCredentials(t *testing.T, provider string) {
	envVars := map[string][]string{
		"aws":   {"AWS_ACCESS_KEY_ID", "AWS_SECRET_ACCESS_KEY"},
		"azure": {"AZURE_CLIENT_ID", "AZURE_CLIENT_SECRET", "AZURE_TENANT_ID"},
		"gcp":   {"GOOGLE_APPLICATION_CREDENTIALS", "GCP_PROJECT_ID"},
	}

	vars, ok := envVars[provider]
	if !ok {
		t.Skipf("unknown provider: %s", provider)
	}

	missing := []string{}
	for _, envVar := range vars {
		if os.Getenv(envVar) == "" {
			missing = append(missing, envVar)
		}
	}

	if len(missing) > 0 {
		t.Skipf("missing credentials for %s: %v", provider, missing)
	}
}

// AssertFileExists asserts that a file exists.
func AssertFileExists(t *testing.T, filePath string) {
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		t.Fatalf("file does not exist: %s", filePath)
	}
}

// AssertFileNotExists asserts that a file does not exist.
func AssertFileNotExists(t *testing.T, filePath string) {
	if _, err := os.Stat(filePath); err == nil {
		t.Fatalf("file exists but should not: %s", filePath)
	}
}
