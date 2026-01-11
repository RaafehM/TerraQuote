# GCP Resource Handlers Implementation Plan

**Status:** Not Started  
**Priority:** High  
**Epic:** Resource Handler Expansion  
**Location:** `docs/context/plans/resource-handlers/gcp/plan-developer-tools.md`

## Overview

This plan covers implementation of GCP Developer Tools handlers for cost estimation. This is part of a larger implementation plan split by resource category.

## Context

GCP resources are managed through the Google Cloud Resource Manager API. GCP pricing is typically structured around:
- Machine type-based pricing for compute
- Per-second billing (with minimum 1-minute charges)
- Sustained use discounts (automatic discounts for long-running instances)
- Committed use discounts (prepaid discounts)
- Pay-per-GB for storage
- Pay-per-operation for many services

Each handler must:
- Extract required attributes from Terraform plan JSON
- Look up pricing from the pricing engine (GCP Cloud Billing Catalog API - requires service account credentials)
- Calculate monthly costs (fixed + usage-based)
- Return estimates with appropriate confidence levels
- Support usage-based cost modeling where applicable

## Dependencies

- **Requires:** Core estimation framework (US-1.1), Pricing data sync (US-5.1), Usage-based cost modeling (US-1.4)
- **Blocks:** None (can be developed incrementally)
- **Can parallel with:** AWS and Azure handler implementations

## Cost Calculation Approaches

### Fixed Cost Resources
- **Machine-based:** Compute Engine, GKE nodes - Calculate: (machine_type_price × hours_per_month)
- **Storage-based:** Cloud Storage, Persistent Disks - Calculate: (storage_gb × price_per_gb_month)
- **Instance-based:** Cloud SQL, Bigtable - Calculate: (instance_price × hours_per_month)

### Usage-Based Resources
- **Request-based:** Cloud Functions, Cloud Run, API Gateway - Requires usage profile with request counts
- **Data transfer:** Cloud CDN, Load Balancers - Requires usage profile with data transfer GB
- **Query-based:** BigQuery, Firestore - Requires usage profile with query/operation counts

### Hybrid Resources
- **Databases:** Instance cost + storage cost + backup cost
- **Container Services:** Base service cost + compute costs from underlying VMs


## Implementation Phase

### Phase 10: Developer Tools (Lower Priority)

#### Task 10.1: Cloud Build Trigger Handler
- [ ] Create `internal/handlers/gcp/cloud_build.go`
- [ ] Extract project and location
- [ ] **Cost Calculation:**
  - Extract `project` and `location`
  - Lookup Cloud Build pricing: service="Cloud Build", SKU="Build Minute", location=location
  - Calculate: build_minutes × price_per_minute
  - First 120 build-minutes/day are free
- [ ] **Usage Keys:** `project`, `location`
- [ ] **Usage Cost Keys:** `build_minutes`
- [ ] **Write Tests:** Unit tests for Cloud Build Trigger
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Cloud Build pricing

#### Task 10.2: Cloud Build Worker Pool Handler
- [ ] Create `internal/handlers/gcp/cloud_build_worker.go` or extend cloud_build.go
- [ ] Extract location and worker configuration
- [ ] **Cost Calculation:**
  - Extract `location`
  - Extract `worker_config.machine_type` and worker count
  - Lookup Cloud Build pricing: service="Cloud Build", SKU="Worker Hour", location=location
  - Calculate: worker_hours × price_per_worker_hour
- [ ] **Usage Keys:** `location`
- [ ] **Usage Cost Keys:** `worker_hours`
- [ ] **Write Tests:** Unit tests for Cloud Build Worker Pool
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Cloud Build Worker Pool pricing

**Phase 10 Implementation Notes:**
- Cloud Build is per-build-minute pricing with free tier
- Worker pools have per-worker-hour pricing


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

- `internal/handlers/gcp/cloud_build.go` and `*_test.go`
- `internal/handlers/gcp/cloud_build_worker.go` and `*_test.go`

### Modified Files

- `cmd/terraquote/estimate.go` - Register new handlers
- `cmd/terraquote/check.go` - Register new handlers
- `cmd/terraquote-action/main.go` - Register new handlers

## Related

- Other GCP Resource Handler Plans: See `docs/context/plans/resource-handlers/gcp/` for other categories
- [Free Resources Handler Plan](../common/plan-free-resources-handlers.md)
- Handler Development Guide: `docs/guides/development/handlers.md`
- Coding Style Guide: `docs/guides/coding-style.md`

---

**Last Updated:** 2025-01-11  
**Status:** Not Started
