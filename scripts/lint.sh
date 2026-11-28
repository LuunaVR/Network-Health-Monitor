#!/usr/bin/env bash
# Formatting, static checks, shell syntax and workflow lint.
set -euo pipefail
# shellcheck source=scripts/env.sh
. "$(dirname "$0")/env.sh"
cd "$NHM_ROOT"
"$NHM_ROOT/scripts/install-tools.sh" actionlint shellcheck

mapfile -d '' go_files < <(git ls-files -z --cached --others --exclude-standard -- '*.go')
if [ "${#go_files[@]}" -gt 0 ]; then
  unformatted=$(gofmt -l "${go_files[@]}")
  if [ -n "$unformatted" ]; then
    echo "gofmt needed:" >&2
    echo "$unformatted" >&2
    exit 1
  fi
fi
go vet ./...

mapfile -d '' shell_files < <(git ls-files -z --cached --others --exclude-standard -- '*.sh' '.githooks/*')
for f in "${shell_files[@]}"; do
  bash -n "$f"
done
if [ "${#shell_files[@]}" -gt 0 ]; then
  shellcheck --external-sources "${shell_files[@]}"
fi

# Scripts and hooks must stay executable on Linux and in CI.
nonexec=$(git ls-files -s -- '*.sh' '.githooks/*' | awk '$1 != "100755" {print $4}')
if [ -n "$nonexec" ]; then
  echo "missing executable bit in the index:" >&2
  echo "$nonexec" >&2
  exit 1
fi

actionlint
echo "lint: passed"
