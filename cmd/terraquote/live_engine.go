// Package main: shared live API pricing lookup engine for check and estimate.
// All resource prices are fetched from cloud provider APIs; no local cache or sync.

package main

import (
	"context"
	"fmt"
	"os"

	"github.com/raafeh/terraquote/internal/logging"
	pricingaws "github.com/raafeh/terraquote/internal/pricing/aws"
	pricingazure "github.com/raafeh/terraquote/internal/pricing/azure"
	"github.com/raafeh/terraquote/internal/pricing/custom"
	pricinggcp "github.com/raafeh/terraquote/internal/pricing/gcp"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
	"github.com/raafeh/terraquote/internal/pricing/ondemand"
)

// LiveEngineOptions configures the live lookup engine.
type LiveEngineOptions struct {
	// Verbose enables detailed logging.
	Verbose bool
	// CustomPricingFile is an optional custom pricing file (overrides/negotiated rates).
	CustomPricingFile *custom.PricingFile
	// Logger is used when Verbose is true; can be nil.
	Logger logging.Logger
}

// newLiveLookupEngine creates a lookup engine that fetches all prices from cloud provider APIs.
// No cache or sync is used. Requires at least one provider to be configured (AWS default chain,
// Azure public API, or GCP with GCP_PROJECT_ID and ADC).
func newLiveLookupEngine(ctx context.Context, opts LiveEngineOptions) (lookup.Engine, error) {
	var awsClient *pricingaws.Client
	var azureClient *pricingazure.Client
	var gcpClient *pricinggcp.Client

	// AWS: default credential chain.
	if c, err := pricingaws.NewClient(ctx, pricingaws.Config{}); err != nil {
		if opts.Verbose && opts.Logger != nil {
			opts.Logger.Warn("aws_client_creation_failed", "error", err.Error())
		}
		fmt.Fprintf(os.Stderr, "Warning: Failed to create AWS client: %v (AWS pricing will be unavailable)\n", err)
	} else {
		awsClient = c
	}

	// Azure: public API (no auth required).
	if c, err := pricingazure.NewClient(ctx, pricingazure.Config{}); err != nil {
		if opts.Verbose && opts.Logger != nil {
			opts.Logger.Warn("azure_client_creation_failed", "error", err.Error())
		}
		fmt.Fprintf(os.Stderr, "Warning: Failed to create Azure client: %v (Azure pricing will be unavailable)\n", err)
	} else {
		azureClient = c
	}

	// GCP: requires GCP_PROJECT_ID and Application Default Credentials.
	if projectID := os.Getenv("GCP_PROJECT_ID"); projectID == "" {
		if opts.Verbose && opts.Logger != nil {
			opts.Logger.Warn("gcp_client_skipped", "reason", "GCP_PROJECT_ID not set")
		}
		fmt.Fprintf(os.Stderr, "Warning: GCP_PROJECT_ID not set, skipping GCP client (GCP pricing will be unavailable)\n")
	} else if c, err := pricinggcp.NewClient(ctx, pricinggcp.Config{ProjectID: projectID}); err != nil {
		if opts.Verbose && opts.Logger != nil {
			opts.Logger.Warn("gcp_client_creation_failed", "error", err.Error())
		}
		fmt.Fprintf(os.Stderr, "Warning: Failed to create GCP client: %v (GCP pricing will be unavailable)\n", err)
	} else {
		gcpClient = c
	}

	if awsClient == nil && azureClient == nil && gcpClient == nil {
		return nil, fmt.Errorf("no cloud provider clients available - configure credentials for at least one provider (AWS, Azure, or GCP with GCP_PROJECT_ID)")
	}

	var backends []ondemand.QueryBackend
	if awsClient != nil {
		backends = append(backends, ondemand.NewAWSBackend(awsClient))
	}
	if azureClient != nil {
		backends = append(backends, ondemand.NewAzureBackend(azureClient))
	}
	if gcpClient != nil {
		backends = append(backends, ondemand.NewGCPBackend(gcpClient))
	}

	queryEngine := ondemand.NewQueryEngine(backends, nil) // nil cache = live API only

	engine, err := lookup.NewLiveEngine(lookup.LiveConfig{
		QueryEngine:       queryEngine,
		CustomPricingFile: opts.CustomPricingFile,
		Logger:            opts.Logger,
		Verbose:           opts.Verbose,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create live lookup engine: %w", err)
	}

	return engine, nil
}
