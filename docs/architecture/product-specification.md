# Infrastructure Cost Analyzer

## Project Overview

**Project Name:** terraquote  
**Version:** 1.0  
**Last Updated:** January 2026  
**Project Owner:** Raafeh Mahmood  
**Target Audience:** FinOps Teams, Cloud Architects, DevOps Engineers, Engineering Managers

### Executive Summary

terraquote is a cost estimation and analysis tool that parses Terraform plans, estimates costs across AWS, Azure, and GCP using pricing APIs, and provides actionable insights to prevent cost surprises before infrastructure is deployed. It integrates with CI/CD pipelines to provide cost visibility as a PR check.

### Problem Statement

Cloud cost overruns are a persistent challenge:
- Engineers deploy resources without understanding cost implications
- Cost surprises only appear in monthly bills, weeks after deployment
- Terraform plans show resource changes but not financial impact
- Pricing APIs are complex and differ between cloud providers
- No easy way to compare cost of architectural alternatives
- Reserved instance and savings plan coverage isn't considered during planning

### Vision

Shift cost visibility left by making infrastructure cost a first-class consideration in the development workflow, catching expensive mistakes before they reach production.

---

## User Stories

### Epic 1: Core Cost Estimation

**US-1.1: Terraform Plan Cost Estimation**
> As a DevOps engineer, I want to see the estimated cost of a Terraform plan so that I understand financial impact before applying.

Acceptance Criteria:
- Parses `terraform show -json plan.out` output
- Estimates cost for create, update, and destroy operations
- Shows monthly cost delta (+ or -)
- Supports AWS, Azure, and GCP resources
- Covers 80%+ of common resource types (compute, storage, network, databases)
- Shows per-resource breakdown

**US-1.2: Pre-Commit Cost Check**
> As a DevOps engineer, I want to estimate costs from Terraform files without running `terraform plan` so that I can check costs during development.

Acceptance Criteria:
- Parses `.tf` files directly
- Handles variable interpolation with defaults
- Shows cost estimates with confidence levels (exact vs approximate)
- Fast execution (< 5 seconds for typical modules)
- Works offline with cached pricing data

**US-1.3: Resource Type Coverage**
> As a cloud architect, I want cost estimates for all major resource types so that I can trust the tool for production use.

Acceptance Criteria:
- AWS: EC2, RDS, EKS, Lambda, S3, EBS, ELB, CloudFront, DynamoDB
- Azure: VMs, AKS, App Service, Storage, SQL Database, Cosmos DB
- GCP: Compute Engine, GKE, Cloud Run, Cloud Storage, Cloud SQL, BigQuery
- Clear indication when a resource type isn't supported
- Community contribution path for missing resources

**US-1.4: Usage-Based Cost Modeling** ✅ Complete (2025-01-11)
> As a FinOps analyst, I want to model usage-based costs so that estimates reflect real-world consumption.

Acceptance Criteria:
- ✅ Configurable usage assumptions (e.g., data transfer, API calls)
- ✅ Preset usage profiles (low, medium, high)
- ✅ Custom usage files for specific scenarios (YAML/JSON)
- ✅ Shows breakdown of compute vs usage costs
- ✅ Supports usage-based pricing for S3, Lambda, DynamoDB, RDS
- ✅ CLI flags: `--usage-profile`, `--usage-file`, `--compare-usage`
- ✅ Scenario comparison functionality

### Epic 2: CI/CD Integration

**US-2.1: GitHub PR Comment**
> As a DevOps engineer, I want cost estimates posted on PRs so that reviewers see financial impact.

