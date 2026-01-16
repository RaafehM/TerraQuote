// Package storage provides artifact storage backends for pricing data snapshots.
package storage

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"strings"
	"time"

	"errors"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

// S3Config holds configuration for S3 storage.
// This backend stores pricing cache artifacts in an AWS S3 bucket, enabling.
// sharing across teams and CI/CD pipelines. Artifacts are stored as S3 objects
// with metadata stored in S3 object metadata.
type S3Config struct {
	// Bucket is the S3 bucket name where artifacts will be stored.
	// This is required and must be an existing bucket with appropriate permissions.
	Bucket string

	// Region is the AWS region for the S3 bucket.
	// If empty, defaults to "us-east-1". The bucket must exist in this region.
	Region string

	// Prefix is the key prefix for all artifacts (optional).
	// This allows organizing artifacts in a "folder" structure within the bucket.
	// Example: "pricing-cache/" would store artifacts under that prefix.
	Prefix string

	// Profile is the AWS profile name to use for credentials.
	// If empty, uses default credential chain (env vars, IAM role, default profile).
	Profile string

	// AccessKeyID is the AWS access key ID.
	// If provided, StaticCredentials will be used for authentication.
	AccessKeyID string

	// SecretAccessKey is the AWS secret access key.
	// Required if AccessKeyID is provided. Should be kept secure.
	SecretAccessKey string

	// Compress enables gzip compression for uploads.
	// This reduces storage costs and download times for large cache files.
	Compress bool
}

// S3Backend implements StorageBackend using AWS S3.
// Artifacts are stored as S3 objects with metadata stored in S3 object metadata.
// This backend supports compression, pagination for listings, and automatic.
// checksum calculation and storage.
type S3Backend struct {
	// client is the AWS S3 client used for all S3 operations.
	client *s3.Client

	// bucket is the S3 bucket name where artifacts are stored.
	bucket string

	// prefix is the key prefix for organizing artifacts in the bucket.
	prefix string

	// compress indicates whether artifacts should be gzip-compressed before upload.
	compress bool
}

// NewS3Backend creates a new S3 storage backend.
// The backend uses AWS SDK v2 and supports multiple authentication methods:
// static credentials, AWS profile, or default credential chain.
// Returns an error if the bucket name is not provided or if AWS config fails.
func NewS3Backend(cfg S3Config) (*S3Backend, error) {
	if cfg.Bucket == "" {
		return nil, ErrInvalidConfig{Message: "Bucket is required for S3 storage backend"}
	}

	// Set default region if not specified.
	region := cfg.Region
	if region == "" {
		region = "us-east-1"
	}

	// Build AWS config options.
	opts := []func(*config.LoadOptions) error{
		config.WithRegion(region),
	}

	// Use static credentials if provided.
	if cfg.AccessKeyID != "" && cfg.SecretAccessKey != "" {
		opts = append(opts, config.WithCredentialsProvider(
			aws.NewCredentialsCache(credentials.NewStaticCredentialsProvider(
				cfg.AccessKeyID,
				cfg.SecretAccessKey,
				"",
			)),
		))
	} else if cfg.Profile != "" {
		// Use specific profile.
		opts = append(opts, config.WithSharedConfigProfile(cfg.Profile))
	}

	// Load AWS config.
	awsCfg, err := config.LoadDefaultConfig(context.Background(), opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	// Create S3 client.
	client := s3.NewFromConfig(awsCfg)

	// Normalize prefix (remove leading/trailing slashes, add trailing slash).
	prefix := strings.Trim(cfg.Prefix, "/")
	if prefix != "" {
		prefix += "/"
	}

	return &S3Backend{
		client:   client,
		bucket:   cfg.Bucket,
		prefix:   prefix,
		compress: cfg.Compress,
	}, nil
}

// Upload uploads an artifact to S3.
// The artifact is stored as an S3 object with metadata stored in S3 object metadata.
// If compression is enabled, the artifact is gzip-compressed before upload and.
// the .gz extension is added to the key. SHA256 checksum is calculated and stored
// in both the metadata and S3 object metadata for verification.
func (b *S3Backend) Upload(ctx context.Context, name string, reader io.Reader, metadata Metadata) (string, error) {
	key := b.prefix + name

	// Read all data first to calculate checksum and optionally compress.
	// We need to read the entire artifact to compute the SHA256 checksum,.
	// and compression also requires the full data in memory.
	data, err := io.ReadAll(reader)
	if err != nil {
		return "", fmt.Errorf("failed to read data: %w", err)
	}

	// Calculate SHA256 checksum for integrity verification.
	// The checksum is stored in S3 object metadata and can be used by downloaders.
	// to verify the artifact wasn't corrupted during upload or storage.
	hasher := sha256.New()
	hasher.Write(data)
	checksum := hex.EncodeToString(hasher.Sum(nil))

	// Compress if enabled.
	// Gzip compression reduces storage costs and download times for large cache files.
	// When compressed, the .gz extension is added to the S3 key.
	body := bytes.NewReader(data)
	contentType := "application/octet-stream"
	if b.compress {
		var compressed bytes.Buffer
		gzWriter := gzip.NewWriter(&compressed)
		if _, err := gzWriter.Write(data); err != nil {
			return "", fmt.Errorf("failed to compress data: %w", err)
		}
		if err := gzWriter.Close(); err != nil {
			return "", fmt.Errorf("failed to close gzip writer: %w", err)
		}
		body = bytes.NewReader(compressed.Bytes())
		contentType = "application/gzip"
		key += ".gz"
	}

	// Update metadata.
	metadata.Checksum = checksum
	metadata.Size = int64(body.Size())

	// Prepare metadata for S3.
	metadataMap := make(map[string]string)
	metadataMap["version"] = metadata.Version
	metadataMap["checksum"] = metadata.Checksum
	metadataMap["date"] = metadata.Date.Format(time.RFC3339)
	metadataMap["provider"] = metadata.Provider
	if metadata.Extra != nil {
		for k, v := range metadata.Extra {
			metadataMap["extra-"+k] = v
		}
	}

	// Upload to S3.
	_, err = b.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(b.bucket),
		Key:         aws.String(key),
		Body:        body,
		ContentType: aws.String(contentType),
		Metadata:    metadataMap,
	})
	if err != nil {
		return "", fmt.Errorf("failed to upload to S3: %w", err)
	}

	return key, nil
}

