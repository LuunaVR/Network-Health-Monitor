# Network Health Monitor

Continuous connection quality and reliability monitoring.

Network Health Monitor is a self hosted Raspberry Pi appliance that records packet loss, latency, outages and connection degradation, optionally verifies a steady minimum throughput against a VPS you control, and turns the results into clear evidence for an internet service provider technician.

> **Status:** early development. The repository currently contains the design, the publication safeguards and the development tooling. The monitoring service and dashboard are being built next, and there is no release yet. Screenshots will be added once the dashboard exists.

## What it will do

- **Continuous monitoring.** Your modem, several independent public destinations and your VPS are measured every 250 ms to 1 s, so short failures of around 30 seconds are captured in full.
- **Evidence, not guesses.** Incidents open only on corroborated failures across independent destinations. Each incident records when it started and ended, how long it actually affected the connection and what the diagnostics observed, without claiming more certainty than the data supports.
- **Three simple modes.** Connectivity sends no bulk traffic. Light and Normal keep a steady, capped stream in both directions to your VPS to confirm that a modest rate is really delivered. Modes change only when you change them.
- **Technician ready reports.** A printable summary you can read in 30 seconds, with detailed evidence, CSV export and calendar views of recurring problems on demand.
- **Private by design.** All data stays on the device. No telemetry, no cloud account, no port forwarding. Reports and notifications leave out addresses and other identifying details.
- **Optional extras.** Discord notifications and daily reports, and a touchscreen display running the same dashboard.
- **Ready to flash.** A Raspberry Pi image with a secure first boot and no terminal commands needed.

## Hardware

Development and testing target the Raspberry Pi 4 Model B with Raspberry Pi OS Lite 64 bit and a wired Ethernet connection. Other models are not supported until tested.

## Documentation

| Document | What it covers |
|---|---|
| [Architecture](docs/architecture.md) | Components, the language decision and the repository layout |
| [Development](docs/development.md) | Setting up, the scripts, workspace isolation and cleanup |
| [Workflows](docs/workflows.md) | GitHub workflows, Git hooks, commit messages and versioning |
| [Privacy](docs/privacy.md) | How the repository keeps personal and secret data out |
| [Security policy](SECURITY.md) | Reporting a vulnerability |
| [Contributor rules](AGENTS.md) | Mandatory rules for every developer and coding agent |

## License

Source available, not open source. The draft Network Health Monitor Community License allows anyone to use and modify the software, personally or commercially, and to share it free of charge, including closed source versions. Selling it is allowed only together with the complete source code under the same terms. The terms are a draft, and until they are final all rights are reserved. See [LICENSE](LICENSE) and the [third party notices](THIRD_PARTY_NOTICES.md).

The software is provided as is, without warranty. The author and contributors accept no liability to the extent permitted by applicable law and have no obligation to provide support, maintenance, updates or responses to inquiries. Open source sharing is encouraged.
