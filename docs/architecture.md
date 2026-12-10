# Architecture

## Pieces

| Piece | Runs on | Role |
|---|---|---|
| `script/MpcSidekick.lua` | MPC app (Lua 5.4, controller-script loader) | Reads MPC state, runs commands |
| `relay/` (`sidekick`) | MPC Linux, as root | HTTP server: page, state, commands |
| `web/` → `relay/web/index.html` | Browser (iPad Safari) | Svelte page, built into one file the relay embeds. Tabs: Q-Links (grid, banks, modes) and Controls; live via `/events` |
| `addin/panel.c` (`panel.so`, optional) | Inside the MPC app (LD_PRELOAD) | Active Q-Link bank and mode; switches them by injecting Q-Link presses and touchscreen taps |

Why a relay at all: iPad Safari has no Web MIDI, and a controller script can only talk
MIDI or, through a native library, files. The relay turns that into plain HTTP.

## Script ↔ relay contract

Both sides share `/dev/shm/mpc-sidekick/` (tmpfs, so nothing wears the flash).

**`state.json`** is written by the script whenever something changes (checked every 50 ms), and at
least once a second as a heartbeat. The script writes `state.json.tmp` and then renames it, so readers
never see a half-written file. The relay also falls back to the last valid copy.

```json
{
  "mode": "Main",
  "track": { "name": "Drums", "index": 0, "count": 3 },
  "touched_qlink": null,
  "last_touched_qlink": 5,
  "qlinks": [ { "n": "Vol T1", "v": "-6.0 dB", "p": 0.42 }, … 16 entries, index 0–15 ]
}
```

`p` is `GetPosition()` clamped to 0–1, or `null`. It lags one change (known MPC behaviour)
and is used as the normalized position for control bars. Track Level and Metronome Level use
their displayed dB values for a green-to-red bar on a -60 to +6 dB visual scale, with a 0 dB
marker. Known parameter ranges are shown at bar endpoints; transpose is centered at zero.
`touched_qlink` is the index of a currently touched Q-Link, or
`null`; `last_touched_qlink` is the most recently touched Q-Link index and the script retains
it after release. The MPC API doesn't expose the selected Q-Link bank; the panel add-in (below) does. Without
it, tapping a grid cell selects its bank in the browser only. The page defaults to displaying each Q-Link bank as a column; the Settings dialog can
instead display banks as rows. Banks always group sequential Q-Link indices (1–4, 5–8, 9–12,
13–16). In column mode, Bank A is leftmost; in row mode, Bank A is at the bottom. The selected
orientation and color theme are saved in the browser's local storage. The page has two tabs, Q-Links and
Controls (extra buttons, meant to grow into the MPC XL's buttons for smaller MPCs). On the
Q-Links tab the grid and the bank buttons sit in their own container; beside it (landscape)
or below it (portrait) is the Q-Link mode panel, styled after the MPC's own mode overlay
(colored icons, the active mode highlighted). It shows while the panel add-in reports a mode
or can switch it; on phone landscape it shows icons only. The available themes are
Retro and Black; both use Akai-red highlights, with Black as the default. Each bank is a
labeled lane containing its four Q-Link cells. Settings apply immediately; boolean Q-Link
values such as On/Off use an indicator light instead of a position meter. At phone widths
(430px and below) and short landscape screens (500px tall and below), header details and track
buttons are hidden, Q-Link labels are shortened, and tiles keep a usable minimum size; the page
has a 320px minimum width.
When relay data is unavailable or stale, the Q-Link grid and track controls are hidden and a
centered disconnected message is shown; the header connection icon also opens the status message
on tap.

**`cmd`** is written by the relay: one `<seq> <action>` per line, newest last, with the last
32 kept. The script remembers the highest `seq` it has run, and on load it skips
everything already in the file. Only one writer ever touches each file, so there are no
lock or truncation races. `seq` starts at the relay's start time in milliseconds, so a
relay restart never reuses a number.

## File bridge

The MPC's Lua has no `io` or `os`, but `package.loadlib` works, so the script loads
`/data/mpc-addins/sidekick/bridge.so` (`bridge/bridge.c`). The MPC doesn't export the Lua C API, so the
library reads its string arguments straight from Lua 5.4's memory layout and never writes to it.
It answers by how many values it returns. It reads through `process_vm_readv`, so a wrong pointer
is an error, not a crash of the MPC app. It also exposes a thread-CPU clock the script
uses to time its own ticks (Lua has none), so the self-throttle reacts to real CPU cost
rather than to scheduling latency. The script refuses to use it on any Lua but 5.4 (5.5 lays
strings out differently). On `OnLoad`, it also runs the duplicate-safe relay launcher so the
relay starts whenever MPC loads the script, including after a reboot. This avoids changing the
read-only system image. Measured on the Live III: 55 µs per write.

## Panel add-in

The MPC app opens the front panel's rawmidi device (`/dev/snd/midiC0D0`) exclusively, so
only code inside the app sees or sends panel MIDI. `addin/panel.c` is preloaded into it and
wraps libc only: `open*`/`close` to find the panel fds by path, `read`/`write` to see the
traffic, and `poll`/`ppoll` to add an eventfd to the app's MIDI-thread wait so injected bytes
get read. It never patches or calls into the MPC binary.

Panel map (Live III, firmware build `20261106132031`): the Q-Link button is note `0x00` on
channel 1 (Shift + Q-Link cycles backwards; Shift is note `0x31`), and the bank 1–4 LEDs are
CC `0x5a`–`0x5d` going out, non-zero for the active bank. Q-Link *modes* are picked on the touchscreen while the button is held: an overlay with 15
tiles, 8 on the top row and 7 below. In raw touch units the tiles are every 207 from x=303,
at y=1782 and y=1332 (Live III). The add-in finds the touchscreen fd (the evdev device with
`ABS_MT_POSITION_X`) and reads its events, so the first touch while the button is held tells
it the mode; it remembers it in `/dev/shm/mpc-sidekick/panel-mode` across MPC app restarts. To pick a
mode it injects the button press, waits until the Q-Link overlay is really open, taps the
tile, and releases. "Really open" comes from the controller script: while a popup is open
it writes the last state once more, marked `{"popup":"<name>",…}`, and the overlay is the
popup `Q-Links` (it opens 0.5–0.8 s into the hold). If it doesn't open within 1.5 s (some
screens, e.g. Browser, behave differently) the add-in releases without tapping: a tap there
would land on the screen underneath, and a long hold doesn't count as a bank press. It also
refuses while any other popup is open. Switches start at least 2 s after the previous
release: closer than that, the tap after a mode change was often lost. Mode commands that
queue up meanwhile collapse to the newest.

