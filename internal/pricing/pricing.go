// Package pricing provides pricing data management and caching functionality
// for cloud provider resources (AWS, Azure, GCP).
//
// This package will implement:
// - SQLite-based pricing cache
// - Cloud provider API integration for pricing data sync
// - Pricing lookup and query interfaces
package pricing

// Provider represents a cloud provider.
type Provider string

const (
	// ProviderAWS represents Amazon Web Services.
	ProviderAWS Provider = "aws"
	// ProviderAzure represents Microsoft Azure.
	ProviderAzure Provider = "azure"
	// ProviderGCP represents Google Cloud Platform.
	ProviderGCP Provider = "gcp"
)

// Price represents a pricing entry for a cloud resource.
type Price struct {
	Provider string
	Service  string
	SKU      string
	Region   string
	Amount   float64
	Unit     string
}
