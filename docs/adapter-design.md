# Design: a best-available adapter API

**Status: proposal.** Nothing here is built yet.

## Goal

One API that exposes as much of the MPC as possible. For each capability it picks the best
route that works on *this* device and firmware, and says which one it picked. Sidekick's page
is its first client; other addin authors can be the next. When Akai extends the controller
API, or a route breaks after a firmware update, the adapter switches routes and clients
don't change.

## Routes we know, per capability

Status: **✓** verified on a Live III (3.10.1), **✗** tried and failed, **?** untested.
Sources, credited per route:

| Label | Source | Author |
|---|---|---|
| SK | this repo | |
| OXI | [mpc-oxi-e16](https://github.com/JoeKays/mpc-oxi-e16) (`docs/LIMITATIONS.md`) | JoeKays |
| REM | [MPC Remote](https://github.com/jacob-sabella/mpc-addin-remote) (`src/surface.c`, `touch.c`, `capture.c`) | jacob-sabella |
| CMD | [MPC Commander](https://github.com/jacob-sabella/mpc-addin-commander) | jacob-sabella |
| OMC | [open-mpc/mpc-controllers](https://github.com/open-mpc/mpc-controllers) (`docs/api-reference.md`, `docs/findings/`) | Open MPC contributors |
| LCXL | [mpc-launchcontrolxl-mk3](https://github.com/fuzboxz/mpc-launchcontrolxl-mk3) | fuzboxz |
| QE | [QEngine](https://github.com/Peyton-C/QEngine) (`shims/mpcsurface`) | Peyton-C |

When a route ships, its code comment names the source too.

| Capability | Route | Where | Fidelity | Status |
|---|---|---|---|---|
| Read Q-Link names/values | `controlSurface.qlinks[i].GetTargetName/GetValueString/GetValue` | script | exact (values lag 1–2 changes) | ✓ SK |
| Turn a Q-Link like the knob | inject knob touch + relative CC on the panel | add-in | exact, but selects that bank | ✓ SK |
| | `mappings.controlSurface.qlinks.AddInfiniteCCToQLink(ch, cc, q)` + CCs on Sidekick's own ALSA port | script + own MIDI port | exact, any of 16, no bank change | ✓ LCXL, OXI, SK |
| | `qlinks[i].Twist(n)` | script | per-parameter scaling, drops remainders | ✓ SK (lossy) |
| Set a Q-Link to a position | `AddAbsoluteCCToQLink` + absolute CC | script + own MIDI port | 0–127 of each parameter's range | ✓ SK |
| | `qlinks[i].SetValue(v)` | script | units differ per parameter | ✓ SK (unusable generally) |
| Q-Link bank: read | bank LEDs on the panel | add-in | exact | ✓ SK |
| Q-Link bank: set | inject the Q-Link button | add-in | exact | ✓ SK |
| | `controlSurface.qlink.Press()` | script | does nothing | ✗ OMC, SK |
| Q-Link mode: read | touch on the overlay; or match Q-Link names | add-in | exact after a pick | ✓ SK |
| Q-Link mode: set | One-G2 mode-button notes (6 modes, map from QE) | add-in | instant | ✓ SK |
| | hold Q-Link + tap the overlay tile (all 15) | add-in | visible overlay, ~0.8 s | ✓ SK |
| Press an MPC button | `controlSurface.<name>.Press()` (~130 buttons, every model) | script | as the button | ? (✓ OMC on other models) |
| | inject the button's panel note | add-in | exact, only buttons this panel has | ✓ SK (Q-Link, Shift) |
| | REM `surface_send` / buttons profile | REM addin | exact | ✓ REM |
| Open a screen | `engineMode.RequestModeChange(name)` | script | names differ by firmware | ? OMC |
| Touch the screen | eventfd in libinput's epoll | add-in | exact | ✓ SK |
| | `write()` to the touchscreen's evdev node | any root process | exact, simpler | ✓ REM |
| | `tui.MouseDown/Drag/Up` | script | ? | ? OMC |
| Capture the screen | DRM scanout read | any root process | exact | ✓ REM (`/dev/fb0` is blank: ✗ SK) |
| Track volume/pan/sends/mute/solo/arm | `tracks.*(name, …)`, `normalTracks[i]` | script | exact; cross-page track moves corrupt slots | ✓ OXI, OMC |
| Create a track | `tracks.CreateTrack()` | script | | ✗ SK |
| Transport | `sequencer.*`, `controlSurface.play/stop` | script | | ? OMC |

### The native CC route: verified (2026-12-09)

Prototype on the Live III (3.10.1): a Go program registered an ALSA sequencer client and port
named **"MPC Sidekick"** (raw `/dev/snd/seq` ioctls, no cgo), and the script was built with
`input=`/`output=MPC Sidekick`.

- The MPC **subscribed to the new port by itself within a second**, without an app restart
  (so OXI's L6, ports bound only at start, doesn't apply to new input ports here).
- The script loaded on that port, and `AddInfiniteCCToQLink(0, 20+i, i)` /
  `AddAbsoluteCCToQLink(1, 20+i, i)` (dot form, `(channel, cc, qlink)`) bound all 16 Q-Links.
- **Relative CCs turned Q-Links exactly like the knob**, in any bank, with no bank change:
  TIME CORRECT STRENGTH −5 (100 → 95), TIME DIVISION +10 ticks (1/16 → 1/16T), tempo +10 ticks
  (88 → 89 bpm), while bank A stayed selected (these are in banks B and D).
- **Absolute CCs set a position across each parameter's own range**: 0/64/127 gave
  0/50/100 on TIME CORRECT STRENGTH and −INF/−5.90/+6.00 dB on METRONOME LEVEL.
- The MPC's own JUCE virtual ports (ALSA 128:0, 128:1) did not deliver to the bindings; an
  own port is the route.
- The script only loads while its port exists. So the port's owner must start without the
  script: today the script starts the relay, which would have to change (the add-in, which
  the MPC always loads, can start it).

Credit: the binding is fuzboxz's (mpc-launchcontrolxl-mk3) and JoeKays' (mpc-oxi-e16) route;
the ALSA port is Sidekick's addition.

### Measured: three routes for `qlink.turn` (2026-12-09)

Built into the relay (`a=turn`, with `via=` to force a route) and measured from a Mac over
Wi-Fi, polling `/state` until the value changed. Latency includes the network and the poll.

| Route | +10 ticks, median latency | Ten +1 ticks | Side effects |
|---|---|---|---|
| native (own MIDI port) | 125–170 ms | exact (TC STRENGTH +10, tempo +1 bpm, TIME DIVISION +1) | none |
| panel (add-in, real knob) | 295–340 ms | exact | selects the Q-Link's bank |
| twist (script `Twist`) | 210–250 ms | exact | none |

All three gave the same values on these parameters; the MPC keeps a per-Q-Link remainder,
like the knob. Native is the fastest and is the MPC's own knob handling (OXI found the
software write paths inconsistent across parameter classes, L5), so it is the first choice;
twist is a sound fallback that needs nothing; the add-in's route is last but one, for when
neither the port nor the script is there.

Startup: the MPC binds controller scripts to ports only while it starts, so the add-in starts
the relay from its constructor and waits (up to 3 s) for the port. Verified after a redeploy
and after a cold start with the relay stopped. The script now loads only while the relay's
port exists.

## The adapter

### Shape

A capability is a verb with typed arguments: `qlink.turn(q, steps)`, `qlink.bank.set(b)`,
`button.press(name)`, `screen.open(name)`, `track.volume(name, v)`. Each has an ordered list
of **providers** (routes), best first. A provider:

- lives where its route lives: the script (Lua), the add-in (C), or the relay (Go);
- reports **availability** by detection, not by version tables wherever possible: the API
  function exists, a probe succeeds (`IsQLinkMappedInfinite`, the bank LED seen, the port
  connected). Firmware/device allow-lists remain only for routes that can't be probed
  safely (injecting panel notes);
- declares its **fidelity** (exact, approximate, visible side effect such as an overlay or
  a bank change) so a client can decide whether to use it.

The **broker** is the relay. Each provider host already reports state: the script in
`state.json`, the add-in in `panel.json`. Both gain a `caps` object (capability → available,
fidelity, reason). The relay merges them, picks the best available provider per capability,
and routes each call to that provider's command channel (`cmd` or `panel-cmd`).

### API for clients

- `GET /api/v1/caps`: every capability, the provider chosen, and the alternatives with why
  each is or isn't available. The page uses it to enable controls; authors use it to see
  what a device can do.
- `POST /api/v1/<capability>` with JSON arguments, e.g. `{"q": 7, "steps": -3}`.
- `GET /api/v1/state` and `/api/v1/events` (SSE): today's state, plus `caps`.
- The current `/cmd` form stays as the page's transport until it moves to `/api/v1`.

The relay listens on localhost by default, so other addins on the device can use it too;
network access is set with `bind` (open by default; the relay accepts only its own commands).

### How it helps with firmware updates

- A new Akai API function shows up as a provider that detects itself and outranks the hack
  it replaces, without client changes (e.g. a scriptable Q-Link bank).
- A route that breaks fails its probe or its allow-list and the next provider takes over,
  with the reason visible in `/api/v1/caps`.

## Challenging today's implementation

| Today | Challenge | Proposed |
|---|---|---|
| Knob turns inject panel MIDI, switch banks | Native CC binding turns any Q-Link without a bank change or firmware gate | Try the own-ALSA-port route; keep panel injection as the next provider |
| Touch injected via libinput's epoll set (wraps `epoll_ctl`) | REM writes to the evdev node: no hook needed | Switch mode-overlay taps to evdev writes; keep watching touches |
| Bank/mode read only inside the add-in | Fine: no API exists | Keep; report through `caps` |
| Script ignores Q-Link mode | Q-Link names identify most modes | Add a name-based mode reader as a fallback provider |
| One-off commands (`new`, `qset`, `qtwist`, `knob`) | Ad hoc | Capability verbs through the broker |
| Panel injection duplicates REM's `surface.c` | Two addins hooking the same port | Later: one shared surface addin (see the parked shared-surface idea) |

## Suggested order

1. Native CC route: own ALSA port + script binding. Decide the first provider for
   `qlink.turn`.
2. `caps` reporting in `state.json` and `panel.json`; `/api/v1/caps`.
3. Broker routing for the existing commands; the page reads `caps`.
4. `button.press` via `controlSurface.*` with a per-button verification pass: the Controls tab.
5. Evdev touch for the overlay; name-based mode reading.
6. Write the client API doc for other authors.
