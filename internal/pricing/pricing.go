// Package pricing provides pricing data management and caching functionality.
// for cloud provider resources (AWS, Azure, GCP).
//
// This package will implement:
// - SQLite-based pricing cache.
// - Cloud provider API integration for pricing data sync.
// - Pricing lookup and query interfaces.
package pricing

// Provider represents a cloud provider.
// It is used throughout the codebase to identify which cloud provider.
// a pricing entry or operation relates to.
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
// This is the core data structure used to store and retrieve pricing information.
// across all cloud providers. All provider-specific pricing data is normalized
// into this common format.
type Price struct {
	// Provider is the cloud provider identifier (e.g., "aws", "azure", "gcp").
	Provider string

	// Service is the normalized service name (e.g., "ec2", "vm", "compute").
	// Service names are normalized to a common format regardless of provider.
	Service string

	// SKU is the stock keeping unit identifier for the resource.
	// Format varies by provider:
	//   - AWS: Instance type (e.g., "t3.medium"), storage class, etc.
	//   - Azure: SKU name (e.g., "Standard_D2s_v3")
	//   - GCP: SKU ID from Cloud Billing API
	SKU string

	// Region is the cloud region where the resource is located.
	// Format varies by provider:
	//   - AWS: "us-east-1", "eu-west-1", etc.
	//   - Azure: "eastus", "westus2", etc.
	//   - GCP: "us-central1", "europe-west1", etc.
	//   - Special value "global" indicates a global service.
	Region string

	// Amount is the price amount in USD.
	// Must be non-negative and represents the cost per unit.
	Amount float64

	// Unit is the billing unit (e.g., "Hrs", "GB-Mo", "per unit").
	// Describes what the Amount represents (per hour, per GB-month, etc.).
	Unit string
}
