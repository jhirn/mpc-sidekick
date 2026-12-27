# Changelog

All notable changes to MPC Sidekick. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org/spec/v2.0.0.html). The version lives in `VERSION`.

The Open MPC catalog only takes `X.Y.Z`, so a pre-release ships there as its core version
(`0.1.0-beta` as `0.1.0`), with the pre-release named in the package description.

## [Unreleased]

## [0.4.3] - 2026-12-27

Tested on an MPC Live III with MPC OS 3.11 (build 20261129170449).

### Changed

- With a Q-Link picked, an open page no longer asks the MPC about it every 2 seconds in the modes that
  have no assignments to show (Screen, Volume, Pan, the Sends, MIDI, Step Seq).

### Fixed

- Two commands sent at the same moment, as a tap on a Q-Link does (its bank, and which Q-Link you
  picked), no longer collide in the relay, where one could be held up until the next one.

## [0.4.2] - 2026-12-25

Tested on an MPC Live III with MPC OS 3.11 (build 20261129170449).

### Fixed

- **Screen mode on an insert effect's screen** (Trigger FX, AIR effects and the rest): the page kept
  showing the Q-Links of the screen before it. It now shows the effect's own, with its banks, tabs and
  values.

## [0.4.1] - 2026-12-24

Fixes Sidekick not coming back after a power-off on some MPCs. Tested on an MPC Live III with MPC OS
3.11 (build 20261129170449).

### Fixed

- **Sidekick not coming back after a power-off on some MPCs**
  ([#1](https://github.com/jhirn/mpc-sidekick/issues/1)): the relay wasn't running, and starting it by
  hand gave "the MPC script hasn't written any state yet". Addin Restore reloads add-ins after a
  power-off by taking the first `.so` in each one's folder, and Sidekick had two; which comes first
  depends on how that MPC's drive was formatted. The second one is now `bridge.bin`, and the old
  `bridge.so` is removed when MPC starts with the new version.
- **Banks follow the MPC's own layout, on every plug-in page** (MPC OS 3.11). Each page of a plug-in
  picks its own: Fabric XL has bank A on top, others have columns, and Organ has both. Sidekick
  guessed from the screen's name, so on Fabric XL it outlined columns, highlighted the wrong
  Q-Links, and a tap could pick the wrong bank. It now reads the layout MPC is using, so
  it no longer depends on the plug-in's name.

### Changed

- Step Seq always shows the bar and page, as soon as the mode opens and for a single page too
  ("Bar 1", "Page 1/1"). They used to appear only after a bar change, and the page only when a bar had
  more than one (MPC OS 3.11).
- When the MPC hasn't loaded Sidekick's script, the page says what to do about it.

## [0.4.0] - 2026-12-17

Q-Link Learn without the trip to Q-Link Edit: what each Q-Link controls, and every setting of each
assignment, from the page. Tested on an MPC Live III with MPC OS 3.11 (build 20261129170449). The
first release built and attested in CI (`gh attestation verify <zip> --repo jhirn/mpc-sidekick`).

### Added

- **Config**, next to Momentary: a flyout beside the picked Q-Link (its tile stays in view) that
  lists what the Q-Link controls, by MPC's own names (track and parameter), for one assignment or a
  macro of many, as Q-Link Edit does. Pick one to change its settings, laid out as Q-Link Edit has
  them: **Parameter Range** with **Flip** and two dials, **Control Input** with its scale (Linear,
  Logarithmic, Exponential) and two dials, and **Toggle** (Off, Toggle, Trigger Max). A trash can
  removes an assignment. It stays open while you pick other Q-Links (Config or × closes it).
  Everything goes through MPC's own commands, so MPC's screen follows (MPC OS 3.11).

  ![Config on a two-target macro: its assignments, Parameter Range with Flip, Control Input, Toggle](https://raw.githubusercontent.com/jhirn/mpc-sidekick/main/docs/screenshots/config.png)

  **Caveat:** the range dials don't show their values yet. MPC labels them in each parameter's own
  terms ("-INF dB", "+6.00dB", "C", "ON"); finding how it does that is next, and a percentage would
  be wrong. Turn a dial and watch Q-Link Edit on the MPC for the value.
- **Q-Edit ↗** opens the MPC's Q-Link Edit screen from any Q-Link mode, the MPC's Menu included.
- **Show Q-Link editors** (Settings): Momentary and Config always, or only while learning.

- **Clear and Momentary next to LEARN** (MPC OS 3.11), for the outlined Q-Link (tap one, or touch
  its knob on the MPC). Momentary shows in every mode MPC learns in (Settings: Always or While
  learning); Clear while LEARN is on.
  - **Clear** removes every assignment from it, as MPC does before a learn with Add off.
  - **Momentary**, styled like the MPC's: what the Q-Link does when it's let go. Its ▼ picks Go to
    minimum or Go to previous; the button turns it on and off. Mirrors the MPC's setting.

  Both call MPC's own functions through its undoable Q-Link group, in the modes MPC learns in.

- **Back and Forward work between pages:** Controls is at `#controls`, the Q-Links at the page's own address, so
  the browser's Back button (or a swipe) returns to the Q-Links. A link or bookmark to `#controls` opens Controls.

### Fixed

- The Q-Links kept updating on the page while MPC's Menu is open (they froze under any popup). The track shown holds
  until the Menu closes; other popups still freeze everything, as before.

### Changed

- LEARN shows in every Q-Link mode the MPC learns in: Track, Pad Scene, Pad Param and Track FX
  as well as Project 1 and 2.
- The picked Q-Link and the active bank are outlined thicker; while learning, both turn LEARN
  yellow with a soft glow.
- Q-Link mode tiles: each icon dead center, its name below.
- The smallest landscape layout fits all four Q-Link rows (the bank letters and the mode panel's
  heading make room; the mode panel stays).
- LEARN off is clear rather than grey, in both themes.

## [0.3.0] - 2026-12-16

The first release that isn't a beta. Tested on an MPC Live III with MPC OS 3.11 (build
20261129170449).

### Added

- **Every Q-Link mode switches instantly on MPC OS 3.11**, with no overlay and no held Q-Link
  button: the add-in calls MPC's own mode setter (found in the 3.11 build; per-build, refused on
  any other). It also sees every mode change, from the page, the overlay or the mode buttons, so
  the mode Sidekick shows is exact. Other builds keep the overlay route.
- **A bar under the Q-Links with the current mode's actions.** Step Seq: ◀ Bar / Bar ▶ (the MPC's
  Previous / Next buttons) and the bar being edited, with its page when a bar has more than 16
  steps, read from MPC (3.11). Other modes: empty for now.
