# AWS Resource Handlers Implementation Plan

**Status:** Not Started  
**Priority:** High  
**Epic:** Resource Handler Expansion  
**Location:** `docs/context/plans/resource-handlers/aws/plan-networking-content-delivery.md`

## Overview

This plan covers implementation of AWS Networking & Content Delivery handlers for cost estimation. This is part of a larger implementation plan split by resource category.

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

### Phase 4: Networking & Content Delivery (High Priority)

#### Task 4.1: NAT Gateway Handler

- [ ] Create `internal/handlers/aws/nat_gateway.go`
- [ ] Extract region
- [ ] **Cost Calculation:**
  - Lookup NAT Gateway pricing: service="natgateway", SKU="nat-gateway"
  - Calculate: (hourly_rate × hours_per_month) + (data_processed_gb × data_transfer_price)
- [ ] **Usage Keys:** `region`
- [ ] **Usage Cost Keys:** `data_processed_gb`
- [ ] **Write Tests:** Unit tests for NAT Gateway
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document NAT Gateway pricing model

#### Task 4.2: VPC Endpoint Handler

- [ ] Create `internal/handlers/aws/vpc_endpoint.go`
- [ ] Extract endpoint type (Gateway vs Interface) and region
- [ ] **Cost Calculation:**
  - Extract `vpc_endpoint_type` (Gateway vs Interface)
  - Gateway endpoints: Free for S3 and DynamoDB, $7.20/month for others
  - Interface endpoints: $0.01/hour + data processed
  - Calculate based on type
- [ ] **Usage Keys:** `vpc_endpoint_type`, `region`
- [ ] **Usage Cost Keys:** `data_processed_gb` (for Interface endpoints)
- [ ] **Write Tests:** Unit tests for VPC endpoint
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document VPC endpoint pricing

#### Task 4.3: VPC Peering Connection Handler

- [ ] Create `internal/handlers/aws/vpc_peering.go`
- [ ] Extract region
- [ ] **Cost Calculation:**
  - VPC peering is free, but data transfer has costs
  - Return $0 with note about data transfer costs
- [ ] **Usage Keys:** `region`
- [ ] **Usage Cost Keys:** `data_transfer_gb`
- [ ] **Write Tests:** Unit tests for VPC peering
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document VPC peering data transfer costs

#### Task 4.4: VPN Connection Handler

- [ ] Create `internal/handlers/aws/vpn.go`
- [ ] Extract VPN type and region
- [ ] **Cost Calculation:**
  - Extract `type` (ipsec.1, etc.)
  - Lookup VPN pricing: service="vpn", SKU=type
  - Calculate: (hourly_rate × hours_per_month) + (data_transfer_gb × data_transfer_price)
- [ ] **Usage Keys:** `vpn_type`, `region`
- [ ] **Usage Cost Keys:** `data_transfer_gb`
- [ ] **Write Tests:** Unit tests for VPN
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document VPN pricing

#### Task 4.5: Direct Connect Connection Handler

- [ ] Create `internal/handlers/aws/direct_connect.go`
- [ ] Extract port speed and region
- [ ] **Cost Calculation:**
  - Extract `bandwidth` (1Gbps, 10Gbps, etc.)
  - Lookup Direct Connect pricing: service="directconnect", SKU=bandwidth
  - Calculate: (port_hourly_rate × hours_per_month) + (data_transfer_gb × data_transfer_price)
- [ ] **Usage Keys:** `port_speed`, `region`
- [ ] **Usage Cost Keys:** `data_transfer_gb`
- [ ] **Write Tests:** Unit tests for Direct Connect
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Direct Connect pricing

#### Task 4.6: API Gateway REST API Handler

- [ ] Create `internal/handlers/aws/api_gateway.go`
- [ ] Extract region and caching configuration
- [ ] **Cost Calculation:**
  - Lookup API Gateway pricing: service="apigateway", SKU="rest-api"
  - Calculate: (requests × price_per_request) + (cache_size_gb × cache_price)
  - Note: First 1M requests/month are free
