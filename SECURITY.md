# Security policy

## Reporting a vulnerability

Please report security problems **privately** using GitHub's "Report a vulnerability" feature on this repository's Security tab. Do not open a public issue for a security problem, and do not include real addresses, webhook URLs, credentials or personal data in a report.

This is a personal project: there is no guaranteed response time and no bug bounty. Reports with steps to reproduce against a local setup are the most useful.

## Supported versions

There is no release yet. Once releases exist, only the latest release receives fixes.

## What the project does about security

- Every commit and push passes a fail closed publication gate: the project's own privacy rules plus Gitleaks. CI repeats it on every push and pull request. See [docs/privacy.md](docs/privacy.md).
- Every commit is signed, and commit identities are limited to a public GitHub login with its noreply address.
- GitHub Actions are pinned to exact commits, run with read only permissions and never keep checkout credentials.
- The Go toolchain and dependencies are checked with govulncheck, and the code with CodeQL, on every change and weekly.
- Binaries are built with trimmed paths, so they never contain the build machine's file locations.
- The product design keeps all measurement data on the device, has no telemetry and requires authentication for the dashboard. See [docs/architecture.md](docs/architecture.md).
