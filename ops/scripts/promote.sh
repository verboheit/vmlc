#!/usr/bin/env bash
set -euo pipefail
if [[ $# -ne 1 || ! "$1" =~ ^[0-9]+$ ]]; then
  echo "Usage: mise run promote -- <successful-staging-run-id>" >&2
  exit 1
fi
gh workflow run server-deployment.yaml --ref main -f "staging_run_id=$1"
