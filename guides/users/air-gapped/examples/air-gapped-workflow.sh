#!/usr/bin/env bash
set -euo pipefail

# Online machine: sync and export
./bin/terraquote pricing sync --providers aws,azure,gcp --verbose
./bin/terraquote pricing export --file pricing-cache.tar.gz --compress

echo "Transfer pricing-cache.tar.gz and pricing-cache.tar.gz.metadata.json to the air-gapped environment."

# Air-gapped machine: import and verify
./bin/terraquote pricing import --file pricing-cache.tar.gz --force
./bin/terraquote pricing status --freshness-tolerance-days 60

# Run estimation offline
./bin/terraquote estimate plan.json --offline --format detailed
