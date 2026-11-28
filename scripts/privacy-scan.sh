#!/usr/bin/env bash
# Fresh privacy and secret scan. Fails closed on any finding or error and
# never prints matched values.
#
#   scripts/privacy-scan.sh [worktree]        tracked and unignored files
#   scripts/privacy-scan.sh staged            the exact staged snapshot
#   scripts/privacy-scan.sh tree <rev>        the files of one commit
#   scripts/privacy-scan.sh history <base> <head>
#                                             introduced commits, identities,
#                                             messages and changed files; an
#                                             empty base means all history
#
# NHM_SCANNERS selects "repocheck", "gitleaks" or both (the default).
set -euo pipefail
# shellcheck source=scripts/env.sh
. "$(dirname "$0")/env.sh"
cd "$NHM_ROOT"
mode=${1:-worktree}
mkdir -p "$NHM_TMP"
snapshot=$(mktemp -d "$NHM_TMP/privacy.XXXXXX")
trap 'rm -rf "$snapshot"' EXIT

gitleaks_args=(--redact --no-banner --log-level error --exit-code 1
  --config "$NHM_ROOT/.gitleaks.toml"
  --report-format template --report-path -
  --report-template "$NHM_ROOT/scripts/gitleaks-report.tmpl")

scanners=${NHM_SCANNERS:-repocheck gitleaks}
enabled() { case " $scanners " in *" $1 "*) return 0 ;; *) return 1 ;; esac; }
enabled repocheck || enabled gitleaks || { echo "no valid scanner selected" >&2; exit 2; }
if enabled gitleaks; then
  "$NHM_ROOT/scripts/install-tools.sh" gitleaks
fi

scan_snapshot() {
  if enabled repocheck; then
    go run ./tools/repocheck privacy "$snapshot"
  fi
  if enabled gitleaks; then
    # Relative paths keep workspace locations out of the output.
    (cd "$snapshot" && gitleaks dir "${gitleaks_args[@]}" .)
    echo "secret scan: no findings"
  fi
}

case "$mode" in
  worktree)
    files=()
    while IFS= read -r -d '' f; do
      [ -e "$f" ] || [ -L "$f" ] || continue # deleted but still tracked
      files+=("$f")
    done < <(git ls-files -z --cached --others --exclude-standard)
    [ "${#files[@]}" -gt 0 ] || { echo "no files to scan" >&2; exit 1; }
    printf '%s\0' "${files[@]}" | tar --null -T - -cf - | tar -xf - -C "$snapshot"
    scan_snapshot
    ;;
  staged)
    git checkout-index --all --prefix="$snapshot/"
    scan_snapshot
    ;;
  tree)
    rev=${2:?revision required}
    git archive --format=tar "$rev" | tar -xf - -C "$snapshot"
    scan_snapshot
    ;;
  history)
    base=${2-}
    head=${3:?head revision required}
    if enabled repocheck; then
      go run ./tools/repocheck history --base "$base" --head "$head"
    fi
    if enabled gitleaks; then
      range=$head
      [ -z "$base" ] || range="$base..$head"
      gitleaks git "${gitleaks_args[@]}" --log-opts="$range" .
      echo "history secret scan: no findings"
    fi
    ;;
  *)
    echo "unknown mode: $mode" >&2
    exit 2
    ;;
esac