- **Q-Link Learn from the page** in Project 1 and 2: a LEARN button that looks and works like
  the MPC's own (set directly on MPC OS 3.11, and it follows the MPC's), and a link to the
  Q-Link Edit screen. While learning, tapping a Q-Link touches it on the MPC, so touch a control
  on the MPC, then tap a Q-Link to map it. The Q-Link Learn will assign to is outlined, whether
  you tapped it here or touched its knob on the MPC. LEARN's ▼ sets its options from here too:
  Add, Range, and Toggle or Trigger.
- **Keyboard:** Shift + arrows pick a Q-Link, arrows turn it (Up/Down 5 steps, Left/Right 1).
- `mise run deploy:dev`: add-in, script and relay onto the MPC in about 30 s, without the installer.
- MPC OS 3.11 (build 20261129170449) is a tested firmware.
- `mise run mpc:test`: a regression test of the base use cases on a real MPC (all Q-Link modes,
  banks, step sequencer bars, a turn, a fast mixed sequence, no stuck popup, nothing undelivered in
  the add-in's log).

### Changed

- **Requires MPC OS 3.11** (build 20261129170449). 3.10.1 is no longer a tested firmware.
- **The controller script ships unsigned.** Turn on Preferences > Enhancements > Unverified
  Controller Scripts (see Install); the page says so when it's off. Script signing and its
  build tasks are gone.
- The bank ◀ / ▶ buttons are gone: tap a bank on the Q-Link grid instead. Empty columns or rows
  don't select a bank when the mode has only one bank in use (Volume, Pan and the Sends page by
  track, 16 to a bank).
- The relay passes the add-in's status through as it is, so new add-in fields need no relay change.

## [0.2.0-beta] - 2026-12-15

Security, reworked around MPC Gateway. Tested on an MPC Live III with MPC OS 3.10.1 (build
20261106132031), with MPC Gateway installed.

### Added

- **Sidekick behind MPC Gateway at its own address:** `https://<device>/sidekick/`, on the
  gateway's HTTPS and password, instead of a port of its own (`ADDIN_WEB_PATH`). Plain
  `http://<device>:6740/` works as before.