Six modes skip the overlay. The Live III has no Q-Link mode buttons, but its firmware takes
the MPC One Gen 2's (notes from QEngine's `mpcsurface`): `0x3b` Project, `0x3c` Track, `0x3d`
Pad Scene, `0x3e` Pad Param, `0x3f` Screen. They switch at once. Project opens Project 1 from
any other mode and toggles 1 <-> 2 when pressed again, so Project 2 is two presses unless the
MPC is already on Project 1. Nearby notes (`0x38`-`0x3a`, `0x40`-`0x45`) did nothing, so
Volume, Pan, Sends, MIDI, Step Seq and Track FX still need the overlay.

The app reads
touches through libinput's own epoll set, so `epoll_ctl` is wrapped too: when libinput adds
the touchscreen, the add-in adds an eventfd to the same set with the same registration data.
When that fires, libinput reads the touch fd and gets the queued events from `read()`.

**Q-Link knobs** (Live III, 3.10.1): knob k (0-3, top to bottom) sends note `0x54+k` while
touched and relative turns on CC `0x10+k` (`01`-`3f` clockwise, `7f` down counter-clockwise),
a message every ~10 ms. The app ignores turns until the touch has registered (the add-in
waits 120 ms), and one message may carry several steps (the add-in sends up to ±10).
`qlink turn <bank> <knob> <steps>` selects the bank if needed, touches the knob, turns it and
lets go after 400 ms without turns. The app also handles only the first MIDI message of a
read, so the add-in hands out injected bytes one message per `read()`.

Tile numbers, as the page names them: 1 Volume, 2 Send 1, 3 Send 3, 4 Project 1, 5 Track,
6 Pad Scene, 7 MIDI, 8 Step Seq, 9 Pan, 10 Send 2, 11 Send 4, 12 Project 2, 13 Track FX,
14 Pad Param, 15 Screen. The mode is unknown (`null`) until one is picked, unless a value
was remembered. A mode changed some other way than the overlay (the Q-Links screen, a mode
button) isn't seen by the add-in; the page then recognises the mode from the Q-Link names
(`web/src/lib/modeGuess.ts`, patterns measured per mode). Project 2, Track FX and Screen can
all be empty: then the add-in's mode is kept if it is one of those three, else nothing is
highlighted.

