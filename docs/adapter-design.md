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
| | `mappings.controlSurface.qlinks.AddInfiniteCCToQLink(ch, cc, q)` + CCs on the script's port | script + a MIDI port | exact, any of 16, no bank change | ✓ LCXL, OXI; binding ✓ SK, delivery ✗ SK so far |
| | `qlinks[i].Twist(n)` | script | per-parameter scaling, drops remainders | ✓ SK (lossy) |
| Set a Q-Link to a position | `AddAbsoluteCCToQLink` + absolute CC | script + port | 0–127 of the range | ? binding ✓ SK |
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

### The native CC route: what we found

- With the script bound to a MIDI port, `AddInfiniteCCToQLink(0, 20+i, i)` (dot form) and
  `AddAbsoluteCCToQLink` register for all 16 Q-Links: `IsQLinkMappedInfinite` reports true.
- The script only loads (`OnLoad`) once its `.ini` port connects. Port names in the `.ini`
  are the MPC's device names; only the MPC's enabled virtual pair ("JUCE Virtual MIDI
  Input/Output 2") loaded it here. Only the `.lua` is signed, so the port lines can be edited.
- Sending CCs into the MPC's own JUCE virtual ports (ALSA 128:0, 128:1) did **not** reach
  the bindings. Which ALSA port feeds which MPC device name is still unclear.
- The likely clean route: Sidekick registers **its own ALSA sequencer port** ("MPC Sidekick")
  and the script binds to it. The MPC only enumerates ports when it starts (OXI L6), so the
  port must exist before the app does: the add-in's constructor or a small service creates
  it, not the relay (which the script starts). Go can do it without cgo (raw `/dev/snd/seq`
  ioctls), or the add-in in C.
- If it works, knob turns stop needing the add-in, the firmware gate and the bank change.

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
network access stays opt-in (`bind`).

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
