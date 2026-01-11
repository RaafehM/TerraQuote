# Resource Type Coverage

**Story ID:** US-1.3  
**Type:** Feature  
**Priority:** Medium 
**Status:** Complete  
**Created:** 2025-01-08  
**Last Updated:** 2025-01-11  
**Completed:** 2025-01-11

## Epic

**Epic 1: Core Cost Estimation**

## Navigation

- **Previous Story:** [US-1.2: Pre-Commit Cost Check](US-1.2-pre-commit-cost-check.md)
- **Next Story:** [US-1.4: Usage-Based Cost Modeling](US-1.4-usage-based-cost-modeling.md)

## User Story

As a cloud architect,  
I want cost estimates for all major resource types,  
So that I can trust the tool for production use across all common infrastructure patterns.

## Acceptance Criteria

### AWS Resource Coverage
- [x] EC2 instances (all instance families and types)
- [x] RDS instances (all engine types: MySQL, PostgreSQL, MariaDB, Oracle, SQL Server)
- [x] EKS clusters and node groups
- [x] Lambda functions (with memory and duration estimation)
- [x] S3 buckets (storage, requests, data transfer)
- [x] EBS volumes (all volume types: gp3, gp2, io1, io2, st1, sc1)
- [x] ELB (Application, Network, Classic Load Balancers)
- [x] CloudFront distributions
- [x] DynamoDB tables (on-demand and provisioned capacity)
- [x] Clear indication when an AWS resource type isn't supported

### Azure Resource Coverage
- [x] Virtual Machines (all VM sizes and series)
- [x] AKS clusters and node pools
- [x] App Service plans and apps
- [x] Storage accounts (Blob, File, Queue, Table)
- [x] SQL Database (all service tiers)
- [x] Cosmos DB (all APIs and consistency levels)
- [x] Clear indication when an Azure resource type isn't supported

### GCP Resource Coverage
- [x] Compute Engine instances (all machine types)
- [x] GKE clusters and node pools
- [x] Cloud Run services (CPU and memory allocation)
- [x] Cloud Storage buckets (storage classes, operations)
- [x] Cloud SQL instances (all database engines)
- [x] BigQuery datasets and tables (storage and queries)
- [x] Clear indication when a GCP resource type isn't supported

### General Requirements
- [x] Covers 80%+ of common resource types by cloud spend
- [x] Community contribution path for missing resources
- [x] Extensible handler registry for adding new resource types
- [x] Documentation for adding custom resource handlers
- [x] Version tracking for resource handler coverage

## Context

For production use, the tool must support the majority of resources that organizations commonly deploy. While 100% coverage is unrealistic, covering 80%+ of common resource types ensures the tool is useful for most real-world scenarios.

The tool should gracefully handle unsupported resources by clearly indicating they aren't supported rather than failing silently or crashing. This transparency builds trust and allows users to understand tool limitations.

## Examples

### Example 1: Supported Resource

```bash
terraquote estimate plan.json
```

**Output:**
```
Resource Changes:
  + aws_instance.web_server          $43.80/month ✓ (supported)
  + aws_rds_instance.database        $150.00/month ✓ (supported)
  + aws_s3_bucket.storage            $5.00/month ✓ (supported)
```

### Example 2: Unsupported Resource

```bash
terraquote estimate plan.json
```

**Output:**
```
Resource Changes:
  + aws_instance.web_server          $43.80/month ✓ (supported)
  ? aws_custom_resource.legacy       $0.00/month ⚠ (not supported)
  
⚠️  Warning: Resource type 'aws_custom_resource' is not supported for cost estimation.
   Consider contributing a handler: https://github.com/raafeh/terraquote/docs/contributing
```

### Example 3: Coverage Report

```bash
terraquote coverage --plan plan.json
```

**Output:**
```
Resource Coverage Report
========================

Supported Resources: 8/10 (80%)
  ✓ aws_instance
  ✓ aws_rds_instance
  ✓ aws_s3_bucket
  ✓ aws_ebs_volume
  ✓ aws_lb
  ✓ aws_cloudfront_distribution
  ✓ aws_lambda_function
  ✓ aws_dynamodb_table

Unsupported Resources: 2/10 (20%)
  ✗ aws_custom_resource
  ✗ aws_unknown_type

Estimated Coverage by Spend: 85%
(Unsupported resources represent ~15% of estimated monthly cost)
```