// Download downloads an artifact from S3.
// The artifact is retrieved from S3 and returned as a reader. Metadata is extracted
// from S3 object metadata. If the artifact was compressed during upload, it should be
// decompressed by the caller (the backend doesn't automatically decompress).
//
// Returns a reader for the artifact content (caller must close it), the metadata,.
// and any error encountered during download.
func (b *S3Backend) Download(ctx context.Context, path string) (io.ReadCloser, Metadata, error) {
	key := path
	if !strings.HasPrefix(key, b.prefix) {
		key = b.prefix + key
	}

	// Get object.
	result, err := b.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(b.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return nil, Metadata{}, fmt.Errorf("failed to download from S3: %w", err)
	}

	// Extract metadata from S3 metadata.
	metadata := Metadata{
		Size:  *result.ContentLength,
		Extra: make(map[string]string),
	}

	if result.Metadata != nil {
		if version, ok := result.Metadata["version"]; ok {
			metadata.Version = version
		}
		if checksum, ok := result.Metadata["checksum"]; ok {
			metadata.Checksum = checksum
		}
		if dateStr, ok := result.Metadata["date"]; ok {
			if date, err := time.Parse(time.RFC3339, dateStr); err == nil {
				metadata.Date = date
			}
		}
		if provider, ok := result.Metadata["provider"]; ok {
			metadata.Provider = provider
		}
		for k, v := range result.Metadata {
			if strings.HasPrefix(k, "extra-") {
				metadata.Extra[strings.TrimPrefix(k, "extra-")] = v
			}
		}
	}

	// If LastModified is available, use it for date.
	if result.LastModified != nil && metadata.Date.IsZero() {
		metadata.Date = *result.LastModified
	}

	// Decompress if needed.
	reader := result.Body
	if strings.HasSuffix(key, ".gz") {
		gzReader, err := gzip.NewReader(reader)
		if err != nil {
			result.Body.Close()
			return nil, Metadata{}, fmt.Errorf("failed to create gzip reader: %w", err)
		}
		reader = &gzipReadCloser{
			gz:   gzReader,
			body: result.Body,
		}
	}

	return reader, metadata, nil
}

