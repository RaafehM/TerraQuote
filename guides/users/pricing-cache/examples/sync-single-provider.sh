#!/usr/bin/env bash
set -euo pipefail

provider="${1:-aws}"
region="${2:-us-east-1}"

./bin/terraquote pricing sync --providers "${provider}" --region "${region}" --incremental
./bin/terraquote pricing status
