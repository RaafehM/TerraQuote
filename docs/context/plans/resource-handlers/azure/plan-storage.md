# Azure Resource Handlers Implementation Plan

**Status:** Not Started  
**Priority:** High  
**Epic:** Resource Handler Expansion  
**Location:** `docs/context/plans/resource-handlers/azure/plan-storage.md`

## Overview

This plan covers implementation of AZURE Storage Resources handlers for cost estimation. This is part of a larger implementation plan split by resource category.

## Context

Azure resources are managed through the Azure Resource Manager (ARM) API. Azure pricing is typically structured around:
- Service tiers (Basic, Standard, Premium)
- vCore/DTU-based pricing for databases
- Consumption-based pricing for serverless services
- Pay-per-GB for storage
- Pay-per-operation for many services

Each handler must:
- Extract required attributes from Terraform plan JSON
- Look up pricing from the pricing engine (Azure Retail Prices API - public, no credentials needed)
- Calculate monthly costs (fixed + usage-based)
- Return estimates with appropriate confidence levels
- Support usage-based cost modeling where applicable

## Dependencies

- **Requires:** Core estimation framework (US-1.1), Pricing data sync (US-5.1), Usage-based cost modeling (US-1.4)
- **Blocks:** None (can be developed incrementally)
- **Can parallel with:** AWS and GCP handler implementations

## Cost Calculation Approaches

### Fixed Cost Resources
- **VM-based:** Virtual Machines, VM Scale Sets - Calculate: (vm_size_price × hours_per_month)
- **Storage-based:** Storage Accounts, Managed Disks - Calculate: (storage_gb × price_per_gb_month)
- **Service-tier-based:** App Service Plans, SQL Databases - Calculate: (tier_monthly_price)

### Usage-Based Resources
- **Request-based:** Functions, Logic Apps, Event Grid - Requires usage profile with request/execution counts
- **Data transfer:** CDN, Load Balancers - Requires usage profile with data transfer GB
- **Storage operations:** Storage Accounts - Requires usage profile with operation counts

### Hybrid Resources
- **Databases:** Instance cost (DTU/vCore) + storage cost + backup cost
- **Container Services:** Base service cost + compute costs from underlying VMs


## Implementation Phase

### Phase 2: Storage Resources (High Priority)

#### Task 2.1: Storage Container Handler (Blob Storage)
- [ ] Create `internal/handlers/azure/storage_container.go` or extend storage.go
- [ ] Extract storage account tier, replication type, and location
- [ ] **Cost Calculation:**
  - Extract storage account reference to get tier and replication
  - Lookup Azure Storage pricing: service="Storage", SKU based on tier (Standard/Premium) and replication (LRS/GRS/ZRS)
  - Calculate: storage_gb × price_per_gb_month
  - Note: Operations are usage-based
- [ ] **Usage Keys:** `storage_account_name`, `location`
- [ ] **Usage Cost Keys:** `storage_gb`, `operations`
- [ ] **Write Tests:** Unit tests for Storage Container
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Storage Container pricing

#### Task 2.2: Storage Table Handler
- [ ] Create `internal/handlers/azure/storage_table.go` or extend storage.go
- [ ] Extract storage account reference and location
- [ ] **Cost Calculation:**
  - Extract storage account tier
  - Lookup Azure Table Storage pricing: service="Storage", SKU="Table"
  - Calculate: (storage_gb × storage_price) + (operations × operation_price)
- [ ] **Usage Keys:** `storage_account_name`, `location`
- [ ] **Usage Cost Keys:** `storage_gb`, `operations`
- [ ] **Write Tests:** Unit tests for Storage Table
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Table Storage pricing

#### Task 2.3: Storage Queue Handler
- [ ] Create `internal/handlers/azure/storage_queue.go` or extend storage.go
- [ ] Extract storage account reference and location
- [ ] **Cost Calculation:**
  - Similar to Storage Table (storage + operations)
- [ ] **Usage Keys:** `storage_account_name`, `location`
- [ ] **Usage Cost Keys:** `storage_gb`, `operations`
- [ ] **Write Tests:** Unit tests for Storage Queue
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Queue Storage pricing

#### Task 2.4: Storage Share Handler (File Storage)
- [ ] Create `internal/handlers/azure/storage_share.go` or extend storage.go
- [ ] Extract storage account reference, share type, and location
- [ ] **Cost Calculation:**
  - Extract `quota` (share size)
  - Extract storage account tier
  - Lookup Azure File Storage pricing: service="Storage", SKU="Files"
  - Calculate: (storage_gb × storage_price) + (operations × operation_price)
- [ ] **Usage Keys:** `storage_account_name`, `location`
- [ ] **Usage Cost Keys:** `storage_gb`, `operations`
- [ ] **Write Tests:** Unit tests for Storage Share
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document File Storage pricing

#### Task 2.5: Managed Disk Handler
- [ ] Create `internal/handlers/azure/managed_disk.go`
- [ ] Extract disk type, size, and location
- [ ] **Cost Calculation:**
  - Extract `storage_account_type` (Premium_LRS, Standard_LRS, StandardSSD_LRS, UltraSSD_LRS)
  - Extract `disk_size_gb`
  - Extract `location`
  - Lookup Azure Disk pricing: service="Storage", SKU=disk_type, location=location
  - Calculate: (disk_size_gb × price_per_gb_month) + (iops × iops_price) for UltraSSD
- [ ] **Usage Keys:** `storage_account_type`, `disk_size_gb`, `location`
- [ ] **Usage Cost Keys:** `iops` (for UltraSSD)
- [ ] **Write Tests:** Unit tests for Managed Disk
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Managed Disk pricing model

#### Task 2.6: Snapshot Handler
- [ ] Create `internal/handlers/azure/snapshot.go`
- [ ] Extract snapshot size and location
- [ ] **Cost Calculation:**
  - Extract `source_uri` to determine source disk size
  - Extract `location`
  - Lookup Azure Snapshot pricing: service="Storage", SKU="Snapshot"
  - Calculate: snapshot_size_gb × price_per_gb_month
- [ ] **Usage Keys:** `location`
- [ ] **Usage Cost Keys:** `storage_gb`
- [ ] **Write Tests:** Unit tests for Snapshot
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Snapshot pricing

**Phase 2 Implementation Notes:**
- All storage resources need storage_gb usage cost key
- Storage accounts have different tiers (Standard vs Premium)
- Replication types affect pricing (LRS, GRS, ZRS, RA-GRS)
- Managed Disks have different types with different performance characteristics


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

- `internal/handlers/azure/managed_disk.go` and `*_test.go`
- `internal/handlers/azure/snapshot.go` and `*_test.go`
- `internal/handlers/azure/storage_container.go` and `*_test.go`
- `internal/handlers/azure/storage_queue.go` and `*_test.go`
- `internal/handlers/azure/storage_share.go` and `*_test.go`
- `internal/handlers/azure/storage_table.go` and `*_test.go`

### Modified Files

- `cmd/terraquote/estimate.go` - Register new handlers
- `cmd/terraquote/check.go` - Register new handlers
- `cmd/terraquote-action/main.go` - Register new handlers

## Related

- Other AZURE Resource Handler Plans: See `docs/context/plans/resource-handlers/azure/` for other categories
- [Free Resources Handler Plan](../common/plan-free-resources-handlers.md)
- Handler Development Guide: `docs/guides/development/handlers.md`
- Coding Style Guide: `docs/guides/coding-style.md`

---

**Last Updated:** 2025-01-11  
**Status:** Not Started
