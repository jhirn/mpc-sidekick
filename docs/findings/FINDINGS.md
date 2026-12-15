# Findings

Sidekick's research log, in the order things were found, on an MPC Live III (MPC OS 3.10.1.12,
build `20261106132031`) unless noted. Entries are kept as written; later corrections are noted
under the entry they correct. The settled facts are in [../API-CONTRACT.md](../API-CONTRACT.md).

## F: Q-Link bank investigation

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

## F: Q-Link bank/mode: live API enumeration (device, 3.10.1.12, 2026-12-07)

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

## F: Hybrid LD_PRELOAD add-in route (device findings, 2026-12-07)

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

## F: Panel MIDI sniff result (device, 2026-12-07)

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

## F: Panel add-in result (device, 2026-12-07)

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

## F: Q-Link modes (device, 2026-12-07)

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

## F: Mode switching pitfalls (device, 2026-12-07)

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

## F: Q-Link writes (device, 2026-12-08)

- The Q-Link functions are bound: `q.SetValue(v)` works, `q:SetValue(v)` passes `q` as the value.
- `SetValue`/`GetValue` use each parameter's own units: METRONOME LEVEL 0-1, TIME CORRECT
  STRENGTH 0-100. A 0-1 drag via `SetValue` only ever set TIME CORRECT STRENGTH to 0 or 1.
- `Twist(1)` didn't move tempo or TIME DIVISION; `Twist(10)` moved one step.
  *Correction (2026-12-09):* the remainder carries over; ten `Twist(1)` move tempo 1 bpm.

## F: Q-Link knobs on the panel (device, 2026-12-08)

- A real turn: touch note `0x54+k`, then CC `0x10+k` every ~10 ms, `01`-`03` clockwise,
  `7f`/`7e` counter-clockwise. (MPC Remote's map, measured on 3.9.1, has the same numbers.)
- Injected turns were ignored until the touch had registered: touch, wait ~120 ms, turn.
- Injected bursts counted as one tick: the app handles only the first message of a `read()`.
  Fixed by delivering one message per read.
- One message carries several steps: `0a` = +10, `76` = −10.

## F: The Q-Link mode from its names (device, 2026-12-10)

Names per mode in a 4-track project: Volume = track names; Pan/Send n = `<track> (Pan)`,
`<track> (Send n)`; Project 1 = `Out 1/2 (Volume)`…; Track = `Volume`, `Send 4`, …, `Solo`,
`Mute` in fixed slots; Pad Scene = one pad, many parameters (`A15 (Level)`, `A15 (Pan)`);
Pad Param = many pads, one parameter (`A01 (Level)`…); MIDI = `Snd Control n`,
`Sustain On/Off`; Step Seq = `STEP n\nVELOCITY`. Project 2, Track FX and Screen were empty.
No panel message or LED reports the mode, including for the mode buttons.

## F: Native Q-Link bindings through an own MIDI port (device, 2026-12-09)

- `AddInfiniteCCToQLink(0, 20+i, i)` and `AddAbsoluteCCToQLink(1, 20+i, i)` (dot form) bind;
  `IsQLinkMappedInfinite(0, 20+i)` reports true.
- The script loads only when its `.ini` port exists at app start. The MPC's own JUCE virtual
  ports (ALSA 128:0/128:1) loaded it (port pair 2, enabled in its MIDI settings) but CCs sent
  into them didn't reach the bindings.
- A raw ALSA sequencer client/port "MPC Sidekick" was subscribed by the MPC within a second
  (hot), but the script loaded only after an app restart with the port present.
- Through it: relative CCs turned TIME CORRECT STRENGTH −5, TIME DIVISION +10 ticks, tempo
  +10 ticks, in banks B/D while bank A stayed selected; absolute 0/64/127 gave 0/50/100 and
  −INF/−5.90/+6.00 dB.
- Measured from a Mac over Wi-Fi (median to a visible change): native 125-170 ms, add-in
  knob 295-340 ms, `Twist` 210-250 ms; all three exact on ten +1 ticks.
- The MPC lists "MPC Sidekick" in Preferences > MIDI as an input, Track on.

## F: Mode buttons and other panels (device, 2026-12-08)

- The MPC One Gen 2's Q-Link mode notes (`0x3b`-`0x3f`, from QEngine's mpcsurface) work on
  the Live III. Project opens Project 1, again toggles to 2. Shift adds nothing. Notes
  `0x38`-`0x3a`, `0x40`-`0x45` do nothing.

