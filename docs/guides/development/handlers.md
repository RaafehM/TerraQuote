# Handler Development Guide

This guide explains how to create new resource handlers for terraquote. Handlers are responsible for estimating costs for specific Terraform resource types.

## Table of Contents

- [Handler Interface Overview](#handler-interface-overview)
- [Handler Implementation Pattern](#handler-implementation-pattern)
- [Example Handler Implementation](#example-handler-implementation)
- [Testing Requirements](#testing-requirements)
- [Registration](#registration)
- [Contribution Process](#contribution-process)

## Handler Interface Overview

All resource handlers must implement the `ResourceHandler` interface defined in `internal/handlers/interface.go`:

```go
type ResourceHandler interface {
    ResourceType() string
    EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*Estimate, error)
    UsageKeys() []string
    UsageCostKeys() []string
}
```

### ResourceType()

Returns the Terraform resource type this handler supports (e.g., `"aws_instance"`, `"azurerm_virtual_machine"`). This must match exactly the resource type as it appears in Terraform plans.

### EstimateCost()

Estimates the monthly cost for a resource change. This is the core method that:

1. Extracts relevant attributes from `resourceConfig`
2. Uses `lookupEngine` to query pricing data
3. Calculates the monthly cost
4. Returns an `Estimate` with cost, confidence level, and details

### UsageKeys()

Returns a list of pricing dimension keys used by this resource. These identify which attributes are relevant for pricing lookups (e.g., `["instance_type", "region"]` for EC2 instances).

### UsageCostKeys()

Returns a list of usage cost keys that this resource supports for usage-based cost modeling. These identify which usage-based cost components can be modeled (e.g., `["storage_gb", "put_requests", "get_requests"]` for S3 buckets). This is separate from `UsageKeys()` which are for pricing lookup dimensions.

**Note:** If a handler doesn't support usage-based cost modeling, it should return an empty slice. The default `BaseHandler` implementation returns an empty slice.

### Estimate Struct

The `Estimate` struct contains:

- **Cost**: Monthly cost in USD (float64)
- **Confidence**: One of `ConfidenceExact`, `ConfidenceEstimate`, or `ConfidenceUnknown`
- **Source**: Where pricing data came from (`SourceCache`, `SourceAPI`, `SourceUnknown`)
- **Details**: Additional information, warnings, or assumptions

## Handler Implementation Pattern

### Using BaseHandler

Most handlers should embed `BaseHandler` to get default implementations of `ResourceType()` and `UsageKeys()`:

```go
type MyHandler struct {
    *handlers.BaseHandler
}

func NewMyHandler() *MyHandler {
    return &MyHandler{
        BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
            "aws_my_resource",
            []string{"instance_type", "region"}, // UsageKeys for pricing lookup
            []string{"storage_gb", "requests"},  // UsageCostKeys for usage modeling
        ),
    }
}
```

**Note:** If your handler doesn't support usage-based cost modeling, use `NewBaseHandler()` instead:
```go
func NewMyHandler() *MyHandler {
    return &MyHandler{
        BaseHandler: handlers.NewBaseHandler(
            "aws_my_resource",
            []string{"instance_type", "region"},
        ),
    }
}
```

### Resource Attribute Extraction

Extract attributes from the `resourceConfig` map. Common patterns:

```go
// Extract string value
func (h *MyHandler) extractInstanceType(resourceConfig map[string]interface{}) string {
    if instanceType, ok := getStringValue(resourceConfig, "instance_type"); ok {
        return instanceType
    }
    return ""
}

// Extract nested value
func (h *MyHandler) extractRegion(resourceConfig map[string]interface{}) string {
    // Try direct attribute
    if region, ok := getStringValue(resourceConfig, "region"); ok {
        return normalizeRegion(region)
    }
    
    // Try provider config
    if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
        if region, ok := getStringValue(provider, "region"); ok {
            return normalizeRegion(region)
        }
    }
    
    return ""
}

// Extract from nested block
func (h *MyHandler) extractFromBlock(resourceConfig map[string]interface{}) string {
    if block, ok := resourceConfig["some_block"].(map[string]interface{}); ok {
        if value, ok := getStringValue(block, "attribute"); ok {
            return value
        }
    }
    return ""
}
```

### Region/Location Extraction Helpers

Each provider has different attribute names for location:

- **AWS**: `region` or `availability_zone`
- **Azure**: `location`
- **GCP**: `region` or `zone`

Create helper functions to normalize these values:

```go
func normalizeRegion(region string) string {
    // Normalize AWS region format
    return strings.ToLower(region)
}
```

### Pricing Lookup

Use the `lookupEngine` to query pricing data:

```go
req := lookup.Request{
    Provider: pricing.ProviderAWS,
    Service:  "ec2",
    SKU:      instanceType,
    Region:   region,
}

result, err := lookupEngine.Lookup(ctx, req)
if err != nil {
    return &handlers.Estimate{
        Cost:       0,
        Confidence: handlers.ConfidenceUnknown,
        Source:     lookup.SourceUnknown,
        Details:    fmt.Sprintf("pricing lookup error: %v", err),
    }, nil
}

if !result.Found {
    return &handlers.Estimate{
        Cost:       0,
        Confidence: handlers.ConfidenceUnknown,
        Source:     lookup.SourceUnknown,
        Details:    "pricing not found",
    }, nil
}
```

### Cost Calculation

Calculate monthly cost from pricing data:

```go
func (h *MyHandler) calculateMonthlyCost(amount float64, unit string) float64 {
    switch unit {
    case "Hrs", "Hours":
        return amount * 24 * 30 // Convert hourly to monthly
    case "1/Month", "Monthly":
        return amount
    case "GB-Mo", "GB-Month":
        return amount // Already monthly
    default:
        // Unknown unit - return as-is (may need adjustment)
        return amount
    }
}
```

### Usage-Based Cost Modeling

If your resource supports usage-based cost modeling (e.g., S3 storage and requests, Lambda invocations), implement `UsageCostKeys()`:

```go
// For a resource with usage-based costs (e.g., S3)
func NewS3Handler() *S3Handler {
    return &S3Handler{
        BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
            "aws_s3_bucket",
            []string{"region"}, // UsageKeys for pricing lookup
            []string{"storage_gb", "put_requests", "get_requests", "data_transfer_gb"}, // UsageCostKeys
        ),
    }
}
```

**Usage Cost Keys:**
- Declare which usage components your resource supports (e.g., `storage_gb`, `put_requests`)
- These keys are used to look up usage values from usage profiles
- The usage calculator will calculate costs for each component
- If your resource doesn't support usage-based costs, return an empty slice (default)

**Common Usage Cost Keys:**
- S3: `storage_gb`, `put_requests`, `get_requests`, `data_transfer_gb`
- Lambda: `invocations`, `duration_gb_seconds`
- DynamoDB: `read_requests`, `write_requests`, `storage_gb`
- RDS: `io_requests`, `backup_storage_gb`

See [Usage-Based Cost Modeling](../../context/story-artifacts/epic-1-core-estimation/US-1.4-usage-based-cost-modeling.md) for more details.

### Error Handling

Always return a valid `Estimate`, even on errors. Use appropriate confidence levels:

- **ConfidenceExact**: Pricing found in cache or API
- **ConfidenceEstimate**: Approximate pricing or assumptions made
- **ConfidenceUnknown**: Pricing unavailable or required attributes missing

```go
if region == "" {
    return &handlers.Estimate{
        Cost:       0,
        Confidence: handlers.ConfidenceUnknown,
        Source:     lookup.SourceUnknown,
        Details:    "region is required but not found in resource configuration",
    }, nil
}
```

## Example Handler Implementation

Here's a complete example for a simple AWS resource:

```go
package aws

import (
    "context"
    "fmt"
    
    "github.com/raafeh/terraquote/internal/handlers"
    "github.com/raafeh/terraquote/internal/pricing"
    "github.com/raafeh/terraquote/internal/pricing/lookup"
)

// MyResourceHandler handles cost estimation for aws_my_resource.
type MyResourceHandler struct {
    *handlers.BaseHandler
}

// NewMyResourceHandler creates a new handler for aws_my_resource.
// If the resource supports usage-based cost modeling, use NewBaseHandlerWithUsageCostKeys.
func NewMyResourceHandler() *MyResourceHandler {
    return &MyResourceHandler{
        BaseHandler: handlers.NewBaseHandler(
            "aws_my_resource",
            []string{"instance_type", "region"}, // UsageKeys for pricing lookup
        ),
    }
}

// Example: Handler with usage cost keys (e.g., S3 bucket)
// func NewS3Handler() *S3Handler {
//     return &S3Handler{
//         BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
//             "aws_s3_bucket",
//             []string{"region"}, // UsageKeys for pricing lookup
//             []string{"storage_gb", "put_requests", "get_requests", "data_transfer_gb"}, // UsageCostKeys
//         ),
//     }
// }

// EstimateCost estimates the monthly cost for aws_my_resource.
func (h *MyResourceHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
    // Extract required attributes.
    instanceType := h.extractInstanceType(resourceConfig)
    if instanceType == "" {
        return &handlers.Estimate{
            Cost:       0,
            Confidence: handlers.ConfidenceUnknown,
            Source:     lookup.SourceUnknown,
            Details:    "instance_type is required but not found",
        }, nil
    }
    
    region := h.extractRegion(resourceConfig)
    if region == "" {
        region = "us-east-1" // Default region
    }
    
    // Look up pricing.
    req := lookup.Request{
        Provider: pricing.ProviderAWS,
        Service:  "ec2",
        SKU:      instanceType,
        Region:   region,
    }
    
    result, err := lookupEngine.Lookup(ctx, req)
    if err != nil {
        return &handlers.Estimate{
            Cost:       0,
            Confidence: handlers.ConfidenceUnknown,
            Source:     lookup.SourceUnknown,
            Details:    fmt.Sprintf("pricing lookup error: %v", err),
        }, nil
    }
    
    if !result.Found {
        return &handlers.Estimate{
            Cost:       0,
            Confidence: handlers.ConfidenceUnknown,
            Source:     lookup.SourceUnknown,
            Details:    fmt.Sprintf("pricing not found for instance_type=%s, region=%s", instanceType, region),
        }, nil
    }
    
    // Calculate monthly cost.
    monthlyCost := h.calculateMonthlyCost(result.Amount, result.Unit)
    
    return &handlers.Estimate{
        Cost:       monthlyCost,
        Confidence: handlers.ConfidenceExact,
        Source:     result.Source,
        Details:    fmt.Sprintf("Instance type: %s, Region: %s", instanceType, region),
    }, nil
}

// extractInstanceType extracts the instance type from resource configuration.
func (h *MyResourceHandler) extractInstanceType(resourceConfig map[string]interface{}) string {
    if instanceType, ok := getStringValue(resourceConfig, "instance_type"); ok {
        return instanceType
    }
    return ""
}

// extractRegion extracts the AWS region from resource configuration.
func (h *MyResourceHandler) extractRegion(resourceConfig map[string]interface{}) string {
    if region, ok := getStringValue(resourceConfig, "region"); ok && region != "" {
        return normalizeRegion(region)
    }
    
    if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
        if region, ok := getStringValue(provider, "region"); ok && region != "" {
            return normalizeRegion(region)
        }
    }
    
    return ""
}

// calculateMonthlyCost converts pricing amount to monthly cost.
func (h *MyResourceHandler) calculateMonthlyCost(amount float64, unit string) float64 {
    switch unit {
    case "Hrs", "Hours":
        return amount * 24 * 30 // Convert hourly to monthly
    case "1/Month", "Monthly":
        return amount
    default:
        return amount
    }
}
```

## Testing Requirements

### Test Structure

Use table-driven tests following the project's testing patterns:

```go
func TestMyResourceHandler_EstimateCost(t *testing.T) {
    ctx := context.Background()
    
    // Create test database and lookup engine.
    db, err := cache.NewDB(cache.Config{})
    if err != nil {
        t.Fatalf("failed to create test database: %v", err)
    }
    defer db.Close()
    
    // Insert test pricing data.
    testPrice := pricing.Price{
        Provider: "aws",
        Service:  "ec2",
        SKU:      "t3.micro",
        Region:   "us-east-1",
        Amount:   0.0104,
        Unit:     "Hrs",
    }
    if err := db.InsertPricingEntry(testPrice); err != nil {
        t.Fatalf("failed to insert test price: %v", err)
    }
    
    lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
    if err != nil {
        t.Fatalf("failed to create lookup engine: %v", err)
    }
    
    handler := NewMyResourceHandler()
    
    tests := []struct {
        name           string
        resourceConfig map[string]interface{}
        wantCost       float64
        wantConfidence handlers.Confidence
    }{
        {
            name: "valid configuration",
            resourceConfig: map[string]interface{}{
                "instance_type": "t3.micro",
                "region":        "us-east-1",
            },
            wantCost:       0.0104 * 24 * 30, // Convert hourly to monthly
            wantConfidence: handlers.ConfidenceExact,
        },
        {
            name: "missing instance_type",
            resourceConfig: map[string]interface{}{
                "region": "us-east-1",
            },
            wantCost:       0,
            wantConfidence: handlers.ConfidenceUnknown,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            estimate, err := handler.EstimateCost(ctx, tt.resourceConfig, lookupEngine)
            if err != nil {
                t.Fatalf("EstimateCost() error = %v", err)
            }
            
            if estimate.Cost != tt.wantCost {
                t.Errorf("EstimateCost() Cost = %v, want %v", estimate.Cost, tt.wantCost)
            }
            
            if estimate.Confidence != tt.wantConfidence {
                t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
            }
        })
    }
}
```

### Test Coverage Requirements

- **Minimum 80% coverage** for handler code
- Test both happy path and error cases
- Test missing attributes
- Test pricing lookup failures
- Test unit conversion logic
- Test attribute extraction helpers

### Mock Pricing Data

Set up test pricing data in the database before running tests:

```go
testPrice := pricing.Price{
    Provider: "aws",
    Service:  "ec2",
    SKU:      "t3.micro",
    Region:   "us-east-1",
    Amount:   0.0104,
    Unit:     "Hrs",
}
db.InsertPricingEntry(testPrice)
```

## Registration

### Register in estimate.go

Add your handler to the handler list in `cmd/terraquote/estimate.go`:

```go
allHandlers := []handlers.ResourceHandler{
    // ... existing handlers ...
    aws.NewMyResourceHandler(),
}
```

### Register in check.go

Also register in `cmd/terraquote/check.go` for HCL file parsing:

```go
allHandlers := []handlers.ResourceHandler{
    // ... existing handlers ...
    aws.NewMyResourceHandler(),
}
```

### Handler Metadata (Optional)

You can register handlers with metadata for documentation:

```go
metadata := handlers.HandlerMetadata{
    Version:     "1.0.0",
    Description: "Handles cost estimation for aws_my_resource",
    CoverageInfo: handlers.CoverageInfo{
        SupportedAttributes: []string{"instance_type", "region"},
        Notes:              "Supports all instance types",
    },
}
registry.RegisterWithMetadata(handler, metadata)
```

## Contribution Process

### Before You Start

1. Check `docs/context/plans/` for related work
2. Review existing handlers for similar resources
3. Check if the resource type is already supported

### Implementation Checklist

- [ ] Create handler file in appropriate provider directory (`internal/handlers/aws/`, `internal/handlers/azure/`, `internal/handlers/gcp/`)
- [ ] Implement `ResourceHandler` interface
- [ ] Use `BaseHandler` or `NewBaseHandlerWithUsageCostKeys` for common functionality
- [ ] If resource supports usage-based costs, implement `UsageCostKeys()` method
- [ ] Extract required attributes from resource configuration
- [ ] Implement pricing lookup using `lookupEngine`
- [ ] Calculate monthly cost with proper unit conversion
- [ ] Handle errors gracefully (return valid `Estimate`)
- [ ] Write comprehensive tests (80%+ coverage)
- [ ] Test `UsageCostKeys()` if applicable
- [ ] Register handler in `estimate.go` and `check.go`
- [ ] Add godoc comments for all exported functions/types
- [ ] Run `make check-docs` to verify documentation
- [ ] Run `go test ./...` to ensure all tests pass

### Code Review Checklist

- [ ] Code follows project style guide (`docs/guides/coding-style.md`)
- [ ] All exported functions/types have godoc comments
- [ ] Tests cover happy path and error cases
- [ ] Test coverage is 80% or higher
- [ ] Handler handles missing attributes gracefully
- [ ] Pricing lookup errors are handled properly
- [ ] Unit conversion is correct (hourly to monthly, etc.)
- [ ] `UsageCostKeys()` implemented if resource supports usage-based costs
- [ ] Handler is registered in both `estimate.go` and `check.go`

### Documentation Requirements

**MANDATORY:** All exported functions, types, methods, and struct fields must have godoc comments.

Example:

```go
// MyResourceHandler handles cost estimation for aws_my_resource.
// It extracts instance type and region from the resource configuration
// and looks up pricing data to calculate monthly costs.
type MyResourceHandler struct {
    *handlers.BaseHandler
}

// NewMyResourceHandler creates a new handler for aws_my_resource.
func NewMyResourceHandler() *MyResourceHandler {
    // ...
}

// EstimateCost estimates the monthly cost for aws_my_resource.
// It extracts instance_type and region from resourceConfig and uses
// lookupEngine to query pricing data.
func (h *MyResourceHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
    // ...
}
```

### Submitting Your Contribution

1. Create a feature branch: `git checkout -b feature/add-aws-my-resource-handler`
2. Implement the handler and tests
3. Run all checks: `make lint`, `make check-docs`, `go test ./...`
4. Commit with descriptive message
5. Push and create a pull request
6. Link to related plan file in PR description if applicable

## Additional Resources

- [Coding Style Guide](../coding-style.md)
- [Unit Testing Guide](../../reference/unit-testing.md)
- [Documentation Template](documentation-template.md)
- [Existing Handler Examples](../../../internal/handlers/)

## Getting Help

If you need help creating a handler:

1. Review existing handlers in `internal/handlers/aws/`, `internal/handlers/azure/`, `internal/handlers/gcp/`
2. Check the [Architecture Documentation](../../architecture/)
3. Ask questions in pull requests or issues
4. Refer to cloud provider pricing documentation for pricing dimensions
