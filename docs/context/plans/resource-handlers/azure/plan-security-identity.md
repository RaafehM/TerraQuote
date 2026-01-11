# Azure Resource Handlers Implementation Plan

**Status:** Not Started  
**Priority:** High  
**Epic:** Resource Handler Expansion  
**Location:** `docs/context/plans/resource-handlers/azure/plan-security-identity.md`

## Overview

This plan covers implementation of AZURE Security & Identity handlers for cost estimation. This is part of a larger implementation plan split by resource category.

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

### Phase 9: Security & Identity (Lower Priority)

#### Task 9.1: Key Vault Handler
- [ ] Create `internal/handlers/azure/key_vault.go`
- [ ] Extract SKU name and location
- [ ] **Cost Calculation:**
  - Extract `sku_name` (standard, premium)
  - Extract `location`
  - Lookup Key Vault pricing: service="Key Vault", SKU=sku_name, location=location
  - Calculate: (vault_price × hours_per_month) + (operations × operation_price) + (secrets_stored × secret_price)
- [ ] **Usage Keys:** `sku_name`, `location`
- [ ] **Usage Cost Keys:** `operations`, `secrets_stored`
- [ ] **Write Tests:** Unit tests for Key Vault
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Key Vault pricing

#### Task 9.2: Key Vault Secret Handler
- [ ] Create `internal/handlers/azure/key_vault_secret.go` or extend key_vault.go
- [ ] Extract vault reference
- [ ] **Cost Calculation:**
  - Costs come from vault (operations + storage)
- [ ] **Usage Cost Keys:** `operations`
- [ ] **Write Tests:** Unit tests for Key Vault Secret
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document that secret has no additional cost

#### Task 9.3: Key Vault Certificate Handler
- [ ] Create `internal/handlers/azure/key_vault_certificate.go` or extend key_vault.go
- [ ] Extract vault reference
- [ ] **Cost Calculation:**
  - Costs come from vault (operations)
- [ ] **Usage Cost Keys:** `operations`
- [ ] **Write Tests:** Unit tests for Key Vault Certificate
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document that certificate has no additional cost

**Phase 9 Implementation Notes:**
- Key Vault has Standard (free for first 10K operations) and Premium tiers
- Secrets and certificates have no direct cost, operations are charged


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

- `internal/handlers/azure/key_vault.go` and `*_test.go`
- `internal/handlers/azure/key_vault_certificate.go` and `*_test.go`
- `internal/handlers/azure/key_vault_secret.go` and `*_test.go`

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
