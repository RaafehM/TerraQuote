# AWS Resource Handlers Implementation Plan

**Status:** Not Started  
**Priority:** High  
**Epic:** Resource Handler Expansion  
**Location:** `docs/context/plans/resource-handlers/aws/plan-other-services.md`

## Overview

This plan covers implementation of AWS Other Services handlers for cost estimation. This is part of a larger implementation plan split by resource category.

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

### Phase 13: Other Services (Lower Priority)

#### Task 13.1: WorkSpaces Workspace Handler

- [ ] Create `internal/handlers/aws/workspaces.go`
- [ ] Extract bundle ID and region
- [ ] **Cost Calculation:**
  - Extract `bundle_id`
  - Lookup WorkSpaces pricing: service="workspaces", SKU=bundle_id
  - Calculate: workspace_price × user_hours
- [ ] **Usage Keys:** `bundle_id`, `region`
- [ ] **Usage Cost Keys:** `user_hours`
- [ ] **Write Tests:** Unit tests for WorkSpaces
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document WorkSpaces pricing

#### Task 13.2: AppStream Fleet Handler

- [ ] Create `internal/handlers/aws/appstream.go`
- [ ] Extract instance type and region
- [ ] **Cost Calculation:**
  - Extract `instance_type`
  - Lookup AppStream pricing: service="appstream", SKU=instance_type
  - Calculate: instance_price × instance_hours
- [ ] **Usage Keys:** `instance_type`, `region`
- [ ] **Usage Cost Keys:** `instance_hours`
- [ ] **Write Tests:** Unit tests for AppStream
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document AppStream pricing

#### Task 13.3: Backup Plan Handler

- [ ] Create `internal/handlers/aws/backup_plan.go` or extend backup.go
- [ ] Extract backup rules and region
- [ ] **Cost Calculation:**
  - Extract backup frequency and retention from `rule` blocks
  - Calculate: storage_gb × price_per_gb_month + (restore_requests × restore_price)
- [ ] **Usage Keys:** `region`
- [ ] **Usage Cost Keys:** `storage_gb`, `restore_requests`
- [ ] **Write Tests:** Unit tests for Backup plan
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Backup plan pricing

**Phase 13 Implementation Notes:**

- WorkSpaces and AppStream are per-user/instance-hour pricing
- Backup plan costs depend on storage and restore operations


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

- `internal/handlers/aws/appstream.go` and `*_test.go`
- `internal/handlers/aws/backup_plan.go` and `*_test.go`
- `internal/handlers/aws/workspaces.go` and `*_test.go`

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
