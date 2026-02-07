// Package handlers provides resource handlers for cost estimation.
// Each cloud provider resource type has a dedicated handler that knows how to.
// extract resource attributes and estimate costs based on pricing data.
package handlers

import (
	"context"

	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// ResourceHandler is the interface that all resource handlers must implement.
// Each handler is responsible for estimating costs for a specific resource type.
// (e.g., aws_instance, azurerm_virtual_machine, google_compute_instance).
type ResourceHandler interface {
	// ResourceType returns the resource type this handler supports.
	// This should match the Terraform resource type (e.g., "aws_instance").
	ResourceType() string

	// EstimateCost estimates the monthly cost for a resource change.
	// The resourceConfig contains the resource attributes from the Terraform plan.
	// The lookupEngine provides access to pricing data (cache and on-demand queries).
	//
	// Returns an Estimate with the cost, confidence level, and pricing source.
	// If the resource cannot be estimated (e.g., missing required attributes),
	// returns an estimate with ConfidenceUnknown and Cost 0.
	EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine lookup.Engine) (*Estimate, error)

	// UsageKeys returns the list of usage-based pricing keys that this resource uses.
	// These keys identify which pricing dimensions are relevant for cost calculation.
	// For example, an EC2 instance might use "instance_type" and "region" as keys.
	//
	// This is used by the estimation engine to determine which pricing data to look up.
	// Returns an empty slice if the resource doesn't use usage-based pricing.
	UsageKeys() []string

	// UsageCostKeys returns the list of usage cost keys that this resource supports.
	// These keys identify which usage-based cost components can be modeled (e.g., "storage_gb", "put_requests").
	// This is separate from UsageKeys() which are for pricing lookup dimensions.
	//
	// Returns an empty slice if the resource doesn't support usage-based cost modeling.
	UsageCostKeys() []string
}

// Estimate represents a cost estimate for a resource.
type Estimate struct {
	// Cost is the estimated monthly cost in USD.
	// For create operations, this is the cost of the new resource.
	// For delete operations, this is the negative cost (savings).
	// For update operations, this is the cost delta (positive for increases, negative for decreases).
	Cost float64

	// Confidence indicates the confidence level of the estimate.
	Confidence Confidence

	// Source indicates where the pricing data came from.
	Source lookup.Source

	// Details contains additional information about the estimate.
	// This can include breakdowns, assumptions, or warnings.
	Details string
}

// Confidence indicates the confidence level of a cost estimate.
type Confidence string

const (
	// ConfidenceExact indicates the estimate is based on exact pricing data.
	// This is the highest confidence level, used when pricing is found in cache or API.
	ConfidenceExact Confidence = "exact"

	// ConfidenceEstimate indicates the estimate is based on approximate pricing.
	// This is used when exact pricing isn't available but similar pricing can be used.
	ConfidenceEstimate Confidence = "estimate"

	// ConfidenceUnknown indicates the estimate could not be determined.
	// This is used when pricing data is unavailable or required attributes are missing.
	ConfidenceUnknown Confidence = "unknown"
)

// confidenceRank returns an ordinal for confidence (higher = better).
// Used for semantic comparison; lexicographic comparison of string values is wrong.
func confidenceRank(c Confidence) int {
	switch c {
	case ConfidenceExact:
		return 2
	case ConfidenceEstimate:
		return 1
	case ConfidenceUnknown:
		return 0
	default:
		return 0
	}
}

// ConfidenceLess returns true if a is a lower (worse) confidence than b.
// Use this when deciding whether to upgrade overall confidence (e.g. from calculator vs HCL).
func ConfidenceLess(a, b Confidence) bool {
	return confidenceRank(a) < confidenceRank(b)
}

// BaseHandler provides common functionality for resource handlers.
// Handlers can embed this struct to get default implementations of common methods.
type BaseHandler struct {
	// resourceType is the resource type this handler supports.
	resourceType string

	// usageKeys are the pricing keys used by this resource.
	usageKeys []string

	// usageCostKeys are the usage cost keys supported by this resource.
	usageCostKeys []string
}

// NewBaseHandler creates a new base handler with the given resource type and usage keys.
func NewBaseHandler(resourceType string, usageKeys []string) *BaseHandler {
	return &BaseHandler{
		resourceType:  resourceType,
		usageKeys:     usageKeys,
		usageCostKeys: []string{}, // Default: no usage cost keys
	}
}

// NewBaseHandlerWithUsageCostKeys creates a new base handler with usage cost keys.
func NewBaseHandlerWithUsageCostKeys(resourceType string, usageKeys []string, usageCostKeys []string) *BaseHandler {
	return &BaseHandler{
		resourceType:  resourceType,
		usageKeys:     usageKeys,
		usageCostKeys: usageCostKeys,
	}
}

// ResourceType returns the resource type this handler supports.
func (h *BaseHandler) ResourceType() string {
	return h.resourceType
}

// UsageKeys returns the list of usage-based pricing keys.
func (h *BaseHandler) UsageKeys() []string {
	return h.usageKeys
}

// UsageCostKeys returns the list of usage cost keys supported by this resource.
func (h *BaseHandler) UsageCostKeys() []string {
	return h.usageCostKeys
}