## F: Popups (device, 2026-12-08)

- The script stopped writing state under popups, so holding the Q-Link button made the page
  say "disconnected". It now rewrites the last state every 0.5 s under a popup (the timer
  slows there: a 1 s beat came out at 2.4 s).

## F: MIDI device settings are matched by name (device, 2026-12-10)

- The MPC saves per-device MIDI options in `/data/Settings/MPC/MPC.settings` (escaped JSON
  inside the XML): `deviceName`, `deviceId` (ALSA `client-port`), `displayName`, `track`,
  `global`, `sync`, `control`, `ignoreAuto`, …
- "MPC Sidekick" defaults to Track on. With its saved entry's `deviceId` changed to a bogus
  value (Track off), the MPC still showed Track off: entries are matched by `deviceName`.
- With the add-in starting the relay first, Sidekick's client number is 129 each start.

## F: Uninstall and the relay's lifetime (device, 2026-12-10)

- Open MPC's `uninstall.sh` removes the addin's files (settings included) and its LD_PRELOAD
  entry (in `/run` on the Live III; nothing under `/etc`), then restarts the MPC. It has no hook
  for files elsewhere.
- A relay started from inside the MPC app lives in `acvs.service`'s cgroup, and the service's
  `KillMode=control-group` kills it on every app restart, including the uninstall's. Started
  with `systemd-run` as its own unit, it survives and could clean up: after an uninstall
  nothing of Sidekick remained but the MPC's own MIDI-settings entry.
- Restarting the relay recreates its MIDI port; the script logged "unloaded" and stayed so
  until the app restarted.

## F: Watching files with inotify (device, 2026-12-10)

- inotify works on the MPC's tmpfs (`/dev/shm`) and data partition. The relay watches folders, not
  files, because the script and the add-in replace their files by rename.
- In Go, read inotify through a non-blocking fd wrapped in `os.NewFile`: closing a raw fd does not
  wake a goroutine blocked in `read`, and the reused fd number hands the next watcher's events to the
  stale reader.
- Use `syscall.SizeofInotifyEvent` (16): `unsafe.Sizeof(syscall.InotifyEvent{})` is 20, because Go
  pads the trailing zero-length name field.
