# Contributing

How Sidekick works, how to build it, and how to work on it. For what it does and how to
install it, see the [README](README.md).

## How it works

```
MPC app ── MpcSidekick.lua ──► /dev/shm/mpc-sidekick/state.json ──► relay ──HTTP──► browser
         (controller script) ◄── /dev/shm/mpc-sidekick/cmd ◄────── POST /cmd ◄────┘
   └── panel.so (add-in) ◄──── /dev/shm/mpc-sidekick/panel-cmd ◄──┘  (bank and mode switching)
```

- **`script/MpcSidekick.lua`:** an MPC OS 3.11 controller script. Every 50 ms it reads the
  Q-Links, the screen and the current track, writes them as JSON, and runs queued commands.
- **`bridge/`:** a small C library the script loads to read and write those files, because
  the MPC's Lua has no `io`.
- **`addin/`:** `panel.so`, an LD_PRELOAD add-in inside the MPC app. It watches the front
  panel's MIDI and the touchscreen to report the Q-Link bank and mode, and injects panel
  notes and touches to switch them. It wraps libc calls only (no hooks into the MPC binary),
  and switching turns itself off on untested firmware while the display keeps working.
- **`relay/`:** a static Go binary on the MPC. It serves the page plus `GET /events` (live
  push), `GET /state` and `POST /cmd`. The page is embedded in the binary.
- **`web/`:** the page: Svelte 5 and Tailwind v4, built with Vite+ into one inlined
  `relay/web/index.html`.

More detail: [docs/](docs/README.md), in particular
- [docs/overview.md](docs/overview.md): the components in brief, and what the controller script vs. the panel add-in can do;
- [docs/API-CONTRACT.md](docs/API-CONTRACT.md): every interface Sidekick relies on and provides, tagged by evidence;
- [docs/LIMITATIONS.md](docs/LIMITATIONS.md): the walls and their workarounds;
- [docs/findings/](docs/findings/README.md): the research log and credited community findings.

When you find something on a device, add a dated entry to `docs/findings/FINDINGS.md`, then
update the contract or limitations with its tag. Credit other projects in `COMMUNITY.md`.

## Requirements