// gzipReadCloser wraps a gzip reader and the underlying body to close both.
type gzipReadCloser struct {
	gz   *gzip.Reader
	body io.ReadCloser
}

func (r *gzipReadCloser) Read(p []byte) (int, error) {
	return r.gz.Read(p)
}

func (r *gzipReadCloser) Close() error {
	var errs []error
	if err := r.gz.Close(); err != nil {
		errs = append(errs, err)
	}
	if err := r.body.Close(); err != nil {
		errs = append(errs, err)
	}
	if len(errs) > 0 {
		return fmt.Errorf("close errors: %v", errs)
	}
	return nil
}

// List lists all artifacts in S3 matching the prefix.
// This uses S3's pagination to retrieve all objects matching the prefix.
// The prefix is combined with the backend's configured prefix to form the full key prefix.
//
// Returns a list of artifact information including path, metadata, and size.
// This is useful for finding the latest artifact or listing all available caches.
func (b *S3Backend) List(ctx context.Context, prefix string) ([]ArtifactInfo, error) {
	keyPrefix := b.prefix + prefix

	var artifacts []ArtifactInfo
	paginator := s3.NewListObjectsV2Paginator(b.client, &s3.ListObjectsV2Input{
		Bucket: aws.String(b.bucket),
		Prefix: aws.String(keyPrefix),
	})

	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to list objects: %w", err)
		}

		for _, obj := range page.Contents {
			// Skip directories (keys ending with /).
			if strings.HasSuffix(*obj.Key, "/") {
				continue
			}

			// Get relative path.
			relPath := strings.TrimPrefix(*obj.Key, b.prefix)

			// Get object metadata.
			result, err := b.client.HeadObject(ctx, &s3.HeadObjectInput{
				Bucket: aws.String(b.bucket),
				Key:    obj.Key,
			})
			if err != nil {
				// If we can't get metadata, create basic metadata.
				metadata := Metadata{
					Size: *obj.Size,
					Date: *obj.LastModified,
				}
				artifacts = append(artifacts, ArtifactInfo{
					Path:     relPath,
					Metadata: metadata,
				})
				continue
			}

			// Extract metadata.
			metadata := Metadata{
				Size:  *obj.Size,
				Date:  *obj.LastModified,
				Extra: make(map[string]string),
			}

			if result.Metadata != nil {
				if version, ok := result.Metadata["version"]; ok {
					metadata.Version = version
				}
				if checksum, ok := result.Metadata["checksum"]; ok {
					metadata.Checksum = checksum
				}
				if dateStr, ok := result.Metadata["date"]; ok {
					if date, err := time.Parse(time.RFC3339, dateStr); err == nil {
						metadata.Date = date
					}
				}
				if provider, ok := result.Metadata["provider"]; ok {
					metadata.Provider = provider
				}
				for k, v := range result.Metadata {
					if strings.HasPrefix(k, "extra-") {
						metadata.Extra[strings.TrimPrefix(k, "extra-")] = v
					}
				}
			}

			artifacts = append(artifacts, ArtifactInfo{
				Path:     relPath,
				Metadata: metadata,
			})
		}
	}

	return artifacts, nil
}

// Delete deletes an artifact from S3.
// This permanently removes the S3 object. The path should be the S3 key
// (with or without the backend's prefix - it will be added if missing).
// Returns an error if deletion fails.
func (b *S3Backend) Delete(ctx context.Context, path string) error {
	key := path
	if !strings.HasPrefix(key, b.prefix) {
		key = b.prefix + key
	}

	_, err := b.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(b.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("failed to delete from S3: %w", err)
	}

	return nil
}

// Exists checks if an artifact exists in S3.
// This uses S3's HeadObject operation, which is a lightweight check that.
// doesn't download the object contents. Returns true if the object exists,
// false if it doesn't, and an error if the check fails.
func (b *S3Backend) Exists(ctx context.Context, path string) (bool, error) {
	key := path
	if !strings.HasPrefix(key, b.prefix) {
		key = b.prefix + key
	}

	_, err := b.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(b.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		var nsk *types.NotFound
		if errors.As(err, &nsk) {
			return false, nil
		}
		return false, err
	}

	return true, nil
}
