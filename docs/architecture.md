# Architecture

Network Health Monitor consists of two programs built from one Go module:

- **Monitoring service** runs continuously on the Raspberry Pi. It collects measurements, classifies incidents, stores data, produces reports, delivers optional notifications and serves the local dashboard.
- **VPS agent** is optional and runs on one VPS the owner controls. It provides authenticated, capped, continuous throughput streams and directional UDP probes for the monitoring service.

Neither program exists yet; this page describes the design they are being built to. What exists today is listed under [Repository layout](#repository-layout).

## Language decision

The owner chose **Go** for both programs, with a plain, locally bundled HTML, CSS and JavaScript frontend, instead of the initially suggested Python with FastAPI:

- **Measurement timing accuracy.** Probes every 250 ms to 1 s need predictable scheduling. Go timers, goroutines and monotonic clock readings avoid interpreter pauses and event loop contention.
- **Low resource use** on the Raspberry Pi 4, leaving headroom for the optional kiosk display.
- **One static binary per program**, cross compiled for ARM64, so the image needs no language runtime or package installation at first boot.
- **Shared code** between the monitoring service and the VPS agent: the wire protocol, authentication and rate control live in one place.

The frontend uses no framework, no build step and no external CDN. All assets, including any charting library, are bundled and served by the monitoring service.

## Components

The monitoring service is split into independent parts so that a failure in one never stops measurement:

| Component | Responsibility | Never depends on |
|---|---|---|
| Measurement | Probes, sampling schedule, monotonic timing | Browser, VPS, Discord, reports, internet availability |
| Incident engine | States (healthy, suspected, active, recovering), classification, bounded diagnostics | Notification delivery |
| Storage | SQLite with WAL, migrations, batched writes, retention | Web interface |
| Reporting | Summaries, HTML and PDF reports, CSV and evidence exports | Discord |
| Notifications | Optional Discord delivery, cooldowns, queueing | Measurement |
| Configuration | Validated settings, atomic updates, secret handling | |
| Web | Authenticated API, live updates, static frontend | |

Optional measurement sources, such as the VPS, plug into the measurement layer without changing incident history or reports.

## Repository layout

| Path | Contents |
|---|---|
| `VERSION`, `version.go` | The authoritative version, embedded into every binary |
| `tools/repocheck/` | Privacy, commit and version checks; development only, never shipped |
| `scripts/` | Scripts shared by local development and CI |
| `.githooks/` | Commit and push hooks |
| `.github/workflows/` | CI and security workflows |
| `docs/` | Documentation |

Program code will live in `cmd/` (entry points), `internal/` (packages) and `web/` (frontend), and the Raspberry Pi image build in `image/`.

## Versioning

`VERSION` holds the single `MAJOR.MINOR.PATCH` version. The root package embeds it through `networkhealthmonitor.Version()`, so binaries, the dashboard, reports and artifact names all derive from one value. The increment rules are in [AGENTS.md](../AGENTS.md) and are enforced as described in [workflows.md](workflows.md).

The Go toolchain is pinned by the `toolchain` line in `go.mod`; local scripts and CI both read it.
