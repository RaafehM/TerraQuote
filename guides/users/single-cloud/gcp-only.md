# GCP-Only

## Steps

1. Set `GCP_PROJECT_ID` for pricing sync if needed.
2. Prepare plan or HCL.
3. Run estimation:

```bash
./bin/terraquote estimate plan.json --format detailed
# or HCL
./bin/terraquote check . --format json
```

## Example

`examples/gcp-only/main.tf` provisions a compute instance and storage bucket.

```bash
terraform -chdir=guides/users/single-cloud/examples/gcp-only init
terraform -chdir=guides/users/single-cloud/examples/gcp-only plan -out=plan.out
terraform -chdir=guides/users/single-cloud/examples/gcp-only show -json plan.out > plan.json
./bin/terraquote estimate guides/users/single-cloud/examples/gcp-only/plan.json --format detailed
```

