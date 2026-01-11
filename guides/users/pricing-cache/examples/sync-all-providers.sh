#!/usr/bin/env bash
set -euo pipefail

./bin/terraquote pricing sync --providers aws,azure,gcp --verbose
./bin/terraquote pricing status --freshness-tolerance-days 45
