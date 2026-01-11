# GCP Resource Handlers Implementation Plan

**Status:** Not Started  
**Priority:** High  
**Epic:** Resource Handler Expansion  
**Location:** `docs/context/plans/resource-handlers/gcp/plan-networking-content-delivery.md`

## Overview

This plan covers implementation of GCP Networking & Content Delivery handlers for cost estimation. This is part of a larger implementation plan split by resource category.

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

### Phase 4: Networking & Content Delivery (High Priority)

#### Task 4.1: Compute Address Handler
- [ ] Create `internal/handlers/gcp/compute_address.go` or extend compute.go
- [ ] Extract address type and region
- [ ] **Cost Calculation:**
  - Extract `address_type` (EXTERNAL, INTERNAL)
  - Extract `region`
  - External static IPs: $0.004/hour when not in use, free when attached
  - Internal IPs: Free
  - Calculate based on type and usage
- [ ] **Usage Keys:** `address_type`, `region`
- [ ] **Usage Cost Keys:** `unused_ip_hours`
- [ ] **Write Tests:** Unit tests for Compute Address
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Compute Address pricing

#### Task 4.2: Compute Forwarding Rule Handler
- [ ] Create `internal/handlers/gcp/compute_forwarding_rule.go` or extend compute.go
- [ ] Extract load balancing scheme and region
- [ ] **Cost Calculation:**
  - Extract `load_balancing_scheme` (EXTERNAL, INTERNAL, INTERNAL_MANAGED, INTERNAL_SELF_MANAGED)
  - Extract `region`
  - Lookup Forwarding Rule pricing: service="Compute Engine", SKU="Forwarding Rule", region=region
  - Calculate: forwarding_rule_price × hours_per_month
- [ ] **Usage Keys:** `load_balancing_scheme`, `region`
- [ ] **Write Tests:** Unit tests for Forwarding Rule
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Forwarding Rule pricing

#### Task 4.3: Compute Backend Service Handler
- [ ] Create `internal/handlers/gcp/compute_backend.go` or extend compute.go
- [ ] Extract region
- [ ] **Cost Calculation:**
  - Extract `region`
  - Lookup Backend Service pricing: service="Compute Engine", SKU="Backend Service", region=region
  - Calculate: backend_service_price × hours_per_month
- [ ] **Usage Keys:** `region`
- [ ] **Write Tests:** Unit tests for Backend Service
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Backend Service pricing

#### Task 4.4: Compute URL Map Handler
- [ ] Create `internal/handlers/gcp/compute_url_map.go` or extend compute.go
- [ ] Extract region
- [ ] **Cost Calculation:**
  - Extract `region`
  - Lookup URL Map pricing: service="Compute Engine", SKU="URL Map", region=region
  - Calculate: url_map_price × hours_per_month
- [ ] **Usage Keys:** `region`
- [ ] **Write Tests:** Unit tests for URL Map
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document URL Map pricing

#### Task 4.5: Compute Target HTTPS Proxy Handler
- [ ] Create `internal/handlers/gcp/compute_https_proxy.go` or extend compute.go
- [ ] Extract region
- [ ] **Cost Calculation:**
  - Extract `region`
  - Lookup HTTPS Proxy pricing: service="Compute Engine", SKU="HTTPS Proxy", region=region
  - Calculate: https_proxy_price × hours_per_month
- [ ] **Usage Keys:** `region`
- [ ] **Write Tests:** Unit tests for HTTPS Proxy
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document HTTPS Proxy pricing

#### Task 4.6: Compute Global Forwarding Rule Handler
- [ ] Create `internal/handlers/gcp/compute_global_forwarding_rule.go` or extend compute.go
- [ ] Extract region (global service)
- [ ] **Cost Calculation:**
  - Extract `region` (global)
  - Lookup Global Forwarding Rule pricing: service="Compute Engine", SKU="Global Forwarding Rule", region=region
  - Calculate: global_forwarding_rule_price × hours_per_month
- [ ] **Usage Keys:** `region` (global)
- [ ] **Write Tests:** Unit tests for Global Forwarding Rule
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Global Forwarding Rule pricing

