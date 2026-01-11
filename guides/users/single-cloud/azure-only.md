# Azure-Only

## Steps

1. Azure pricing uses public API; credentials optional.
2. Prepare plan or HCL.
3. Run estimation:

```bash
./bin/terraquote estimate plan.json --format detailed
# or HCL
./bin/terraquote check . --format json
```

## Example

`examples/azure-only/main.tf` provisions a VM and storage.

```bash
terraform -chdir=guides/users/single-cloud/examples/azure-only init
terraform -chdir=guides/users/single-cloud/examples/azure-only plan -out=plan.out
terraform -chdir=guides/users/single-cloud/examples/azure-only show -json plan.out > plan.json
./bin/terraquote estimate guides/users/single-cloud/examples/azure-only/plan.json --format detailed
```

