# Architecture

## Pieces

| Piece | Runs on | Role |
|---|---|---|
| `script/MpcSidekick.lua` | MPC app (Lua 5.4, controller-script loader) | Reads MPC state, runs commands |
| `relay/` (`sidekick`) | MPC Linux, as root | HTTP server: page, state, commands |
| `relay/web/index.html` | Browser (iPad Safari) | 4x4 grid + buttons, live via `/events` |

Why a relay at all: iPad Safari has no Web MIDI, and a controller script can only talk
MIDI or (we hope) files. The relay turns that into plain HTTP.

## Script ↔ relay contract

Both sides share `/dev/shm/mpc-sidekick/` (tmpfs, so nothing wears the flash).

**`state.json`** is written by the script whenever something changes (checked every 50 ms), and at
least once a second as a heartbeat. The script writes `state.json.tmp` and then renames it, so readers
never see a half-written file. The relay also falls back to the last valid copy.

```json
{
  "mode": "Main",
  "track": { "name": "Drums", "index": 0, "count": 3 },
  "qlinks": [ { "n": "Vol T1", "v": "-6.0 dB", "p": 0.42 }, … 16 entries, index 0–15 ]
}
```

`p` is `GetPosition()` clamped to 0–1, or `null`. It lags one change (known MPC behaviour)
and is only used for the bar. Q-Link indices are column-major on the Live III. The page
lays them out that way and has a setting to switch to row-major.

**`cmd`** is written by the relay: one `<seq> <action>` per line, newest last, with the last
32 kept. The script remembers the highest `seq` it has run, and on load it skips
everything already in the file. Only one writer ever touches each file, so there are no
lock or truncation races. `seq` starts at the relay's start time in milliseconds, so a
relay restart never reuses a number.

## HTTP API (port 6740)

| Method | Path | Notes |
|---|---|---|
| GET | `/` | The page (embedded) |
| GET | `/events` | Server-Sent Events: one `data: <same JSON as /state>` per change, plus a 1 s heartbeat |
| GET | `/state` | `{"age_ms": N, "state": {…}}`; polling fallback. `age_ms` > 3000 means the script is stale |
| POST | `/cmd` | form field `a` = `prev` \| `next` \| `new` → `{"seq": N}` |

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
| Mode | `mpc.engineMode.CurrentMode.value` | yes |
| Popup guard | `mpc.engineMode.CurrentPopup.value` | yes |
| Current track | `mpc.tracks.currentTrack.Name/Index`, `SizeNormalTracks()` | yes |
| Next / prev track | `mpc.controlSurface.trackInc/trackDec` `.Press()/.Release()` | yes |
| New track | `mpc.tracks.CreateTrack()` | **no**, listed in the API dump only |
| File bridge | Lua `io.open`, `os.rename` | **unknown**, logged on load |

## Ideas / next

- **No-hardware port:** have the relay register its own ALSA sequencer client (as
  `mpc-addin-remote` does) so the script's `.ini` binds to it, no USB device needed. This
  is also Plan B if `io` turns out to be unavailable: MIDI SysEx through that port
  replaces the files.
- Merge the Q-Link export into the Launch Control XL 3 script, so one script drives both.
- More buttons: anything under `mpc.controlSurface.*` is one entry in `ACTIONS` plus one
  in the relay's allow-list.
- Survive reboots (Open MPC's add-in restore pattern).
