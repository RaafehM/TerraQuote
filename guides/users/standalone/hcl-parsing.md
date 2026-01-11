# Direct HCL Parsing (No Plan)

Estimate costs directly from `.tf` files without running `terraform plan`.

## Steps

1. Point terraquote at a directory or file:
   ```bash
   ./bin/terraquote check .
   ```
2. Improve confidence with variables:
   ```bash
   ./bin/terraquote check . \
     --var-file=prod.tfvars \
     --var-file=shared.tfvars \
     --var="instance_type=t3.medium"
   ```
3. Control scope and output:
   - `--include-modules=false` to skip local modules
   - `--format json` or `--format detailed`
   - `--output costs.txt` to write to a file

## Examples

- `standalone/examples/multi-resource/main.tf` — multi-service stack.
- `standalone/examples/with-variables/` — variables + tfvars example.

Run:

```bash
./bin/terraquote check guides/users/standalone/examples/with-variables --format json
```

