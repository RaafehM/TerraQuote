# Azure Resource Handlers Implementation Plan

**Status:** Not Started  
**Priority:** High  
**Epic:** Resource Handler Expansion  
**Location:** `docs/context/plans/resource-handlers/azure/plan-database.md`

## Overview

This plan covers implementation of AZURE Database Resources handlers for cost estimation. This is part of a larger implementation plan split by resource category.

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

### Phase 3: Database Resources (High Priority)

#### Task 3.1: PostgreSQL Server Handler
- [ ] Create `internal/handlers/azure/postgresql.go`
- [ ] Extract SKU name, storage, and location
- [ ] **Cost Calculation:**
  - Extract `sku_name` (e.g., "B_Gen5_2", "GP_Gen5_4")
  - Extract `storage_mb` or `storage_profile.storage_mb`
  - Extract `location`
  - Lookup PostgreSQL pricing: service="Azure Database for PostgreSQL", SKU=sku_name, location=location
  - Calculate: (instance_price × hours_per_month) + (storage_gb × storage_price)
- [ ] **Usage Keys:** `sku_name`, `location`
- [ ] **Usage Cost Keys:** `storage_gb`
- [ ] **Write Tests:** Unit tests for PostgreSQL
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document PostgreSQL pricing

#### Task 3.2: PostgreSQL Database Handler
- [ ] Create `internal/handlers/azure/postgresql_database.go` or extend postgresql.go
- [ ] **Cost Calculation:** Database is included with server (no additional cost)
- [ ] **Write Tests:** Unit tests for PostgreSQL database
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document that database has no additional cost

#### Task 3.3: MySQL Server Handler
- [ ] Create `internal/handlers/azure/mysql.go`
- [ ] Extract SKU name, storage, and location
- [ ] **Cost Calculation:**
  - Extract `sku_name` (e.g., "B_Gen5_2", "GP_Gen5_4")
  - Extract `storage_mb`
  - Extract `location`
  - Lookup MySQL pricing: service="Azure Database for MySQL", SKU=sku_name, location=location
  - Calculate: (instance_price × hours_per_month) + (storage_gb × storage_price)
- [ ] **Usage Keys:** `sku_name`, `location`
- [ ] **Usage Cost Keys:** `storage_gb`
- [ ] **Write Tests:** Unit tests for MySQL
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document MySQL pricing

#### Task 3.4: MySQL Database Handler
- [ ] Create `internal/handlers/azure/mysql_database.go` or extend mysql.go
- [ ] **Cost Calculation:** Database is included with server (no additional cost)
- [ ] **Write Tests:** Unit tests for MySQL database
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document that database has no additional cost

#### Task 3.5: Cosmos DB SQL Database Handler
- [ ] Create `internal/handlers/azure/cosmosdb_sql_database.go` or extend cosmosdb.go
- [ ] Extract account reference and throughput mode
- [ ] **Cost Calculation:**
  - Extract `throughput` or `autoscale_settings.max_throughput`
  - Extract `account_name` to get account location
  - Lookup Cosmos DB pricing: service="Azure Cosmos DB", SKU based on API type and throughput
  - Calculate: (request_units_per_second × ru_price) × hours_per_month
  - Note: Most Cosmos DB costs are usage-based
- [ ] **Usage Keys:** `account_name`, `location`
- [ ] **Usage Cost Keys:** `request_units_per_second`, `storage_gb`
- [ ] **Write Tests:** Unit tests for Cosmos DB SQL Database
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Cosmos DB SQL Database pricing

#### Task 3.6: Cosmos DB Container Handler
- [ ] Create `internal/handlers/azure/cosmosdb_container.go` or extend cosmosdb.go
- [ ] Extract throughput configuration
- [ ] **Cost Calculation:**
  - Extract `throughput` or `autoscale_settings.max_throughput`
  - Calculate: (request_units_per_second × ru_price) × hours_per_month
- [ ] **Usage Keys:** `account_name`, `location`
- [ ] **Usage Cost Keys:** `request_units_per_second`, `storage_gb`
- [ ] **Write Tests:** Unit tests for Cosmos DB Container
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Cosmos DB Container pricing

#### Task 3.7: Redis Cache Handler
- [ ] Create `internal/handlers/azure/redis.go`
- [ ] Extract SKU name, family, capacity, and location
- [ ] **Cost Calculation:**
  - Extract `sku_name` (Basic, Standard, Premium)
  - Extract `family` (C, P)
  - Extract `capacity` (0, 1, 2, 3, 4, 5, 6)
  - Extract `location`
  - Lookup Redis Cache pricing: service="Azure Cache for Redis", SKU=sku_name-family-capacity, location=location
  - Calculate: cache_price × hours_per_month
- [ ] **Usage Keys:** `sku_name`, `family`, `capacity`, `location`
- [ ] **Write Tests:** Unit tests for Redis Cache
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Redis Cache pricing model

#### Task 3.8: MariaDB Server Handler
- [ ] Create `internal/handlers/azure/mariadb.go`
- [ ] Extract SKU name, storage, and location
- [ ] **Cost Calculation:**
  - Similar to MySQL/PostgreSQL
  - Extract `sku_name` and `storage_mb`
  - Lookup MariaDB pricing: service="Azure Database for MariaDB", SKU=sku_name, location=location
  - Calculate: (instance_price × hours_per_month) + (storage_gb × storage_price)
- [ ] **Usage Keys:** `sku_name`, `location`
- [ ] **Usage Cost Keys:** `storage_gb`
- [ ] **Write Tests:** Unit tests for MariaDB
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document MariaDB pricing

**Phase 3 Implementation Notes:**
- All database resources follow similar pattern: instance_price × hours + storage
- PostgreSQL, MySQL, MariaDB use SKU-based pricing (B_Gen5_2, GP_Gen5_4, etc.)
- Cosmos DB uses Request Units (RU/s) pricing - primarily usage-based
- Redis Cache uses tier-based pricing (Basic, Standard, Premium) with capacity levels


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

- `internal/handlers/azure/cosmosdb_container.go` and `*_test.go`
- `internal/handlers/azure/cosmosdb_sql_database.go` and `*_test.go`
- `internal/handlers/azure/mariadb.go` and `*_test.go`
- `internal/handlers/azure/mysql.go` and `*_test.go`
- `internal/handlers/azure/mysql_database.go` and `*_test.go`
- `internal/handlers/azure/postgresql.go` and `*_test.go`
- `internal/handlers/azure/postgresql_database.go` and `*_test.go`
- `internal/handlers/azure/redis.go` and `*_test.go`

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
