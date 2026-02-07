#!/usr/bin/env bash
# Smoke test runner for TerraQuote: clone repos, run direct HCL check and optional plan-based check.
# Usage: ./run.sh [scenario_id]   or   ./run.sh   (interactive, no build)   or   ./run.sh -h|help|?
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
SMOKE_DIR="$SCRIPT_DIR"
TMP_DIR="$SMOKE_DIR/tmp"
VARS_DIR="$SMOKE_DIR/vars"
BIN_DIR="$SMOKE_DIR/bin"
TERRAQUOTE_BIN="$BIN_DIR/terraquote"
SCENARIOS_YAML="$SMOKE_DIR/scenarios.yaml"

print_help() {
  cat <<'EOF'
Smoke test runner for TerraQuote

Usage:
  ./run.sh              Build terraquote, then interactive: list scenarios, choose one or run all.
  ./run.sh <scenario>   Build and run a single scenario by id.
  ./run.sh help   or   ./run.sh ?   Show this help.

Examples:
  ./run.sh                  # Build, then pick scenario from menu
  ./run.sh teratrilogy      # Build and run teratrilogy scenario
  SMOKE_SCENARIO=multi-cloud-aws ./run.sh   # Build, then interactive with pre-selected scenario

Prerequisites: Go, jq. Optional: Terraform, bc/awk (for monotonic checks).
EOF
}

# Parse scenarios.yaml into arrays: ID, NAME, REPO, DIR, VARS_DIR, ALLOW_ZERO
parse_scenarios() {
  local yaml="$1"
  local in_block=0
  local id="" name="" repo="" dir="" vardir="" allowzero="0" provider_inject=""
  SCENARIO_IDS=()
  SCENARIO_NAMES=()
  SCENARIO_REPOS=()
  SCENARIO_DIRS=()
  SCENARIO_VARS_DIRS=()
  SCENARIO_ALLOW_ZERO=()
  SCENARIO_PROVIDER_INJECT=()
  trim_quotes() { echo "$1" | sed 's/^[" ]*//;s/[" ]*$//'; }
  while IFS= read -r line; do
    if [[ "$line" =~ ^[[:space:]]*-[[:space:]]+id:[[:space:]]+(.+)$ ]]; then
      in_block=1
      id="$(trim_quotes "${BASH_REMATCH[1]}")"
      name=""; repo=""; dir=""; vardir=""; allowzero="0"; provider_inject=""
    elif [[ $in_block -eq 1 ]]; then
      if [[ "$line" =~ ^[[:space:]]*name:[[:space:]]+(.+)$ ]]; then
        name="$(trim_quotes "${BASH_REMATCH[1]}")"
      elif [[ "$line" =~ ^[[:space:]]*repo:[[:space:]]+(.+)$ ]]; then
        repo="$(trim_quotes "${BASH_REMATCH[1]}")"
      elif [[ "$line" =~ ^[[:space:]]*dir:[[:space:]]+(.+)$ ]]; then
        dir="$(trim_quotes "${BASH_REMATCH[1]}")"
      elif [[ "$line" =~ ^[[:space:]]*allow_zero:[[:space:]]*(.+)$ ]]; then
        local val
        val="$(trim_quotes "${BASH_REMATCH[1]}")"
        [[ "$val" == "true" || "$val" == "yes" || "$val" == "1" ]] && allowzero="1" || allowzero="0"
      elif [[ "$line" =~ ^[[:space:]]*provider_inject:[[:space:]]+(.+)$ ]]; then
        provider_inject="$(trim_quotes "${BASH_REMATCH[1]}")"
      elif [[ "$line" =~ ^[[:space:]]*vars_dir:[[:space:]]+(.+)$ ]]; then
        vardir="$(trim_quotes "${BASH_REMATCH[1]}")"
        if [[ -n "$id" && -n "$repo" && -n "$vardir" ]]; then
          SCENARIO_IDS+=( "$id" )
          SCENARIO_NAMES+=( "$name" )
          SCENARIO_REPOS+=( "$repo" )
          SCENARIO_DIRS+=( "${dir:-.}" )
          SCENARIO_VARS_DIRS+=( "$vardir" )
          SCENARIO_ALLOW_ZERO+=( "$allowzero" )
          SCENARIO_PROVIDER_INJECT+=( "$provider_inject" )
        fi
        in_block=0
      fi
    fi
  done < "$yaml"
}

