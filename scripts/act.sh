#!/usr/bin/env bash
# Runs the GitHub Actions workflows locally with act. Needs a running Docker
# engine and at least one commit. act configuration, caches and artifacts
# stay in the workspace; Docker stores the runner image (see
# docs/development.md).
#
#   scripts/act.sh [act arguments]      defaults to the pull_request event
set -euo pipefail
# shellcheck source=scripts/env.sh
. "$(dirname "$0")/env.sh"
cd "$NHM_ROOT"
scripts/install-tools.sh act

runner_image=catthehacker/ubuntu:act-24.04
platform="-P ubuntu-24.04=$runner_image"

# An existing actrc stops act from prompting and writing one elsewhere.
mkdir -p "$XDG_CONFIG_HOME/act" "$NHM_CACHE/act" "$NHM_TMP/act-artifacts"
actrc="$XDG_CONFIG_HOME/act/actrc"
[ -f "$actrc" ] || printf '%s\n' "$platform" >"$actrc"

if [ "$#" -eq 0 ]; then
  set -- pull_request
fi
act "$@" \
  -P "ubuntu-24.04=$runner_image" \
  --action-cache-path "$NHM_CACHE/act/actions" \
  --cache-server-path "$NHM_CACHE/act/cache" \
  --artifact-server-path "$NHM_TMP/act-artifacts"
