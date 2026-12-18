# Q-Link assignments in MPC OS 3.11 (build 20261129170449)

Where a Q-Link's assignments (targets) live, and how MPC changes them, for showing and editing them in Sidekick
without Q-Link Edit. Addresses are VAs (Ghidra = VA + 0x100000). Found 2026-12-17.

## Getting to a Q-Link

- `QLinkModeController` (the object Sidekick already has: `qm_prop - 0x68`); its current Q-Link mode at `+0xb8`
  (MPC's enum; 1-6 are the modes MPC learns in: Project 1, Project 2, Track, Pad Scene, Pad Param, Track FX).
- `group = FUN_1e628c0(controller, mode)`, then the undoable group interface at `group + 0x138`
  (`UndoableAssignableControlGroup`, vtable `0x7cbb440`). Changes through it go through MPC's commands (undoable).
- `getControl(q)`: interface vtable `+0xe8`, returns a `shared_ptr` through x8 (`call_sret` in addin/panel.c).

## A Q-Link (control object)

| Offset | What |
|---|---|
| `+0x1a8` | Momentary, an int property (value at `+0x1c`): 0 off, 1 go to previous, 2 go to minimum (checked against MPC's own menu) |
| `+0x3b8`, `+0x3c0` | its targets: a vector of `shared_ptr<Target>` (16 bytes each). `FUN_1f153a0(control, i)` returns target i (or `control + 0x228` when out of range) |

Every Q-Link seen had one target, an empty one too (a placeholder, to confirm).

## A target (measured 2026-12-17)

The vector holds `shared_ptr`s to wrapper objects; the target's data is at `*(wrapper + 0x10)` (Ghidra 0x201d9e4): often right after the wrapper (`+0x60`), but not always.
Each field below was found by changing it in Q-Link Edit (driven through MPC Remote's HTTP API) and diffing the data:

| Offset | Field | Values |
|---|---|---|
| `+0x20`, `+0x24` | Control Input min, max | floats 0-1 (100% = 1.0, 95% = 0.95) |
| `+0xb0`, `+0xb4` | Parameter Range min, max | floats 0-1, normalised (Volume: -INF = 0, +6 dB = 1) |
| `+0xbc` | Control Input curve (the range's skew; mirrored at `+0x13c`) | Linear 1.0, Logarithmic 1.8, Exponential 0.5 |
| `+0x138` | Flip | a byte, 1 flipped (the screen swaps min and max; the values stay). The rest of the word is uninitialised |
| `+0x140` | Toggle | read as a byte: 0 Off, 1 Toggle, 2 Trigger Max |

What a target is (by RTTI, on the device): the vector's elements point to a `ProjectControlAssignment` (vtable
`0x7d9a538`); its data (the fields above) is embedded at `+0x60`. In that data:

| Offset | What |
|---|---|
| `+0x08` | parameter id (Track Volume: 7) |
| `+0x10` | the `Track` it belongs to (vtable `0x7e11fe8`); the track's name is a string pointer at `Track + 0x870` ("Drum 001") |
| `+0x18` | parameter type (`0x101` for a track parameter) |

Parameter names ("Volume", "Pitch Env Decay Curve") come from a registry MPC fills at start (Ghidra 0x2c64ae0 and its
neighbours register descriptors by id, e.g. `0x456` "Global Semi Tune", through 0x2c494e0). It's an
`unordered_map<int, descriptor *>` (about 1,160 entries): the holder's pointer is in a global at VA `0x81a2ff0`, the map
starts 0x10 into the holder (buckets, bucket count, first node, element count). A node is {next, key (the id),
descriptor}; a descriptor is {id, pointer to its name}. Track parameters are in it too (7 "Volume", 94 "Send 4").

`+0xa4` follows Control Input max (2.0 -> 1.95): derived, not set. Reading all of this is safe and immediate; changes
should go through the interface's commands (below), for undo and for MPC's screen.

## Changing a target: the interface's methods (each builds an MPC command)

| Slot | Command | Arguments |
|---|---|---|
| `+0x168` | SetAssignableControlMomentaryCommand | `(iface, q, value)` (used) |
| `+0x200` | Remove all targets of a Q-Link | `(iface, q, notify)` via `FUN_1e726ec(group, q, 1)` (used: Clear) |
| `+0x1d0`, `+0x1d8` | SetAssignableControlInputRangeCommand | `+0x1d8`: `(iface, q, target, const Range *)`, the 0x90 bytes at data `+0x20` (used: Control Input min/max, checked on MPC's screen) |
| `+0x1e0`, `+0x1e8` | SetAssignableControlParamRangeCommand | `+0x1e8`: `(iface, q, target, const Range *)`, the 0x90 bytes at data `+0xb0`: min `+0x00`, max `+0x04`, skew (the scale) `+0x0c` and `+0x8c`, Flip `+0x88` (used: Flip, scale, Parameter Range, checked on MPC's screen). MPC's bytes are copied and changed, never built: they hold callbacks the setter clones |
| `+0x1b0` | RemoveAssignableControlTargetCommand | `(iface, control *, target index)`: one assignment, as Q-Link Edit's trash can (used: the trash icon, checked on MPC's screen). `+0x200` removes all by calling it for each, last first |
| `+0x1f0` | SetAssignableControlBehaviourCommand | `(iface, q, target, int value)`: 0 off, 1 toggle, 2 trigger max (used: Toggle, checked on MPC's screen) |
| `+0x1f8` | SetAssignableControlTargetValueCommand | |
| `+0x190` | SetAssignableControlTargetCommand | |
| `+0x1a0`, `+0x1c0` | AddAssignableControlTargetCommand | |

`RangeArg` (0x90 bytes, from the setters): an optional JUCE `NormalisableRange<float>`: 16 bytes of floats (start, end,
interval, skew), a bool (symmetric skew), three `std::function`s (32 bytes each), the optional's flag at `+0x78`;
then 8 bytes at `+0x80`, a byte at `+0x88` and an int at `+0x8c`. Building one by hand is the risky part: copy MPC's
own (from the target) and change only start/end, so Flip is a swap.

## The serialised form (the project file), for names

`AssignableControlGroupSerialiser` writes per Q-Link: `controlType`, `targetData`, `momentary`, `controlValue`; per
target: `parameter`, `paramType`, `track`, `insertParamIndex`, `instrumentIndex`, `controlInputRange` and
`parameterRange` (each `min`, `max`, `stride`, `deadspot`, `skew`), `behaviour`. In that data copy a target is 0xc0
bytes: input range min / max at `+0x54` / `+0x58`, parameter range min / max at `+0x8c` / `+0x90`, behaviour `+0xa0`.

## Next

1. The target's name and parameter (what Q-Link Edit lists: "Drum 001  Volume  0.00dB").
2. Which command field carries Flip (the setters' extra byte at `+0x88` is the candidate) and Toggle's command arguments.
3. Then: list a Q-Link's assignments on the page; Remove one; Flip; the ranges; Toggle.
