# Azure Resource Handlers Implementation Plan

**Status:** Not Started  
**Priority:** High  
**Epic:** Resource Handler Expansion  
**Location:** `docs/context/plans/resource-handlers/azure/plan-container-orchestration.md`

## Overview

This plan covers implementation of AZURE Container & Orchestration handlers for cost estimation. This is part of a larger implementation plan split by resource category.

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

### Phase 8: Container & Orchestration (Medium Priority)

#### Task 8.1: Container Registry Handler
- [ ] Create `internal/handlers/azure/container_registry.go`
- [ ] Extract SKU and location
- [ ] **Cost Calculation:**
  - Extract `sku` (Basic, Standard, Premium)
  - Extract `location`
  - Lookup Container Registry pricing: service="Container Registry", SKU=sku, location=location
  - Calculate: (registry_price × hours_per_month) + (storage_gb × storage_price) + (operations × operation_price)
- [ ] **Usage Keys:** `sku`, `location`
- [ ] **Usage Cost Keys:** `storage_gb`, `operations`
- [ ] **Write Tests:** Unit tests for Container Registry
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Container Registry pricing

#### Task 8.2: Service Fabric Cluster Handler
- [ ] Create `internal/handlers/azure/service_fabric.go`
- [ ] Extract VM sizes and node counts
- [ ] **Cost Calculation:**
  - Extract `node_type[].vm_instance_count` and `node_type[].vm_size`
  - Extract `location`
  - Calculate: Sum of (vm_price × node_count) for each node type × hours_per_month
- [ ] **Usage Keys:** `location`
- [ ] **Write Tests:** Unit tests for Service Fabric
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Service Fabric pricing

**Phase 8 Implementation Notes:**
- Container Registry has tier-based pricing (Basic, Standard, Premium)
- Service Fabric costs come from underlying VMs
- AKS already implemented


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

- `internal/handlers/azure/container_registry.go` and `*_test.go`
- `internal/handlers/azure/service_fabric.go` and `*_test.go`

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