# Write a minimal provider block so terraform plan can run (region/project only; creds may still be required).
inject_provider_block() {
  local workdir="$1"
  local provider_type="$2"
  [[ -z "$provider_type" ]] && return 0
  local file="$workdir/_smoke_provider.tf"
  case "$provider_type" in
    aws)
      printf '%s\n' 'provider "aws" { region = "us-east-1" }' > "$file"
      ;;
    azurerm)
      printf '%s\n' 'provider "azurerm" {' '  features {}' '}' > "$file"
      ;;
    google)
      printf '%s\n' 'provider "google" { project = "smoke-test" }' > "$file"
      ;;
    *)
      echo "WARN: unknown provider_inject=$provider_type, skipping" >&2
      return 0
      ;;
  esac
  echo "  Injected $file for provider $provider_type"
}

# Clone name from repo URL (e.g. https://github.com/org/repo.git -> repo)
clone_name() {
  local url="$1"
  local base
  base="$(basename "$url")"
  echo "${base%.git}"
}

# Build terraquote binary.
build_terraquote() {
  echo "Building terraquote..."
  (cd "$REPO_ROOT" && go build -o "$TERRAQUOTE_BIN" ./cmd/terraquote)
  echo "Built: $TERRAQUOTE_BIN"
}

# Ensure repo is cloned under TMP_DIR; return path to repo root.
ensure_cloned() {
  local repo_url="$1"
  local name
  name="$(clone_name "$repo_url")"
  local dest="$TMP_DIR/$name"
  if [[ ! -d "$dest" ]]; then
    echo "Cloning $repo_url into $dest..." >&2
    git clone --depth 1 "$repo_url" "$dest"
  fi
  echo "$dest"
}

