# API contract

What Sidekick relies on, on the MPC and between its own parts. Target: MPC Live III
(product code ACVG), MPC OS 3.11, firmware build `20261129170449` (earlier entries were found
on 3.10.1, build `20261106132031`, and still hold unless noted).

Tags: **[dv]** verified on that device (dated in [findings/FINDINGS.md](findings/FINDINGS.md));
**[xv]** verified by another project, credited in [findings/COMMUNITY.md](findings/COMMUNITY.md);
**[p0]** not yet verified. A claim isn't re-decided without new device evidence.

The general controller-script API is documented by
[open-mpc/mpc-controllers](https://github.com/open-mpc/mpc-controllers/blob/main/docs/api-reference.md);
this file records the subset Sidekick uses and what it found beyond it.

## 0. Script loading

- A `.ini` + `.lua` pair in `<user root>/MPC Documents/Devices/MpcSidekick/` (the add-in copies
  it there from `/data/mpc-addins/sidekick/` when the app starts). **[dv]**
- Unsigned, with no `checksum=` line: MPC OS 3.11 loads it when Preferences > Enhancements >
  Unverified Controller Scripts is on (read from `/data/Settings/MPC/MPC.settings`; the add-in
  reports it as `scripts_allowed`). **[dv]**
- `input=`/`output=` name an ALSA sequencer port; the script loads (`OnLoad`) only when that
  port exists **while the MPC app starts**. A port that appears later is subscribed by the
  MPC (within a second) but the script isn't loaded. **[dv]**
- Sidekick's `.ini` names `MPC Sidekick` (the relay's port, §6). The MPC lists it in
  Preferences > MIDI as an input, Track on by default; the options are saved in
  `/data/Settings/MPC/MPC.settings` and matched by device **name**, not ALSA ID. **[dv]** Whether Track routing passes
  the CCs to the armed track while the script holds the port: **[p0]**.
- Lua 5.4 (sol2); no `io`/`os`; `package.loadlib` works (the bridge). **[dv]**
- Device table `MpcSidekick`: `OnLoad`, `OnUnload`, `HandleTimer` (`timer.Start(ms)`),
  `HandleMIDI*`. `print()` → `journalctl -u acvs`. **[dv]**

## 1. Q-Links (`mpc.controlSurface.qlinks[i]`, i = 0-15)

- Functions are **bound**: `q.GetValue()`, `q.Twist(n)`; passing `q` as the first argument
  breaks them (`SetPosition` then zeroes the Q-Link). **[dv]** [xv: OXI L7]
- `GetTargetName()`, `GetValueString()`: name and display text. **[dv]** Can both be empty
  for a working parameter. [xv: OXI L13]
- `GetValue()` / `SetValue(v)`: the value in **each parameter's own units** (0-1 on METRONOME
  LEVEL, 0-100 on TIME CORRECT STRENGTH); the range can't be read. **[dv]**
- `GetPosition()` / `SetPosition(n)`: 0-127; `GetPosition` lags one change. **[dv]**
  [xv: OMC: `SetPosition` may change only the display]
- `Twist(n)`: n knob ticks. Tempo and TIME DIVISION take 10 per step; the remainder carries
  over between calls, as on the knob. **[dv]**
