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
| `+0x1a8` | Momentary, an int property (value at `+0x1c`): 0 off, 1 / 2 go to minimum / previous (order assumed from MPC's menu) |
| `+0x3b8`, `+0x3c0` | its targets: a vector of `shared_ptr<Target>` (16 bytes each). `FUN_1f153a0(control, i)` returns target i (or `control + 0x228` when out of range) |

Every Q-Link seen had one target, an empty one too (a placeholder, to confirm).

## Changing a target: the interface's methods (each builds an MPC command)

| Slot | Command | Arguments |
|---|---|---|
| `+0x168` | SetAssignableControlMomentaryCommand | `(iface, q, value)` (used) |
| `+0x200` | Remove all targets of a Q-Link | `(iface, q, notify)` via `FUN_1e726ec(group, q, 1)` (used: Clear) |
| `+0x1d0`, `+0x1d8` | SetAssignableControlInputRangeCommand | `(iface, q, target, const RangeArg *)` |
| `+0x1e0`, `+0x1e8` | SetAssignableControlParamRangeCommand | `(iface, q, target, const RangeArg *)` |
| `+0x1f0` | SetAssignableControlBehaviourCommand | (Toggle: off / toggle / trigger max) |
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

1. The live target object's fields: with the MPC in Q-Link Edit, change one setting (Parameter Range min, Flip,
   Control Input, Linear / Exponential / Logarithmic, Toggle) and diff `qlink learn dump <q>` before and after.
2. The target's name and parameter (what Q-Link Edit lists: "A11  Pitch Env Decay Curve  3").
3. Then: list a Q-Link's assignments on the page; Remove one; Flip; the ranges; Toggle.