- [mise](https://mise.jdx.dev). It installs Go, Node, pnpm, Python, Lua and StyLua for this repo.
- clang, plus `ld.lld` or a Rust toolchain (for its `rust-lld`), to cross-compile the bridge and add-in.
- For work on the MPC: an MPC Live III on MPC OS 3.11 with root SSH (`ssh root@<local-ip>`, with `MPC_HOST = "root@<local-ip>"` in `mise.local.toml`).

## Quick start

```sh
mise install          # toolchain
mise run test         # everything, no hardware needed
mise run dev          # the real script against a simulated MPC, relay on :6740
```

`mise run dev` lets you work on the page without an MPC, from any browser at
`http://<your-mac>.local:6740`.

## The page

```sh
mise run dev:web        # hot reload at :5173, against the relay on the MPC
mise run dev:sim-web    # the same, against `mise run dev`
mise run build:web      # rebuild relay/web/index.html (commit it)
```

`relay/web/index.html` is committed so the relay builds without Node. `mise run ci` fails if
it's out of date.

- **Live data and commands:** `web/src/lib/live.svelte.ts`. Browser settings: `settings.svelte.ts`.
- **Q-Link layout:** `web/src/lib/qlinkLayout.ts` (screen grid, row/column banks, controllers)
  and each mode's layout in `modes.ts`. See [docs/qlink-layouts.md](docs/qlink-layouts.md).
- **Q-Link tiles:** `viewQLink()` in `web/src/lib/qlink.ts` decides each tile's kind, and
  `web/src/components/tiles/registry.ts` maps kinds to components. A new tile type is a kind,
  a component and one registry line.
- **Controls tab:** buttons in `web/src/lib/controls.ts`, each sending a relay command.
- **Theme:** colors are CSS variables in `web/src/app.css`, exposed to Tailwind as `bg-panel`,
  `text-dim`, `border-line` and so on. Screen-size variants: `phone:`, `short:`, `compact:`,
  `narrow:`, plus Tailwind's `portrait:` and `landscape:`.
- **Budget:** keep the page's code (Svelte, libraries, our own scripts) under 100 KB gzipped, so no big packages creep in. Assets such as fonts and icons don't count.

## Design terms

One name per kind of element, in the code (component names, comments) and in conversation:

| Term | What it is | Behaviour | Here |
|---|---|---|---|
| **Tile** | one Q-Link's cell in the grid | tap picks it (outlined); in LEARN the picked tile glows yellow | `QLinkCell` |
| **Lane** | a bank's row or column of tiles | the active bank is outlined; never yellow | `QLinkGrid` |
| **Bar** | the strip under the tiles with the mode's actions | — | `ActionBar` |
| **Button** | an action; `tile-btn` in the bar, `ctl` inside a flyout | borders follow the theme's text color | `PressButton`, `app.css` |
| **Split button** | a button with a ▼ part that opens its menu | LEARN, Momentary (MPC's own look, their own colors) | `LearnButton`, `MomentaryButton` |
| **Segmented control** | one choice of a few, side by side | `ctl-seg` / `ctl-opt` | Toggle |
| **Menu** | a list opened from a split button's ▼, attached to it | stays open while choosing; closes on a tap outside, and when its button turns off | LEARN, Momentary |
| **Flyout** | a panel beside the element it's about, the page still usable | sticky: stays open and follows the picked element; closes with its button, × or Escape | `ConfigFlyout` (Config) |
| **Dialog** | modal, centred over a backdrop | closes with ×, Escape or a click on the backdrop | `SettingsDialog` |

## Working on the MPC

The MPC needs MPC OS 3.11 with **Preferences > Enhancements > Unverified Controller Scripts**
on: the controller script ships unsigned. Set `MPC_HOST` in `mise.local.toml`.

Keep the cycle short; every MPC app restart loses the open project unless it's saved:

- **The page:** `mise run dev:web` serves it on your computer with hot reload, against the
  relay on the MPC. No deploy. New add-in fields reach the page without relay changes (the
  relay passes `panel.json` through).
- **The add-in, script or relay:** `mise run --yes deploy:dev` (about 30 s plus the build).
  Restarting only the relay unloads the script (its MIDI port goes away), so this restarts the
  MPC app.
- **Step sequencer tests** need more than one bar: Rec to Arrange, then the sequence length on
  Q-Link 14 in Screen mode.

```sh
mise run --yes deploy    # the release zip with its own installer, as a user installs it (restarts the MPC app)
mise run mpc:test        # the regression test on the MPC
mise run mpc:logs        # the script's log
mise run mpc:panel       # the panel add-in's status and log
mise run mpc:panel-cmd qlink mode 15   # send the add-in a command
```

Coming from an install before the addin packaging? Run `mise run mpc:migrate` once first.

## Releasing

```sh
mise run release    # dist/addin/ packaged as the Open MPC addin zip, checked with catalog_check
```

Publish the zip from `dist/` as a GitHub release on `jhirn/mpc-sidekick`; mark a pre-release (`x.y.z-beta`) as one.

## Tasks

| Task | What it does |
|---|---|
| `test`, `lint`, `fmt`, `ci` | Tests, checks and formatting for Go, Lua, the signer and the page |
| `dev`, `dev:web`, `dev:sim-web` | Simulator and page dev servers |
| `build`, `dist`, `release` | Build every piece, assemble the addin folder, package the zip |
| `deploy` | Install the release zip on the MPC (asks first) |
| `mpc:logs`, `mpc:relay`, `mpc:panel`, `mpc:diag` | Inspect the MPC |
| `mpc:restart`, `mpc:stop`, `mpc:uninstall` | Control the MPC app and relay, or uninstall |
| `mpc:panel-cmd`, `mpc:qlink-probe` | Drive the panel add-in, catalog Q-Link layouts |

`mise tasks ls` lists them all.

## Layout

```
addin/     panel.c (the panel add-in), addin.manifest, sidekick.conf
bridge/    bridge.c, the script's file access
relay/     Go relay and its tests, plus web/index.html (built, embedded)
script/    MpcSidekick.lua and its .ini (unsigned)
web/       the page source
tests/     mock_mpc.lua (fake MPC API) and run.lua (script tests)
tools/     simulator, relay launcher, Open MPC tooling, Q-Link probe
docs/      overview, API contract, limitations, findings, architecture, Q-Link layouts, hardware checklist, screenshots
```

## Commits

Commit directly to `main`, one commit per change, with a message that says why.

## Releasing

Versions follow [Semantic Versioning](https://semver.org); `VERSION` holds the current one, and
the builds read it (the add-in reports it, the relay reports it with the commit as build
metadata, `0.1.0-beta+1a2b3c4`).

1. Move the `[Unreleased]` notes in `CHANGELOG.md` under the new version and date, and set
   `VERSION` to match.
2. `mise run ci`, then `mise run release` locally, to check: `dist/MPC-Sidekick-<x.y.z>-mpc-aarch64.zip`,
   checked by Open MPC's catalog check. The release itself is built in CI (step 4), never from a laptop. The catalog takes `X.Y.Z` only, so a pre-release ships as its
   core version, named in the package description.
3. Install it on a device, run the [hardware checklist](docs/hardware-checklist.md), and
   uninstall and reinstall once.
4. Tag `v<VERSION>` and push the tag. The release workflow builds the zip, attests it and the
   binaries in it, and publishes a **draft** release with the changelog section. Download the zip
   from the draft, `gh attestation verify <zip> --repo jhirn/mpc-sidekick`, install it on an MPC, and
   publish the draft (as a pre-release for `-beta` versions). Add a `tested.json` entry for it.
5. Start the next development cycle: set `VERSION` to the next patch with `-dev` (`0.3.0` →
   `0.3.1-dev`) and commit. Builds then report it (the add-in, the relay), and `mise run deploy:dev`
   writes it into the MPC's `addin.manifest`, so the Plugin Manager shows the development build
   rather than the last release. The next release sets the real version in step 1.

## To do

- **Test on emulated MPCs, not just a real one.** Today a change is only checked against the
  simulator (`mise run dev`: the real controller script, a fake MPC) and then on one Live III.
  Run Akai's real `MPC` program from a firmware update image under emulation instead, so
  installs, the add-in's hooks and the relay can be tested without a device, and on models and
  firmware we don't own (Live II, One, X, Force, newer MPC OS). Prior art to build on: Open MPC's
  `modeslot/real_mpc_test.sh` (unpacks an update image and runs its `MPC` under qemu user-mode
  emulation with an add-in preloaded) and the `open-mpc/mpc-compat-tests` suite. The screen,
  touchscreen and panel MIDI would need stand-ins.
- **Move the hacks into a shared runtime that Sidekick depends on.** Everything Sidekick does
  inside the MPC process (`addin/panel.c`: front-panel button and LED injection, Q-Link bank and
  mode switching through the touchscreen, and any later screen hacks) belongs in one small
  add-in that other control surfaces use too, instead of each shipping its own copies of the
  same hooks. It would expose verbs (`qlink bank`, `qlink mode`, `press`, `tap`, events) on a
  socket; Sidekick's relay becomes its first client, and the catalog's `depends` installs it
  along with Sidekick. Proposal, shared with joekays (OXI 16):
  https://gist.github.com/jhirn/dcb476aa91118735b7355d6570f56a51 . MPC Remote and MPC Commander
  (jacob-sabella) have overlapping button and touch injection.