# Run direct HCL check and assert monotonic costs; optionally run plan + estimate.
# allow_zero: "1" = pass when all tiers are zero if confidence=exact (free-tier or not yet costed).
run_scenario() {
  local id="$1"
  local name="$2"
  local repo_url="$3"
  local dir="$4"
  local vars_dir="$5"
  local allow_zero="${6:-0}"
  local provider_inject="${7:-}"
  local repo_root
  repo_root="$(ensure_cloned "$repo_url")"
  local workdir="$repo_root/$dir"
  if [[ ! -d "$workdir" ]]; then
    echo "ERROR: workdir not found: $workdir"
    return 1
  fi
  local var_base="$VARS_DIR/$vars_dir"
  echo "========== Scenario: $name (id=$id) =========="
  echo "Workdir: $workdir"

  # 1) Direct HCL check with small, medium, large
  local tier small_cost medium_cost large_cost last_confidence
  small_cost=""; medium_cost=""; large_cost=""; last_confidence=""

  for tier in small medium large; do
    local tfvars="$var_base/$tier.tfvars"
    if [[ ! -f "$tfvars" ]]; then
      echo "WARN: $tfvars not found; skipping tier $tier"
      continue
    fi
    echo "--- Direct check ($tier) ---"
    local outfile="$TMP_DIR/out_${tier}_$$.json"
    if ! "$TERRAQUOTE_BIN" check "$workdir" --var-file="$tfvars" --format json 2>/dev/null > "$outfile"; then
      echo "FAIL: terraquote check failed for $tier"
      rm -f "$outfile" 2>/dev/null || true
      return 1
    fi
    local cost conf
    cost="$(jq -r '.total_cost' "$outfile")"
    conf="$(jq -r '.confidence' "$outfile")"
    last_confidence="$conf"
    echo "  total_cost=$cost confidence=$conf"
    case "$tier" in
      small) small_cost="$cost" ;;
      medium) medium_cost="$cost" ;;
      large) large_cost="$cost" ;;
    esac
    rm -f "$outfile" 2>/dev/null || true
  done

  # Fail if all costs are zero (smoke scenarios are expected to have cost or differentiated tiers).
  if [[ -n "${small_cost:-}" && -n "${medium_cost:-}" && -n "${large_cost:-}" ]]; then
    local all_zero=0
    if [[ "$small_cost" == "0" || "$small_cost" == "0.0" || "$small_cost" == "null" ]]; then
      if [[ "$medium_cost" == "0" || "$medium_cost" == "0.0" || "$medium_cost" == "null" ]]; then
        if [[ "$large_cost" == "0" || "$large_cost" == "0.0" || "$large_cost" == "null" ]]; then
          all_zero=1
        fi
      fi
    fi
    if [[ $all_zero -eq 1 ]]; then
      if [[ "$allow_zero" == "1" && "${last_confidence:-}" == "exact" ]]; then
        echo "PASS: direct check (all tiers zero; allow_zero=true, confidence=exact)"
      else
        echo "FAIL: direct check produced zero cost for all tiers (expected non-zero cost or tier differentiation; confidence=${last_confidence:-unknown})"
        return 1
      fi
    fi
  fi

  # Monotonic check: small <= medium <= large (allow equal for storage-only scenarios)
  if [[ -n "${small_cost:-}" && -n "${medium_cost:-}" && -n "${large_cost:-}" && "$small_cost" != "null" && "$medium_cost" != "null" && "$large_cost" != "null" ]]; then
    local ok=1
    if command -v bc &>/dev/null; then
      [[ "$(echo "$small_cost <= $medium_cost" | bc 2>/dev/null)" -eq 1 ]] || ok=0
      [[ "$(echo "$medium_cost <= $large_cost" | bc 2>/dev/null)" -eq 1 ]] || ok=0
    else
      [[ "$(awk "BEGIN { print ($small_cost <= $medium_cost && $medium_cost <= $large_cost) ? 1 : 0 }")" -eq 1 ]] || ok=0
    fi
    if [[ $ok -eq 1 ]]; then
      echo "PASS: monotonic (small=$small_cost <= medium=$medium_cost <= large=$large_cost)"
    else
      echo "FAIL: monotonic check failed (small=$small_cost medium=$medium_cost large=$large_cost)"
      return 1
    fi
  else
    echo "PASS: direct check completed (single or partial tiers)"
  fi

  # 2) Optional plan-based check (if terraform and credentials available)
  echo "--- Plan-based check (optional) ---"
  if ! command -v terraform &>/dev/null; then
    echo "SKIP: terraform not in PATH"
    echo ""
    return 0
  fi
  inject_provider_block "$workdir" "$provider_inject"
  local plan_out="$TMP_DIR/plan_$$.out"
  local plan_json="$TMP_DIR/plan_$$.json"
  local plan_err="$TMP_DIR/plan_err_$$.txt"
  local small_tfvars="$var_base/small.tfvars"
  (cd "$workdir" && terraform init -input=false -backend=false 2>/dev/null) || true
  if (cd "$workdir" && terraform plan -var-file="$small_tfvars" -out="$plan_out" -input=false 2>"$plan_err"); then
    (cd "$workdir" && terraform show -json "$plan_out" > "$plan_json")
    local est_json="$TMP_DIR/estimate_$$.json"
    if "$TERRAQUOTE_BIN" estimate "$plan_json" --format json 2>/dev/null > "$est_json"; then
      local plan_cost plan_conf
      plan_cost="$(jq -r '.total_cost' "$est_json")"
      plan_conf="$(jq -r '.confidence' "$est_json")"
      echo "  plan total_cost=$plan_cost confidence=$plan_conf"
      if [[ "$plan_cost" != "0" && "$plan_cost" != "null" ]]; then
        echo "PASS: plan-based estimate non-zero"
      fi
    else
      echo "WARN: terraquote estimate failed (plan JSON may be unsupported)"
    fi
    rm -f "$est_json" 2>/dev/null || true
  else
    echo "SKIP: terraform plan failed (credentials or provider config may be missing)"
    if [[ -s "$plan_err" ]]; then
      echo "  Terraform error:"
      head -15 "$plan_err" | sed 's/^/  /'
    fi
  fi
  rm -f "$plan_out" "$plan_json" "$plan_err" 2>/dev/null || true
  echo ""
  return 0
}

