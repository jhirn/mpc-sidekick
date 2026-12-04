# Architecture

## Pieces

| Piece | Runs on | Role |
|---|---|---|
| `script/MpcSidekick.lua` | MPC app (Lua 5.4, controller-script loader) | Reads MPC state, runs commands |
| `relay/` (`sidekick`) | MPC Linux, as root | HTTP server: page, state, commands |
| `relay/web/index.html` | Browser (iPad Safari) | 4x4 grid + buttons, live via `/events` |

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
it after release. The MPC API doesn't expose the selected Q-Link bank when no knob is touched.
Tapping a grid cell selects its bank in the browser only; it doesn't switch the MPC's hardware
bank. The page defaults to displaying each Q-Link bank as a column; the Settings dialog can
instead display banks as rows. Banks always group sequential Q-Link indices (1–4, 5–8, 9–12,
13–16). In column mode, Bank A is leftmost; in row mode, Bank A is at the bottom. The selected
orientation and color theme are saved in the browser's local storage. The available themes are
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
`/data/mpc-sidekick/bridge.so` (`bridge/bridge.c`). The MPC doesn't export the Lua C API, so the
library reads its string arguments straight from Lua 5.4's memory layout and never writes to it.
It answers by how many values it returns. It reads through `process_vm_readv`, so a wrong pointer
is an error, not a crash of the MPC app. It also exposes a thread-CPU clock the script
uses to time its own ticks (Lua has none), so the self-throttle reacts to real CPU cost
rather than to scheduling latency. The script refuses to use it on any Lua but 5.4 (5.5 lays
strings out differently). On `OnLoad`, it also runs the duplicate-safe relay launcher so the
relay starts whenever MPC loads the script, including after a reboot. This avoids changing the
read-only system image. Measured on the Live III: 55 µs per write.

## HTTP API (port 6740)

| Method | Path | Notes |
|---|---|---|
| GET | `/` | The page (embedded) |
| GET | `/events` | Server-Sent Events: one `data: <same JSON as /state>` per change, plus a 1 s heartbeat |
| GET | `/state` | `{"age_ms": N, "state": {…}}`; polling fallback. `age_ms` > 3000 means the script is stale |
| POST | `/cmd` | form field `a` = `bank-prev` \| `bank-next` \| `new` → `{"seq": N}` |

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
| Q-Link bank forward | `mpc.controlSurface.qlink` `.Press()/.Release()` | command exercised; visual bank change unverified |
| Q-Link bank backward | `mpc.controlSurface.shift` + `mpc.controlSurface.qlink` press/release | command exercised; visual bank change unverified |
| New track | `mpc.tracks.CreateTrack()` | **no**, listed in the API dump only |
| File bridge | `package.loadlib` | yes (Addin Restore); our library only in its own process |

## Ideas / next

- Merge the Q-Link export into the Launch Control XL 3 script, so one script drives both.
- More buttons: anything under `mpc.controlSurface.*` is one entry in `ACTIONS` plus one
  in the relay's allow-list.
