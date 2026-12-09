# Controls inventory: MPC XL buttons the Live III lacks

Source for the hardware: Akai's *MPC Live III, MPC XL User Guide* (v3.7), Features > Top Panel,
for both models. Source for the script side: the `mpc.controlSurface` virtual buttons in
[open-mpc/mpc-controllers' API reference](https://github.com/open-mpc/mpc-controllers/blob/main/docs/api-reference.md)
(each has `Press`, `Release`, `Hold`, `DoublePress`, pressable from any MPC model). **The
script names are from the API dump and not yet tested on the Live III**; pressing each once on
the device is the next step.

The Key 37 G2 isn't covered yet: no Gen 2 top-panel list was found online.

## What the Live III already has

Data dial, −/+, Shift, Undo/Redo, 16 pads, Pad Banks A–D, Note Repeat, Full Level, 16 Level,
Erase, Copy, Notes/Next Seq, TC, 4 Q-Link knobs and the Q-Link button, Touch Strip and its
button, Menu, Main, Sounds/Favorites, Edit, Arrange/Matrix, Mixer, Load/Project, Save,
Sample Edit, Track Mute/Pad Mute, Set, 16 Step buttons, Prev/Next, Tap Tempo, Loop On,
Rec to Arrange, Rec, Overdub, Stop, Play, Play Start, Event </>, Locate, <</>>, Mic On.

## XL-only controls, grouped

Shift functions are after the slash. "Live III: Shift+…" means the Live III reaches it only
through Shift or a menu.

### Navigation and entry

| XL control | Script button | Notes |
|---|---|---|
| Cursors ↑ ↓ ← → | `cursorUp`, `cursorDown`, `cursorLeft`, `cursorRight` | |
| Numeric keypad 0–9 | `keypad1` … `keypad10` | `keypad10` is likely 0 |
| Enter (keypad) | `enter` | |
| TRK− / TRK+ | `trackDec`, `trackInc` | Previous/next track |

### Screens and modes

| XL control | Script button | Live III today |
|---|---|---|
| Matrix / Config | `matrix` | Shift+Arrange |
| Grid Edit / List Edit | `grid` | menu only |
| Next Seq / Song | `nextSeq`, `song` | Shift+Notes / menu |
| Pad Mute / XYFX | `padMute`, `xyfx` | Shift+Track Mute / menu |
| Mixer / Pad Mix | `trackMixer`, `padMixer` | Mixer (last used) |
| Chop / Convert | `chop` | menu only |
| Stem / Flatten | `stem` | menu only |
| Browse / Pad Assign | `browser`, `padAssign` | Load |
| Favorites | `favourites` | Shift+Sounds |
| Q-Links / Learn (Q-Link Edit) | `qlink`? or `engineMode.RequestModeChange("Q-Link Edit")` | menu only |
| Touch FX / Config | `touchFX` | none |

Screens can also be opened by name: `engineMode.RequestModeChange(name)`, names from
`GetAvailableModes()`.

### Transport, timing and recording

| XL control | Script button | Notes |
|---|---|---|
| Metronome / Config | `metronome` | |
| TC On/Off / Config | `tcOnOff` | Live III's TC opens the window |
| Quantize / All TRKS | `quantizeApply` | Applies only while TC is on |
| Loop On / Punch In | `loopOn` | Punch In: Shift |
| Arrange / Clip (record destination) | `recordToArrange` | Live III has Rec to Arrange |
| Read/Write / Clear (automation) | none found | `project.GlobalAutomationFilterType` is writable |
| Audition / Lock | `stepSeqAudition` | |
| Prev / Next with Nudge | `stepSeqPrev`, `stepSeqNext` | Live III has Prev/Next |

### Channel strip (current track)

| XL control | Script route | Notes |
|---|---|---|
| Tracks, Outputs, Returns, Submixes | `tracks`, `outputs`, `returns`, `submixes` | Select the first track of that kind |
| Rec Arm | `normalTracks[i].SetRecArm(bool)` | No `recArm` button outside the Force |
| Track FX | `trackFx` | Opens the current track's inserts |
| Mute, Solo | `mute`?, `tracks.SetMute/SetSolo(name, bool)` | `tracks.*` takes the track **name** |
| Channel Control knob | `tracks.SetTrackVolume(name, v)` | |
| Channel level meter | none | The Lua API has no metering |

### Audio I/O (hardware only)

Gain 1/2, Rear/Front, +48V, 3/4 Rec Gain, Dir/Main, Stereo/Mono and the input meters are
analog controls with no script equivalent. `usbSelect` and `prePost` exist as buttons but only
matter with the XL's I/O and meters.

## Next steps

1. With the MPC back online, press each script button once and note what it does on the
   Live III (some may only work on the XL's panel).
2. Pick the groups for the Controls tab: likely Screens, Transport/timing, Channel strip and
   Navigation.
3. Find the Key 37 G2's extra buttons (Akai's Gen 2 guide or the device itself).
