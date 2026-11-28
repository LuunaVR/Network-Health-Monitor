# shellcheck shell=bash
# Source this file to keep tool caches, temporary files and tooling inside the
# repository. Every variable is process scoped; nothing is written to user or
# system configuration.
#
#   . scripts/env.sh

nhm_script_dir=$(cd "$(dirname "${BASH_SOURCE[0]:-$0}")" && pwd)
NHM_ROOT=$(cd "$nhm_script_dir/.." && pwd)
unset nhm_script_dir

# Native Windows tools (Go, Docker) need drive letter paths, not MSYS paths.
if command -v cygpath >/dev/null 2>&1; then
  NHM_ROOT_NATIVE=$(cygpath -m "$NHM_ROOT")
else
  NHM_ROOT_NATIVE=$NHM_ROOT
fi
export NHM_ROOT NHM_ROOT_NATIVE

export NHM_CACHE="$NHM_ROOT_NATIVE/.cache"
export NHM_TMP="$NHM_ROOT_NATIVE/.tmp"
export NHM_TOOLS="$NHM_ROOT_NATIVE/.tools"

export GOPATH="$NHM_CACHE/go/path"
export GOMODCACHE="$NHM_CACHE/go/mod"
export GOCACHE="$NHM_CACHE/go/build"
export GOENV="$NHM_CACHE/go/env"
export GOTMPDIR="$NHM_TMP/go"
export GOBIN="$NHM_TOOLS/bin"
# The toolchain pinned in go.mod is downloaded into the module cache above.
GOTOOLCHAIN=$(sed -n 's/^toolchain //p' "$NHM_ROOT/go.mod" 2>/dev/null)
export GOTOOLCHAIN="${GOTOOLCHAIN:-local}"
# Writable module cache so the project cache can be deleted without chmod;
# trimmed paths so binaries never embed workspace locations.
export GOFLAGS="-modcacherw -trimpath"

export TMPDIR="$NHM_TMP"
export TMP="$NHM_TMP"
export TEMP="$NHM_TMP"

export PIP_CACHE_DIR="$NHM_CACHE/pip"
export PIP_DISABLE_PIP_VERSION_CHECK=1
export PYTHONPYCACHEPREFIX="$NHM_CACHE/pycache"

export XDG_CACHE_HOME="$NHM_CACHE/xdg/cache"
export XDG_CONFIG_HOME="$NHM_CACHE/xdg/config"
export XDG_DATA_HOME="$NHM_CACHE/xdg/data"
export XDG_STATE_HOME="$NHM_CACHE/xdg/state"

# On Windows, Go telemetry and other per-user state resolve through these.
case "$(uname -s)" in
  MINGW* | MSYS* | CYGWIN*)
    export APPDATA="$NHM_CACHE/appdata/roaming"
    export LOCALAPPDATA="$NHM_CACHE/appdata/local"
    mkdir -p "$APPDATA" "$LOCALAPPDATA"
    ;;
esac

mkdir -p "$GOMODCACHE" "$GOCACHE" "$GOTMPDIR" "$GOBIN" "$GOPATH" \
  "$XDG_CACHE_HOME" "$XDG_CONFIG_HOME" "$XDG_DATA_HOME" "$XDG_STATE_HOME" \
  "$NHM_CACHE/go"

# Python based tools live in a project virtual environment.
for nhm_bin in "$NHM_ROOT/.tools/venv/Scripts" "$NHM_ROOT/.tools/venv/bin" "$NHM_ROOT/.tools/bin"; do
  case ":$PATH:" in
    *":$nhm_bin:"*) ;;
    *) PATH="$nhm_bin:$PATH" ;;
  esac
done
unset nhm_bin
export PATH
