# Basic Estimation (Plan-Based)

Estimate costs from a Terraform plan JSON file.

## Steps

1. Generate a plan and JSON:
   ```bash
   terraform plan -out=plan.out
   terraform show -json plan.out > plan.json
   ```
2. Run terraquote:
   ```bash
   ./bin/terraquote estimate plan.json --format detailed
   ```
3. Optional flags:
   - `--usage-profile low|medium|high`
   - `--usage-file usage.yaml --usage-profile profileName`
   - `--threshold-monthly 500 --threshold-action warn`
   - `--format github --output summary.md`

## Example

Use the sample at `standalone/examples/simple-ec2/main.tf`:

```bash
terraform -chdir=guides/users/standalone/examples/simple-ec2 init
terraform -chdir=guides/users/standalone/examples/simple-ec2 plan -out=plan.out
terraform -chdir=guides/users/standalone/examples/simple-ec2 show -json plan.out > plan.json
./bin/terraquote estimate guides/users/standalone/examples/simple-ec2/plan.json --format detailed
```