- No `IsTouched`, no bank or mode, no Q-Link edit state. **[dv]**
- Index order: the API numbers Q-Links bottom row up (1-4 = the screen's bottom row).
  **[dv]** [xv: OXI]. Bank layout per mode: [qlink-layouts.md](qlink-layouts.md).

### Native bindings (`MpcSidekick.mappings.controlSurface.qlinks`)

- `AddInfiniteCCToQLink(channel, cc, qlink)`, `RemoveInfiniteCCToQLink(channel, cc)`,
  `IsQLinkMappedInfinite(channel, cc)`; `AddAbsoluteCCToQLink(channel, cc, qlink)`,
  `RemoveAbsoluteCCToQLink(channel, cc)`. Dot form, 0-based channels. **[dv]** [xv: LCXL, OXI]
- Sidekick binds relative turns on channel 0 and absolute positions on channel 1, CC `20+q`.
  **[dv]**
- Relative values: 1-63 clockwise, 65-127 counter-clockwise (two's complement); applied
  exactly like the hardware knob, in any bank, without changing the bank. **[dv]**
- Absolute 0-127 spans each parameter's own range (TIME CORRECT STRENGTH 0/50/100 at
  0/64/127). **[dv]**
- CCs must arrive on the script's own port: the MPC's JUCE virtual ports didn't reach the
  bindings. **[dv]**

## 2. Engine mode and popups (`mpc.engineMode`)

- `CurrentMode.value`: the screen ("Main Mode", "Track Edit", …). **[dv]**
- `CurrentPopup.value`: the open popup ("Q-Links" while the Q-Link mode overlay is open,
  "No Popup" otherwise). **[dv]**
- Project-scoped native calls can abort the MPC under a popup, uncatchably: Sidekick's edits
  and `new` refuse while one is open. [xv: OXI L8, OMC C6]
- `RequestModeChange(name)`: **[p0]** (names follow the menu labels [xv: OMC C11]).

## 3. Tracks (`mpc.tracks`)

- `currentTrack.Name` / `Index`, `SizeNormalTracks()`: **[dv]**
- `CreateTrack()`: fails (`false`, error value a function). **[dv]** Not used.
- `normalTracks[i]` properties and name-keyed functions: [xv: OXI, OMC C13]; unused so far.

## 4. Front panel (panel add-in, inside the MPC app)

The app opens `/dev/snd/midiC0D0` exclusively; only code inside the app (LD_PRELOAD,
libc wrappers) sees or injects panel MIDI. **[dv]**

| Control | Message (channel 1) | Direction | Tag |
|---|---|---|---|
| Q-Link button | note `0x00` (press/release); hold opens the mode overlay | in | [dv] |
| Shift | note `0x31` | in | [dv] |
| Q-Link knob k (0-3, top down) touch | note `0x54+k` | in | [dv] |
| Q-Link knob k turn | CC `0x10+k`, `01`-`3f` cw, `7f` down ccw, ~every 10 ms | in | [dv] |
| Q-Link mode buttons (One G2 map) | notes `0x3b` Project, `0x3c` Track, `0x3d` Pad Scene, `0x3e` Pad Param, `0x3f` Screen | in (accepted though the Live III has none) | [dv] [xv: QE] |
| Bank LEDs 1-4 | CC `0x5a`-`0x5d`, `03` lit / `00` off | out | [dv] |
| Q-Link button LED | CC `0x00` | out | [dv] |
| Heartbeat | sysex every 4 s | in/out | [dv] |

- The app handles **one MIDI message per `read()`**; injected bytes must be delivered one
  message per read. **[dv]**
- Knob turns count only once the touch has registered (~120 ms). One message may carry up to
  ±63 steps (Sidekick sends ±10). **[dv]**
- Holds under ~200 ms count as a Q-Link tap (bank +1); a long hold released without a tap
  changes nothing. **[dv]**
- No message reports the Q-Link mode; mode buttons send no LED feedback. **[dv]**
- The two panel output fds swap order between app starts. **[dv]**
- Q-Link mode numbers, as Sidekick numbers the overlay tiles (1-8 the top row, 9-15 below):
  1 Volume, 2 Send 1, 3 Send 3, 4 Project 1, 5 Track, 6 Pad Scene, 7 MIDI, 8 Step Seq, 9 Pan,
  10 Send 2, 11 Send 4, 12 Project 2, 13 Track FX, 14 Pad Param, 15 Screen. **[dv]**

## 5. Touchscreen (panel add-in)

- ILI210x, `/dev/input/event2`, read through libinput's epoll set. **[dv]**
- A tap: `ABS_MT_TRACKING_ID`, `ABS_MT_POSITION_X/Y`, `BTN_TOUCH 1`, `ABS_X/Y`, `SYN_REPORT`;
  release: `TRACKING_ID -1`, `BTN_TOUCH 0`, `SYN_REPORT`. **[dv]**
- Mode overlay tiles in raw touch units: x = 303 + 207·col, y = 1782 (tiles 1-8) / 1332
  (9-15). **[dv]**
- Writing events to the evdev node also injects. [xv: REM]; Sidekick uses an eventfd in
  libinput's epoll set.

## 6. Sidekick's MIDI port

- An ALSA sequencer client and port named `MPC Sidekick`, owned by the relay (raw
  `/dev/snd/seq` ioctls; capabilities READ | SUBS_READ; type MIDI_GENERIC | SOFTWARE |
  APPLICATION). The MPC subscribes to it by itself. **[dv]**
- The add-in starts the relay from its constructor and waits up to 3 s for the port, so it
  exists when the MPC binds scripts. **[dv]**
- The relay runs as its own transient systemd unit, `mpc-sidekick-relay` (`systemd-run`, in
  `/run`), so the MPC service's restarts (KillMode=control-group) don't kill it. **[dv]**
- Restarting the relay recreates the port; the script unloads and returns only when the MPC
  app restarts. **[dv]**
- The relay reads the "MPC Sidekick" input's Track option from `MPC.settings` (read only)
  and reports it as `midi.track` in `/state`. **[dv]**
- After an uninstall (the addin's manifest and binary both gone, twice 2 s apart) the relay
  removes the script copy in Devices, its tmpfs files and log, and exits. **[dv]**

## 7. Sidekick's interfaces

Shared folder: `/dev/shm/mpc-sidekick/` (tmpfs).

**`state.json`** (script → relay), written on change and at least once a second,
atomically (write `.tmp`, rename):

```json
{
  "mode": "Main Mode",
  "track": { "name": "Drum 001", "index": 0, "count": 4 },
  "touched_qlink": null,
  "last_touched_qlink": null,
  "qlinks": [{ "n": "TRACK LEVEL", "v": "0.00dB", "p": 1.0 }],
  "caps": { "native_qlinks": true }
}
```

`qlinks` has 16 entries; `p` is `GetValue()` clamped to 0-1 (meaningful only where the
parameter's units are 0-1). While a popup is open the last state is rewritten every 0.5 s
with `"popup":"<name>"` first. Under the Menu ("Mode Select") and an insert effect's screen
("Insert Effect Parameter Edit") the Q-Links and mode are still read, the track isn't
(`QLINKS_UNDER_POPUP`: each checked on the MPC for a minute of turns).

**`cmd`** (relay → script) and **`panel-cmd`** (relay → add-in): `<seq> <command>` per line,
newest last, the last 32 kept; each reader remembers the highest `seq` it ran. Script
commands: `new`, `qset <q> <hi> <lo>`, `qtwist <q> <n+128>` (the bridge passes up to four
0-255 numbers). Add-in commands: `qlink next|prev`, `qlink bank <1-4>`, `qlink mode <1-15>`,
`qlink turn <bank> <knob> <steps>`; development: `raw <hex>`, `trace 1|0`, `hold`, `gap`,
`bgap`.

**`panel.json`** (add-in → relay, every second): `version`, `firmware`, `device`, `tested`,
`control`, `bank` (1-4|null), `can_select_bank`, `mode` (1-15|null), `can_select_mode`,
counters.

**HTTP** (relay, `bind:port` from `sidekick.conf`, default `0.0.0.0:6740`; every path also under
`/sidekick/`, where MPC Gateway mounts it). With pairing on
(Settings > Security > Pairing: Never by default, Once per device, Every reboot) everything but the page
and `/pair*` answers 403 with `X-Sidekick-Pairing: required` until the browser is paired (never
401: MPC Gateway's Basic-auth login would take it as its password failing); requests from the MPC itself (loopback,
an SSH tunnel) need no pairing, but requests through MPC Gateway (loopback with
`X-Forwarded-*` headers) do. Through the gateway the cookie is `Secure` with `Path=/sidekick/`.

| Request | Result |
|---|---|
| `GET /` | the page |
| `GET /state` | `{"age_ms", "state", "panel", "routes", "midi", "cpu", "web"}`; `age_ms` > 3000 = stale; `panel` null when the add-in isn't reporting; `cpu.relay` is the relay's CPU use in % of one core over the last second (null for the first second); `web` fingerprints the page the relay serves, and the page reloads itself when it changes |
| `GET /events` | Server-Sent Events, one `/state` payload per change plus a 1 s heartbeat |
| `POST /cmd a=turn&q=<0-15>&n=<±1-127>[&bank&knob][&via]` | turns Q-Link q through the best route (`native`, `panel`, `twist`; `via` forces one) → `{"via"}` |
| `POST /cmd a=pos&q=<0-15>&v=<0-1>` | sets a position across the parameter's range (native route only; 409 otherwise) |
| `POST /cmd a=bank-next\|bank-prev\|bank-<1-4>` | Q-Link bank (add-in) |
| `POST /cmd a=mode-<1-15>` | Q-Link mode (add-in; numbers in §4) |
| `POST /cmd a=qtwist\|qset …` | the script's `Twist` / `SetValue` directly |
| `GET /pair` | `{"mode": "never"\|"device"\|"reboot", "paired"}` |
| `POST /pair/start` | shows a 6-digit code on the MPC's screen (script command `pair`; at most one new code every 5 s) |
| `POST /pair/finish code=&label=` | pairs this browser: a 10-year `sidekick_pair` cookie (HttpOnly, SameSite=Strict); 403 wrong code, 410 expired or used (2 min, 5 tries) |
| `POST /pair/forget` | unpairs this browser |
| `GET /security` | `{"httpsOnly", "viaGateway", "gatewayInstalled"}` (Settings > Security > HTTPS only) |
| `POST /security/https-only on=1\|0` | HTTPS only on or off. On only through MPC Gateway (409 otherwise). While on, and while the gateway is installed, requests from the network get a 302 to `https://<host>[:<gateway port>]/sidekick/<path>` (GET) or 403; the gateway and the MPC itself (SSH tunnels) still get through. `relay.sh https-off` turns it off |
| `POST /pair/mode mode=never\|device\|reboot&label=` | sets the pairing mode; while pairing is on, paired browsers only. Turning it on pairs the caller; device→reboot unpairs everyone; reboot→device keeps the pairings; never forgets them all. 409 from `/pair/start`/`finish` while it's off |

`routes` reports the route each capability uses now, e.g. `{"qlink.turn":"native"}`
([adapter-design.md](adapter-design.md)).
