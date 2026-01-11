# AWS Resource Handlers Implementation Plan

**Status:** Not Started  
**Priority:** High  
**Epic:** Resource Handler Expansion  
**Location:** `docs/context/plans/resource-handlers/aws/plan-security-identity.md`

## Overview

This plan covers implementation of AWS Security & Identity handlers for cost estimation. This is part of a larger implementation plan split by resource category.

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

### Phase 10: Security & Identity (Lower Priority)

#### Task 10.1: Secrets Manager Secret Handler

- [ ] Create `internal/handlers/aws/secrets_manager.go`
- [ ] Extract region
- [ ] **Cost Calculation:**
  - Lookup Secrets Manager pricing: service="secretsmanager", SKU="secret"
  - Calculate: secrets_count × price_per_secret_month + (api_calls × price_per_api_call)
- [ ] **Usage Keys:** `region`
- [ ] **Usage Cost Keys:** `api_calls`
- [ ] **Write Tests:** Unit tests for Secrets Manager
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Secrets Manager pricing

#### Task 10.2: KMS Key Handler

- [ ] Create `internal/handlers/aws/kms.go`
- [ ] Extract key type and region
- [ ] **Cost Calculation:**
  - Extract `key_usage` (ENCRYPT_DECRYPT, SIGN_VERIFY)
  - Lookup KMS pricing: service="kms", SKU=key_type
  - Calculate: keys_count × price_per_key_month + (api_calls × price_per_api_call)
  - Customer-managed keys: $1.00/month
  - AWS-managed keys: Free
- [ ] **Usage Keys:** `region`, `key_usage`
- [ ] **Usage Cost Keys:** `api_calls`
- [ ] **Write Tests:** Unit tests for KMS
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document KMS pricing

#### Task 10.3: KMS Alias Handler

- [ ] Create `internal/handlers/aws/kms_alias.go` or extend kms.go
- [ ] **Cost Calculation:** No direct cost (uses key)
- [ ] **Write Tests:** Unit tests for KMS alias
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document that alias has no cost

#### Task 10.4: WAF Web ACL Handler

- [ ] Create `internal/handlers/aws/waf.go`
- [ ] Extract region and WAF version
- [ ] **Cost Calculation:**
  - Extract WAF version (classic vs v2)
  - Lookup WAF pricing: service="waf", SKU="web-acl"
  - Calculate: web_acls × price_per_web_acl_month + (requests × price_per_million)
- [ ] **Usage Keys:** `region`
- [ ] **Usage Cost Keys:** `requests`
- [ ] **Write Tests:** Unit tests for WAF
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document WAF pricing

#### Task 10.5: WAFv2 Web ACL Handler

- [ ] Create `internal/handlers/aws/wafv2.go` or extend waf.go
- [ ] Extract scope (CloudFront vs Regional)
- [ ] **Cost Calculation:**
  - Extract `scope` (CLOUDFRONT vs REGIONAL)
  - CloudFront scope: $1.00 per million requests
  - Regional scope: $1.00 per million requests + $5.00 per web ACL per month
  - Calculate based on scope
- [ ] **Usage Keys:** `region`, `scope`
- [ ] **Usage Cost Keys:** `requests`
- [ ] **Write Tests:** Unit tests for WAFv2
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document WAFv2 pricing

#### Task 10.6: Shield Protection Handler

- [ ] Create `internal/handlers/aws/shield.go`
- [ ] Extract protection type (Standard vs Advanced)
- [ ] **Cost Calculation:**
  - Extract protection level
  - Standard Shield: Free
  - Advanced Shield: $3,000/month + data transfer costs
  - Calculate based on protection type
- [ ] **Usage Keys:** `region`
- [ ] **Write Tests:** Unit tests for Shield
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Shield pricing

**Phase 10 Implementation Notes:**

- Secrets Manager and KMS have per-resource costs + API call costs
- WAF has different pricing for classic vs v2 and CloudFront vs Regional
- Shield Standard is free, Advanced is expensive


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

- `internal/handlers/aws/kms.go` and `*_test.go`
- `internal/handlers/aws/kms_alias.go` and `*_test.go`
- `internal/handlers/aws/secrets_manager.go` and `*_test.go`
- `internal/handlers/aws/shield.go` and `*_test.go`
- `internal/handlers/aws/waf.go` and `*_test.go`
- `internal/handlers/aws/wafv2.go` and `*_test.go`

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
