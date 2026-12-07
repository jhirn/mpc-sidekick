# mpc-sidekick

A second screen for the Akai MPC Live III. It shows the 16 Q-Links (what each one controls
and its current value) in a 4x4 grid in any browser on your network, plus Q-Link bank
controls and a **New Track** button. With the optional panel add-in installed, the page shows
the MPC's real active bank and Q-Link mode and can switch both; without it, bank controls only move the
highlight in the browser.

It's built for an iPad on a stand next to the MPC, but any browser works.

> **Status: working on hardware.** Verified end to end on an MPC Live III (MPC OS 3.10.1.12):
> the signed script loads, reads the 16 Q-Links, and the page updates live over the relay.
> See [docs/hardware-checklist.md](docs/hardware-checklist.md).

## How it works

```
MPC app ── MpcSidekick.lua ──► /dev/shm/mpc-sidekick/state.json ──► sidekick relay ──HTTP──► browser
         (controller script) ◄── /dev/shm/mpc-sidekick/cmd ◄────── POST /cmd ◄────────────┘
```

- **`script/MpcSidekick.lua`** is an MPC 3.10 controller script. Every 50 ms it reads the
  Q-Links, the mode and the current track, writes them as JSON, and runs any queued commands.
- **`bridge/`** is a small C library the script loads to read and write those files, because
  the MPC's Lua has no `io`.
- **`addin/`** is an optional LD_PRELOAD add-in (`panel.so`) that runs inside the MPC app. It
  watches the front-panel MIDI and the touchscreen to report the active Q-Link bank and mode,
  and injects Q-Link button presses (and, for modes, a tap on the mode overlay) to switch them. It only wraps libc calls (no hooks into the MPC binary), and bank
  switching turns itself off on firmware it wasn't tested on while bank display keeps working.
  Installed with the community addin installer, alongside other addins.
- **`relay/`** is a small static Go binary that runs on the MPC. It serves the page plus
  `GET /events` (live push), `GET /state` and `POST /cmd` on port 6740. The page is
  embedded in the binary.

More detail is in [docs/architecture.md](docs/architecture.md). MPC API references are
collected in [docs/references.md](docs/references.md).
Ideas for future work are collected in [docs/roadmap.md](docs/roadmap.md).

## Requirements

- MPC Live III on MPC OS 3.10.x, with root SSH (`ssh root@mpc-live-iii` works)
- [mise](https://mise.jdx.dev). It installs Go, Python, Lua and StyLua for this repo.
- clang, plus either `ld.lld` or a Rust toolchain (for its `rust-lld`), to build the bridge

## Quick start

```sh
mise install                               # toolchain
mise run test                              # everything, no hardware needed
mise run dev                               # real script + fake MPC + relay on :6740
```

`mise run dev` runs the actual Lua script against a simulated MPC, so you can work on the
page from the iPad at `http://<your-mac>.local:6740` without the MPC.

### The page

The page lives in `web/`: Svelte 5, Tailwind v4, built with Vite+ (`vp`) into one inlined
`relay/web/index.html` (~35 KB gzipped) that the relay embeds. That file is committed, so the
relay builds without Node; `mise run ci` fails if it's out of date.

```sh
mise run dev:web        # hot reload at :5173, against the relay on the MPC
mise run dev:sim-web    # the same against `mise run dev` (the simulator)
mise run build:web      # rebuild relay/web/index.html (commit it)
```

- Live data and commands: `web/src/lib/live.svelte.ts`. Settings: `settings.svelte.ts`.
- Q-Link tiles: `viewQLink()` in `web/src/lib/qlink.ts` decides each tile's `kind`, and
  `web/src/components/tiles/registry.ts` maps kinds to components. A new tile type is a
  kind, a component and one registry line.
- Controls tab buttons: `web/src/lib/controls.ts` (each sends a relay command).
- Theme colors are CSS variables in `web/src/app.css`, exposed to Tailwind as `bg-panel`,
  `text-dim`, `border-line`, …; screen-size variants are `phone:`, `short:`, `compact:`,
  `narrow:` plus Tailwind's `portrait:`/`landscape:`.

## Install on the MPC

```sh
mise run mpc:bootstrap /path/to/MPC-3.10.0-Gen2-update.img # salt from the firmware image (docs/signing.md)
mise run mpc:verify-salt                   # prove the salt before using it
mise run deploy                            # build, sign, copy relay + script, restart MPC app
                                              # prompts you to save your project first
mise run mpc:logs                          # expect: MpcSidekick: loaded; bridge=true ...
```

Then open `http://mpc-live-iii:6740` on the iPad. In Safari, use Share → Add to Home Screen.

## Tasks

| Task | What it does |
|---|---|
| `test`, `lint`, `fmt`, `ci` | Go + Lua + signer tests, vet/format checks |
| `dev` | Local relay plus a simulator running the real script |
| `build` | `dist/sidekick` (linux/arm64) and the signed `dist/script/` |
| `deploy` | Install relay + script and restart the MPC app (asks you to save first) |
| `deploy:relay`, `deploy:script` | Install only the selected component over SSH |
| `mpc:ports`, `mpc:logs`, `mpc:relay` | Inspect the MPC (ports, script log, relay status) |
| `mpc:restart`, `mpc:stop`, `mpc:uninstall` | Control it (with confirmation) |
| `mpc:verify-salt` | Check your salt against Akai's own shipped script |

## Layout

```
bridge/       bridge.c, the script's file access (runs inside the MPC app)
addin/        panel.c: the LD_PRELOAD panel add-in + its addin.manifest
web/          the page: Svelte + Tailwind, built with Vite+ into relay/web/index.html
relay/        Go relay (main.go, server.go, tests) + web/index.html (built, embedded)
script/       MpcSidekick.lua + .ini template (signed at build time)
tests/        mock_mpc.lua (fake MPC API) + run.lua (script tests)
tools/        sign.py (+ tests), sim.lua (simulator for `mise run dev`), mpc-relay.sh (runs on the MPC)
docs/         architecture, signing, hardware checklist, roadmap, references
```

## Safety

- Everything is reversible: `mise run mpc:uninstall`, then `mise run mpc:restart`. Nothing
  touches the read-only system image.
- The panel add-in can be switched off without uninstalling: `touch /data/mpc-sidekick/panel-off`
  on the MPC, then restart the app. It then never injects (bank display still works).
- The relay has **no authentication** and listens on your LAN. It only accepts the
  `new` command, the bank commands (`bank-next`, `bank-prev`, `bank-1`…`bank-4`) and the
  mode commands (`mode-1`…`mode-15`).
- The controller script starts the relay when MPC loads it, including after a reboot.
- `mise run mpc:stop` stops the relay until the next time the controller script loads.
- The signing salt is never committed, printed or written to disk. Don't share yours.

## Credits

The controller-script API knowledge and the signing scheme come from
[open-mpc/mpc-controllers](https://github.com/open-mpc/mpc-controllers) and
[fuzboxz/mpc-launchcontrolxl-mk3](https://github.com/fuzboxz/mpc-launchcontrolxl-mk3).
This project is not affiliated with or endorsed by Akai Professional / inMusic.

## License

MIT
