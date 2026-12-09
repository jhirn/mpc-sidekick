# Overview

How Sidekick's pieces fit together, in brief. The details are in
[architecture.md](architecture.md).

```
                       ┌──────────────────── MPC app process ─────────────────────┐
 browser ──HTTP──► relay│  MpcSidekick.lua ── bridge.so        panel.so (add-in)    │
 (web page)  ◄─SSE─ (Go)│  (controller script)  (file access)  (LD_PRELOAD)         │
                    │   └────────▲────────────────▲──────────────────▲─────────────┘
                    │            │                │                  │
                    └──── /dev/shm/mpc-sidekick ──┴── state.json, cmd │
                                  panel.json, panel-cmd ──────────────┘
```

## Two ways into the MPC

Sidekick talks to the MPC app through two very different doors.

**The controller script** is Akai's official extension point: a signed Lua script the MPC
loads like a MIDI controller's script. It uses the MPC's own API (`mpc.*`), so it is stable
across firmware updates and safe. It can:
- read the 16 Q-Links (target names, values), the current screen, the current track and
  any open popup;
- press the MPC's virtual buttons (`mpc.controlSurface.*`: the future Controls tab);
- turn or set a Q-Link through the API (`Twist`, `SetValue`), the fallback for drags.

It **cannot**:
- see or change the Q-Link **bank** or **mode**: the API has no such state, and its
  virtual Q-Link button press does nothing;
- turn a Q-Link the way the hardware knob does: `SetValue` and `Twist` behave differently per
  parameter (see references.md);
- read or write files (the MPC's Lua has no `io`), hence the bridge.

**The panel add-in** (`panel.so`) is loaded into the MPC app with `LD_PRELOAD`. It sits between
the app and the real hardware, below the API: it sees the front panel's MIDI (buttons, knobs,
LEDs) and the touchscreen, and can add its own events as if they came from the hardware. That
gives it what the script can't have:
- the **bank**, from the Q-Link bank LEDs the app lights;
- the **mode**, from the touch on the Q-Link mode overlay;
- **switching** banks (a Q-Link button press) and modes (a mode button note, or a tap on the
  overlay);
- **turning a Q-Link knob** exactly like a hand would (touch, relative turns), so every
  parameter steps as on the MPC.

The price: it depends on the panel's MIDI notes and the screen layout, which a firmware
update could change. So everything that **acts** is gated: it only runs on the firmware build
and device it was tested on (or with `untested_firmware=1`), and `control=0` turns it off.
Reading the bank keeps working everywhere. It wraps only libc functions, never addresses in
the MPC binary.

Rule of thumb: if the MPC's API can do it, the script does it. The add-in is only for what
lives below the API: Q-Link banks, modes and knob turns.

## Components

**Web page** (`web/`, built into `relay/web/index.html`). Svelte 5 and Tailwind, one inlined
file of about 36 KB gzipped. Renders the Q-Links in the MPC's layout for the current mode,
the mode panel and the Controls tab; turns taps, drags and the wheel into commands. Live
updates come over Server-Sent Events. Works in any browser; built for an iPad.

**Relay** (`relay/`, Go, static binary on the MPC at `/data/mpc-addins/sidekick/sidekick`).
The only network-facing piece. Serves the page, `GET /state`, `GET /events` (live push) and
`POST /cmd`. Merges the script's `state.json` and the add-in's `panel.json` into one state.
Checks every command against an allow-list and routes it: script commands to `cmd`, add-in
commands to `panel-cmd`. Listens on `bind:port` from `sidekick.conf` (device only by
default); no login of its own.

**Controller script** (`script/MpcSidekick.lua`, signed by `MpcSidekick.ini`). Runs on a
50 ms timer inside the MPC app. Each tick it reads the Q-Links, screen and track, writes
`state.json` when something changed, and runs queued `cmd` commands. Leaves the project alone
while a popup is open (some API calls can crash the MPC then). Starts the relay when it loads.

**Bridge** (`bridge/bridge.c`, `bridge.so`). A small C library the script loads with
`package.loadlib`, because the MPC's Lua has no file access and the MPC doesn't export the
Lua C API. It writes `state.json`, polls `cmd` (with up to four small numeric arguments),
measures the script's CPU use, and starts the relay. It only reads Lua's memory, never
writes it.

**Panel add-in** (`addin/panel.c`, `panel.so`). Described above. Also copies the signed
controller script into the MPC's `Devices` folder when the app starts. Writes `panel.json`
(bank, mode, what it may do) every second and reads `panel-cmd`.

**Packaging** (`addin/addin.manifest`, `sidekick.conf`, `tools/mpc-relay.sh`). An Open MPC
addin: installed to `/data/mpc-addins/sidekick` with Open MPC's installer, which adds
`panel.so` to the MPC app's `LD_PRELOAD`. `relay.sh` starts, stops and restarts the relay.

## A command's path

Dragging a Q-Link tile: page → `POST /cmd a=knob` → relay → `panel-cmd` → add-in → touch and
turn the knob → the MPC changes the value → script reads it → `state.json` → relay → SSE →
page. About 100 ms end to end.

Without the add-in's control (untested firmware): page → `a=qtwist` → relay → `cmd` →
bridge → script → `Twist()` → same way back.
