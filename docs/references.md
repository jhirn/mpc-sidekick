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
