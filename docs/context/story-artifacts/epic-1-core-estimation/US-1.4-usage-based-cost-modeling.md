# Usage-Based Cost Modeling

**Story ID:** US-1.4  
**Type:** Feature  
**Priority:** Low
**Status:** Complete  
**Created:** 2025-01-08  
**Last Updated:** 2025-01-11  
**Completed:** 2025-01-11

## Epic

**Epic 1: Core Cost Estimation**

## Navigation

- **Previous Story:** [US-1.3: Resource Type Coverage](US-1.3-resource-type-coverage.md)
- **Next Story:** None (Last story in Epic 1)

## User Story

As a FinOps analyst,  
I want to model usage-based costs,  
So that estimates reflect real-world consumption patterns and not just provisioned capacity.

## Acceptance Criteria

- [x] Configurable usage assumptions (e.g., data transfer GB/month, API calls/month)
- [x] Preset usage profiles: low, medium, high
- [x] Custom usage files (YAML/JSON format) for specific scenarios
- [x] Shows breakdown of compute costs vs usage costs
- [x] Supports usage-based pricing for:
  - Data transfer (outbound, cross-region, internet)
  - API requests (S3, DynamoDB, Lambda invocations)
  - Storage operations (PUT, GET, DELETE requests)
  - Database queries (RDS I/O requests, backup storage)
  - Network egress (all providers)
- [x] Applies usage multipliers to base resource costs
- [x] Shows cost impact of different usage scenarios
- [x] Validates usage profile format and values

## Context

Many cloud resources have both fixed costs (provisioned capacity) and variable costs (usage). For example:
- S3: Storage cost (fixed) + Request costs (usage)
- Lambda: No fixed cost + Invocation and duration costs (usage)
- RDS: Instance cost (fixed) + I/O requests (usage)
- Data Transfer: Often the largest variable cost

This feature allows users to model different usage scenarios to understand cost variability and plan for different workload patterns.

## Examples

### Example 1: Using Preset Profile

```bash
terraquote estimate plan.json --usage-profile medium
```

**Output:**
```
Monthly Cost Estimate
=====================

Fixed Costs (Provisioned):
  + aws_instance.server              $87.60/month
  + aws_rds_instance.db             $300.00/month
  Subtotal:                          $387.60/month

Usage-Based Costs (Medium Profile):
  + aws_s3_bucket.storage
    - Storage (100 GB)               $2.30/month
    - PUT requests (10K)             $0.05/month
    - GET requests (100K)            $0.40/month
    Subtotal:                        $2.75/month
  
  + aws_lambda_function.api
    - Invocations (1M)               $0.20/month
    - Duration (100M GB-seconds)     $1.67/month
    Subtotal:                        $1.87/month

  + Data Transfer (outbound, 50 GB)  $4.50/month

Total Monthly Cost: $396.72
  Fixed: $387.60 (98%)
  Usage: $9.12 (2%)
```

### Example 2: Custom Usage File

**usage-profile.yaml:**
```yaml
profiles:
  production:
    s3:
      storage_gb: 500
      put_requests: 50000
      get_requests: 1000000
    lambda:
      invocations: 10000000
      duration_gb_seconds: 1000
    data_transfer_gb: 200
```

```bash
terraquote estimate plan.json --usage-file usage-profile.yaml --usage-profile production
```

**Output:**
```
Monthly Cost Estimate (Production Usage Profile)
================================================

Fixed Costs:                         $387.60/month

Usage-Based Costs:
  + aws_s3_bucket.storage            $15.25/month
  + aws_lambda_function.api          $18.67/month
  + Data Transfer                     $18.00/month

Total Monthly Cost: $439.52
  Fixed: $387.60 (88%)
  Usage: $51.92 (12%)
```

### Example 3: Comparing Usage Scenarios

```bash
terraquote estimate plan.json --compare-usage low,medium,high
```

**Output:**
```
Cost Comparison by Usage Profile
================================

Scenario          Fixed    Usage    Total    % Usage
----------------------------------------------------
Low Profile       $387.60  $2.50    $390.10  0.6%
Medium Profile    $387.60  $9.12    $396.72  2.3%
High Profile      $387.60  $45.80   $433.40  10.6%

Recommendation: Usage costs are minimal. Focus optimization on fixed costs.
```

### Example 4: Usage Breakdown by Resource

```bash
terraquote estimate plan.json --usage-profile medium --breakdown
```

