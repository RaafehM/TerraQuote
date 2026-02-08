# Getting Started (Standalone)

Use this guide to run terraquote locally for the first time.

## Install or Build

```bash
git clone https://github.com/raafeh/terraquote.git
cd terraquote
go build -o bin/terraquote ./cmd/terraquote
```

## Prepare a Plan

```bash
terraform plan -out=plan.out
terraform show -json plan.out > plan.json
```

## Run an Estimate

```bash
./bin/terraquote estimate plan.json --format detailed
```

What you get:
- Fixed vs usage cost breakdown
- Confidence level per resource
- Threshold evaluation if flags are set

## Directly from HCL (No Plan)

Point terraquote at a directory containing your `.tf` files (e.g. current directory or a module path):

```bash
./bin/terraquote check . --var-file=prod.tfvars --format json
```

If the binary is in your PATH, you can run `terraquote` instead of `./bin/terraquote`.

## Prepare Pricing Cache (Recommended)

> **Note**: Before syncing pricing data, you'll need to configure cloud provider credentials. See the [Cloud Provider Credentials](credentials.md) guide for setup instructions.

```bash
./bin/terraquote pricing sync --providers aws,azure,gcp --verbose
./bin/terraquote pricing status
```

## Troubleshooting

- Missing prices: ensure pricing cache is synced or downloaded.
- Low confidence: provide variable files (`--var-file`) or overrides (`--var key=value`).
- Air-gapped: export pricing cache from a connected machine and import on the target (see `air-gapped/`).