- [ ] **Usage Keys:** `region`
- [ ] **Usage Cost Keys:** `requests`, `cache_size_gb`
- [ ] **Write Tests:** Unit tests for API Gateway
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document API Gateway pricing model

#### Task 4.7: API Gateway V2 API Handler (HTTP API)

- [ ] Create `internal/handlers/aws/api_gateway_v2.go`
- [ ] Extract protocol type (HTTP vs WebSocket)
- [ ] **Cost Calculation:**
  - Extract `protocol_type` (HTTP, WEBSOCKET)
  - HTTP API: $1.00 per million requests
  - WebSocket: $1.00 per million messages
  - Calculate: requests × price_per_million
- [ ] **Usage Keys:** `region`, `protocol_type`
- [ ] **Usage Cost Keys:** `requests` or `messages`
- [ ] **Write Tests:** Unit tests for API Gateway V2
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document API Gateway V2 pricing

#### Task 4.8: API Gateway Stage Handler

- [ ] Create `internal/handlers/aws/api_gateway_stage.go` or extend api_gateway.go
- [ ] Extract caching configuration
- [ ] **Cost Calculation:** Similar to API Gateway (requests + cache)
- [ ] **Write Tests:** Unit tests for API Gateway stage
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document stage pricing

#### Task 4.9: Route53 Zone Handler

- [ ] Create `internal/handlers/aws/route53.go`
- [ ] Extract zone type (public vs private)
- [ ] **Cost Calculation:**
  - Extract `zone_type` or determine from configuration
  - Public hosted zone: $0.50/month
  - Private hosted zone: $0.50/month
  - Query costs are usage-based
- [ ] **Usage Keys:** `region` (global)
- [ ] **Usage Cost Keys:** `queries`
- [ ] **Write Tests:** Unit tests for Route53 zone
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Route53 pricing

#### Task 4.10: Route53 Record Handler

- [ ] Create `internal/handlers/aws/route53_record.go` or extend route53.go
- [ ] **Cost Calculation:** Query costs are usage-based (via zone)
- [ ] **Usage Cost Keys:** `queries`
- [ ] **Write Tests:** Unit tests for Route53 record
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Route53 record query costs

#### Task 4.11: Global Accelerator Handler

- [ ] Create `internal/handlers/aws/global_accelerator.go`
- [ ] Extract region (global service)
- [ ] **Cost Calculation:**
  - Lookup Global Accelerator pricing: service="globalaccelerator", SKU="accelerator"
  - Calculate: (hourly_rate × hours_per_month) + (data_transfer_gb × data_transfer_price)
- [ ] **Usage Keys:** `region` (global)
- [ ] **Usage Cost Keys:** `data_transfer_gb`
- [ ] **Write Tests:** Unit tests for Global Accelerator
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Global Accelerator pricing

**Phase 4 Implementation Notes:**

- Networking resources often have fixed hourly costs + data transfer costs
- API Gateway has free tier (first 1M requests)
- VPC endpoints have different pricing for Gateway vs Interface
- Route53 has fixed zone costs + per-query costs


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

- `internal/handlers/aws/api_gateway.go` and `*_test.go`
- `internal/handlers/aws/api_gateway_stage.go` and `*_test.go`
- `internal/handlers/aws/api_gateway_v2.go` and `*_test.go`
- `internal/handlers/aws/direct_connect.go` and `*_test.go`
- `internal/handlers/aws/global_accelerator.go` and `*_test.go`
- `internal/handlers/aws/nat_gateway.go` and `*_test.go`
- `internal/handlers/aws/route53.go` and `*_test.go`
- `internal/handlers/aws/route53_record.go` and `*_test.go`
- `internal/handlers/aws/vpc_endpoint.go` and `*_test.go`
- `internal/handlers/aws/vpc_peering.go` and `*_test.go`
- `internal/handlers/aws/vpn.go` and `*_test.go`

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