# Interactive: list scenarios and run selected.
run_interactive() {
  parse_scenarios "$SCENARIOS_YAML"
  local n=${#SCENARIO_IDS[@]}
  echo "Smoke test scenarios:"
  for (( i=0; i<n; i++ )); do
    echo "  $((i+1))) ${SCENARIO_IDS[$i]}: ${SCENARIO_NAMES[$i]}"
  done
  echo "  a) Run all"
  echo ""
  if [[ -n "${SMOKE_SCENARIO:-}" ]]; then
    local sel="$SMOKE_SCENARIO"
    echo "Using SMOKE_SCENARIO=$sel"
  else
    read -r -p "Select scenario (1-$n or a): " sel
  fi
  if [[ "$sel" == "a" || "$sel" == "A" ]]; then
    for (( i=0; i<n; i++ )); do
      run_scenario "${SCENARIO_IDS[$i]}" "${SCENARIO_NAMES[$i]}" "${SCENARIO_REPOS[$i]}" "${SCENARIO_DIRS[$i]}" "${SCENARIO_VARS_DIRS[$i]}" "${SCENARIO_ALLOW_ZERO[$i]:-0}" "${SCENARIO_PROVIDER_INJECT[$i]:-}" || true
    done
  else
    local idx=$((sel - 1))
    if [[ $idx -lt 0 || $idx -ge n ]]; then
      echo "Invalid selection"
      exit 1
    fi
    run_scenario "${SCENARIO_IDS[$idx]}" "${SCENARIO_NAMES[$idx]}" "${SCENARIO_REPOS[$idx]}" "${SCENARIO_DIRS[$idx]}" "${SCENARIO_VARS_DIRS[$idx]}" "${SCENARIO_ALLOW_ZERO[$idx]:-0}" "${SCENARIO_PROVIDER_INJECT[$idx]:-}"
  fi
}

# Single scenario by id.
run_by_id() {
  local want_id="$1"
  parse_scenarios "$SCENARIOS_YAML"
  local n=${#SCENARIO_IDS[@]}
  for (( i=0; i<n; i++ )); do
    if [[ "${SCENARIO_IDS[$i]}" == "$want_id" ]]; then
      run_scenario "${SCENARIO_IDS[$i]}" "${SCENARIO_NAMES[$i]}" "${SCENARIO_REPOS[$i]}" "${SCENARIO_DIRS[$i]}" "${SCENARIO_VARS_DIRS[$i]}" "${SCENARIO_ALLOW_ZERO[$i]:-0}" "${SCENARIO_PROVIDER_INJECT[$i]:-}"
      return
    fi
  done
  echo "Scenario not found: $want_id"
  exit 1
}

if ! command -v jq &>/dev/null; then
  echo "ERROR: jq is required for parsing JSON output. Install jq and re-run."
  exit 1
fi
mkdir -p "$TMP_DIR" "$BIN_DIR"

# Help: only "help" or "?"
if [[ $# -ge 1 ]]; then
  case "$1" in
    help|\?) print_help; exit 0 ;;
  esac
fi

if [[ $# -ge 1 ]]; then
  # Single scenario: build then run.
  build_terraquote
  run_by_id "$1"
else
  # No args: build then interactive.
  build_terraquote
  run_interactive
fi
