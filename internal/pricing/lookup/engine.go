// Package lookup provides a unified interface for looking up pricing information.
// This package provides the Engine interface and LiveEngine implementation for
// querying cloud provider pricing APIs directly.
package lookup

import (
	"context"

	"github.com/raafeh/terraquote/internal/pricing"
)

// Engine is the interface for pricing lookup engines.
// LiveEngine implements this interface for direct API queries.
//
//revive:disable:exported
type Engine interface {
	// Lookup retrieves pricing information for a resource.
	Lookup(ctx context.Context, req Request) (*Result, error)

	// LookupBatch retrieves pricing information for multiple resources.
	LookupBatch(ctx context.Context, requests []Request) (map[Request]*Result, error)
}

// Request represents a request for pricing information.
type Request struct {
	// Provider is the cloud provider (aws, azure, gcp).
	Provider pricing.Provider

	// Service is the service name (e.g., "ec2", "Virtual Machines", "Compute Engine").
	Service string

	// SKU is the SKU identifier (e.g., "t3.medium", "Standard_D2s_v3", "n1-standard-1").
	SKU string

	// Region is the region identifier (e.g., "us-east-1", "eastus", "us-central1").
	Region string
}

// Result represents the result of a pricing lookup.
type Result struct {
	// Price is the pricing information for the requested resource.
	Price pricing.Price

	// Source indicates where the price was retrieved from.
	Source Source

	// Found indicates whether pricing information was found.
	Found bool
}

// Source indicates where pricing data was retrieved from.
type Source string

const (
	// SourceCache indicates the price was retrieved from a custom pricing override.
	// This is used when custom pricing matches the request.
	SourceCache Source = "cache"

	// SourceAPI indicates the price was retrieved from the cloud provider API.
	SourceAPI Source = "api"

	// SourceBundled indicates the price is from bundled/embedded pricing data.
	// This is used for free resources or resources with known fixed costs.
	SourceBundled Source = "bundled"

	// SourceUnknown indicates the source is unknown or unavailable.
	SourceUnknown Source = "unknown"
)
