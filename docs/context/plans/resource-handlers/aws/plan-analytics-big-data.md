# AWS Resource Handlers Implementation Plan

**Status:** Not Started  
**Priority:** High  
**Epic:** Resource Handler Expansion  
**Location:** `docs/context/plans/resource-handlers/aws/plan-analytics-big-data.md`

## Overview

This plan covers implementation of AWS Analytics & Big Data handlers for cost estimation. This is part of a larger implementation plan split by resource category.

## Context

AWS has the largest number of resources to support. Resources are categorized by their primary function to enable parallel development and logical grouping. Each handler must:

- Extract required attributes from Terraform plan JSON
- Look up pricing from the pricing engine
- Calculate monthly costs (fixed + usage-based)
- Return estimates with appropriate confidence levels
- Support usage-based cost modeling where applicable

## Dependencies

- **Requires:** Core estimation framework (US-1.1), Pricing data sync (US-5.1), Usage-based cost modeling (US-1.4)
- **Blocks:** None (can be developed incrementally)
- **Can parallel with:** Azure and GCP handler implementations

## Cost Calculation Approaches

### Fixed Cost Resources

- **Instance-based:** EC2, RDS, ElastiCache - Calculate: (instance_price × hours_per_month)
- **Storage-based:** EBS, S3, EFS - Calculate: (storage_gb × price_per_gb_month)
- **Service-based:** EKS cluster, NAT Gateway - Calculate: (service_hourly_rate × hours_per_month)

### Usage-Based Resources

- **Request-based:** Lambda, API Gateway, SQS - Requires usage profile with request counts
- **Data transfer:** CloudFront, NAT Gateway - Requires usage profile with data transfer GB
- **Storage operations:** S3, EFS - Requires usage profile with operation counts

### Hybrid Resources

- **Load Balancers:** Fixed hourly cost + LCU/data transfer usage costs
- **Databases:** Instance cost + storage cost + backup cost (if applicable)


## Implementation Phase

### Phase 6: Analytics & Big Data (Medium Priority)

#### Task 6.1: EMR Cluster Handler

- [ ] Create `internal/handlers/aws/emr.go`
- [ ] Extract instance types and counts for master/core/task nodes
- [ ] **Cost Calculation:**
  - Extract `master_instance_type`, `core_instance_type`, `task_instance_type`
  - Extract `core_instance_count`, `task_instance_count`
  - Calculate: (master_price + core_price × core_count + task_price × task_count) × hours_per_month
  - Note: EMR adds ~$0.10/hour per instance
- [ ] **Usage Keys:** `master_instance_type`, `core_instance_type`, `region`
- [ ] **Write Tests:** Unit tests for EMR
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document EMR pricing model

#### Task 6.2: Glue Job Handler

- [ ] Create `internal/handlers/aws/glue.go`
- [ ] Extract DPU allocation and region
- [ ] **Cost Calculation:**
  - Extract `allocated_capacity` or `max_capacity` (DPUs)
  - Lookup Glue pricing: service="glue", SKU="dpu-hour"
  - Calculate: dpu_count × dpu_hourly_price × job_runtime_hours
  - Note: Actual cost depends on job execution time (usage-based)
- [ ] **Usage Keys:** `region`
- [ ] **Usage Cost Keys:** `dpu_hours`
- [ ] **Write Tests:** Unit tests for Glue
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Glue pricing

#### Task 6.3: Glue Crawler Handler

- [ ] Create `internal/handlers/aws/glue_crawler.go` or extend glue.go
- [ ] Extract DPU allocation
- [ ] **Cost Calculation:** Similar to Glue job
- [ ] **Write Tests:** Unit tests for Glue crawler
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Glue crawler pricing

#### Task 6.4: Athena Database Handler

- [ ] Create `internal/handlers/aws/athena.go`
- [ ] Extract region
- [ ] **Cost Calculation:**
  - Lookup Athena pricing: service="athena", SKU="query"
  - Calculate: data_scanned_tb × price_per_tb
  - First 10 TB scanned/month are free
- [ ] **Usage Keys:** `region`
- [ ] **Usage Cost Keys:** `data_scanned_tb`
- [ ] **Write Tests:** Unit tests for Athena
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Athena pricing

#### Task 6.5: Athena Workgroup Handler

- [ ] Create `internal/handlers/aws/athena_workgroup.go` or extend athena.go
- [ ] **Cost Calculation:** Similar to Athena database
- [ ] **Write Tests:** Unit tests for Athena workgroup
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Athena workgroup pricing

#### Task 6.6: QuickSight Account Subscription Handler

- [ ] Create `internal/handlers/aws/quicksight.go`
- [ ] Extract subscription type (per-user vs per-session)
- [ ] **Cost Calculation:**
  - Extract `edition` (Standard, Enterprise, Enterprise + Q)
  - Per-user: $5-18/month per user
  - Per-session: $0.30-0.38 per session
  - Calculate based on subscription type
- [ ] **Usage Keys:** `region`, `edition`
- [ ] **Usage Cost Keys:** `users` or `sessions`
- [ ] **Write Tests:** Unit tests for QuickSight
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document QuickSight pricing

#### Task 6.7: Kinesis Analytics V2 Handler

- [ ] Create `internal/handlers/aws/kinesis_analytics_v2.go` or extend kinesis_analytics.go
- [ ] Extract KPU count
- [ ] **Cost Calculation:** Similar to Kinesis Analytics
- [ ] **Write Tests:** Unit tests for Kinesis Analytics V2
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Kinesis Analytics V2 pricing

**Phase 6 Implementation Notes:**

- EMR has complex pricing (master + core + task nodes + EMR surcharge)
- Glue and Athena are primarily usage-based
- QuickSight has per-user vs per-session pricing models
- Most analytics services have free tiers


## Success Criteria

- [ ] All tasks in this phase completed with handlers implemented
- [ ] All unit tests passing (minimum 80% coverage)
- [ ] All handlers registered in `cmd/terraquote/estimate.go` and `cmd/terraquote/check.go`
- [ ] All exported functions/types have godoc comments
- [ ] Documentation updated (code, plans, guides)
- [ ] Cost calculation approaches documented for each resource type
- [ ] Usage cost keys properly defined for usage-based resources
## Files to Create/Modify

### New Handler Files

- `internal/handlers/aws/athena.go` and `*_test.go`
- `internal/handlers/aws/athena_workgroup.go` and `*_test.go`
- `internal/handlers/aws/emr.go` and `*_test.go`
- `internal/handlers/aws/glue.go` and `*_test.go`
- `internal/handlers/aws/glue_crawler.go` and `*_test.go`
- `internal/handlers/aws/kinesis_analytics_v2.go` and `*_test.go`
- `internal/handlers/aws/quicksight.go` and `*_test.go`

### Modified Files

- `cmd/terraquote/estimate.go` - Register new handlers
- `cmd/terraquote/check.go` - Register new handlers
- `cmd/terraquote-action/main.go` - Register new handlers

## Related

- Other AWS Resource Handler Plans: See `docs/context/plans/resource-handlers/aws/` for other categories
- [Free Resources Handler Plan](../common/plan-free-resources-handlers.md)
- Handler Development Guide: `docs/guides/development/handlers.md`
- Coding Style Guide: `docs/guides/coding-style.md`

---

**Last Updated:** 2025-01-11  
**Status:** Not Started
