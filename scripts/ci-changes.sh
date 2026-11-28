#!/usr/bin/env bash
# Prints "go=true" when Go code, scripts or workflows changed in the range,
# so expensive optional jobs can be skipped for documentation changes.
# Mandatory privacy and secret scans never depend on this result.
set -euo pipefail
cd "$(dirname "$0")/.."
# shellcheck source=scripts/ci-range.sh
. scripts/ci-range.sh

if [ -z "$NHM_BASE" ]; then
  echo "go=true"
  exit 0
fi
if git diff --name-only "$NHM_BASE" "$NHM_HEAD" |
  grep -qvE '^(docs/.*|[^/]*\.md)$'; then
  echo "go=true"
else
  echo "go=false"
fi
