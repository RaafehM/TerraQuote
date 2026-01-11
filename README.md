# terraquote

**Terraform cost estimation tool for AWS, Azure, and GCP**

terraquote is a CLI tool that parses Terraform plans and estimates cloud infrastructure costs across AWS, Azure, and GCP. The tool integrates with CI/CD pipelines to provide cost visibility before infrastructure deployment, preventing cost surprises.

## Status

**Current Version:** 0.1.0  
**Status:** Early Development

### Completed Features

✅ **Pricing Data Sync (US-5.1)** - Complete
- SQLite-based pricing cache with version tracking
- AWS, Azure, and GCP API integration
- Sync orchestration with parallel execution
- Incremental sync capabilities
- Data validation system
- Artifact storage (local, S3, GitHub Releases)
- Cache upload/download for CI/CD
- On-demand API query fallback
- CLI commands: `pricing sync`, `pricing status`, `pricing download`, `pricing upload`

✅ **Core Cost Estimation (US-1.1)** - Complete
- Terraform plan JSON parsing (format versions 0.1 and 0.2)
- Resource change extraction
- Pricing lookup engine with cache and API fallback
- Resource handler framework with registry
- AWS handlers: EC2, S3, RDS
- Azure handlers: VM, Storage
- GCP handlers: Compute Engine, Cloud Storage
- Cost calculation and aggregation
- Output formatters: table, JSON, detailed
- Unknown resource handling (graceful degradation)
- Comprehensive error handling with structured error types
- CLI command: `estimate [plan-file]` with `--format`, `--output`, `--verbose` flags

✅ **Pre-Commit Cost Check (US-1.2)** - Complete
- HCL v2 parser integration for direct Terraform file parsing
- Variable resolution engine with precedence (overrides > .tfvars > defaults)
- Expression evaluation (variables, arithmetic, conditionals, count, for_each)
- Local module parsing with cycle detection
- HCL to ResourceChange conversion integrated with estimation engine
- Confidence level calculation based on variable resolution
- CLI command: `check [path]` with `--var-file`, `--var`, `--include-modules`, `--format`, `--output` flags

### In Progress

- Resource type coverage expansion (US-1.3)
- Usage-based cost modeling (US-1.4)
- CI/CD integration (Epic 2)

## Quick Start

### Installation

```bash
# Build from source
go build -o bin/terraquote ./cmd/terraquote
```

### Usage

```bash
# Sync pricing data from cloud provider APIs
terraquote pricing sync --providers aws,azure,gcp

# Check pricing cache status
terraquote pricing status

# Download pricing cache from artifact storage
terraquote pricing download --storage-type local

# Upload pricing cache to artifact storage
terraquote pricing upload --storage-type local

# Estimate costs from a Terraform plan
terraform plan -out=plan.out
terraform show -json plan.out > plan.json
terraquote estimate plan.json

# Estimate with different output formats
terraquote estimate plan.json --format json
terraquote estimate plan.json --format detailed
terraquote estimate plan.json --output costs.txt

# Estimate costs directly from Terraform HCL files (no terraform plan needed)
terraquote check .

# Check with variable files
terraquote check . --var-file=production.tfvars

# Check with variable overrides
terraquote check . --var="instance_type=t3.large" --var="region=us-west-2"

# Check with different output formats
terraquote check . --format json
terraquote check . --format detailed --output costs.txt
```

## Project Structure

```
terraquote/
├── cmd/terraquote/          # CLI application
├── internal/
│   ├── pricing/             # Pricing data management
│   │   ├── aws/             # AWS Pricing API integration
│   │   ├── azure/           # Azure Retail Prices API integration
│   │   ├── gcp/             # GCP Cloud Billing API integration
│   │   ├── cache/           # SQLite cache implementation
│   │   ├── lookup/          # Pricing lookup engine
│   │   ├── sync/            # Sync orchestration
│   │   ├── storage/         # Artifact storage backends
│   │   └── ondemand/        # On-demand API queries
│   ├── parser/              # Terraform plan and HCL file parsing
│   ├── handlers/            # Resource cost estimation handlers
│   │   ├── aws/             # AWS resource handlers (EC2, S3, RDS)
│   │   ├── azure/           # Azure resource handlers (VM, Storage)
│   │   ├── gcp/             # GCP resource handlers (Compute, Storage)
│   │   └── unknown.go       # Unknown resource handler
│   ├── estimate/            # Cost calculation and aggregation
│   └── output/              # Output formatters (table, JSON, detailed)
├── pkg/                      # Public API (planned)
├── test/                     # Test fixtures and integration tests
└── docs/                     # Documentation
```

## Development

### Prerequisites

- Go 1.21 or later
- AWS credentials (for AWS sync)
- Azure credentials (optional, for Azure sync)
- GCP credentials (for GCP sync)

### Building

```bash
# Build binary
go build -o bin/terraquote ./cmd/terraquote

# Run tests
go test ./...

# Run tests with coverage
go test ./... -cover
```

### Testing

```bash
# Run all tests
go test ./...

# Run integration tests
go test ./test/integration/... -tags=integration

# Run tests with coverage
go test ./... -cover
```

### Code Quality and Documentation

```bash
# Install development tools (golangci-lint, goimports)
make install-tools

# Run all linters (including documentation checks)
make lint

# Check for missing documentation
make check-docs

# Run only documentation linters
make lint-docs

# Format code
make format
```

**Note:** Documentation is mandatory. All exported functions, types, and methods must have godoc comments. Missing documentation will cause CI to fail. See `docs/guides/development/documentation-template.md` for examples.

## Documentation

- [Project Documentation](docs/README.md)
- [Getting Started Guide](docs/GETTING-STARTED.md)
- [Development Guide](docs/guides/development/)
- [Architecture Documentation](docs/architecture/)

## License

See [LICENSE](LICENSE) file for details.