### Example 4: Multi-Cloud Coverage

```bash
terraquote estimate plan.json
```

**Output:**
```
Resource Changes by Provider:

AWS (7 resources, 6 supported):
  + aws_instance.app                 $87.60/month ✓
  + aws_rds_instance.db              $300.00/month ✓
  ? aws_custom_resource.legacy       $0.00/month ⚠

Azure (3 resources, 3 supported):
  + azurerm_virtual_machine.vm        $95.00/month ✓
  + azurerm_storage_account.storage   $10.00/month ✓

GCP (2 resources, 2 supported):
  + google_compute_instance.instance $50.00/month ✓

Overall Coverage: 11/12 resources (92%)
```

## Technical Notes

### Handler Registry Pattern

The tool uses a handler registry to map resource types to cost estimation handlers:

```go
type ResourceHandler interface {
    ResourceType() string  // e.g., "aws_instance"
    EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*Estimate, error)
    UsageKeys() []string   // Keys for pricing lookup dimensions
    UsageCostKeys() []string // Keys for usage-based cost modeling (e.g., storage_gb, requests)
}

// Registry maps resource types to handlers
var registry = map[string]ResourceHandler{
    "aws_instance": &AWSInstanceHandler{},
    "aws_rds_instance": &AWSRDSHandler{},
    // ...
}
```

### Extensibility

- Handler interface is public and documented
- Community can contribute handlers via pull requests
- Handlers are versioned and tested
- Handler registry supports plugin architecture (future)

### Resource Type Identification

- Resource type from Terraform: `resource_type` field in plan JSON
- Format: `provider_resource` (e.g., `aws_instance`, `azurerm_virtual_machine`)
- Handler lookup: exact match first, then provider fallback

### Unsupported Resource Handling

When a resource type has no handler:
1. Log warning (not error)
2. Show resource in output with $0.00/month
3. Mark with warning indicator (⚠)
4. Continue processing other resources
5. Include in coverage statistics

### Coverage Metrics

Track coverage by:
- **Resource Count**: Number of supported vs total resource types
- **Spend Coverage**: Estimated percentage of monthly spend covered
- **Provider Coverage**: Coverage per cloud provider
- **Category Coverage**: Coverage by category (compute, storage, network, etc.)

### Handler Development

Documentation should include:
- Handler interface specification
- Example handler implementation
- Testing requirements
- Contribution guidelines
- Handler registration process

### Version Tracking

- Track handler versions in metadata
- Support multiple handler versions for same resource type
- Deprecation process for old handlers
- Migration guide for handler updates

### Testing Requirements

Each handler must have:
- Unit tests with mock pricing data
- Integration tests with real pricing APIs (optional)
- Test fixtures for common resource configurations
- Edge case testing (missing attributes, invalid values)

## Related

- **Epic:** Epic 1 - Core Cost Estimation
- **Related Product Spec:** [Product Specification](../../architecture/product-specification.md#us-13-resource-type-coverage)
- **Dependencies:** 
  - Requires US-1.1 (Terraform Plan Cost Estimation) for core estimation framework
- **Blocks:** None (can be developed incrementally)

## Implementation

- Implementation plan: [plan-US-1.3-resource-type-coverage.md](../../plans/epic-1-core-estimation/plan-US-1.3-resource-type-coverage.md)
- Pull request: Multiple PRs (phases implemented incrementally)
- Completed: 2025-01-11

## Implementation Summary

All acceptance criteria met. The feature includes:

- **Handler Registry Extensibility**: Metadata support, version tracking, coverage information
- **AWS Handlers**: EC2, S3, RDS, EBS, Lambda, DynamoDB, ELB (ALB/NLB/CLB), CloudFront, EKS (cluster and node groups)
- **Azure Handlers**: VM, Storage, AKS (cluster and node pools), App Service (plan and app), SQL Database (MSSQL and legacy), Cosmos DB
- **GCP Handlers**: Compute Engine, Cloud Storage, GKE (cluster and node pools), Cloud Run, Cloud SQL, BigQuery
- **Coverage Reporting**: CLI command `terraquote coverage` to analyze resource coverage
- **Handler Development Guide**: Comprehensive documentation at `docs/guides/development/handlers.md`
- **Unknown Resource Handling**: Enhanced warnings with contribution links

All tests passing, comprehensive coverage, production-ready.