#### Task 4.7: DNS Managed Zone Handler
- [ ] Create `internal/handlers/gcp/dns.go`
- [ ] Extract project
- [ ] **Cost Calculation:**
  - Extract `project`
  - Lookup Cloud DNS pricing: service="Cloud DNS", SKU="Zone"
  - Calculate: (zone_price × hours_per_month) + (queries × price_per_million)
  - First 1M queries/month are free
- [ ] **Usage Keys:** `project`
- [ ] **Usage Cost Keys:** `queries`
- [ ] **Write Tests:** Unit tests for DNS Managed Zone
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Cloud DNS pricing

#### Task 4.8: DNS Record Set Handler
- [ ] Create `internal/handlers/gcp/dns_record.go` or extend dns.go
- [ ] Extract managed zone reference
- [ ] **Cost Calculation:**
  - Query costs come from managed zone (usage-based)
- [ ] **Usage Cost Keys:** `queries`
- [ ] **Write Tests:** Unit tests for DNS Record Set
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document DNS Record Set query costs

#### Task 4.9: Compute VPN Tunnel Handler
- [ ] Create `internal/handlers/gcp/compute_vpn.go` or extend compute.go
- [ ] Extract region
- [ ] **Cost Calculation:**
  - Extract `region`
  - Lookup VPN Tunnel pricing: service="Compute Engine", SKU="VPN Tunnel", region=region
  - Calculate: (vpn_tunnel_price × hours_per_month) + (data_transfer_gb × data_transfer_price)
- [ ] **Usage Keys:** `region`
- [ ] **Usage Cost Keys:** `data_transfer_gb`
- [ ] **Write Tests:** Unit tests for VPN Tunnel
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document VPN Tunnel pricing

#### Task 4.10: Compute Router Handler
- [ ] Create `internal/handlers/gcp/compute_router.go` or extend compute.go
- [ ] Extract region
- [ ] **Cost Calculation:**
  - Extract `region`
  - Lookup Router pricing: service="Compute Engine", SKU="Router", region=region
  - Calculate: router_price × hours_per_month
- [ ] **Usage Keys:** `region`
- [ ] **Write Tests:** Unit tests for Router
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Router pricing

#### Task 4.11: Compute Router NAT Handler
- [ ] Create `internal/handlers/gcp/compute_router_nat.go` or extend compute.go
- [ ] Extract router reference and region
- [ ] **Cost Calculation:**
  - Extract `router` and `region`
  - Lookup Router NAT pricing: service="Compute Engine", SKU="Router NAT", region=region
  - Calculate: (router_nat_price × hours_per_month) + (data_transfer_gb × data_transfer_price)
- [ ] **Usage Keys:** `router`, `region`
- [ ] **Usage Cost Keys:** `data_transfer_gb`
- [ ] **Write Tests:** Unit tests for Router NAT
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Router NAT pricing

**Phase 4 Implementation Notes:**
- Networking resources often have per-hour costs
- DNS has free tier (first 1M queries/month)
- VPN and Router NAT have data transfer costs
- Forwarding rules and backend services are part of load balancer infrastructure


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

- `internal/handlers/gcp/compute_address.go` and `*_test.go`
- `internal/handlers/gcp/compute_backend.go` and `*_test.go`
- `internal/handlers/gcp/compute_forwarding_rule.go` and `*_test.go`
- `internal/handlers/gcp/compute_global_forwarding_rule.go` and `*_test.go`
- `internal/handlers/gcp/compute_https_proxy.go` and `*_test.go`
- `internal/handlers/gcp/compute_router.go` and `*_test.go`
- `internal/handlers/gcp/compute_router_nat.go` and `*_test.go`
- `internal/handlers/gcp/compute_url_map.go` and `*_test.go`
- `internal/handlers/gcp/compute_vpn.go` and `*_test.go`
- `internal/handlers/gcp/dns.go` and `*_test.go`
- `internal/handlers/gcp/dns_record.go` and `*_test.go`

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
