# MPC controller-script references

We link to the upstream research rather than copying the full repository. This keeps
technical claims attributed and avoids a stale duplicate. The upstream skill is written
for Claude; use it as a reading guide, not as a drop-in Copilot skill.

## Core references

- [mpc-controllers](https://github.com/open-mpc/mpc-controllers)
- [Capabilities by task](https://github.com/open-mpc/mpc-controllers/blob/main/docs/capabilities.md)
- [Lua API reference](https://github.com/open-mpc/mpc-controllers/blob/main/docs/api-reference.md)
- [Known limitations](https://github.com/open-mpc/mpc-controllers/blob/main/docs/limitations.md)
- [Dated findings](https://github.com/open-mpc/mpc-controllers/blob/main/docs/findings/FINDINGS.md)
- [Community findings](https://github.com/open-mpc/mpc-controllers/blob/main/docs/findings/COMMUNITY.md)
- [Recipes index](https://github.com/open-mpc/mpc-controllers/blob/main/docs/recipes/README.md)
- [Upstream controller-script skill](https://github.com/open-mpc/mpc-controllers/blob/main/skill/SKILL.md)

The API reference and skill focus on MPC 3.10.1.8. Sidekick's hardware is on 3.10.1.12,
so treat unverified API behavior as a hypothesis and test it on the device.

## Q-Link bank investigation

- The MPC API dump lists `mpc.controlSurface.qlink` and `shift` virtual buttons, but
  upstream reports that Q-Link `Press`/`Hold` can be no-ops.
- The API reference lists no selected-bank getter or direct Q-Link bank setter.
- `mpc.tui.MouseDown/MouseUp` exists, but we have not found a documented or verified
  way to use it to switch Q-Link banks.
- Sidekick's attempted virtual-button commands reached the script but did not change the
  MPC's active bank. The browser controls now change only the local highlight and do not
  send bank commands to the MPC.
- The TUI mouse methods remain unverified; without a reliable signature or target
  coordinates, calling them would be speculative rather than a supported control route.

Keep the hardware result in [the hardware checklist](./hardware-checklist.md) separate
from API presence or successful command delivery.

## Q-Link bank/mode: live API enumeration (device, 3.10.1.12, 2026-12-07)

`pairs()` works on the sol2 objects, so the exposed API can be listed directly on the
device. The active Q-Link bank/mode is **not** reachable from the controller-script Lua:

- `controlSurface` buttons (`qlink`, `bank1`-`bank4`, `shift`, …) expose only
  `Press` / `Release` / `Hold` / `DoublePress` — **no LED / lit / value state to read**.
- `controlSurface.qlinks[i]` exposes `GetPosition`, `GetTargetName`, `GetValue`,
  `GetValueString`, `SetPosition`, `SetValue`, `Touch`, `Twist` (+ `TargetName` /
  `ValueString` properties). **No `IsTouched`, no bank/active flag.**
- The Q-Link functions are **bound**: call `q.SetValue(0.5)`, not `q:SetValue(0.5)` (passing `q`
  as the first argument reads it as 0: `SetPosition` then zeroes the Q-Link). Measured on
  METRONOME LEVEL (device, 3.10.1.12, 2026-12-08):
  - `GetValue()` / `SetValue(v)` use **each parameter's own units**: 0-1 on METRONOME LEVEL,
    0-100 on TIME CORRECT STRENGTH (`SetValue(0.5)` rounds to 0 there). No way to read the range.
  - `Twist(n)` turns n knob ticks. Some parameters need several ticks per step (tempo and TIME
    DIVISION: 10), and the MPC carries the remainder over to the next call, as with the real
    knob: ten `Twist(1)` move tempo 1 bpm (measured 2026-12-09; an earlier note here said
    remainders were dropped, which was wrong).
  - `SetPosition(n)` sets 0-127 and `GetPosition()` lags.
  - Best route: the native CC binding on Sidekick's own MIDI port (adapter-design.md); then the
    add-in's real knob; then `Twist`.
- `engineMode` exposes `CurrentMode`, `CurrentPopup`, `RequestModeChange` — engine mode
  only, nothing Q-Link.
- No `currentQLinkMode`, `QLinkMode`, `CurrentBank` or similar on `controlSurface`,
  `qlinks`, `engineMode`, `ui`, `modeMenu`, `features` or `project`. Those names exist as
  strings in the MPC binary but are internal C++, not Lua-exposed.

**Conclusion.** Reading the active bank (the bank LED) and switching bank/mode are both
impossible through the exposed API. The virtual `qlink.Press()` reaches the script but does
not cycle the hardware bank (upstream notes Q-Link `Press`/`Hold` can be no-ops). The only
remaining script-side routes are speculative:

- **Switch**: drive the touchscreen with `mpc.tui.MouseDown/MouseDrag/MouseUp` at the
  on-screen Q-Link controls — coordinate-dependent and layout-fragile, unverified.
- **Detect**: read the bank variable from MPC's C++ memory via the native bridge
  (`process_vm_readv`) — needs reverse-engineering its address per firmware build.

## Hybrid LD_PRELOAD add-in route (device findings, 2026-12-07)

Idea: keep the controller script for efficient Q-Link data, add an LD_PRELOAD add-in for
the hardware-level bank control the Lua sandbox can't reach.

- **Front-panel buttons/knobs are NOT evdev.** `/proc/bus/input/devices` shows only the
  power key, `gpio-keys`, and the `ILI210x` touchscreen (`event2`). So the clean
  evdev-injection trick (how `mpc-addin-remote` injects touch) does not apply to the
  Q-Link button.
- **The panel is internal MIDI** on card0 `Private` (`amidi` port `hw:0,1`): buttons send
  notes in, MPC sends LED/OLED updates out on the same port (MPC owns the tx substream).
- **Twister's approach is inline function hooks at hard-coded binary offsets** (e.g.
  `image + 0x7b74b70`), which break on every firmware build — high effort, brittle.
- **Open question that decides the clean route:** does MPC read the panel via ALSA *seq*
  (client 16:1, injectable by an external seq client) or via *rawmidi* `hw:0,1` directly
  (a userspace process cannot feed a rawmidi input)? If seq, the add-in can inject the
  Q-Link button note to switch banks and sniff the LED stream to detect the active bank —
  all offset-free. If rawmidi-direct, injection/sniffing must happen inside MPC (hooking),
  back to the brittle route.
- **Next experiment:** sniff `hw:0,1` input while pressing the Q-Link button and cycling
  banks to capture the button note (and whether injected notes switch the bank).

## Panel MIDI sniff result (device, 2026-12-07)

Sniffed the panel ports with `amidi` (correct form `hw:0,0,N`):

- `hw:0,0,0` (Public), `hw:0,0,1` (Private), `hw:0,0,2` (DIN-A) input substreams all return
  **"Device or resource busy"** — MPC holds the panel rawmidi **exclusively** and reads it
  directly, not via the shareable ALSA *seq* ports. So **no external process can sniff or
  inject** the panel, and seq injection won't reach MPC's panel handler. The external-MIDI
  add-in idea is out.
- The user confirmed a **bank can be selected by tapping a row on the touchscreen**, so the
  bank selector is on-screen and `mpc.tui.MouseDown/MouseUp` can switch banks with no add-in
  (coordinates TBD by reading `/dev/input/event2` while tapping each row). Detection would be
  optimistic (track the selection we made).
- The viable **add-in** route is **symbol interposition** (LD_PRELOAD wrapping MPC's
  `read`/`write`/`snd_rawmidi_*` on the panel fd), not Twister-style offset hooking: it can
  read button notes, inject a Q-Link press to switch, and watch LED writes to detect the
  active bank — stable across firmware.

## Panel add-in result (device, 2026-12-07)

Built the interposition add-in (`addin/panel.c`). Confirmed on the Live III, firmware build
`20261106132031`:

- The MPC's `MIDI` thread waits in `poll()` with a timeout on the panel input fd plus a wake
  fd, then reads through libasound's `snd_rawmidi_read` → libc `read`. Wrapping `poll`/`ppoll`
  and `read` is enough to inject.
- Panel in: Q-Link button = note `0x00` ch1 (`90 00 7f` / `80 00 00`), Shift = note `0x31`.
  Panel out: bank LEDs = CC `0x5a`–`0x5d`, value `03` lit / `00` off. CC `0x00` is the Q-Link
  button's own LED. The panel sends a sysex heartbeat every 4 s.
- Injected presses switch banks forward, and with an injected Shift, backward. The LEDs also
  follow banks picked on the touchscreen, so detection covers every way the bank changes.
- Q-Link mode can't be picked from the panel: holding the button opens an on-screen overlay,
  and the choice is a touchscreen tap (evdev `event2`, not panel MIDI).
- The two panel output fds swap order between app starts; the add-in watches every output fd.

## Q-Link modes (device, 2026-12-07)

- Holding the Q-Link button opens an overlay of 15 mode tiles; the choice is a touchscreen
  tap. No panel LED or MIDI message reports the mode.
- The MPC reads the ILI210x touchscreen (`/dev/input/event2`) through libinput, which waits
  on its own epoll set. A tap is `ABS_MT_TRACKING_ID`, `ABS_MT_POSITION_X/Y`, `BTN_TOUCH 1`,
  `ABS_X/Y`, `SYN_REPORT`; the release is `TRACKING_ID -1`, `BTN_TOUCH 0`, `SYN_REPORT`.
- Injected taps (an eventfd registered in libinput's epoll set under the touchscreen's data)
  switch modes reliably; the Q-Link names the script reads change to match.
- Some modes (e.g. Project 1/2, Track FX) reset the bank to A when picked.
- In Track FX the Q-Links are laid out in columns rather than rows; a per-mode layout in the
  page is a possible follow-up.
- The framebuffer (`/dev/fb0`) is blank; the MPC draws through DRM, so screen capture isn't
  a cheap way to read the overlay.

## Mode switching pitfalls (device, 2026-12-07)

- `engineMode.CurrentPopup` reads `Q-Links` while the mode overlay is open; it opens 0.5–0.8 s
  into a held press. A fixed 300 ms wait tapped too early under load.
- Holds under ~200 ms also count as a Q-Link tap (bank +1). A 2 s hold released without a tap
  changes nothing.
- On the Browser screen a tap at a tile position hit the browser UI (it switched the MPC to
  Pad Mixer), so tapping without confirming the overlay is unsafe.
- Within ~2 s after a mode change, the next switch's tap was often lost (Pan → Screen
  failed 2 of 3 with a 1.2 s gap, 0 of 3 with 2 s).
- The add-in sees its own injected taps, so its mode is what it sent, not proof the app took it.
  The Q-Link target names in state.json are the ground truth (Screen: `TRACK LEVEL`,
  Volume: `<track>`, Pan: `<track> (Pan)`, Send n: `<track> (Send n)`).
