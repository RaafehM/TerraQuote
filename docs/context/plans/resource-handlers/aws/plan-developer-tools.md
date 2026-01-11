# AWS Resource Handlers Implementation Plan

**Status:** Not Started  
**Priority:** High  
**Epic:** Resource Handler Expansion  
**Location:** `docs/context/plans/resource-handlers/aws/plan-developer-tools.md`

## Overview

This plan covers implementation of AWS Developer Tools handlers for cost estimation. This is part of a larger implementation plan split by resource category.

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

### Phase 12: Developer Tools (Lower Priority)

#### Task 12.1: CodeBuild Project Handler

- [ ] Create `internal/handlers/aws/codebuild.go`
- [ ] Extract compute type and region
- [ ] **Cost Calculation:**
  - Extract `environment.compute_type` (BUILD_GENERAL1_SMALL, BUILD_GENERAL1_MEDIUM, etc.)
  - Lookup CodeBuild pricing: service="codebuild", SKU=compute_type
  - Calculate: build_minutes × price_per_minute
- [ ] **Usage Keys:** `region`, `compute_type`
- [ ] **Usage Cost Keys:** `build_minutes`
- [ ] **Write Tests:** Unit tests for CodeBuild
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document CodeBuild pricing

#### Task 12.2: CodePipeline Handler

- [ ] Create `internal/handlers/aws/codepipeline.go`
- [ ] Extract region
- [ ] **Cost Calculation:**
  - Lookup CodePipeline pricing: service="codepipeline", SKU="pipeline"
  - Calculate: active_pipelines × price_per_pipeline_month
  - First active pipeline is free
- [ ] **Usage Keys:** `region`
- [ ] **Write Tests:** Unit tests for CodePipeline
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document CodePipeline pricing

#### Task 12.3: CodeCommit Repository Handler

- [ ] Create `internal/handlers/aws/codecommit.go`
- [ ] Extract region
- [ ] **Cost Calculation:**
  - Lookup CodeCommit pricing: service="codecommit", SKU="user" and "storage"
  - Calculate: (users × price_per_user_month) + (storage_gb × price_per_gb_month)
- [ ] **Usage Keys:** `region`
- [ ] **Usage Cost Keys:** `users`, `storage_gb`
- [ ] **Write Tests:** Unit tests for CodeCommit
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document CodeCommit pricing

#### Task 12.4: Amplify App Handler

- [ ] Create `internal/handlers/aws/amplify.go`
- [ ] Extract region
- [ ] **Cost Calculation:**
  - Lookup Amplify pricing: service="amplify", SKU="build-minute" and "hosting"
  - Calculate: (build_minutes × build_price) + (hosting_gb × hosting_price)
- [ ] **Usage Keys:** `region`
- [ ] **Usage Cost Keys:** `build_minutes`, `hosting_gb`
- [ ] **Write Tests:** Unit tests for Amplify
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Amplify pricing

**Phase 12 Implementation Notes:**

- CodeBuild is per-build-minute pricing
- CodePipeline is per-active-pipeline pricing with free tier
- CodeCommit is per-user + storage pricing
- Amplify is build minutes + hosting pricing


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

- `internal/handlers/aws/amplify.go` and `*_test.go`
- `internal/handlers/aws/codebuild.go` and `*_test.go`
- `internal/handlers/aws/codecommit.go` and `*_test.go`
- `internal/handlers/aws/codepipeline.go` and `*_test.go`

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