- **HTTPS only** (Settings > Security): Sidekick then only answers through MPC Gateway, and plain
  HTTP is sent to the gateway's address. It can only be turned on through the gateway, it stands
  aside while the gateway isn't installed, and `relay.sh https-off` turns it off over SSH.
- **A warning when unprotected:** a yellow triangle, top left, while the page is open over plain
  HTTP from another device, with a link to set up MPC Gateway.

### Changed

- The Pairing tab in Settings is now **Security**, with pairing and HTTPS only.
- **Pairing applies through MPC Gateway too** (before, the gateway counted as the MPC itself and
  skipped it), so a gateway left on its default password is still guarded. Through the gateway
  the pairing cookie is `Secure` and kept to `/sidekick/`.
- The release zip carries the licence (`LICENSE`).

### Fixed

- "Pair this device first" and "wrong code" answer 403 instead of 401, so MPC Gateway's
  password prompt doesn't come back while pairing.

## [0.1.0-beta] - 2026-12-14

First public beta. Tested on an MPC Live III with MPC OS 3.10.1 (build 20261106132031).

### Added

- **Q-Link view:** all 16 Q-Links with their names and live values in any browser, as the
  MPC's screen lays them out, or as a 1x4 column per bank to match the Live III's knobs
  (Settings > Q-Link layout).
- **Meters that read like the MPC:**
  - levels (track, metronome, Volume mode) on the MPC's own curve, -∞ to +6 dB, 0 dB marked;
  - sends from -∞ to 0 dB;
  - Pan from the center, L to R;
  - Track Transpose from 0;
  - step sequencer velocity in the MPC's yellow-to-red;
  - a box per value for Metronome Enable and Time Correct;
  - Rec Arm red when armed.
- **Turn Q-Links from the page:** drag up/down for big moves (faster drags go further) and
  right/left for single steps, switching mid-drag; the mouse wheel works too. Turns reach the
  MPC as MIDI on Sidekick's own port, exactly like the knob, on any bank.
- **Q-Link bank and mode switching** from the page, for all 15 modes, with the mode shown as
  the MPC has it.
- **Optional pairing** (Settings > Pairing: Never by default, Once per device, Every reboot):
  a device enters a 6-digit code shown on the MPC's screen before it can see or move
  anything. Pairing helps but isn't a guarantee on a plain-HTTP page.
- **Overhead meter:** the relay's CPU use, with the last minute graphed.
- **Made for the iPad:** touch-first, full screen in Safari, Home Screen app, two themes
  (Black, Retro).
- **Track warning:** a reminder while the MPC routes Sidekick's MIDI input to the armed track
  (turn Track off in Preferences > MIDI).
- **Updates itself:** an open page reloads when the MPC serves a new version.
- **Open on your network by default,** answering only Sidekick's own requests: other
  websites can't drive it. For a password and HTTPS, put it behind MPC Gateway.
- **Clean install and uninstall:** an Open MPC addin; uninstalling removes everything Sidekick
  put on the MPC.

### Known limitations

See [docs/LIMITATIONS.md](docs/LIMITATIONS.md). In short:

- Plain HTTP on the local network: with pairing off anyone who reaches the page can use it;
  with it on, a device capturing traffic on the same Wi-Fi could still copy a paired
  browser's key. Use a network of your own at gigs.
- After changing `bind` or `port`, restart the relay, then the MPC app.
- Bank and mode switching turn off on firmware other than the tested build.
- After a cold boot the MPC app restarts once (Open MPC's Addin Restore) before add-ins,
  Sidekick included, are running.

[Unreleased]: https://github.com/jhirn/mpc-sidekick/compare/v0.4.3...HEAD
[0.4.3]: https://github.com/jhirn/mpc-sidekick/compare/v0.4.2...v0.4.3
[0.4.2]: https://github.com/jhirn/mpc-sidekick/compare/v0.4.1...v0.4.2
[0.4.1]: https://github.com/jhirn/mpc-sidekick/compare/v0.4.0...v0.4.1
[0.4.0]: https://github.com/jhirn/mpc-sidekick/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/jhirn/mpc-sidekick/compare/v0.2.0-beta...v0.3.0
[0.2.0-beta]: https://github.com/jhirn/mpc-sidekick/compare/v0.1.0-beta...v0.2.0-beta
[0.1.0-beta]: https://github.com/jhirn/mpc-sidekick/releases/tag/v0.1.0-beta
