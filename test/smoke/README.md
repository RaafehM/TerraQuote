# Smoke tests for TerraQuote

This directory contains a smoke-test harness that clones real Terraform repos, runs direct HCL checks and optional plan-based estimates, and validates monotonic cost changes across small/medium/large variable tiers.

## Prerequisites

- **Go** – to build `terraquote`
- **jq** – to parse JSON output from `terraquote check` and `terraquote estimate`
- **Terraform** (optional) – for plan-based checks; if missing or if credentials are not configured, the plan step is skipped with a clear message
- **bc** or **awk** (optional) – for float comparison in monotonic checks; script falls back to awk if `bc` is not available

## Directory layout

- **`scenarios.yaml`** – Defines all scenarios: repo URL, working directory, variable set name, and optional `allow_zero`. Edit this file to add or change scenarios.
- **`vars/<scenario_id>/`** – Tiered variable files: `small.tfvars`, `medium.tfvars`, `large.tfvars` for each scenario. These drive cost tiers for monotonic checks.
- **`tmp/`** – Cloned repos (created on first run). Safe to delete to re-clone.
- **`bin/`** – Built `terraquote` binary (created on first run).
- **`run.sh`** – Main script: builds terraquote, lists/runs scenarios, runs direct check and optional plan-based check.

## How to run

### Help

Show usage and options (only `help` or `?`):

```bash
./test/smoke/run.sh help
./test/smoke/run.sh ?
```

### Interactive (default)

From the repo root:

```bash
./test/smoke/run.sh
```

The script will:

1. Build terraquote into `test/smoke/bin/terraquote`.
2. Print a numbered list of scenarios.
3. Prompt you to choose one number, or `a` to run all.
4. For the selected scenario(s): clone the repo (if needed), run `terraquote check` with small/medium/large tfvars, assert monotonic cost (small ≤ medium ≤ large), then optionally run `terraform plan` + `terraquote estimate` if Terraform is available and credentials are configured.

### Single scenario

Run one scenario by id (builds then runs that scenario, e.g. for CI):

```bash
./test/smoke/run.sh teratrilogy
./test/smoke/run.sh multi-cloud-aws
```

To pre-select a scenario in interactive mode:

```bash
SMOKE_SCENARIO=multi-cloud-aws ./test/smoke/run.sh
```

### Run all scenarios

```bash
./test/smoke/run.sh
# At the prompt, type: a
```

Or pipe the selection:

```bash
echo a | ./test/smoke/run.sh
```

## What is tested

1. **Direct HCL check** – For each scenario, `terraquote check` is run against the scenario workdir with `--var-file` for small, medium, and large. Output is parsed for `total_cost` and `confidence`. If all three tiers report zero cost, the scenario fails unless it has `allow_zero: true` in `scenarios.yaml` (and confidence is `exact`). Monotonic check: small ≤ medium ≤ large (equality is allowed for storage-only or single-tier scenarios).
2. **Plan-based check (optional)** – If `terraform` is in PATH, the script runs `terraform init` (with `-backend=false`), then `terraform plan` with the small tier tfvars. If plan succeeds, it runs `terraform show -json` and `terraquote estimate` on the plan file and reports total cost and confidence. If plan fails (e.g. missing credentials), the step is skipped with a clear message; no failure.

## Adding a new scenario

1. Add an entry under `scenarios` in `scenarios.yaml` with `id`, `name`, `repo`, `dir`, and `vars_dir`. Add `allow_zero: true` (before `vars_dir`) for scenarios that are free-tier or not yet fully costed and may legitimately report zero cost for all tiers.
2. Create `vars/<vars_dir>/small.tfvars`, `medium.tfvars`, and `large.tfvars` with variables that the repo expects. Prefer variables that change cost (instance type, node count, disk size) so that small ≤ medium ≤ large holds.
3. Re-run the interactive script; the new scenario will appear in the list.

## Enabling plan-based checks

Plan-based checks require:

- Terraform installed and in PATH.
- For AWS: `AWS_ACCESS_KEY_ID` / `AWS_SECRET_ACCESS_KEY` or `~/.aws/credentials`.
- For Azure: `ARM_CLIENT_ID`, `ARM_CLIENT_SECRET`, `ARM_SUBSCRIPTION_ID`, `ARM_TENANT_ID` or Azure CLI login.
- For GCP: `GOOGLE_APPLICATION_CREDENTIALS` or `gcloud auth application-default login`.

If any of these are missing, the script skips the plan step for that scenario and continues. No credentials are required for direct HCL checks.

## Changelog / Notes

- **HCL nested blocks:** Direct check parses resources with nested blocks (e.g. `root_block_device`, `boot_disk`, `dynamic "ingress"`) using a resource block schema; attributes are extracted via `PartialContent` so instance types and other cost-relevant attributes are available.
- **Confidence:** When all variables are resolved and every resource has a handler (including free resources like `aws_default_vpc`, `aws_default_subnet`), overall confidence is reported as `exact`; otherwise it may be `estimate` or `unknown`.
- **Free resource handlers:** Handlers for `aws_default_vpc` and `aws_default_subnet` return $0 with `ConfidenceExact` so multi-cloud repos using default VPC/subnet do not drag overall confidence to `unknown`.
- **allow_zero:** Scenarios that only use free or low-cost resources (e.g. S3 buckets, Azure Storage, GCS, VNet, RG) or whose handlers do not yet return non-zero costs can set `allow_zero: true` so the direct check passes when all tiers are zero and confidence is `exact`. This keeps all scenarios “working” while handlers are extended later.
- **Sanity check (binarythistle-aws):** The Terraform-Multi-Cloud Listener AWS scenario creates billable resources (NAT gateways, ALB, ECS Fargate). It was returning $0 because: (1) several AWS handlers existed in code but were not registered in the check command (NAT gateway, Internet gateway, ECS cluster/service/task definition); (2) HCL uses the legacy resource type `aws_alb` while the handler was registered as `aws_lb`—registry fallback now maps `aws_alb` → `aws_lb`; (3) the parser schema did not include `launch_type`, `load_balancer_type`, or ECS attributes, so handlers received incomplete config; (4) ECS service cost needs CPU/memory from the task definition—a post-pass now merges task definition cpu/memory into the service when there is a single task def. With these fixes, binarythistle-aws reports ~$82/month (NAT gateways + ALB; Fargate adds cost when pricing data is available).