Acceptance Criteria:
- GitHub Action that comments on PRs
- Shows before/after cost comparison
- Highlights resources with significant cost changes
- Collapsible detailed breakdown
- Updates comment on push (doesn't spam)

**US-2.2: Cost Threshold Enforcement**
> As an engineering manager, I want to block PRs that exceed cost thresholds so that expensive changes require approval.

Acceptance Criteria:
- Configurable monthly cost increase threshold
- Configurable percentage increase threshold
- Fails check when exceeded (configurable to warn only)
- Override mechanism with approval
- Different thresholds per environment/path

**US-2.3: GitLab/Azure DevOps Support**
> As a DevOps engineer, I want terraquote to work with my CI/CD platform so that all teams can benefit.

Acceptance Criteria:
- GitLab CI template with MR comment
- Azure DevOps extension with PR comment
- Bitbucket Pipelines support
- Jenkins plugin
- Consistent output format across platforms

### Epic 3: Cost Optimization

**US-3.1: Right-Sizing Recommendations**
> As a FinOps analyst, I want recommendations for right-sizing resources so that we don't over-provision.

Acceptance Criteria:
- Suggests smaller instance types when over-provisioned
- Compares cost savings for alternatives
- Based on resource specifications in Terraform
- Includes ARM vs x86 alternatives where applicable

**US-3.2: Reserved Instance Coverage**
> As a FinOps analyst, I want to see if planned resources are covered by existing commitments so that we maximize savings.

Acceptance Criteria:
- Imports existing RIs/Savings Plans from cloud accounts
- Shows which new resources would be covered
- Calculates effective cost with commitments
- Highlights uncovered resources

**US-3.3: Architecture Alternatives**
> As a cloud architect, I want to compare cost of different approaches so that I can make informed decisions.

Acceptance Criteria:
- Suggests alternatives (e.g., Fargate vs EC2, serverless vs containers)
- Shows cost comparison table
- Includes tradeoffs (not just cost)
- Configurable suggestion rules

**US-3.4: Spot/Preemptible Savings**
> As a FinOps analyst, I want to see potential savings from spot instances so that we use them where appropriate.

Acceptance Criteria:
- Identifies workloads suitable for spot
- Shows current vs spot pricing
- Historical spot price stability
- Risk assessment for workload type

### Epic 4: Reporting & Analytics

**US-4.1: Cost Dashboard**
> As an engineering manager, I want a dashboard showing infrastructure cost trends so that I can track spending over time.

Acceptance Criteria:
- Historical cost estimates per project/repository
- Trend charts (weekly, monthly)
- Comparison across teams
- Cost by resource type breakdown

**US-4.2: Budget Forecasting**
> As a FinOps analyst, I want to forecast future costs based on planned changes so that I can set accurate budgets.

Acceptance Criteria:
- Aggregates all pending Terraform changes
- Projects monthly cost based on merge schedule
- Shows budget vs forecast comparison
- Alerts when forecast exceeds budget

**US-4.3: Export & Integration**
> As a FinOps analyst, I want to export data to my existing tools so that terraquote fits our workflow.

Acceptance Criteria:
- CSV/JSON export of estimates
- Prometheus metrics export
- Integration with CloudHealth, Vantage, Kubecost
- API for custom integrations

### Epic 5: Pricing Data Management

**US-5.1: Pricing Data Sync**
> As a platform engineer, I want pricing data to stay current so that estimates remain accurate.

Acceptance Criteria:
- Automated sync from cloud pricing APIs
- Daily update schedule
- Version tracking for pricing data
- Notification when pricing changes significantly

**US-5.2: Custom Pricing**
> As a FinOps analyst, I want to apply negotiated rates so that estimates reflect our actual costs.

Acceptance Criteria:
- Override pricing for specific SKUs
- Import pricing from CUR/billing export
- Enterprise discount application
- Support partner/reseller pricing

**US-5.3: Offline Operation**
> As a DevOps engineer, I want to run cost estimates without internet so that CI/CD works in air-gapped environments.

Acceptance Criteria:
- Bundled pricing data in distribution
- Configurable cache freshness tolerance
- Clear indication of pricing data age
- Manual pricing data update mechanism

---

## Technology Debate & Decisions

### Primary Language: Python vs Go vs Rust

| Criteria | Python | Go | Rust |
|----------|--------|-----|------|
| Terraform Integration | HCL2 parsing available | Native HashiCorp libs | hcl2 crate available |
| CLI Development | Typer excellent | Cobra excellent | Clap excellent |
| Pricing API Clients | boto3, azure-sdk | AWS/Azure SDKs | AWS SDK available |
| Distribution | PyInstaller or pip | Single binary | Single binary |
| Parse Performance | Adequate | Fast | Fastest |
| Development Speed | Fastest | Medium | Slower |

**Decision: Go**

Rationale:
- Native HashiCorp HCL2 library (exact same parser as Terraform)
- Single binary distribution (no runtime dependencies)
- Excellent concurrency for parallel pricing lookups
- Growing in DevOps/FinOps space (cf. Infracost, which is Go)
- Better CLI performance for quick feedback

### HCL Parsing Strategy

**Decision: hashicorp/hcl v2 library**

```go
import "github.com/hashicorp/hcl/v2"
import "github.com/hashicorp/hcl/v2/hclparse"

parser := hclparse.NewParser()
file, diags := parser.ParseHCLFile("main.tf")
```

Rationale:
- Exact same parser Terraform uses
- Handles all HCL2 features (expressions, functions)
- Avoids compatibility issues with custom parsers

### Plan JSON Parsing

**Decision: Parse `terraform show -json` output**

Rationale:
- Fully resolved resource configurations
- No need to resolve variables/expressions
- Complete change set with before/after values
- Stable JSON schema from HashiCorp

### Pricing Data Source

| Source | Pros | Cons |
|--------|------|------|
| AWS Pricing API | Official, always current | Complex, slow |
| Azure Retail Prices | REST API, easy | Rate limited |
| GCP Cloud Billing | Official | Requires auth setup |
| Pre-scraped data | Fast, offline | Stale |

**Decision: Hybrid approach**

- Use official APIs for sync/update
- Cache locally in SQLite
- Bundle recent snapshot for offline use
- Allow custom pricing overrides

### Existing Tool: Build vs Extend

| Option | Pros | Cons |
|--------|------|------|
| Build from scratch | Full control, learning | Significant effort |
| Fork Infracost | Mature codebase | Complex, heavy |
| Wrap existing tools | Quick | Limited flexibility |

**Decision: Build from scratch with design inspiration from Infracost**

Rationale:
- Portfolio project requires original work
- Infracost has valuable architectural patterns to learn from
- Opportunity to differentiate with unique features
- Simpler implementation focusing on core use cases

### Cost Estimation Model

**Decision: Resource-based with usage multipliers**

```go
type CostEstimate struct {
    Resource        string
    BaseMonthlyCost float64     // From pricing data
    UsageMultiplier float64     // From usage profile
    Confidence      string      // "exact", "estimate", "unknown"
    Components      []CostLine  // Breakdown
}
```

Rationale:
- Clear separation of fixed vs usage costs
- Confidence levels set expectations
- Component breakdown enables analysis

---

## System Architecture

### High-Level Architecture

```
┌──────────────────────────────────────────────────────────────────────┐
│                         terraquote CLI                               │
│  ┌────────────────────────────────────────────────────────────────┐  │
│  │  terraquote estimate <path>                                    │  │
│  │  terraquote plan <path>                                        │  │
│  │  terraquote diff <before> <after>                              │  │
│  └────────────────────────────────────────────────────────────────┘  │
└───────────────────────────────────┬──────────────────────────────────┘
                                    │
┌───────────────────────────────────┼──────────────────────────────────┐
│                                   ▼                                   │
│  ┌─────────────────────────────────────────────────────────────────┐ │
│  │                        Plan Parser                               │ │
│  │  - Terraform JSON plan parsing                                  │ │
│  │  - HCL file parsing (optional)                                  │ │
│  │  - Resource change extraction                                   │ │
│  └─────────────────────────────────────────────────────────────────┘ │
│                                   │                                   │
│  ┌─────────────────────────────────────────────────────────────────┐ │
│  │                    Resource Handlers                             │ │
│  │  ┌───────────────┐  ┌───────────────┐  ┌───────────────┐        │ │
│  │  │     AWS       │  │     Azure     │  │      GCP      │        │ │
│  │  │   Handlers    │  │   Handlers    │  │   Handlers    │        │ │
│  │  │  - EC2        │  │  - VMs        │  │  - Compute    │        │ │
│  │  │  - RDS        │  │  - AKS        │  │  - GKE        │        │ │
│  │  │  - S3         │  │  - Storage    │  │  - GCS        │        │ │
│  │  └───────────────┘  └───────────────┘  └───────────────┘        │ │
│  └─────────────────────────────────────────────────────────────────┘ │
│                                   │                                   │
│  ┌─────────────────────────────────────────────────────────────────┐ │
│  │                      Pricing Engine                              │ │
│  │  - SQLite cache of pricing data                                 │ │
│  │  - Pricing API clients (AWS, Azure, GCP)                       │ │
│  │  - Custom pricing overrides                                     │ │
│  │  - Currency conversion                                          │ │
│  └─────────────────────────────────────────────────────────────────┘ │
│                                   │                                   │
│  ┌─────────────────────────────────────────────────────────────────┐ │
│  │                       Output Formatters                          │ │
│  │  - Console (table, diff)                                        │ │
│  │  - JSON                                                         │ │
│  │  - GitHub PR Comment                                            │ │
│  │  - GitLab MR Note                                               │ │
│  └─────────────────────────────────────────────────────────────────┘ │
└──────────────────────────────────────────────────────────────────────┘
                                    │
                                    ▼
┌──────────────────────────────────────────────────────────────────────┐
│                      Optional: API Server                             │
│  ┌────────────────────────────────────────────────────────────────┐  │
│  │  - Centralized pricing data                                     │  │
│  │  - Usage profiles                                               │  │
│  │  - Historical estimates                                         │  │
│  │  - Team dashboards                                              │  │
│  └────────────────────────────────────────────────────────────────┘  │
└──────────────────────────────────────────────────────────────────────┘
```

### Directory Structure

```
terraquote/
├── cmd/
│   ├── terraquote/              # Main CLI application
│   │   ├── main.go
│   │   ├── root.go
│   │   ├── estimate.go
│   │   ├── check.go
│   │   └── pricing.go
│   └── terraquote-action/        # GitHub Actions binary
│       └── main.go
├── internal/
│   ├── parser/                   # Terraform plan and HCL file parsing
│   │   ├── plan.go               # Terraform plan JSON parsing
│   │   ├── hcl.go                # Direct HCL parsing
│   │   ├── variables.go          # Variable resolution
│   │   ├── eval.go               # Expression evaluation
│   │   ├── modules.go            # Module parsing
│   │   └── convert.go            # HCL to ResourceChange conversion
│   ├── handlers/                 # Resource cost estimation handlers
│   │   ├── registry.go           # Handler registry
│   │   ├── interface.go          # Handler interface
│   │   ├── metadata.go           # Handler metadata
│   │   ├── unknown.go            # Unknown resource handler
│   │   ├── aws/                  # AWS resource handlers
│   │   │   ├── ec2.go
│   │   │   ├── rds.go
│   │   │   ├── s3.go
│   │   │   ├── ebs.go
│   │   │   ├── lambda.go
│   │   │   ├── dynamodb.go
│   │   │   ├── elb.go
│   │   │   ├── cloudfront.go
│   │   │   └── eks.go
│   │   ├── azure/                # Azure resource handlers
│   │   │   ├── vm.go
│   │   │   ├── storage.go
│   │   │   ├── aks.go
│   │   │   ├── appservice.go
│   │   │   ├── sql.go
│   │   │   └── cosmosdb.go
│   │   └── gcp/                  # GCP resource handlers
│   │       ├── compute.go
│   │       ├── storage.go
│   │       ├── gke.go
│   │       ├── cloudrun.go
│   │       ├── cloudsql.go
│   │       └── bigquery.go
│   ├── pricing/                  # Pricing data management
│   │   ├── aws/                  # AWS Pricing API integration
│   │   ├── azure/                # Azure Retail Prices API integration
│   │   ├── gcp/                  # GCP Cloud Billing API integration
│   │   ├── bundled/              # Bundled pricing data (embedded in binary)
│   │   ├── cache/                # SQLite cache implementation
│   │   ├── lookup/               # Pricing lookup engine
│   │   ├── offline/              # Offline operation support
│   │   ├── sync/                 # Sync orchestration
│   │   ├── storage/              # Artifact storage backends
│   │   ├── ondemand/             # On-demand API queries
│   │   └── pricing.go           # Core pricing types
│   ├── estimate/                 # Cost calculation and aggregation
│   │   ├── calculator.go        # Cost calculation engine
│   │   ├── confidence.go        # Confidence level calculation
│   │   └── types.go             # Domain types
│   ├── output/                   # Output formatters
│   │   ├── formatters.go        # Base formatter interface
│   │   ├── unified.go           # Unified formatter
│   │   ├── github.go           # GitHub PR comment formatter
│   │   ├── gitlab.go            # GitLab MR comment formatter
│   │   ├── azuredevops.go       # Azure DevOps PR comment formatter
│   │   ├── bitbucket.go         # Bitbucket PR comment formatter
│   │   └── jenkins.go           # Jenkins console output formatter
│   ├── github/                   # GitHub API integration
│   ├── gitlab/                   # GitLab API integration
│   ├── azuredevops/              # Azure DevOps API integration
│   ├── bitbucket/                # Bitbucket API integration
│   ├── jenkins/                  # Jenkins integration
│   ├── threshold/                # Cost threshold enforcement
│   ├── usage/                    # Usage-based cost modeling
│   └── config/                   # Configuration management
├── scripts/                      # Build and utility scripts
│   ├── bundle-pricing.go        # Script to bundle pricing data
│   └── check-docs.sh            # Documentation checker
├── test/                         # Test fixtures and integration tests
│   ├── fixtures/
│   │   ├── plans/               # Sample Terraform plan JSON files
│   │   └── hcl/                 # Sample HCL files
│   └── integration/             # Integration tests
├── .github/
│   └── workflows/
│       └── lint.yml            # CI/CD workflows
├── docs/                         # Documentation
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

### Resource Handler Interface

```go
// internal/handlers/handler.go
type ResourceHandler interface {
    // ResourceType returns Terraform resource type (e.g., "aws_instance")
    ResourceType() string
    
    // EstimateCost estimates cost for a resource
    EstimateCost(ctx context.Context, resource Resource, pricing PricingClient) (*Estimate, error)
    
    // UsageKeys returns keys for usage-based cost components
    UsageKeys() []string
}

// Example implementation
type EC2Handler struct{}

func (h *EC2Handler) ResourceType() string {
    return "aws_instance"
}

func (h *EC2Handler) EstimateCost(ctx context.Context, r Resource, p PricingClient) (*Estimate, error) {
    instanceType := r.GetString("instance_type")
    region := r.Provider.Region
    
    price, err := p.GetEC2Price(region, instanceType)
    if err != nil {
        return nil, err
    }
    
    return &Estimate{
        MonthlyCost: price * 730, // hours per month
        Confidence:  ConfidenceExact,
        Components: []Component{
            {Name: "Compute", MonthlyCost: price * 730},
        },
    }, nil
}
```

---

## Development Environment Setup

### Prerequisites

- Go 1.21+
- Terraform 1.5+ (for testing)
- SQLite3
- Cloud provider credentials (for pricing API access)

### Local Development Setup

```bash
# Clone repository
git clone https://github.com/raafeh/terraquote.git
cd terraquote

# Install dependencies
go mod download

# Run tests
go test ./...

# Build
go build -o bin/terraquote ./cmd/terraquote

# Initialize pricing cache
./bin/terraquote pricing sync --providers aws,azure,gcp

# Run on a Terraform plan
cd /path/to/terraform/project
terraform plan -out=plan.out
terraform show -json plan.out > plan.json
terraquote estimate plan.json
```

### Testing with Fixtures

```bash
# Create test plan
cd test/fixtures/plans/aws-simple
terraform init
terraform plan -out=plan.out
terraform show -json plan.out > plan.json

# Run estimate
go run ./cmd/terraquote estimate test/fixtures/plans/aws-simple/plan.json
```

---

## Production Deployment

### Distribution

**Primary: Pre-built Binaries**
```bash
# Download from GitHub Releases
curl -Lo terraquote https://github.com/raafeh/terraquote/releases/latest/download/terraquote-linux-amd64
chmod +x terraquote
sudo mv terraquote /usr/local/bin/
```

**Secondary: Go Install**
```bash
go install github.com/raafeh/terraquote/cmd/terraquote@latest
```

**Tertiary: Docker**
```bash
docker run --rm -v $(pwd):/workspace ghcr.io/raafeh/terraquote estimate /workspace/plan.json
```

### GitHub Action

```yaml
# .github/actions/terraquote/action.yml
name: 'terraquote Cost Estimate'
description: 'Estimate Terraform infrastructure costs'
inputs:
  working-directory:
    description: 'Terraform directory'
    default: '.'
  cost-threshold:
    description: 'Monthly cost increase threshold to fail'
    required: false

runs:
  using: 'composite'
  steps:
    - name: Setup terraquote
      shell: bash
      run: |
        curl -Lo /usr/local/bin/terraquote https://github.com/raafeh/terraquote/releases/latest/download/terraquote-linux-amd64
        chmod +x /usr/local/bin/terraquote

    - name: Generate Plan
      shell: bash
      working-directory: ${{ inputs.working-directory }}
      run: |
        terraform plan -out=plan.out
        terraform show -json plan.out > plan.json

    - name: Estimate Cost
      shell: bash
      working-directory: ${{ inputs.working-directory }}
      run: |
        terraquote estimate plan.json --format github >> $GITHUB_STEP_SUMMARY
```

### CI/CD Workflow Example

```yaml
# .github/workflows/cost-estimate.yml
name: Cost Estimate
on: [pull_request]

jobs:
  estimate:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      
      - uses: hashicorp/setup-terraform@v3
      
      - name: Terraform Init
        run: terraform init
        
      - name: Terraform Plan
        run: |
          terraform plan -out=plan.out
          terraform show -json plan.out > plan.json
          
      - name: Cost Estimate
        uses: raafeh/terraquote-action@v1
        with:
          plan-file: plan.json
          github-token: ${{ secrets.GITHUB_TOKEN }}
          cost-threshold: 500  # USD/month
```

---

## Testing Strategy

### Unit Tests
- HCL and JSON parsing
- Individual resource handlers
- Pricing calculations
- Output formatters

### Integration Tests
- Full estimate pipeline with fixture plans
- Pricing API integration (with mocks)
- CI/CD output verification

### Accuracy Tests
- Compare estimates with actual cloud bills
- Track estimate vs actual variance

---

## Success Metrics

| Metric | Target |
|--------|--------|
| Estimate time (50 resources) | < 10 seconds |
| AWS resource coverage | 80%+ of spend |
| Estimate accuracy | Within 10% of actual |
| GitHub Stars (6 months) | 400+ |

---

## Risk Assessment

| Risk | Probability | Impact | Mitigation |
|------|------------|--------|------------|
| Pricing API changes | Medium | Medium | Abstraction layer, tests |
| Estimate inaccuracy | Medium | High | Validation against bills |
| Missing resource types | High | Medium | Contribution guide, handlers |
| Performance with large plans | Medium | Medium | Caching, parallelization |

---

## Future Roadmap

**v1.1:**
- Kubernetes cost estimation (via Helm)
- Pulumi support

**v1.2:**
- Cost anomaly detection
- Slack notifications for large changes

**v2.0:**
- Web dashboard
- Organization-wide cost tracking
- Budget alerts integration
