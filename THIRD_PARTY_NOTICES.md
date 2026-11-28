# Third party notices

## Code compiled into Network Health Monitor

| Component | Version | Licence | Notes |
|---|---|---|---|
| Go standard library and runtime | 1.27.4 | BSD-3-Clause ([go.dev/LICENSE](https://go.dev/LICENSE)) | Statically linked into every binary. The licence text must accompany binary distributions. |

There are no third party Go module dependencies at this time (`go.mod` has no `require` entries).

## Development tools (not distributed)

| Tool | Version | Licence | Use |
|---|---|---|---|
| Go toolchain | 1.27.4 | BSD-3-Clause | Build and test; downloaded into `.cache/` by Go's toolchain mechanism |
| Gitleaks | 8.30.1 | MIT | Secret scanning |
| actionlint | 1.7.12 | MIT | Workflow lint |
| govulncheck (`golang.org/x/vuln`) | 1.10.0 | BSD-3-Clause | Vulnerability check |
| act | 0.2.99 | MIT | Running workflows locally |
| ShellCheck (via `shellcheck-py`) | 0.11.0 | GPL-3.0-only (wrapper MIT) | Shell script lint; run as a separate program, never linked or distributed |

## GitHub Actions (CI only)

| Action | Version | Licence |
|---|---|---|
| `actions/checkout` | 7.0.1 | MIT |
| `actions/setup-go` | 7.1.0 | MIT |
| `actions/cache` | 6.1.0 | MIT |
| `github/codeql-action` | 4.39.5 | MIT |