- Two writes within one kernel clock tick share an mtime, so the relay compares contents.
- Measured: page update 113–133 ms after a native turn (was 125–170 ms with the 10 ms poll); the
  idle relay wakes ~20 times a second (Go runtime and the script's heartbeat) instead of 100+.

## F: Upgrades and the relay's port (device, 2026-12-10)

- After an upgrade the old relay is still running when the app starts. `relay.sh start` replaces it,
  but the add-in used to look for the port without waiting for `relay.sh`: the old relay's port
  passed, the script bound to it, and unloaded when that relay stopped a second later. The add-in now
  waits for `relay.sh` (at once when the relay is current, about a second when it starts one, at
  most 10 s) before it looks. Two deploys in a row came back on the native route with no extra restart.

## F: The script timer's floor (device, 2026-12-10)

- `dev.timer.Start(ms)` does not fire faster than about every 50 ms: asked for 15 or 25 ms, the
  script still ran about every 55 ms (200 ticks took ~11 s, as at 50 ms). 100 ms is honored.
- Asking for less than 50 ms made the page slower: a native turn reached the page in a median of
  ~218 ms at 15 or 25 ms, against ~122 ms at 50 ms (16 turns each). So the script stays at 50 ms,
  and an Update rate setting was tried and dropped.

## F: Level curve and named values (device, 2026-12-10)

- Levels (TRACK LEVEL, METRONOME LEVEL, and each track in Volume mode, where the Q-Link is named
  after the track) report a position x from 0 to 1 in 128 knob steps, and dB = 6 + 40·log10(x):
  `-INF dB` at 0, -60 dB at 3.2%, 0 dB at 70.8%, +6 dB at 1. The page's level meter uses that curve.
- METRONOME ENABLE has four values, in knob order: Off, Play, Record, PlayRecord. A step-by-one turn
  can leave it in place: it moves about every 6-8 knob steps.
- Pan reads `50L` … `C` … `50R`, linear in the knob (position 0 to 1). Step sequencer Q-Links are
  named `STEP <n>\n<PARAM>`; with VELOCITY a step reads `OFF` (no note) or `0%`-`100%`.
- Modes in the panel add-in's numbering run down the overlay's columns: 1 Volume, 2 Send 1, 3 Send 3,
  4 Project 1, 5 Track, 6 Pad Scene, 7 MIDI, 8 Step Seq, 9 Pan, 10 Send 2, …
- Sends ("Drum 001 (Send 1)") follow another curve: dB = 20·log10(x), `-INF dB` at 0, -6.02 dB at
  0.5, 0.00 dB at the top. They have no headroom above 0 dB.

## F: The restart after a cold boot (device, 2026-12-14)

- After a cold boot the MPC app starts, then about 23 s later it stops and starts again. That is
  Open MPC's Addin Restore (a port-less controller script): add-ins load through an LD_PRELOAD
  drop-in in `/run` (the root is read-only), a reboot clears `/run`, and Addin Restore writes the
  drop-in back and restarts the app. Every Open MPC add-in waits for that second start; Sidekick
  can't avoid it.
- A controller script whose `.ini` names no port loads on every start (Addin Restore's has none),
  and `mpc.ui.popups.ShowInfoPopup(text)` runs without error from one. A startup notice built
  that way was tried and set aside (commit 12b85b2).
- Deleting the drop-in and restarting the app does not replay a cold boot: Addin Restore then
  didn't restore it (it seems to remember it already ran this boot).

## F: MPC OS 3.11: the Q-Link mode, set directly (device + Ghidra, 2026-12-15)

Build `20261129170449` (MPC OS 3.11), MPC Live III. Ghidra project (not in this repo):
`~/src/mpc/ghidra`; addresses below are file virtual addresses (Ghidra adds `0x100000`).

- **The 3.11 SDK has no Q-Link bank or mode API.** Lua `controlSurface.qlink:Press()`/`:Hold()` still
  do nothing; `qlinks.CurrentMode` is nil. Named controls through `mappings.controlSurface.AddCCToControl`
  reach MPC (`Mode` opens the menu, `Track FX` the insert list) but `Q-Links`, `Project`, `Program`,
  `Screen`, `Pad Scene`, `Pad Parameter` don't touch the Q-Links. MIDI Learn's "Q-Link Mode" target
  (40) reaches only Screen, Project 1/2, Program, Pad Scene, Pad Parameter: its handlers clamp to 0-5.
  No MIDI Learn target selects the Q-Link bank.
- **One property holds the mode:** `QLinkModeController + 0x68`, a `Property<QLinkMode>` whose setter
  (`0x1e25880`) locks, stores the value at `+0x50` and notifies listeners. The enum (from its name
  table at `0x1e60de0`): 0 Screen, 1 Project 1, 2 Project 2, 3 Program (Track), 4 PadScene,
  5 PadParameter, 6 Track Effects Rack, 7 MIDI, 8 ClipGridLevel (Volume), 9 ClipGridPan, 10-13
  ClipGridSend1-4, 14 StepSequencer.
- **Every route ends in that setter:** the overlay tile (closure `0x40582b0`), the mode notes
  (closures `0x1e63ac8` = 3, `0x1e63ba0` = 0, ...), MIDI Learn (`0x23618e4`/`0x2361a48`, queued),
  project load (`0x1e63ca0`, a controller listener). `QLinkModeController::setMode` (`0x1e63960`)
  calls it too, guarding 14 (Step Sequencer) when it isn't available.
- **All on "MPC 3 Main"**, the process's main thread (JUCE's message thread, renamed after start).
  Its event loop calls `poll()` ~2,000-3,000 times a second, mostly with timeout 0.
- **Setting it ourselves works when called at the top of that loop** (the add-in waits in the
  main thread's `poll()` on an eventfd and calls `setMode` when it fires): all 15 modes switch at
  once, the overlay and MPC's "Q-Links: <mode>" notice follow, also with the overlay or the menu
  open. 500 changes back to back and a 3-minute soak (148 changes) left the same process running.
  Called from inside libinput's `read()` the value was taken but the Q-Links didn't follow.
- **Copying a new `panel.so` over the loaded one crashes MPC** (SEGV, SIGILL): the running process
  has the file mapped. Several crashes during this work came from `scp` onto the live file, not
  from the hook. Replace it by rename (as Open MPC's installer does), then restart. A crash makes
  MPC switch every beta enhancement off on its next start (VST2 support included).
- Cost: MPC at idle measured 24.0% of one core with the hook and the main-thread `poll()` wrapper,
  23.4% with the 0.2.0 add-in (20 s samples).
