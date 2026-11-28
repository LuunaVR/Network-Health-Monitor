# Privacy

Network Health Monitor must never publish personal, private or secret data. This page describes how the repository enforces that; the rules for developers are in [AGENTS.md](../AGENTS.md).

## Scanners

`scripts/privacy-scan.sh` runs two independent scanners and fails closed on any finding or error:

- **repocheck** (`tools/repocheck`): the project's own privacy rules
- **Gitleaks**: maintained secret detection with its default rules

| Mode | Scans |
|---|---|
| `worktree` | Tracked files and new files that are not ignored |
| `staged` | The exact staged snapshot, exported from the index |
| `tree <rev>` | Every file of one commit |
| `history <base> <head>` | Introduced commits: identities, messages, file names and changed files |

Findings show a location and a rule name only, never the matched value or line.

## Rules

| Rule | Detects |
|---|---|
| `ipv4-address`, `ipv6-address` | Any address outside the approved list below |
| `mac-address` | Hardware addresses outside the documentation range |
| `email-address` | Addresses outside reserved example domains |
| `user-home-path` | Windows, macOS, Linux and MSYS home directory paths |
| `windows-absolute-path`, `unc-path` | Any drive letter path or network share path |
| `discord-webhook` | Webhook URLs with an ID and token |
| `private-key`, `credential-header` | Key blocks, authorization and cookie headers |
| `private-hostname` | `.local`, `.lan`, `.home.arpa`, `.internal` and similar names |
| `device-identifier` | Serial numbers, machine and boot IDs |
| `private-term` | Identifying values from the local environment (below) |
| `sensitive-filename` | Databases, keys, captures, logs, disk images, dotenv files |
| `unreviewable-artifact` | Binaries and archives whose content cannot be reviewed |
| `image-metadata`, `unreadable-image`, `unchecked-image-format` | Text, EXIF, XMP or timestamp metadata in PNG and JPEG, and image formats that cannot be inspected |
| `file-too-large`, `special-file` | Content that cannot be fully scanned |
| `author-not-github-noreply`, `committer-not-github-noreply` | Commit identities other than a GitHub login with its matching noreply address |

## Approved values

Built into `tools/repocheck/privacy.go` after review:

- Public probe destinations: `1.1.1.1`, `8.8.8.8`, `9.9.9.9`, `208.67.222.222`
- Loopback, unspecified and `0.0.0.0/8` addresses
- Documentation ranges: `192.0.2.0/24`, `198.51.100.0/24`, `203.0.113.0/24`, `2001:db8::/32`, MAC `00:00:5e:00:53:00` to `00:00:5e:00:53:ff`
- Reserved domains: `example.com`, `example.org`, `example.net`, `.example`, `.invalid`, `.test`, `.localhost`
- The product's own name `network-health-monitor.local`
- The repository path `github.com/LuunaVR/Network-Health-Monitor` and the public handle in the copyright notice

Adding any other real address requires owner review.

## Private terms

The scanner also looks for values that identify the developer's machine, without storing them in the repository:

- Account name, computer name, host name and home directory name from the local environment
- The global Git `user.name` and `user.email`, unless they are a GitHub login with its matching noreply address, which is public anyway
- Lines in `.privacy-terms.local` at the repository root (ignored by Git), for example a real name, a household address or a VPS address
- Lines in the `NHM_PRIVACY_TERMS` environment variable; in CI this comes from an optional repository secret of the same name

Short and generic names such as `admin` or `runner` are ignored.

## Exceptions

Reviewed exceptions go in `.privacy/allowlist`, created when the first one is needed, one per line in the form `rule path-pattern # reason`. Patterns use Go `path.Match` syntax and must stay narrow. Prefer synthetic values that need no exception: documentation addresses, reserved domains, or test values assembled at runtime as in `tools/repocheck/privacy_test.go`.

## Limits

Automated scanning cannot prove that sensitive data is absent. Inspect screenshots, generated images, reports and release contents manually before requesting approval.
