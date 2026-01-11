# Azure Resource Handlers Implementation Plan

**Status:** Not Started  
**Priority:** High  
**Epic:** Resource Handler Expansion  
**Location:** `docs/context/plans/resource-handlers/azure/plan-networking-content-delivery.md`

## Overview

This plan covers implementation of AZURE Networking & Content Delivery handlers for cost estimation. This is part of a larger implementation plan split by resource category.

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

### Phase 4: Networking & Content Delivery (High Priority)

#### Task 4.1: Public IP Handler
- [ ] Create `internal/handlers/azure/public_ip.go`
- [ ] Extract SKU, allocation method, and location
- [ ] **Cost Calculation:**
  - Extract `sku` (Basic vs Standard)
  - Extract `allocation_method` (Static vs Dynamic)
  - Extract `location`
  - Static IPs: $0.005/hour for Standard SKU, free for Basic
  - Dynamic IPs: Free when in use, $0.005/hour when unused
  - Calculate: ip_price × hours_per_month + (data_transfer_gb × data_transfer_price)
- [ ] **Usage Keys:** `sku`, `location`
- [ ] **Usage Cost Keys:** `data_transfer_gb`
- [ ] **Write Tests:** Unit tests for Public IP
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Public IP pricing

#### Task 4.2: Load Balancer Handler
- [ ] Create `internal/handlers/azure/lb.go`
- [ ] Extract SKU and location
- [ ] **Cost Calculation:**
  - Extract `sku` (Basic vs Standard)
  - Extract `location`
  - Basic: Free
  - Standard: $0.025/hour + data processed
  - Calculate: (hourly_rate × hours_per_month) + (data_processed_gb × data_transfer_price)
- [ ] **Usage Keys:** `sku`, `location`
- [ ] **Usage Cost Keys:** `data_processed_gb`
- [ ] **Write Tests:** Unit tests for Load Balancer
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Load Balancer pricing

#### Task 4.3: Application Gateway Handler
- [ ] Create `internal/handlers/azure/application_gateway.go`
- [ ] Extract SKU name, instance count, and location
- [ ] **Cost Calculation:**
  - Extract `sku.name` (Standard_Small, Standard_Medium, Standard_Large, WAF_Medium, WAF_Large, Standard_v2, WAF_v2)
  - Extract `sku.capacity` (instance count)
  - Extract `location`
  - Lookup Application Gateway pricing: service="Application Gateway", SKU=sku_name, location=location
  - Calculate: (gateway_price × instance_count × hours_per_month) + (capacity_units × cu_price)
- [ ] **Usage Keys:** `sku_name`, `location`
- [ ] **Usage Cost Keys:** `capacity_units`
- [ ] **Write Tests:** Unit tests for Application Gateway
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Application Gateway pricing model

#### Task 4.4: Front Door Handler
- [ ] Create `internal/handlers/azure/frontdoor.go`
- [ ] Extract location
- [ ] **Cost Calculation:**
  - Lookup Front Door pricing: service="Front Door", SKU="Standard" or "Premium"
  - Calculate: (requests × price_per_million) + (data_transfer_gb × data_transfer_price)
  - Note: First 5M requests/month are free for Standard
- [ ] **Usage Keys:** `location`
- [ ] **Usage Cost Keys:** `requests`, `data_transfer_gb`
- [ ] **Write Tests:** Unit tests for Front Door
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Front Door pricing

#### Task 4.5: CDN Profile Handler
- [ ] Create `internal/handlers/azure/cdn.go`
- [ ] Extract SKU and location
- [ ] **Cost Calculation:**
  - Extract `sku` (Standard_Akamai, Standard_Microsoft, Standard_Verizon, Premium_Verizon)
  - Extract `location`
  - Lookup CDN pricing: service="Content Delivery Network", SKU=sku, location=location
  - Calculate: data_transfer_gb × price_per_gb
- [ ] **Usage Keys:** `sku`, `location`
- [ ] **Usage Cost Keys:** `data_transfer_gb`
- [ ] **Write Tests:** Unit tests for CDN Profile
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document CDN pricing

#### Task 4.6: CDN Endpoint Handler
- [ ] Create `internal/handlers/azure/cdn_endpoint.go` or extend cdn.go
- [ ] Extract profile reference
- [ ] **Cost Calculation:** Costs come from CDN profile (data transfer)
- [ ] **Usage Cost Keys:** `data_transfer_gb`
- [ ] **Write Tests:** Unit tests for CDN Endpoint
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document that endpoint has no additional cost

