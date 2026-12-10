# Community findings

Findings from other projects that Sidekick uses or confirmed, credited per project. Where
Sidekick re-verified one on its device, the entry says so.

## fuzboxz/mpc-launchcontrolxl-mk3 (LCXL)

[github.com/fuzboxz/mpc-launchcontrolxl-mk3](https://github.com/fuzboxz/mpc-launchcontrolxl-mk3)

- **Script signing:** `checksum = sha256(lua || salt)`, the salt's location in the binary.
  Sidekick's signer follows it.
- **Native Q-Link CC binding:** `AddInfiniteCCToQLink(channel, cc, qlink)` with
  `IsQLinkMappedInfinite` to verify. Re-verified by Sidekick, with absolute bindings too.
- **Documentation structure:** this folder's API contract and limitations follow its
  `docs/API-CONTRACT.md` and `docs/LIMITATIONS.md`.

## JoeKays/mpc-oxi-e16 (OXI)

[github.com/JoeKays/mpc-oxi-e16](https://github.com/JoeKays/mpc-oxi-e16), `docs/LIMITATIONS.md`

- **L7, bound functions:** `q:Twist()` corrupts the Q-Link page; use the dot form.
  Re-verified (the colon form zeroes `SetPosition`).
- **L8, popups:** project-scoped calls can abort the MPC under a popup. Sidekick guards edits.
- **L1/L3, lag:** values lag on fast turns and after bank changes.
- **L5, inconsistent writes:** write functions behave per parameter. Re-verified for
  `SetValue`'s units.
- **L12, Q-Link order:** the API numbers Q-Links bottom row up; some pages are column-wise.
  Matches Sidekick's row/column layouts.
- **L13, L16, L17:** empty target names, track-prefixed insert names (used to recognise Track
  FX), and track-table corruption after cross-page moves.
- **The native binding as the only turn path.**

## jacob-sabella's addins (REM, CMD, Gateway)

[MPC Remote](https://github.com/jacob-sabella/mpc-addin-remote),
[MPC Commander](https://github.com/jacob-sabella/mpc-addin-commander),
[MPC Gateway](https://github.com/jacob-sabella/mpc-addin-gateway)

- **REM `surface.c`:** panel injection at the libasound level, only at MIDI message
  boundaries, with a tap of the hardware stream; finds the port by name.
- **REM `touch.c`:** touches by writing to the touchscreen's evdev node (simpler than
  Sidekick's epoll route).
- **REM `capture.c`:** screen capture from the DRM scanout (the framebuffer is blank).
- **REM `next_sym`:** finding the next `dlsym` with `dlvsym`, robust when another addin
  exports `dlsym`.
- **REM `buttons.c`:** a Live III button map (measured on 3.9.1); its knob touch and turn
  notes match Sidekick's.
- **Gateway:** one HTTPS address and password for every addin's page; Sidekick recommends it.

## open-mpc/mpc-controllers (OMC)

[github.com/open-mpc/mpc-controllers](https://github.com/open-mpc/mpc-controllers):
`docs/api-reference.md`, `capabilities.md`, `limitations.md`, `findings/`

- The API reference: about 130 `controlSurface` virtual buttons, `engineMode`, `tracks`,
  `mappings`.
- **C6:** check `CurrentPopup` before project-scoped calls.
- **C11:** `RequestModeChange(name)` takes menu labels.
- **C12:** native function calls cost about 2.9 ms on a Live II. Not reproduced: Sidekick's
  per-tick reads show no slow ticks.
- **C13:** `tracks.*` functions take the track name.

## Peyton-C/QEngine (QE)

[github.com/Peyton-C/QEngine](https://github.com/Peyton-C/QEngine), `shims/mpcsurface`

- The MPC One Gen 2's button notes, including the Q-Link mode buttons (`0x3b`-`0x3f`), which
  the Live III accepts. Re-verified.
- Emulation of MPC firmware for testing (see mpc-compat-tests).
