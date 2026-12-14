# Documentation

Following the structure of [open-mpc/mpc-controllers](https://github.com/open-mpc/mpc-controllers)
and [fuzboxz/mpc-launchcontrolxl-mk3](https://github.com/fuzboxz/mpc-launchcontrolxl-mk3).

| Doc | What's in it |
|---|---|
| [settings.md](settings.md) | `sidekick.conf`: who can open the page, and the port |
| [security.md](security.md) | Why Sidekick is open by default, pairing, and how to lock it down further |
| [mpc-gateway.md](mpc-gateway.md) | A password and HTTPS with MPC Gateway |
| [overview.md](overview.md) | The components in brief, and what the script vs. the add-in does |
| [capabilities.md](capabilities.md) | What Sidekick can do, by task, and how |
| [API-CONTRACT.md](API-CONTRACT.md) | Every interface Sidekick relies on (MPC API, panel, touch, MIDI port) and its own (files, HTTP), each tagged by evidence |
| [LIMITATIONS.md](LIMITATIONS.md) | Hard walls, their consequences and workarounds |
| [findings/](findings/) | The research log and credited community findings |
| [architecture.md](architecture.md) | Internals: the bridge, the add-in, latency |
| [adapter-design.md](adapter-design.md) | The best-available route design and measurements |
| [qlink-layouts.md](qlink-layouts.md) | Row/column Q-Link layouts per mode and screen |
| [switching-and-firmware.md](switching-and-firmware.md) | How bank and mode switching works, the tested firmware, and its settings |
| [controls-inventory.md](controls-inventory.md) | MPC XL buttons the Live III lacks, for the Controls tab |
| [signing.md](signing.md) | Signing the controller script (release builders only) |
| [hardware-checklist.md](hardware-checklist.md) | What to check on a device |

Tags used throughout: **[dv]** verified on our device, **[xv]** verified by another project
(credited), **[p0]** not yet verified.
