# Azure Resource Handlers Implementation Plan

**Status:** Not Started  
**Priority:** High  
**Epic:** Resource Handler Expansion  
**Location:** `docs/context/plans/resource-handlers/azure/plan-compute.md`

## Overview

This plan covers implementation of AZURE Compute Resources handlers for cost estimation. This is part of a larger implementation plan split by resource category.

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

### Phase 1: Compute Resources (High Priority)

#### Task 1.1: Virtual Machine Scale Set Handler
- [ ] Create `internal/handlers/azure/vmss.go`
- [ ] Extract VM size, instance count, and location
- [ ] **Cost Calculation:**
  - Extract `sku.name` (VM size, e.g., "Standard_D2s_v3")
  - Extract `sku.capacity` (instance count)
  - Extract `location`
  - Lookup Azure VM pricing: service="Virtual Machines", SKU=vm_size, location=location
  - Calculate: (vm_price × instance_count) × hours_per_month
- [ ] **Usage Keys:** `vm_size`, `location`, `instances`
- [ ] **Write Tests:** Unit tests for VMSS cost calculation
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document VMSS pricing model

#### Task 1.2: Linux Virtual Machine Handler
- [ ] Create `internal/handlers/azure/linux_vm.go` or extend vm.go
- [ ] Extract VM size and location
- [ ] **Cost Calculation:**
  - Extract `size` (VM size)
  - Extract `location`
  - Lookup Azure VM pricing: service="Virtual Machines", SKU=size, location=location
  - Calculate: vm_price × hours_per_month
- [ ] **Usage Keys:** `size`, `location`
- [ ] **Write Tests:** Unit tests for Linux VM
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Linux VM pricing

#### Task 1.3: Windows Virtual Machine Handler
- [ ] Create `internal/handlers/azure/windows_vm.go` or extend vm.go
- [ ] Extract VM size, location, and Windows license
- [ ] **Cost Calculation:**
  - Extract `size` (VM size)
  - Extract `location`
  - Extract Windows license cost (included in VM price or separate)
  - Lookup Azure VM pricing: service="Virtual Machines", SKU=size, location=location
  - Calculate: (vm_price + windows_license_price) × hours_per_month
- [ ] **Usage Keys:** `size`, `location`
- [ ] **Write Tests:** Unit tests for Windows VM
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Windows VM pricing (includes license)

#### Task 1.4: Container Group Handler (Azure Container Instances)
- [ ] Create `internal/handlers/azure/container_group.go`
- [ ] Extract CPU, memory, and location
- [ ] **Cost Calculation:**
  - Extract `container[].resources.cpu` and `container[].resources.memory`
  - Extract `location`
  - Lookup ACI pricing: service="Container Instances", SKU based on CPU/memory
  - Calculate: (cpu_price × cpu_count + memory_price × memory_gb) × hours_per_month
- [ ] **Usage Keys:** `location`
- [ ] **Usage Cost Keys:** `vcpu_hours`, `memory_gb_hours`
- [ ] **Write Tests:** Unit tests for Container Group
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document ACI pricing model

#### Task 1.5: Batch Account Handler
- [ ] Create `internal/handlers/azure/batch_account.go`
- [ ] Extract location
- [ ] **Cost Calculation:**
  - Batch account itself is free
  - Costs come from Batch pools (VMs)
  - Return $0 with note about pool costs
- [ ] **Usage Keys:** `location`
- [ ] **Write Tests:** Unit tests for Batch account
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document that Batch account is free

#### Task 1.6: Batch Pool Handler
- [ ] Create `internal/handlers/azure/batch_pool.go`
- [ ] Extract VM size, node count, and location
- [ ] **Cost Calculation:**
  - Extract `vm_size` from `vm_configuration` or `scale_configuration`
  - Extract `target_dedicated_nodes` or `target_low_priority_nodes`
  - Extract `location`
  - Calculate: (vm_price × node_count) × hours_per_month
- [ ] **Usage Keys:** `vm_size`, `location`, `node_count`
- [ ] **Write Tests:** Unit tests for Batch pool
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Batch pool pricing

**Phase 1 Implementation Notes:**
- All compute resources should extract location for pricing lookup
- Windows VMs include Windows license in pricing
- Container Instances use vCPU + memory pricing model
- Batch pools inherit VM costs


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

- `internal/handlers/azure/batch_account.go` and `*_test.go`
- `internal/handlers/azure/batch_pool.go` and `*_test.go`
- `internal/handlers/azure/container_group.go` and `*_test.go`
- `internal/handlers/azure/linux_vm.go` and `*_test.go`
- `internal/handlers/azure/vmss.go` and `*_test.go`
- `internal/handlers/azure/windows_vm.go` and `*_test.go`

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
