#!/usr/bin/env bash
# Reports known vulnerabilities in the Go toolchain and dependencies.
set -euo pipefail
# shellcheck source=scripts/env.sh
. "$(dirname "$0")/env.sh"
cd "$NHM_ROOT"
"$NHM_ROOT/scripts/install-tools.sh" govulncheck
govulncheck ./...
