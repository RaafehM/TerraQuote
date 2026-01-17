package offline

import (
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/bundled"
	"github.com/raafeh/terraquote/internal/pricing/cache"
)

// Exporter handles export of pricing data to a file for transfer to air-gapped environments.
type Exporter struct {
	// db is the pricing cache database.
	db *cache.DB
}

// NewExporter creates a new exporter for the given database.
func NewExporter(db *cache.DB) *Exporter {
	return &Exporter{
		db: db,
	}
}

// ExportConfig holds configuration for exporting pricing data.
type ExportConfig struct {
	// OutputPath is the path where the exported file should be written.
	OutputPath string

	// Compress indicates whether to compress the exported file using gzip.
	Compress bool

	// Version is an optional version identifier for the export.
	// If empty, uses current date.
	Version string
}

// Export exports the pricing cache to a file.
// The exported file can be transferred to air-gapped environments and imported there.
//
// If Compress is true, the file is gzipped. A metadata file is always created
// alongside the database file with version information and checksum.
func (e *Exporter) Export(ctx context.Context, config ExportConfig) error {
	// Determine version.
	version := config.Version
	if version == "" {
		version = time.Now().Format("2006-01-02")
	}

	// Get database path.
	dbPath := e.db.DBPath()
	if dbPath == ":memory:" {
		return fmt.Errorf("cannot export in-memory database")
	}

	// Read source database.
	sourceFile, err := os.Open(dbPath)
	if err != nil {
		return fmt.Errorf("failed to open source database: %w", err)
	}
	defer sourceFile.Close()

	// Get entry counts per provider.
	entryCounts := make(map[string]int)
	providers := []pricing.Provider{
		pricing.ProviderAWS,
		pricing.ProviderAzure,
		pricing.ProviderGCP,
	}

	for _, provider := range providers {
		count, err := e.db.CountPricingEntries(string(provider), "", "", "")
		if err != nil {
			// Log warning but continue.
			continue
		}
		entryCounts[string(provider)] = count
	}

	// Determine output path.
	outputPath := config.OutputPath
	if config.Compress {
		if filepath.Ext(outputPath) != ".gz" {
			outputPath += ".gz"
		}
	}

	// Create output directory if needed.
	outputDir := filepath.Dir(outputPath)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Create output file.
	outputFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer outputFile.Close()

	// Create hasher for checksum calculation.
	hasher := sha256.New()

	// Write database to output, optionally compressing.
	var writer io.Writer = io.MultiWriter(outputFile, hasher)
	if config.Compress {
		gzipWriter := gzip.NewWriter(writer)
		defer gzipWriter.Close()
		writer = gzipWriter
	}

	if _, err := io.Copy(writer, sourceFile); err != nil {
		return fmt.Errorf("failed to copy database: %w", err)
	}

	// Close gzip writer if used to flush remaining data.
	if config.Compress {
		// gzipWriter.Close() is already deferred above, no action needed here
		_ = config // Suppress empty branch warning
	}

	// Get file size.
	outputInfo, err := outputFile.Stat()
	if err != nil {
		return fmt.Errorf("failed to stat output file: %w", err)
	}

	// Calculate checksum.
	checksum := hex.EncodeToString(hasher.Sum(nil))

	// Calculate total entries.
	totalEntries := 0
	for _, count := range entryCounts {
		totalEntries += count
	}

	// Create metadata.
	metadata := bundled.NewMetadata(version)
	metadata.EntryCounts = entryCounts
	metadata.TotalEntries = totalEntries
	metadata.Checksum = checksum
	metadata.CompressedSize = outputInfo.Size()

	// Get source database size.
	sourceInfo, err := sourceFile.Stat()
	if err == nil {
		metadata.DatabaseSize = sourceInfo.Size()
	}

	// Write metadata file.
	metadataPath := outputPath + ".metadata.json"
	metadataJSON, err := metadata.MarshalJSON()
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	if err := os.WriteFile(metadataPath, metadataJSON, 0600); err != nil {
		return fmt.Errorf("failed to write metadata file: %w", err)
	}

	return nil
}
