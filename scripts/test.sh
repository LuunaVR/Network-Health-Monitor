#!/usr/bin/env bash
# Runs the Go test suite. Extra arguments are passed to go test, for
# example scripts/test.sh -race in CI.
set -euo pipefail
# shellcheck source=scripts/env.sh
. "$(dirname "$0")/env.sh"
cd "$NHM_ROOT"
go test -count=1 "$@" ./...
