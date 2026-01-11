# Azure Resource Handlers Implementation Plan

**Status:** Not Started  
**Priority:** High  
**Epic:** Resource Handler Expansion  
**Location:** `docs/context/plans/resource-handlers/azure/plan-ai-ml.md`

## Overview

This plan covers implementation of AZURE AI/ML Services handlers for cost estimation. This is part of a larger implementation plan split by resource category.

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

### Phase 11: AI/ML Services (Lower Priority)

#### Task 11.1: Cognitive Account Handler
- [ ] Create `internal/handlers/azure/cognitive.go`
- [ ] Extract kind, SKU name, and location
- [ ] **Cost Calculation:**
  - Extract `kind` (ComputerVision, TextAnalytics, etc.)
  - Extract `sku_name` (F0, S0, S1, etc.)
  - Extract `location`
  - Lookup Cognitive Services pricing: service="Cognitive Services", SKU=kind-sku_name, location=location
  - Calculate: transactions × price_per_transaction
  - Many services have free tiers (F0)
- [ ] **Usage Keys:** `kind`, `sku_name`, `location`
- [ ] **Usage Cost Keys:** `transactions`
- [ ] **Write Tests:** Unit tests for Cognitive Account
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Cognitive Services pricing

#### Task 11.2: Machine Learning Workspace Handler
- [ ] Create `internal/handlers/azure/machine_learning.go`
- [ ] Extract location
- [ ] **Cost Calculation:**
  - Lookup Machine Learning pricing: service="Machine Learning", SKU="Compute" and "Storage"
  - Calculate: (compute_hours × compute_price) + (storage_gb × storage_price)
  - Note: Complex pricing with compute instances, compute clusters, and storage
- [ ] **Usage Keys:** `location`
- [ ] **Usage Cost Keys:** `compute_hours`, `storage_gb`
- [ ] **Write Tests:** Unit tests for Machine Learning
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Machine Learning pricing model

#### Task 11.3: Search Service Handler
- [ ] Create `internal/handlers/azure/search.go`
- [ ] Extract SKU and location
- [ ] **Cost Calculation:**
  - Extract `sku` (free, basic, standard, standard2, standard3, storage_optimized_l1, storage_optimized_l2)
  - Extract `location`
  - Lookup Search Service pricing: service="Search", SKU=sku, location=location
  - Calculate: (search_units × su_price × hours_per_month) + (storage_gb × storage_price)
- [ ] **Usage Keys:** `sku`, `location`
- [ ] **Usage Cost Keys:** `search_units`, `storage_gb`
- [ ] **Write Tests:** Unit tests for Search Service
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Search Service pricing

**Phase 11 Implementation Notes:**
- Cognitive Services have many different service types (ComputerVision, TextAnalytics, etc.)
- Machine Learning has complex pricing (compute + storage)
- Search Service uses search units pricing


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

- `internal/handlers/azure/cognitive.go` and `*_test.go`
- `internal/handlers/azure/machine_learning.go` and `*_test.go`
- `internal/handlers/azure/search.go` and `*_test.go`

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
