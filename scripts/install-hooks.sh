#!/usr/bin/env bash
# Points this clone at the repository hooks. Changes only the local
# repository configuration.
set -euo pipefail
cd "$(dirname "$0")/.."
git config core.hooksPath .githooks
echo "hooks enabled: .githooks"