#### Task 4.7: Traffic Manager Profile Handler
- [ ] Create `internal/handlers/azure/traffic_manager.go`
- [ ] Extract location
- [ ] **Cost Calculation:**
  - Lookup Traffic Manager pricing: service="Traffic Manager", SKU="Profile"
  - Calculate: (profile_price × hours_per_month) + (queries × price_per_million)
  - First 1M queries/month are free
- [ ] **Usage Keys:** `location`
- [ ] **Usage Cost Keys:** `queries`
- [ ] **Write Tests:** Unit tests for Traffic Manager
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Traffic Manager pricing

#### Task 4.8: Virtual Network Gateway Handler
- [ ] Create `internal/handlers/azure/vnet_gateway.go`
- [ ] Extract SKU and location
- [ ] **Cost Calculation:**
  - Extract `sku` (Basic, VpnGw1, VpnGw2, VpnGw3, etc.)
  - Extract `location`
  - Lookup VPN Gateway pricing: service="VPN Gateway", SKU=sku, location=location
  - Calculate: (gateway_price × hours_per_month) + (data_transfer_gb × data_transfer_price)
- [ ] **Usage Keys:** `sku`, `location`
- [ ] **Usage Cost Keys:** `data_transfer_gb`
- [ ] **Write Tests:** Unit tests for Virtual Network Gateway
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document VPN Gateway pricing

#### Task 4.9: VPN Gateway Handler
- [ ] Create `internal/handlers/azure/vpn_gateway.go` or extend vnet_gateway.go
- [ ] Extract SKU and location
- [ ] **Cost Calculation:** Similar to Virtual Network Gateway
- [ ] **Write Tests:** Unit tests for VPN Gateway
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document VPN Gateway pricing

#### Task 4.10: ExpressRoute Circuit Handler
- [ ] Create `internal/handlers/azure/expressroute.go`
- [ ] Extract SKU, bandwidth, and location
- [ ] **Cost Calculation:**
  - Extract `sku.tier` (Local, Standard, Premium)
  - Extract `sku.family` (MeteredData, UnlimitedData)
  - Extract `bandwidth_in_mbps`
  - Extract `location`
  - Lookup ExpressRoute pricing: service="ExpressRoute", SKU based on tier/family/bandwidth, location=location
  - Calculate: (circuit_price × hours_per_month) + (data_transfer_gb × data_transfer_price) for MeteredData
- [ ] **Usage Keys:** `sku_tier`, `bandwidth`, `location`
- [ ] **Usage Cost Keys:** `data_transfer_gb` (for MeteredData)
- [ ] **Write Tests:** Unit tests for ExpressRoute
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document ExpressRoute pricing model

#### Task 4.11: NAT Gateway Handler
- [ ] Create `internal/handlers/azure/nat_gateway.go`
- [ ] Extract location
- [ ] **Cost Calculation:**
  - Lookup NAT Gateway pricing: service="NAT Gateway", SKU="Gateway"
  - Calculate: (hourly_rate × hours_per_month) + (data_processed_gb × data_transfer_price)
- [ ] **Usage Keys:** `location`
- [ ] **Usage Cost Keys:** `data_transfer_gb`
- [ ] **Write Tests:** Unit tests for NAT Gateway
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document NAT Gateway pricing

**Phase 4 Implementation Notes:**
- Networking resources often have Basic (free) vs Standard (paid) SKUs
- Application Gateway has complex pricing (instance + capacity units)
- Front Door and Traffic Manager have free tiers
- ExpressRoute has different pricing for Local/Standard/Premium tiers and Metered/Unlimited data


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

- `internal/handlers/azure/application_gateway.go` and `*_test.go`
- `internal/handlers/azure/cdn.go` and `*_test.go`
- `internal/handlers/azure/cdn_endpoint.go` and `*_test.go`
- `internal/handlers/azure/expressroute.go` and `*_test.go`
- `internal/handlers/azure/frontdoor.go` and `*_test.go`
- `internal/handlers/azure/lb.go` and `*_test.go`
- `internal/handlers/azure/nat_gateway.go` and `*_test.go`
- `internal/handlers/azure/public_ip.go` and `*_test.go`
- `internal/handlers/azure/traffic_manager.go` and `*_test.go`
- `internal/handlers/azure/vnet_gateway.go` and `*_test.go`
- `internal/handlers/azure/vpn_gateway.go` and `*_test.go`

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
