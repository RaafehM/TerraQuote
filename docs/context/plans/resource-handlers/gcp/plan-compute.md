# GCP Resource Handlers Implementation Plan

**Status:** Not Started  
**Priority:** High  
**Epic:** Resource Handler Expansion  
**Location:** `docs/context/plans/resource-handlers/gcp/plan-compute.md`

## Overview

This plan covers implementation of GCP Compute Resources handlers for cost estimation. This is part of a larger implementation plan split by resource category.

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

### Phase 1: Compute Resources (High Priority)

#### Task 1.1: Compute Instance Template Handler
- [ ] Create `internal/handlers/gcp/compute_template.go` or extend compute.go
- [ ] Extract machine type and zone
- [ ] **Cost Calculation:**
  - Extract `machine_type` (e.g., "n1-standard-1", "e2-medium")
  - Extract `zone` or `region`
  - Note: Template itself is free, costs come from instances using template
  - Return $0 with note about instance costs
- [ ] **Usage Keys:** `machine_type`, `zone`
- [ ] **Write Tests:** Unit tests for instance template
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document that template is free

#### Task 1.2: Compute Instance Group Manager Handler
- [ ] Create `internal/handlers/gcp/instance_group.go`
- [ ] Extract machine type, instance count, and zone
- [ ] **Cost Calculation:**
  - Extract `version[].instance_template` to get machine type
  - Extract `target_size` or `autoscaling[].max_replicas`
  - Extract `zone` or `region`
  - Lookup GCP Compute pricing: service="Compute Engine", SKU=machine_type, region=region
  - Calculate: (machine_price × instance_count) × hours_per_month
- [ ] **Usage Keys:** `machine_type`, `zone`, `target_size`
- [ ] **Write Tests:** Unit tests for instance group manager
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document instance group pricing

#### Task 1.3: Compute Autoscaler Handler
- [ ] Create `internal/handlers/gcp/autoscaler.go`
- [ ] Extract target instance group reference
- [ ] **Cost Calculation:**
  - Autoscaler is free, costs come from scaled instances
  - Return $0 with note about instance costs
- [ ] **Usage Keys:** `target`, `zone`
- [ ] **Write Tests:** Unit tests for autoscaler
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document that autoscaler is free

#### Task 1.4: Compute Disk Handler
- [ ] Create `internal/handlers/gcp/compute_disk.go`
- [ ] Extract disk type, size, and zone
- [ ] **Cost Calculation:**
  - Extract `type` (pd-standard, pd-ssd, pd-balanced, pd-extreme)
  - Extract `size` (disk size in GB)
  - Extract `zone`
  - Lookup GCP Disk pricing: service="Compute Engine", SKU=disk_type, region=region
  - Calculate: (disk_size_gb × price_per_gb_month) + (iops × iops_price) for pd-extreme
- [ ] **Usage Keys:** `type`, `size`, `zone`
- [ ] **Usage Cost Keys:** `iops` (for pd-extreme)
- [ ] **Write Tests:** Unit tests for compute disk
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Compute Disk pricing model

#### Task 1.5: Compute Snapshot Handler
- [ ] Create `internal/handlers/gcp/compute_snapshot.go`
- [ ] Extract snapshot size and location
- [ ] **Cost Calculation:**
  - Extract `source_disk` to determine source disk size
  - Extract `location` or `storage_locations`
  - Lookup GCP Snapshot pricing: service="Compute Engine", SKU="Snapshot", region=region
  - Calculate: snapshot_size_gb × price_per_gb_month
- [ ] **Usage Keys:** `location`
- [ ] **Usage Cost Keys:** `storage_gb`
- [ ] **Write Tests:** Unit tests for compute snapshot
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Snapshot pricing

**Phase 1 Implementation Notes:**
- All compute resources should extract zone/region for pricing lookup
- GCP uses per-second billing with 1-minute minimum
- Sustained use discounts apply automatically (not handled in MVP)
- Committed use discounts require separate handling (future enhancement)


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

- `internal/handlers/gcp/autoscaler.go` and `*_test.go`
- `internal/handlers/gcp/compute_disk.go` and `*_test.go`
- `internal/handlers/gcp/compute_snapshot.go` and `*_test.go`
- `internal/handlers/gcp/compute_template.go` and `*_test.go`
- `internal/handlers/gcp/instance_group.go` and `*_test.go`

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
