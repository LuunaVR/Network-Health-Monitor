#!/usr/bin/env bash
# Builds pinned development tools into .tools/bin. Go module checksums are
# verified against the Go checksum database. Used locally and in CI.
#
#   scripts/install-tools.sh [tool ...]
set -euo pipefail
# shellcheck source=scripts/env.sh
. "$(dirname "$0")/env.sh"

declare -A packages=(
  [gitleaks]=github.com/zricethezav/gitleaks/v8@v8.30.1
  [actionlint]=github.com/rhysd/actionlint/cmd/actionlint@v1.7.12
  [act]=github.com/nektos/act@v0.2.99
  [govulncheck]=golang.org/x/vuln/cmd/govulncheck@v1.10.0
)

# Python packages, installed into .tools/venv.
declare -A python_packages=(
  [shellcheck]=shellcheck-py==0.11.0.1
)

if [ "$#" -eq 0 ]; then
  set -- gitleaks actionlint govulncheck shellcheck act
fi

install_python() {
  local tool=$1 package=$2 stamp="$NHM_TOOLS/bin/.$1.version" python
  if [ -f "$stamp" ] && [ "$(cat "$stamp")" = "$package" ]; then
    return
  fi
  python=$(command -v python3 || command -v python)
  if [ ! -d "$NHM_TOOLS/venv" ]; then
    "$python" -m venv "$NHM_TOOLS/venv"
  fi
  echo "installing $package"
  "$python" -m pip --python "$NHM_TOOLS/venv" install --quiet "$package"
  printf '%s\n' "$package" >"$stamp"
}

for tool in "$@"; do
  if [ -n "${python_packages[$tool]:-}" ]; then
    install_python "$tool" "${python_packages[$tool]}"
    continue
  fi
  package=${packages[$tool]:-}
  if [ -z "$package" ]; then
    echo "unknown tool: $tool" >&2
    exit 2
  fi
  # Rebuild when the pinned toolchain changes so the tools can load the code.
  stamp="$NHM_TOOLS/bin/.$tool.version"
  built="$package $GOTOOLCHAIN"
  if [ -f "$stamp" ] && [ "$(cat "$stamp")" = "$built" ]; then
    continue
  fi
  echo "installing $package"
  go install "$package"
  printf '%s\n' "$built" >"$stamp"
done
