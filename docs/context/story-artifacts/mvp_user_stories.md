# MVP User Stories

**Last Updated:** 2025-01-11  
**Status:** Active  
**Purpose:** Overview and index of all MVP user stories for terraquote

## Overview

This document provides an overview of all MVP user stories for terraquote. The MVP focuses on three core epics:

1. **Epic 1: Core Cost Estimation** - Foundation for cost estimation from Terraform plans
2. **Epic 2: CI/CD Integration** - Integration with CI/CD pipelines for automated cost visibility
3. **Epic 5: Pricing Data Management** - Pricing data synchronization and management

**Total Stories:** 10 user stories

## Epic Summary

### Epic 1: Core Cost Estimation

**Status:** Complete  
**Progress:** 4/4 stories  
**Priority:** High (foundational)  
**Completed:** 2025-01-11

This epic provides the core functionality for estimating infrastructure costs from Terraform plans. It includes parsing Terraform plans, estimating costs for resources, handling multiple cloud providers, and supporting usage-based cost modeling.

**Stories:**
- [US-1.1: Terraform Plan Cost Estimation](epic-1-core-estimation/US-1.1-terraform-plan-cost-estimation.md) - Parse Terraform plans and estimate costs
- [US-1.2: Pre-Commit Cost Check](epic-1-core-estimation/US-1.2-pre-commit-cost-check.md) - Estimate costs directly from HCL files
- [US-1.3: Resource Type Coverage](epic-1-core-estimation/US-1.3-resource-type-coverage.md) - Support for major resource types across providers
- [US-1.4: Usage-Based Cost Modeling](epic-1-core-estimation/US-1.4-usage-based-cost-modeling.md) - Model usage-based costs (data transfer, API calls, etc.)

**Dependencies:**
- Requires Epic 5 (Pricing Data Management) for pricing data
- Blocks Epic 2 (CI/CD Integration)

### Epic 2: CI/CD Integration

**Status:** Complete  
**Progress:** 3/3 stories  
**Priority:** Medium  
**Completed:** 2025-01-11

This epic enables automated cost visibility in CI/CD pipelines. It includes GitHub Actions integration, cost threshold enforcement, and support for multiple CI/CD platforms.

**Stories:**
- [x] [US-2.1: GitHub PR Comment](epic-2-ci-cd-integration/US-2.1-github-pr-comment.md) - Post cost estimates as GitHub PR comments - **Complete (2025-01-11)**
- [x] [US-2.2: Cost Threshold Enforcement](epic-2-ci-cd-integration/US-2.2-cost-threshold-enforcement.md) - Block PRs that exceed cost thresholds - **Complete (2025-01-11)**
- [x] [US-2.3: Multi-Platform CI/CD Support](epic-2-ci-cd-integration/US-2.3-multi-platform-ci-cd-support.md) - Support for GitLab, Azure DevOps, Bitbucket, Jenkins - **Complete (2025-01-11)**

**Dependencies:**
- Requires Epic 1 (Core Cost Estimation) for cost calculation
- Can leverage US-2.1 patterns for other platforms

### Epic 5: Pricing Data Management

**Status:** Complete  
**Progress:** 3/3 stories  
**Completed:** 2026-01-11  
**Priority:** High (foundational)

This epic provides pricing data synchronization and management. It includes automated sync from cloud provider APIs, custom pricing support, and offline operation capabilities.

**Stories:**
- [x] [US-5.1: Pricing Data Sync](epic-5-pricing-data-management/US-5.1-pricing-data-sync.md) - Automated sync from cloud provider pricing APIs - **Complete**
- [x] [US-5.2: Custom Pricing](epic-5-pricing-data-management/US-5.2-custom-pricing.md) - Support for negotiated rates and custom pricing - **Complete (2026-01-11)**
- [x] [US-5.3: Offline Operation](epic-5-pricing-data-management/US-5.3-offline-operation.md) - Offline operation with bundled pricing data - **Complete**

**Dependencies:**
- None (foundational epic)
- Blocks Epic 1 (Core Cost Estimation)

## Story Dependency Diagram

```mermaid
graph TD
    US51[US-5.1: Pricing Data Sync] --> US11[US-1.1: Plan Estimation]
    US51 --> US52[US-5.2: Custom Pricing]
    US51 --> US53[US-5.3: Offline Operation]
    
    US11 --> US12[US-1.2: Pre-Commit Check]
    US11 --> US13[US-1.3: Resource Coverage]
    US11 --> US21[US-2.1: GitHub PR Comment]
    
    US12 --> US14[US-1.4: Usage Modeling]
    US13 --> US14
    
    US21 --> US22[US-2.2: Threshold Enforcement]
    US21 --> US23[US-2.3: Multi-Platform CI/CD]
    
    style US51 fill:#e1f5e1
    style US11 fill:#e1f5e1
    style US51 fill:#e1f5e1
    style US11 fill:#e1f5e1
    style US12 fill:#e1f5e1
    style US13 fill:#e1f5e1
    style US14 fill:#e1f5e1
    style US21 fill:#e1f5e1
    style US22 fill:#e1f5e1
    style US23 fill:#e1f5e1
    style US52 fill:#e1f5e1
    style US53 fill:#e1f5e1
```

