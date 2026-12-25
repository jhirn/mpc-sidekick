# Overview

How Sidekick's pieces fit together, in brief. The details are in
[architecture.md](architecture.md).

```
                       ┌──────────────────── MPC app process ─────────────────────┐
 browser ──HTTP──► relay│  MpcSidekick.lua ── bridge.bin        panel.so (add-in)    │
 (web page)  ◄─SSE─ (Go)│  (controller script)  (file access)  (LD_PRELOAD)         │
                    │   └────────▲────────────────▲──────────────────▲─────────────┘
                    │            │                │                  │
                    └──── /dev/shm/mpc-sidekick ──┴── state.json, cmd │
                                  panel.json, panel-cmd ──────────────┘
```

## Two ways into the MPC

Sidekick talks to the MPC app through two very different doors.

**The controller script** is Akai's official extension point: a Lua script the MPC
loads like a MIDI controller's script. It uses the MPC's own API (`mpc.*`), so it is stable
across firmware updates and safe. It can:
- read the 16 Q-Links (target names, values), the current screen, the current track and
  any open popup;
- press the MPC's virtual buttons (`mpc.controlSurface.*`: the future Controls tab);
- bind the 16 Q-Links to CCs on Sidekick's own MIDI port, so the MPC turns them exactly like
  its own knobs, in any bank (the route drags use);
- turn a Q-Link through the API (`Twist`), the fallback when that port is missing.

It **cannot**:
- see or change the Q-Link **bank** or **mode**: the API has no such state, and its
  virtual Q-Link button press does nothing;
- read or write files (the MPC's Lua has no `io`), hence the bridge.

**The panel add-in** (`panel.so`) is loaded into the MPC app with `LD_PRELOAD`. It sits between
the app and the real hardware, below the API: it sees the front panel's MIDI (buttons, knobs,
LEDs) and the touchscreen, and can add its own events as if they came from the hardware. That
gives it what the script can't have:
- the **bank**, from the Q-Link bank LEDs the app lights;
- the **mode**, from the touch on the Q-Link mode overlay;
- **switching** banks (a Q-Link button press) and modes (a mode button note, or a tap on the
  overlay);
- **turning the real Q-Link knob** (touch, relative turns): a fallback for drags, which
  selects that knob's bank.

The price: it depends on the panel's MIDI notes and the screen layout, which a firmware
update could change. So everything that **acts** is gated: it only runs on the firmware build
and device it was tested on (or with `untested_firmware=1`), and `control=0` turns it off.
Reading the bank keeps working everywhere. It wraps only libc functions, never addresses in
the MPC binary.

Rule of thumb: if the MPC's API can do it, the script does it. The add-in is only for what
lives below the API: Q-Link banks and modes (and a fallback for knob turns). It also starts
the relay when the MPC app starts, because the script needs the relay's MIDI port.

## Components

**Web page** (`web/`, built into `relay/web/index.html`). Svelte 5 and Tailwind, one inlined
file of about 36 KB gzipped. Renders the Q-Links in the MPC's layout for the current mode,
the mode panel and the Controls tab; turns taps, drags and the wheel into commands. Live
updates come over Server-Sent Events. Works in any browser; built for an iPad.

**Relay** (`relay/`, Go, static binary on the MPC at `/data/mpc-addins/sidekick/sidekick`).
The only network-facing piece. Serves the page, `GET /state`, `GET /events` (live push) and
`POST /cmd`. Merges the script's `state.json` and the add-in's `panel.json` into one state.
Checks every command against an allow-list and routes it: script commands to `cmd`, add-in
commands to `panel-cmd`, Q-Link turns to the best available route (`routes` in the state).
Owns Sidekick's MIDI port, "MPC Sidekick" (an ALSA sequencer port), which the script's
`.ini` names. Listens on `bind:port` from `sidekick.conf` (the whole network by
default). It refuses POSTs without its own header and requests to unknown host names, so other
websites can't drive it (`relay/guard.go`). With pairing on (Settings > Security > Pairing; off by default) a browser pairs with a code the
script shows on the MPC's screen before it can use the API (`relay/pairing.go`).

**Controller script** (`script/MpcSidekick.lua` and `MpcSidekick.ini`, unsigned: MPC OS 3.11 with Unverified Controller Scripts on). Runs on a
50 ms timer inside the MPC app. Loads only while the relay's MIDI port exists, and then binds
the Q-Links to it. Each tick it reads the Q-Links, screen and track, writes `state.json` when
something changed, and runs queued `cmd` commands. Leaves the project alone while a popup is
open (some API calls can crash the MPC then).

**Bridge** (`bridge/bridge.c`, `bridge.bin`). A small C library the script loads with
`package.loadlib`, because the MPC's Lua has no file access and the MPC doesn't export the
Lua C API. It writes `state.json`, polls `cmd` (with up to four small numeric arguments),
measures the script's CPU use, and starts the relay. It only reads Lua's memory, never
writes it.

**Panel add-in** (`addin/panel.c`, `panel.so`). Described above. When the app starts it also
copies the controller script into the MPC's `Devices` folder and starts the relay,
waiting for its MIDI port so the MPC finds it. Writes `panel.json`
(bank, mode, what it may do) every second and reads `panel-cmd`.

**Packaging** (`addin/addin.manifest`, `sidekick.conf`, `tools/mpc-relay.sh`). An Open MPC
addin: installed to `/data/mpc-addins/sidekick` with Open MPC's installer, which adds
`panel.so` to the MPC app's `LD_PRELOAD`. `relay.sh` starts, stops and restarts the relay.

## A command's path

Dragging a Q-Link tile: page → `POST /cmd a=turn` → relay → CC on "MPC Sidekick" → the MPC
turns the Q-Link as its own knob → script reads it → `state.json` → relay → SSE → page. About
125–170 ms end to end over Wi-Fi.

Fallbacks, chosen by the relay: the add-in turns the real knob (`panel-cmd`), or the script's
`Twist()` (`cmd`).
