# AWS Resource Handlers Implementation Plan

**Status:** Not Started  
**Priority:** High  
**Epic:** Resource Handler Expansion  
**Location:** `docs/context/plans/resource-handlers/aws/plan-storage.md`

## Overview

This plan covers implementation of AWS Storage Resources handlers for cost estimation. This is part of a larger implementation plan split by resource category.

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

### Phase 2: Storage Resources (High Priority)

#### Task 2.1: EBS Snapshot Handler

- [ ] Create `internal/handlers/aws/ebs_snapshot.go`
- [ ] Extract snapshot size and region
- [ ] **Cost Calculation:**
  - Extract `volume_size` from source volume or snapshot
  - Lookup EBS snapshot pricing: service="ebs", SKU="snapshot-storage"
  - Calculate: snapshot_size_gb × price_per_gb_month
- [ ] **Usage Keys:** `region`
- [ ] **Usage Cost Keys:** `storage_gb`
- [ ] **Write Tests:** Unit tests for snapshot cost calculation
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document snapshot pricing

#### Task 2.2: EFS File System Handler

- [ ] Create `internal/handlers/aws/efs.go`
- [ ] Extract performance mode, throughput mode, and region
- [ ] **Cost Calculation:**
  - Extract `performance_mode` (generalPurpose vs maxIO)
  - Extract `throughput_mode` (bursting vs provisioned)
  - Extract `provisioned_throughput_in_mibps` if provisioned mode
  - Lookup EFS pricing: service="efs", SKU based on performance/throughput mode
  - Calculate: (storage_gb × storage_price) + (throughput_mibps × throughput_price) × hours_per_month
- [ ] **Usage Keys:** `performance_mode`, `throughput_mode`, `region`
- [ ] **Usage Cost Keys:** `storage_gb`, `throughput_mibps`
- [ ] **Write Tests:** Unit tests for EFS cost calculation
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document EFS pricing model

#### Task 2.3: FSx Lustre Handler

- [ ] Create `internal/handlers/aws/fsx_lustre.go`
- [ ] Extract deployment type, storage capacity, and region
- [ ] **Cost Calculation:**
  - Extract `deployment_type` (SCRATCH_1, SCRATCH_2, PERSISTENT_1, PERSISTENT_2)
  - Extract `storage_capacity`
  - Extract `per_unit_storage_throughput` for PERSISTENT types
  - Lookup FSx pricing: service="fsx", SKU based on deployment type
  - Calculate: (storage_capacity × storage_price) + (throughput × throughput_price) × hours_per_month
- [ ] **Usage Keys:** `deployment_type`, `storage_capacity`, `region`
- [ ] **Usage Cost Keys:** `storage_gb`, `throughput_mbps`
- [ ] **Write Tests:** Unit tests for FSx Lustre
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document FSx Lustre pricing model

#### Task 2.4: FSx Windows File System Handler

- [ ] Create `internal/handlers/aws/fsx_windows.go`
- [ ] Extract deployment type, storage capacity, and throughput
- [ ] **Cost Calculation:** Similar to FSx Lustre but different pricing
- [ ] **Write Tests:** Unit tests for FSx Windows
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document FSx Windows pricing

#### Task 2.5: FSx ONTAP Handler

- [ ] Create `internal/handlers/aws/fsx_ontap.go`
- [ ] Extract storage capacity and throughput
- [ ] **Cost Calculation:** Similar to other FSx types
- [ ] **Write Tests:** Unit tests for FSx ONTAP
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document FSx ONTAP pricing

#### Task 2.6: FSx OpenZFS Handler

- [ ] Create `internal/handlers/aws/fsx_openzfs.go`
- [ ] Extract storage capacity and throughput
- [ ] **Cost Calculation:** Similar to other FSx types
- [ ] **Write Tests:** Unit tests for FSx OpenZFS
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document FSx OpenZFS pricing

#### Task 2.7: Glacier Vault Handler

- [ ] Create `internal/handlers/aws/glacier.go`
- [ ] Extract region
- [ ] **Cost Calculation:**
  - Lookup Glacier pricing: service="glacier", SKU="storage"
  - Calculate: storage_gb × price_per_gb_month
  - Note: Retrieval costs are usage-based
- [ ] **Usage Keys:** `region`
- [ ] **Usage Cost Keys:** `storage_gb`, `retrieval_requests`
- [ ] **Write Tests:** Unit tests for Glacier
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Glacier pricing model

#### Task 2.8: Backup Vault Handler

- [ ] Create `internal/handlers/aws/backup.go`
- [ ] Extract region
- [ ] **Cost Calculation:**
  - Lookup Backup pricing: service="backup", SKU="storage"
  - Calculate: storage_gb × price_per_gb_month
  - Note: Restore costs are usage-based
- [ ] **Usage Keys:** `region`
- [ ] **Usage Cost Keys:** `storage_gb`, `restore_requests`
- [ ] **Write Tests:** Unit tests for Backup
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Backup pricing model

**Phase 2 Implementation Notes:**

- All storage resources need storage_gb usage cost key
- FSx resources have complex pricing (storage + throughput)
- Glacier and Backup have retrieval/restore costs that are usage-based
- EFS has different pricing for generalPurpose vs maxIO performance modes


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

- `internal/handlers/aws/backup.go` and `*_test.go`
- `internal/handlers/aws/ebs_snapshot.go` and `*_test.go`
- `internal/handlers/aws/efs.go` and `*_test.go`
- `internal/handlers/aws/fsx_lustre.go` and `*_test.go`
- `internal/handlers/aws/fsx_ontap.go` and `*_test.go`
- `internal/handlers/aws/fsx_openzfs.go` and `*_test.go`
- `internal/handlers/aws/fsx_windows.go` and `*_test.go`
- `internal/handlers/aws/glacier.go` and `*_test.go`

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
