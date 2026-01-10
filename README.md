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

### In Progress

- Core cost estimation (Epic 1)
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
│   │   ├── sync/            # Sync orchestration
│   │   ├── storage/         # Artifact storage backends
│   │   └── ondemand/        # On-demand API queries
│   └── parser/              # Terraform plan parsing (planned)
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
