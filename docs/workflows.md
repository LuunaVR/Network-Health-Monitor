# Workflows, hooks and versioning

## GitHub workflows

Every action is pinned to an exact commit, jobs have read only permissions unless they need more, and checkouts never keep credentials.

| Workflow | Runs on | What it does |
|---|---|---|
| CI | Every push to `main`, every pull request, weekly, manual | The checks below |
| Security | Push to `main` and pull requests that change more than Markdown, weekly, manual | govulncheck on the toolchain and dependencies; CodeQL for Go on public repositories only (code scanning on a private repository needs a paid plan) |

### CI jobs

| Job | Checks |
|---|---|
| Changes | Whether anything other than documentation changed |
| Commit format | Message format and signature of every introduced commit, and the version increment |
| Lint and workflow lint | `scripts/lint.sh` |
| Tests | `scripts/test.sh -race`; skipped for documentation only changes |
| Privacy scan | Project privacy rules over the tree and the introduced history, including commit identities |
| Secret scan | Gitleaks over the tree and the introduced history |
| Required checks | Fails unless every job above passed, or Tests was legitimately skipped |

The privacy and secret scans never depend on what changed. Weekly and manual runs scan the full history. The optional `NHM_PRIVACY_TERMS` repository secret adds private values to the privacy scan, as described in [privacy.md](privacy.md).

Action pins are updated deliberately rather than by automated pull requests, because every commit must follow the commit rules and be signed.

## Git hooks

Enable them once per clone with `scripts/install-hooks.sh`.

| Hook | What it does |
|---|---|
| `pre-commit` | Privacy and secret scan of the staged snapshot; version increment check |
| `commit-msg` | Message format and privacy check |
| `pre-push` | Blocks branch deletions, non fast forward pushes and more than one outgoing commit; verifies message, signature and version of the outgoing commit; rescans the outgoing history and tree |

Hooks supplement the explicit scans that [AGENTS.md](../AGENTS.md) requires before every commit and push; they never replace them. Local snapshot refs created by coding agent tools (`refs/agents/...`) stay on the machine and are never pushed.

## Commit messages

One signed commit per push, with a single line message: a conventional prefix, entirely lowercase, at most seven words, no emoji, no trailing punctuation, no body and no trailers. The full rule is in [AGENTS.md](../AGENTS.md).

## Versioning

`VERSION` is the single source of the version. A change to application code (`cmd/`, `internal/`, `web/`, `image/`, `vps-agent/`, `packaging/`, `go.mod`, `go.sum` or root Go files) must raise it by one patch or minor step; the major version changes only on the owner's direction. Documentation, CI and tooling changes leave it unchanged. `tools/repocheck` enforces this in the `pre-commit` and `pre-push` hooks and in CI.

## Running workflows locally

`scripts/act.sh` runs the workflows with act in Docker, keeping act's configuration, caches and artifacts in the workspace. CodeQL cannot run under act.
