# Setup (Multicloud)

## Pricing Data

```bash
./bin/terraquote pricing sync --providers aws,azure,gcp --verbose
./bin/terraquote pricing status
```

## Estimation Approaches

- Plan-based: one combined `plan.json` covering all providers.
- HCL-based: point `terraquote check` at the folder containing all `.tf` files.

## Command Examples

```bash
# Plan-based
./bin/terraquote estimate plan.json --format detailed

# HCL-based
./bin/terraquote check guides/users/multicloud/examples/multicloud --format json
```