Gating, so a firmware update can't make it press the wrong button:

- **Display** (the `bank` field) only reads LED writes, and works on any firmware.
- **Selection** needs all of: the firmware build (`/etc/version`) and device are on the
  add-in's tested list (or `sidekick.conf` says `untested_firmware=1`), `sidekick.conf` doesn't
  say `control=0`, the panel input was found, and a bank LED write has been seen. Each press waits for the LED to
  move before the next one.
- **Mode selection** additionally needs libinput's touchscreen registration, and is refused
  while the Q-Link button is physically held.

**`panel.json`** (add-in → relay, rewritten every second and on each bank change):
`{"version","firmware","tested","bank": 1-4|null,"can_select_bank","mode": 1-15|null,"can_select_mode", …counters}`.
The relay serves those fields as `"panel"` in `/state` and `/events`, or `null` when the
file is over 3 s old (add-in not running).

**`panel-cmd`** (relay → add-in), same format as `cmd`: `qlink next`, `qlink prev`,
`qlink bank <1-4>`, `qlink mode <1-15>`; for development also `raw <hex>` and `trace 1|0`
(`mise run mpc:panel-cmd …`). `trace` logs panel traffic to `panel.trace`;
`trace=1` in `sidekick.conf` turns it on from startup.

Install: the release zip carries Open MPC's addin installer (`install.sh`/`addin-lib.sh`
from mpc-vst-plugins, fetched by `tools/openmpc.sh`); it installs to
`/data/mpc-addins/sidekick` and adds `panel.so` to the shared LD_PRELOAD drop-in next to other addins. The
drop-in is in `/run`, so Addin Restore re-applies it after a reboot.

## HTTP API (port 6740)

| Method | Path | Notes |
|---|---|---|
| GET | `/` | The page (embedded) |
| GET | `/events` | Server-Sent Events: one `data: <same JSON as /state>` per change, plus a 1 s heartbeat |
| GET | `/state` | `{"age_ms": N, "state": {…}}`; polling fallback. `age_ms` > 3000 means the script is stale |
| POST | `/cmd` | form field `a` = `new` (script), or `bank-next`, `bank-prev`, `bank-1`…`bank-4`, `mode-1`…`mode-15` (panel add-in) → `{"seq": N}` |
| POST | `/cmd` | `a=knob&bank=<1-4>&knob=<1-4>&n=<±1-127>` turns a Q-Link knob (panel add-in); `a=qtwist&q=<0-15>&n=<±1-127>` and `a=qset&q=<0-15>&v=<0-1>` use the script's `Twist` / `SetValue` (units per parameter, see references.md) |

## Latency

The relay stats `state.json` every 10 ms (tmpfs, so it's practically free) and pushes each change to
every open `/events` stream at once. The page falls back to polling `/state` every 120 ms if
EventSource fails, and reconnects if heartbeats stop arriving (iPad sleep, Wi-Fi hop).

| Stage | Worst case |
|---|---|
| Q-Link turned → script writes (50 ms tick) | 50 ms |
| File change → relay notices | 10 ms |
| Relay → browser (LAN) | a few ms |

Measured end to end against the fake MPC in headless Chromium: **median 21 ms, max 70 ms**
(previously ~120–220 ms with plain polling).

## MPC API used

All calls are guarded (`pcall`, plus a log line the first time something is missing).

| Need | Call | Verified on device? |
|---|---|---|
| Q-Link name / value / position | `mpc.controlSurface.qlinks[i].GetTargetName/GetValueString/GetPosition` | yes (LCXL3 project) |
| Q-Link touch state | `mpc.controlSurface.qlinks[i].IsTouched` | **no**, guarded; verify on device |
| Mode | `mpc.engineMode.CurrentMode.value` | yes |
| Popup guard | `mpc.engineMode.CurrentPopup.value` | yes |
| Current track | `mpc.tracks.currentTrack.Name/Index`, `SizeNormalTracks()` | yes |
| Q-Link bank selection | No API; done by the panel add-in | yes, with the add-in (3.10.1.12) |
| New track | `mpc.tracks.CreateTrack()` | **no**: fails on the Live III (3.10.1); removed from the page |
| File bridge | `package.loadlib` | yes (Addin Restore); our library only in its own process |

Future work is on the roadmap in the [README](../README.md#roadmap).
