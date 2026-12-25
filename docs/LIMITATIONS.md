# Limitations

Target: MPC Live III, MPC OS 3.11. Each limit has its source (tags as in
[API-CONTRACT.md](API-CONTRACT.md)), what it means for Sidekick, and the workaround that ships.

## MPC API walls (the controller script can't cross)

| Limit | Consequence | Workaround |
|---|---|---|
| No Q-Link bank or mode in the API; `controlSurface.qlink.Press()` does nothing **[dv]** | The script can't show or change the bank or mode | Panel add-in: bank from the LEDs, mode from overlay touches; switching by injected presses and taps |
| `SetValue` / `GetValue` use each parameter's own units; ranges unreadable **[dv]** | No generic "set to 50 %" through the API | Native absolute binding (`a=pos`), which spans each parameter's range |
| `GetPosition` lags; values can lag 1-2 changes on fast turns **[dv]** [xv: OXI L1] | A value read right after a write may be the old one | Read again on the next tick; the page shows what the MPC reports |
| Scripts bind to MIDI ports only while the app starts **[dv]** | The script needs the relay's port before the app looks; a relay restart unloads the script until the app restarts | The add-in starts the relay and waits for its port; the relay runs as its own systemd unit, so app restarts don't touch it; after `relay.sh restart`, restart the app |
| Native calls under a popup can abort the MPC **[xv: OXI L8]** | Edits during a popup are unsafe | Script edits and `new` refuse while a popup is open |
| `tracks.CreateTrack()` fails **[dv]** | No New Track button | Removed; revisit with `controlSurface` buttons |
| No metering in the API [xv: OXI L11] | No level meters on the page | None yet |
| Moving a track across an 8-track mixer page corrupts `normalTracks` until reload [xv: OXI L17] | A future mixer tab could drive the wrong track | Not used yet; reload the project after such a move |
| No Q-Link touch state (`IsTouched` missing) **[dv]** | Bank guessing without the add-in relies on value changes | The add-in's bank LEDs when it runs |

## Front panel and screen (the add-in's walls)

| Limit | Consequence | Workaround |
|---|---|---|
| The app opens the panel exclusively **[dv]** | Only code inside the app can see or inject panel MIDI | LD_PRELOAD add-in wrapping libc only |
| The panel map can change with firmware | Injection could press the wrong button after an update | Switching only on tested firmware and device (`untested_firmware=1` to override); reading the bank works everywhere |
| The app handles one MIDI message per read **[dv]** | Bursts of injected messages were dropped | The add-in delivers injected bytes one message per read |
| Knob turns count only after the touch registers **[dv]** | Turns sent with the touch are lost | Touch, wait 120 ms, then turn |
| 9 of 15 Q-Link modes have no button **[dv]** | Volume, Pan, Sends, MIDI, Step Seq, Track FX switch through the overlay (visible, ~0.8 s, ≥2 s apart) | On MPC OS 3.11: MPC's own mode setter, every mode at once (FINDINGS, "MPC OS 3.11"). Other builds: the shared-table mode notes for 6, the overlay for 9 |
| No message reports the Q-Link mode **[dv]** | Mode changes off the overlay aren't seen by the add-in | On MPC OS 3.11 the add-in hooks MPC's mode setter and sees every change. Otherwise the page recognises the mode from the Q-Link names |
| Project 2, Track FX and Screen can all show empty Q-Links **[dv]** | Their names can't tell them apart | Keep the add-in's mode if it fits, else highlight none |
| Taps land on whatever is under them; the overlay opens late on some screens **[dv]** | A blind tap could press something else (once switched to Pad Mixer) | Tap only after the script reports the "Q-Links" popup; release without tapping otherwise |
| `/dev/fb0` is blank **[dv]** | No cheap screenshot of the MPC screen | DRM capture works [xv: REM]; not used |

## MIDI and network

| Limit | Consequence | Workaround |
|---|---|---|
| The MPC lists "MPC Sidekick" as a MIDI input with Track on by default **[dv]** | Its CCs might reach the armed track **[p0]** | The relay reads the setting from `MPC.settings` (read only) and the page asks the user to turn Track off; Sidekick never writes Akai's settings |
| Open MPC's uninstaller has no hook for files outside the addin folder | The script copy and runtime files would stay | The relay (its own unit) notices the uninstall and removes them, then exits |
| The page is plain HTTP, and pairing is off by default | Anyone who reaches the page can use it; with pairing on, someone capturing traffic on the same Wi-Fi could copy a paired browser's key | Settings > Security > Pairing (Once per device or Every reboot); a network of your own at gigs; MPC Gateway with Settings > Security > HTTPS only for a password and HTTPS. HTTPS was tried and parked (iOS trust and Home Screen problems): branch `feature/https-password-awake` |

## Sidekick's own limits

| Limit | Consequence |
|---|---|
| Tested on one device and firmware | Other models: display should work, switching turns itself off |
| Q-Link drag sensitivity is fixed | A bit fast for fine-tuning wide-range parameters (roadmap) |
| The bank layout is read from MPC only on MPC OS 3.11 (build 20261129170449) | On other builds, Screen mode guesses: columns in Track Edit, rows elsewhere ([qlink-layouts.md](qlink-layouts.md)) |
