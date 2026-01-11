# Standalone Scenarios

Run terraquote locally against Terraform plans or HCL. Use these guides for quick, single-machine workflows.

- [Basic Estimation](basic-estimation.md) — Plan-based estimation.
- [HCL Parsing](hcl-parsing.md) — Estimate directly from `.tf` without `terraform plan`.
- Examples live in `examples/` for immediate testing.

## Quick Commands

```bash
# Plan-based
./bin/terraquote estimate plan.json --format detailed

# HCL-based
./bin/terraquote check . --var-file=prod.tfvars --format json
```

