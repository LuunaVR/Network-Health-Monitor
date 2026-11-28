#!/usr/bin/env bash
# Full local validation to run before requesting commit approval. The same
# scripts run in CI.
set -euo pipefail
scripts=$(cd "$(dirname "$0")" && pwd)
# shellcheck source=scripts/env.sh
. "$scripts/env.sh"
cd "$NHM_ROOT"

step() { printf '\n== %s\n' "$1"; }

step "lint" && scripts/lint.sh
step "tests" && scripts/test.sh
step "vulnerabilities" && scripts/vulncheck.sh
step "version" && go run ./tools/repocheck version
step "privacy" && scripts/privacy-scan.sh worktree
printf '\nall checks passed\n'
