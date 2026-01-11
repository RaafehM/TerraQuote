package storage

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestNewS3Backend_MissingBucket(t *testing.T) {
	cfg := S3Config{}

	_, err := NewS3Backend(cfg)
	if err == nil {
		t.Error("NewS3Backend() error = nil, want error for missing bucket")
	}
}

func TestNewS3Backend_Valid(t *testing.T) {
	cfg := S3Config{
		Bucket: "test-bucket",
		Region: "us-east-1",
	}

	backend, err := NewS3Backend(cfg)
	if err != nil {
		// If AWS credentials are not available, skip the test.
		if strings.Contains(err.Error(), "credentials") || strings.Contains(err.Error(), "NoCredentialProviders") {
			t.Skip("AWS credentials not available, skipping test")
		}
		t.Fatalf("NewS3Backend() error = %v", err)
	}

	if backend == nil {
		t.Fatal("NewS3Backend() returned nil backend")
	}
}

func TestNewS3Backend_WithPrefix(t *testing.T) {
	cfg := S3Config{
		Bucket: "test-bucket",
		Region: "us-east-1",
		Prefix: "artifacts",
	}

	backend, err := NewS3Backend(cfg)
	if err != nil {
		if strings.Contains(err.Error(), "credentials") || strings.Contains(err.Error(), "NoCredentialProviders") {
			t.Skip("AWS credentials not available, skipping test")
		}
		t.Fatalf("NewS3Backend() error = %v", err)
	}

	if backend == nil {
		t.Fatal("NewS3Backend() returned nil backend")
	}
}

func TestS3Backend_Upload_RequiresCredentials(t *testing.T) {
	cfg := S3Config{
		Bucket: "test-bucket",
		Region: "us-east-1",
	}

	backend, err := NewS3Backend(cfg)
	if err != nil {
		if strings.Contains(err.Error(), "credentials") || strings.Contains(err.Error(), "NoCredentialProviders") {
			t.Skip("AWS credentials not available, skipping test")
		}
		t.Fatalf("NewS3Backend() error = %v", err)
	}

	ctx := context.Background()
	reader := strings.NewReader("test content")
	metadata := Metadata{
		Version:  "v1.0.0",
		Date:     time.Now(),
		Provider: "aws",
	}

	// This will fail without valid credentials and bucket, but we test the interface.
	_, err = backend.Upload(ctx, "test/artifact", reader, metadata)
	if err != nil {
		// Expected to fail without valid S3 access.
		// Just verify it's an S3-related error, not a nil pointer or similar.
		if !strings.Contains(err.Error(), "S3") && !strings.Contains(err.Error(), "bucket") && !strings.Contains(err.Error(), "credentials") {
			t.Errorf("Upload() error = %v, want S3-related error", err)
		}
	}
}

func TestS3Backend_Compress(t *testing.T) {
	cfg := S3Config{
		Bucket:   "test-bucket",
		Region:   "us-east-1",
		Compress: true,
	}

	backend, err := NewS3Backend(cfg)
	if err != nil {
		if strings.Contains(err.Error(), "credentials") || strings.Contains(err.Error(), "NoCredentialProviders") {
			t.Skip("AWS credentials not available, skipping test")
		}
		t.Fatalf("NewS3Backend() error = %v", err)
	}

	if !backend.compress {
		t.Error("S3Backend.compress = false, want true")
	}
}

func TestNewStorageBackend_S3(t *testing.T) {
	cfg := Config{
		Type: "s3",
		S3Config: S3Config{
			Bucket: "test-bucket",
			Region: "us-east-1",
		},
	}

	backend, err := NewStorageBackend(cfg)
	if err != nil {
		if strings.Contains(err.Error(), "credentials") || strings.Contains(err.Error(), "NoCredentialProviders") {
			t.Skip("AWS credentials not available, skipping test")
		}
		t.Fatalf("NewStorageBackend() error = %v", err)
	}

	if backend == nil {
		t.Fatal("NewStorageBackend() returned nil backend")
	}
}
