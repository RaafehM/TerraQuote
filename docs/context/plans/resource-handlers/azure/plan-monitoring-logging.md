# Azure Resource Handlers Implementation Plan

**Status:** Not Started  
**Priority:** High  
**Epic:** Resource Handler Expansion  
**Location:** `docs/context/plans/resource-handlers/azure/plan-monitoring-logging.md`

## Overview

This plan covers implementation of AZURE Monitoring & Logging handlers for cost estimation. This is part of a larger implementation plan split by resource category.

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

### Phase 10: Monitoring & Logging (Lower Priority)

#### Task 10.1: Log Analytics Workspace Handler
- [ ] Create `internal/handlers/azure/log_analytics.go`
- [ ] Extract SKU and location
- [ ] **Cost Calculation:**
  - Extract `sku` (PerGB2018, CapacityReservation, etc.)
  - Extract `location`
  - Lookup Log Analytics pricing: service="Log Analytics", SKU=sku, location=location
  - Calculate: (ingestion_gb × ingestion_price) + (storage_gb × storage_price)
  - First 5 GB ingestion/month is free
- [ ] **Usage Keys:** `sku`, `location`
- [ ] **Usage Cost Keys:** `ingestion_gb`, `storage_gb`
- [ ] **Write Tests:** Unit tests for Log Analytics
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Log Analytics pricing

#### Task 10.2: Application Insights Handler
- [ ] Create `internal/handlers/azure/application_insights.go`
- [ ] Extract application type and location
- [ ] **Cost Calculation:**
  - Extract `application_type` (web, other)
  - Extract `location`
  - Lookup Application Insights pricing: service="Application Insights", SKU="Ingestion", location=location
  - Calculate: ingestion_gb × price_per_gb
  - First 5 GB ingestion/month is free
- [ ] **Usage Keys:** `application_type`, `location`
- [ ] **Usage Cost Keys:** `ingestion_gb`
- [ ] **Write Tests:** Unit tests for Application Insights
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Application Insights pricing

**Phase 10 Implementation Notes:**
- Log Analytics has multiple SKU options (PerGB, CapacityReservation)
- Application Insights is primarily ingestion-based pricing
- Both have free tiers (first 5 GB ingestion/month)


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

- `internal/handlers/azure/application_insights.go` and `*_test.go`
- `internal/handlers/azure/log_analytics.go` and `*_test.go`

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