**Output:**
```
Detailed Usage Cost Breakdown
============================

aws_s3_bucket.storage:
  Component              Usage        Unit Price    Cost
  -----------------------------------------------------
  Standard Storage       100 GB       $0.023/GB    $2.30
  PUT Requests           10,000       $0.005/1K    $0.05
  GET Requests           100,000      $0.0004/1K  $0.40
  Data Transfer Out      10 GB        $0.09/GB     $0.90
  -----------------------------------------------------
  Total:                                              $3.65/month

aws_lambda_function.api:
  Component              Usage        Unit Price    Cost
  -----------------------------------------------------
  Invocations            1,000,000    $0.20/1M     $0.20
  Duration               100 GB-sec    $0.0000167   $1.67
  -----------------------------------------------------
  Total:                                              $1.87/month
```

## Technical Notes

### Usage Profile Format

**YAML Format:**
```yaml
profiles:
  profile_name:
    resource_type:
      usage_key: value
      # e.g., storage_gb, requests, data_transfer_gb
```

**JSON Format:**
```json
{
  "profiles": {
    "profile_name": {
      "resource_type": {
        "usage_key": value
      }
    }
  }
}
```

### Preset Profiles

**Low Profile:**
- Minimal usage assumptions
- Suitable for development/test environments
- Low data transfer, few requests

**Medium Profile:**
- Moderate usage assumptions
- Suitable for staging environments
- Average data transfer, moderate requests

**High Profile:**
- High usage assumptions
- Suitable for production peak loads
- High data transfer, many requests

### Usage Keys by Resource Type

**S3:**
- `storage_gb`: Storage in GB
- `put_requests`: PUT requests (thousands)
- `get_requests`: GET requests (thousands)
- `data_transfer_gb`: Data transfer out (GB)

**Lambda:**
- `invocations`: Number of invocations (millions)
- `duration_gb_seconds`: Duration in GB-seconds

**DynamoDB:**
- `read_requests`: Read request units
- `write_requests`: Write request units
- `storage_gb`: Storage in GB

**RDS/Cloud SQL:**
- `io_requests`: I/O requests (thousands)
- `backup_storage_gb`: Backup storage (GB)

**Data Transfer:**
- `outbound_gb`: Outbound data transfer (GB)
- `cross_region_gb`: Cross-region transfer (GB)
- `internet_gb`: Internet egress (GB)

### Cost Calculation

```
Total Cost = Fixed Cost + (Usage × Unit Price)
```

For each usage component:
1. Look up unit price from pricing data
2. Multiply usage amount by unit price
3. Sum all usage components
4. Add to fixed costs

### Usage Multipliers

Some resources support usage multipliers:
- Apply multiplier to base cost
- Example: RDS I/O multiplier based on instance type
- Documented per resource handler

### Validation

- Validate usage profile format (YAML/JSON syntax)
- Validate usage values (non-negative, reasonable ranges)
- Warn on unusually high/low values
- Validate profile name exists

### Integration with Handlers

Handlers declare usage cost keys they support via the `UsageCostKeys()` method (separate from `UsageKeys()` which is for pricing lookup):
```go
func (h *S3Handler) UsageCostKeys() []string {
    return []string{"storage_gb", "put_requests", "get_requests", "data_transfer_gb"}
}
```

Estimation engine:
1. Checks handler for supported usage cost keys via `UsageCostKeys()`
2. Looks up usage values from profile
3. Calculates usage costs using usage calculator
4. Combines with fixed costs in result

### Performance

- Usage calculations are fast (simple arithmetic)
- Profile parsing is cached
- No network calls for usage calculations
- Target: < 1 second overhead for usage modeling

## Related

- **Epic:** Epic 1 - Core Cost Estimation
- **Related Product Spec:** [Product Specification](../../architecture/product-specification.md#us-14-usage-based-cost-modeling)
- **Dependencies:** 
  - Requires US-1.1 (Terraform Plan Cost Estimation) for core estimation
  - Requires US-1.3 (Resource Type Coverage) for handler support
- **Blocks:** None

## Implementation

- Implementation plan: [plan-US-1.4-usage-based-cost-modeling.md](../../plans/epic-1-core-estimation/plan-US-1.4-usage-based-cost-modeling.md)
- Pull request: [#7](https://github.com/RaafehM/TerraQuote/pull/7)
- Completed: 2025-01-11

## Implementation Summary

All acceptance criteria met. The feature includes:

- **Usage Profile Parser**: Supports YAML and JSON formats with validation
- **Preset Profiles**: Three profiles (low, medium, high) with reasonable defaults
- **Usage Cost Calculator**: Integrates with pricing lookup engine
- **Handler Integration**: S3, Lambda, DynamoDB, and RDS handlers support usage keys
- **Output Formatting**: All formatters show fixed vs usage cost breakdown
- **CLI Support**: `--usage-profile`, `--usage-file`, and `--compare-usage` flags
- **Scenario Comparison**: Compare costs across multiple usage profiles

All tests passing, comprehensive coverage, backward compatible.
