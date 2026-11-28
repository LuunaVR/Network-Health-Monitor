# AGENTS.md

Mandatory rules for every developer and coding agent working on Network Health Monitor. They override convenience, earlier approvals and tool defaults.

## Owner approval

- **Never commit without explicit owner approval.**
- **Never push without explicit owner approval.** Approval to commit does not authorize a push.
- Approval applies to one operation only. It never carries forward to later changes or operations.
- Push at most one new commit at a time. Compare the local branch with its upstream first. If more than one outgoing commit exists, ask the owner to approve squashing the unpublished commits, rerun validation and ask for push approval again.
- Never rewrite published history and never force push.
- Never publish releases, tags, packages or images, and never change remote repository settings, without explicit authorization.
- The intended remote is `https://github.com/LuunaVR/Network-Health-Monitor.git`. Verify it before pushing. Never overwrite a different remote without owner approval.

## Commit messages

- One line only: no body and no trailers.
- Conventional prefix: `feat:`, `fix:`, `chore:`, `docs:`, `test:`, `refactor:`, `ci:`, `build:`, `perf:`, `style:` or `revert:`.
- Entirely lowercase, including acronyms.
- At most seven words including the prefix.
- No emoji and no trailing punctuation.
- Never add a Co-Authored-By line or any other attribution.
- Every commit is signed. Never disable or bypass signing.
- Examples: `feat: add discord webhook validation`, `fix: handle vps connection failures`, `ci: cache image build dependencies`.

The `commit-msg` hook, the `pre-push` hook and the CI `Commit format` job enforce these rules on every introduced commit.

## Versioning

- `VERSION` is the single authoritative `MAJOR.MINOR.PATCH` version. Everything else derives from it.
- Major: never increment unless the owner explicitly directs it. Disclose any breaking change and ask for direction.
- Minor: new features, feature additions or removals, meaningful functional changes. Resets patch to zero.
- Patch: minor bug fixes, cosmetic changes, minor rewording.
- Every proposed commit that changes application code includes one increment, using the highest applicable level. Application code is `cmd/`, `internal/`, `web/`, `image/`, `vps-agent/`, `packaging/`, `go.mod`, `go.sum` and root Go files. UI rewording counts.
- Documentation, CI and development tooling changes alone do not change the version unless the owner directs it.

## Privacy gate

**A fresh, complete privacy check is mandatory before every commit and before every push. No exceptions, even after approval or an earlier passing scan. Fail closed on any error, incomplete scan or unresolved finding.**

- Before committing: `scripts/privacy-scan.sh staged` on the exact staged snapshot.
- Before pushing: `scripts/privacy-scan.sh history <upstream> <commit>` and `scripts/privacy-scan.sh tree <commit>`.
- Never commit or publish secrets, credentials, private keys, tokens, real Discord webhooks, personal or private IP addresses, VPS addresses or hostnames, MAC addresses, serial numbers, device identifiers, personal data, absolute developer paths, environment dumps, real databases, logs or captured traffic.
- Never print matched sensitive values in scan output, logs or reports.
- Use synthetic fixtures only: documentation address ranges, `example.com` style domains, or values assembled at runtime in tests. Never use the owner's real network, location, VPS or configuration in examples.
- Exceptions go in `.privacy/allowlist`, one narrow entry with a reason, after owner review. Never allow whole directories, all addresses or all paths.
- Commit author and committer must be the owner's public GitHub login with its GitHub noreply address, as already set in the owner's Git configuration. Never set or change the Git identity.
- Scanners cannot prove absence. Manually inspect screenshots, images, generated artifacts and anything suspicious.
- Hooks supplement the explicit scan; they never replace it. Never bypass hooks or checks.
- Private handoff documents stay outside the repository and are never copied, quoted with private details, or used as scan exceptions.

Details: [docs/privacy.md](docs/privacy.md).

## Workspace

- Keep source, dependencies, tools, caches, builds, temporary files, test databases and logs inside the repository. Source `scripts/env.sh` before running Go or other tools directly; the scripts in `scripts/` do this for you.
- No global installs and no permanent changes to user or system environment variables, PATH, registry, scheduled tasks or services without owner approval.
- Use relative paths and portable configuration. Never write a developer's absolute path into any file, commit message, log or artifact.
- Document any unavoidable write outside the workspace, with cleanup steps, in [docs/development.md](docs/development.md).

## Validation before approval

- Run `scripts/check.sh` (lint, workflow lint, tests, vulnerability check, version check, privacy and secret scans) and `scripts/act.sh` where Docker is available.
- Disclose every check that could not run, why, and the residual risk. Never claim a workflow, image or hardware configuration passed unless it was actually tested.
- To request commit approval, present: summary, version change, proposed commit message, validation results, privacy result and known limitations.
- To request push approval, confirm the single outgoing commit and rerun the privacy check immediately before pushing. Rescan if anything changes.

## Style

- Clear names, small focused functions, modular packages.
- Concise comments that explain reasoning, not restate code. No decorative banners.
- Concise documentation without repetition. Technical instructions belong in `docs/`, not the README.
- Use the full product name, Network Health Monitor. Avoid unnecessary abbreviations; familiar terms such as CPU, RAM, DNS, VPS, IP and Mbps are fine.
- No dashes as punctuation or separators in user facing copy.
