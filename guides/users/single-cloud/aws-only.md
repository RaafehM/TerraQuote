# AWS-Only

## Steps

1. Ensure AWS credentials are available (env vars, profile, or instance role).
2. Prepare a plan or use HCL directly.
3. Run estimation:

```bash
./bin/terraquote estimate plan.json --format detailed
# or directly from HCL
./bin/terraquote check . --format json
```

## Example

`examples/aws-only/main.tf` provisions EC2, EBS, and S3.

```bash
terraform -chdir=guides/users/single-cloud/examples/aws-only init
terraform -chdir=guides/users/single-cloud/examples/aws-only plan -out=plan.out
terraform -chdir=guides/users/single-cloud/examples/aws-only show -json plan.out > plan.json
./bin/terraquote estimate guides/users/single-cloud/examples/aws-only/plan.json --format detailed
```

