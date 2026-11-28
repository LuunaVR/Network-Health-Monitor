# Development

## Requirements

- Go, any recent version. The toolchain pinned in `go.mod` is downloaded into the workspace automatically.
- Git with Bash (Git Bash on Windows)
- Python 3, only to install ShellCheck into a project virtual environment
- Docker, only to run the workflows locally with act

## First steps

```sh
scripts/install-tools.sh   # Gitleaks, actionlint, govulncheck, ShellCheck, act
scripts/install-hooks.sh   # enable the Git hooks for this clone
scripts/check.sh           # full validation
```

## Scripts

| Script | Purpose |
|---|---|
| `scripts/env.sh` | Source it to keep caches, temporary files and tools in the workspace |
| `scripts/install-tools.sh` | Build or install the pinned tools into `.tools/` |
| `scripts/lint.sh` | gofmt, go vet, shell syntax, ShellCheck, executable bits, actionlint |
| `scripts/test.sh` | Go tests; extra arguments go to `go test` |
| `scripts/vulncheck.sh` | govulncheck for the toolchain and dependencies |
| `scripts/privacy-scan.sh` | Privacy rules and Gitleaks; see [privacy.md](privacy.md) |
| `scripts/check.sh` | All of the above, required before requesting commit approval |
| `scripts/act.sh` | Run the workflows locally with act |
| `scripts/install-hooks.sh` | Enable the Git hooks described in [workflows.md](workflows.md) |
| `scripts/ci-range.sh`, `scripts/ci-changes.sh` | Commit range and change detection for CI |

## Workspace isolation

`scripts/env.sh` sets variables for its own process only:

| Variable | Location |
|---|---|
| `GOPATH`, `GOMODCACHE`, `GOCACHE`, `GOENV` | `.cache/go/` |
| `GOTMPDIR`, `TMP`, `TEMP`, `TMPDIR` | `.tmp/` |
| `GOBIN` | `.tools/bin/` |
| `GOTOOLCHAIN` | The toolchain from `go.mod`, stored in the module cache |
| `GOFLAGS` | `-trimpath`, so binaries never contain workspace paths, and a writable module cache |
| `PIP_CACHE_DIR`, `PYTHONPYCACHEPREFIX` | `.cache/` |
| `XDG_*` | `.cache/xdg/` |
| `APPDATA`, `LOCALAPPDATA` (Windows) | `.cache/appdata/`, which also holds Go telemetry state (off) |

`.cache/`, `.tmp/` and `.tools/` are ignored by Git.

## Outside the workspace

| Item | What happens | Undo |
|---|---|---|
| An existing Go installation | Used only to download the pinned toolchain. Its settings are not changed. | Nothing to undo |
| This clone's Git configuration | `scripts/install-hooks.sh` sets `core.hooksPath` | `git config --local --unset core.hooksPath` |
| Docker | `scripts/act.sh` pulls `catthehacker/ubuntu:act-24.04` and runs job containers | `docker image rm catthehacker/ubuntu:act-24.04` |
| Environment variables, PATH, registry, services | Never changed | Nothing to undo |

## Cleanup

Everything the tooling creates in the workspace can be removed from the repository root:

```sh
rm -rf .cache .tmp .tools
```

## Known limits

`scripts/act.sh` needs a running Docker engine and at least one commit.