**Legend:**
- 🟢 Green: High Priority (foundational)
- 🟡 Yellow: Medium Priority
- 🔴 Red: Low Priority (but still MVP)

## Story List

### Epic 1: Core Cost Estimation

| Story ID | Title | Priority | Status | Links |
|----------|-------|----------|--------|-------|
| US-1.1 | Terraform Plan Cost Estimation | High | Complete | [View Story](epic-1-core-estimation/US-1.1-terraform-plan-cost-estimation.md) |
| US-1.2 | Pre-Commit Cost Check | Medium | Complete | [View Story](epic-1-core-estimation/US-1.2-pre-commit-cost-check.md) |
| US-1.3 | Resource Type Coverage | Medium | Complete | [View Story](epic-1-core-estimation/US-1.3-resource-type-coverage.md) |
| US-1.4 | Usage-Based Cost Modeling | Low | Complete | [View Story](epic-1-core-estimation/US-1.4-usage-based-cost-modeling.md) |

### Epic 2: CI/CD Integration

| Story ID | Title | Priority | Status | Links |
|----------|-------|----------|--------|-------|
| US-2.1 | GitHub PR Comment | Medium | Complete | [View Story](epic-2-ci-cd-integration/US-2.1-github-pr-comment.md) |
| US-2.2 | Cost Threshold Enforcement | Low | Complete | [View Story](epic-2-ci-cd-integration/US-2.2-cost-threshold-enforcement.md) |
| US-2.3 | Multi-Platform CI/CD Support | Low | Complete | [View Story](epic-2-ci-cd-integration/US-2.3-multi-platform-ci-cd-support.md) |

### Epic 5: Pricing Data Management

| Story ID | Title | Priority | Status | Links |
|----------|-------|----------|--------|-------|
| US-5.1 | Pricing Data Sync | High | Complete | [View Story](epic-5-pricing-data-management/US-5.1-pricing-data-sync.md) |
| US-5.2 | Custom Pricing | Low | Complete | [View Story](epic-5-pricing-data-management/US-5.2-custom-pricing.md) |
| US-5.3 | Offline Operation | Low | Complete | [View Story](epic-5-pricing-data-management/US-5.3-offline-operation.md) |

## Development Sequence

### Phase 1: Foundation (Must be first)
1. **US-5.1**: Pricing Data Sync - Provides pricing data for all estimation

### Phase 2: Core Estimation (Sequential)
2. **US-1.1**: Terraform Plan Cost Estimation - Core estimation functionality
3. **US-1.2**: Pre-Commit Cost Check - Builds on US-1.1
4. **US-1.3**: Resource Type Coverage - Can be developed incrementally after US-1.1

### Phase 3: CI/CD Integration (After Phase 2)
5. **US-2.1**: GitHub PR Comment - Requires US-1.1 - **Complete (2025-01-11)**
6. **US-2.2**: Cost Threshold Enforcement - **Complete (2025-01-11)**
7. **US-2.3**: Multi-Platform CI/CD Support - **Complete (2025-01-11)**

### Phase 4: Enhancements (Can be parallel)
8. **US-1.4**: Usage-Based Cost Modeling - Can be parallel after US-1.1
9. **US-5.2**: Custom Pricing - Can be parallel after US-5.1
10. **US-5.3**: Offline Operation - Can be parallel after US-5.1

## Parallel Development Opportunities

**After US-1.1 is complete:**
- US-1.2, US-1.3, US-1.4 can be developed in parallel
- US-2.1, US-2.2, US-2.3 can be developed in parallel (after US-1.1)

**After US-5.1 is complete:**
- US-5.2 and US-5.3 can be developed in parallel

## Priority Summary

### High Priority (Critical Path)
- **US-5.1**: Pricing Data Sync - Foundation for all estimation
- **US-1.1**: Terraform Plan Cost Estimation - Core functionality

### Medium Priority
- **US-1.2**: Pre-Commit Cost Check - Developer workflow enhancement
- **US-1.3**: Resource Type Coverage - Production readiness
- **US-2.1**: GitHub PR Comment - Primary CI/CD integration

### Low Priority (but still MVP)
- **US-1.4**: Usage-Based Cost Modeling - Advanced feature
- **US-2.2**: Cost Threshold Enforcement - Governance feature
- **US-2.3**: Multi-Platform CI/CD Support - Platform expansion
- **US-5.2**: Custom Pricing - Enterprise feature
- **US-5.3**: Offline Operation - Edge case support

**Note:** All priorities are marked "For Review" in individual stories.

## Related Documentation

- [Master Progress Tracker](../mvp_progress_tracker.md) - Central tracking file for development progress
- [Product Specification](../../architecture/product-specification.md) - Source of requirements
- [Story Artifacts README](README.md) - User story format and guidelines
- [ADR-001: Use HCL v2 Parser](../../architecture/adr/001-use-hcl-v2-parser.md) - Architecture decision

## Next Steps

1. Review all user stories for completeness
2. Review and adjust priorities as needed
3. Start with Phase 1 (US-5.1: Pricing Data Sync)
4. Update [Master Progress Tracker](../mvp_progress_tracker.md) as work progresses

---

**For detailed information about each story, click on the story links above or navigate to the epic subdirectories.**
