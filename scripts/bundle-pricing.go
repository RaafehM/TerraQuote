//go:build ignore
// +build ignore

// This script creates bundled pricing data for embedding in the binary.
// It reads an existing SQLite pricing cache, compresses it, generates metadata,
// and writes both to the bundled data directory.
//
// Usage:
//
//	go run scripts/bundle-pricing.go --source <cache.db> --output <output-dir> --version <version>
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/bundled"
	"github.com/raafeh/terraquote/internal/pricing/cache"
)

func main() {
	var (
		sourceDBPath = flag.String("source", "", "Path to source SQLite pricing cache database")
		outputDir    = flag.String("output", "", "Output directory for bundled data")
		version      = flag.String("version", "", "Version identifier for bundle (e.g., 2025-01-08). If empty, uses current date.")
	)
	flag.Parse()

	if *sourceDBPath == "" {
		fmt.Fprintf(os.Stderr, "Error: --source is required\n")
		os.Exit(1)
	}

	if *outputDir == "" {
		fmt.Fprintf(os.Stderr, "Error: --output is required\n")
		os.Exit(1)
	}

	// Use current date as version if not provided.
	if *version == "" {
		*version = time.Now().Format("2006-01-02")
	}

	// Open source database to get entry counts.
	db, err := cache.NewDB(cache.Config{DBPath: *sourceDBPath})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to open source database: %v\n", err)
		os.Exit(1)
	}

	// Get entry counts per provider.
	entryCounts := make(map[string]int)
	providers := []pricing.Provider{
		pricing.ProviderAWS,
		pricing.ProviderAzure,
		pricing.ProviderGCP,
	}

	for _, provider := range providers {
		count, err := db.CountPricingEntries(string(provider), "", "", "")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to count entries for %s: %v\n", provider, err)
			continue
		}
		entryCounts[string(provider)] = count
	}

	// Create bundle.
	bundle, err := bundled.CreateBundle(*sourceDBPath, *outputDir, *version, entryCounts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to create bundle: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Bundle created successfully:\n")
	fmt.Printf("  Version: %s\n", bundle.Metadata.Version)
	fmt.Printf("  Created: %s\n", bundle.Metadata.CreatedAtTime().Format(time.RFC3339))
	fmt.Printf("  Total Entries: %d\n", bundle.Metadata.TotalEntries)
	fmt.Printf("  Database Size: %d bytes\n", bundle.Metadata.DatabaseSize)
	fmt.Printf("  Compressed Size: %d bytes\n", bundle.Metadata.CompressedSize)
	fmt.Printf("  Compression Ratio: %.2f%%\n", float64(bundle.Metadata.CompressedSize)/float64(bundle.Metadata.DatabaseSize)*100)
	fmt.Printf("  Checksum: %s\n", bundle.Metadata.Checksum)
	fmt.Printf("\nFiles:\n")
	fmt.Printf("  Database: %s\n", bundle.DatabasePath)
	fmt.Printf("  Metadata: %s\n", bundle.MetadataPath)
}
