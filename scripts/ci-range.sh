# shellcheck shell=bash
# Resolves the commit range under test from BASE_SHA and HEAD_SHA, which the
# workflow sets from the event. Source it; it exports NHM_BASE and NHM_HEAD.
# An empty NHM_BASE means every ancestor of NHM_HEAD, which is the safe
# choice for new branches, manual runs and bases missing from the clone.

NHM_HEAD=$(git rev-parse --verify "${HEAD_SHA:-HEAD}^{commit}")
NHM_BASE=${BASE_SHA:-}
case "$NHM_BASE" in
  "" | 0000000000000000000000000000000000000000) NHM_BASE="" ;;
  *)
    if ! git cat-file -e "$NHM_BASE^{commit}" 2>/dev/null; then
      NHM_BASE=""
    fi
    ;;
esac
export NHM_BASE NHM_HEAD
