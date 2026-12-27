<p align="center"><img src="docs/logo.svg" width="112" alt="MPC Sidekick"></p>

<h1 align="center">MPC Sidekick</h1>

<p align="center"><b>A hybrid display and controller for your MPC, focused on the Q-Links.</b><br>
Runs in the browser, with touch support for phones and tablets.</p>

<p align="center"><b>v0.4.2</b> · <a href="https://open-mpc.github.io/#p-sidekick"><b>Get it on Open MPC</b></a> · <a href="CHANGELOG.md">changelog</a></p>

<p align="center"><b>Gen2 only</b>, tested on the MPC Live III with MPC OS 3.11 · <a href="#got-a-gen1-mpc">Got a Gen1? Help test it</a></p>

![Sidekick on an iPad: the 16 Q-Links of the Main screen with their live values and meters, bank A outlined, and the Q-Link mode panel on the right](docs/screenshots/qlinks-row.png)

## What it does

**Your Q-Links, all of them, at a glance**

- See all 16 names and live values at once, with meters that read like the MPC's own.
- Lay them out as the MPC's screen does, rows or columns depending on the mode, or as a 1x4
  column per bank to match the Live III's knobs.
- Tap a row or column to jump to that bank.
- Switch Q-Link modes in one tap, without holding the Q-Link button and hunting through the
  overlay.
- Drag to turn them: up and down for big moves, left and right to nudge one step. Multi-touch,
  so you can work several at once.
- On a keyboard: Shift + arrows pick a Q-Link, arrows turn it.
- Map Q-Links without the trip to Q-Link Edit and back: turn on LEARN from the page (Project,
  Track, Pad Scene, Pad Param and Track FX modes), touch a control on the MPC, tap a Q-Link. Map a dozen things in a row from the plugin
  you're working in. LEARN's ▼ sets Add, Range and Toggle or Trigger right there, and Q-Link Edit
  is a tap away for the final touches.
- In Step Seq mode, step through the bars with ◀ Bar / Bar ▶ and see which bar (and page)
  you're editing.

**Fast, and wherever you are**

- Low latency: turns reach the MPC as MIDI, like a real knob, and changes on the MPC show up
  in about a tenth of a second.
- Responsive: made for the iPad, and just as usable on a phone or a laptop.
- Any number of devices at once, all in sync.

<table>
<tr>
<td width="68%"><img src="docs/screenshots/qlinks-column.png" alt="Track mode: banks as columns, with level, pan and send meters"></td>
<td><img src="docs/screenshots/phone.png" alt="The same page on a phone"></td>
</tr>
<tr>
<td>Track mode, banks as columns, as the MPC lays them out.</td>
<td>On a phone.</td>
</tr>
</table>

## How it works

Sidekick is part controller script, part add-on. The controller script uses Akai's own
control-surface API to read the Q-Links and turn them. The add-on covers what that API doesn't
offer yet, like switching the Q-Link bank and mode. It's a necessary evil, kept small on
purpose, and it shrinks as Akai's API grows. More in [docs/overview.md](docs/overview.md).

### Got a Gen1 MPC?

Sidekick is Gen2 only for now. To do what Akai's API can't, the add-on calls the MPC app's own
functions directly in memory. Gen1 MPCs (like the One, Live II, X and Force) run a different,
32-bit build of that app, so every one of those calls has to be found and tested again.

The plan is to get it working in an emulator first, so all that's left is a check on real
hardware. If you have a Gen1 and you're up for trying a beta,
[open an issue](https://github.com/jhirn/mpc-sidekick/issues/new?title=Gen1%20tester) with your
model and MPC OS version.

## Install

Sidekick is an [Open MPC](https://open-mpc.github.io) add-on. You need:

- a Gen2 MPC on **MPC OS 3.11** (tested on the Live III; on other models some buttons stay off
  until they're tested);
- root SSH access to the MPC.

> [!CAUTION]
> Sidekick modifies your MPC's software. Install it at your own risk: see the
> [Disclaimer](#disclaimer).

1. **Allow unsigned controller scripts.** Sidekick's controller script isn't signed by Akai, so
   MPC only loads it with this on. On the MPC, open **Preferences > Enhancements**, turn on
   **Enable Enhancements**, then **Unverified Controller Scripts**. MPC saves its settings when
   it shuts down cleanly, so then turn the MPC off with its power button (don't unplug it) and
   back on. Check the setting is still on.
2. Download `MPC-Sidekick-<version>-mpc-aarch64.zip` from
   [Releases](https://github.com/jhirn/mpc-sidekick/releases).
3. Copy it to the MPC and run its installer (`<local-ip>` is the MPC's IP address on your
   network). The MPC app restarts, so save your project first.
   ```sh
   scp MPC-Sidekick-*-mpc-aarch64.zip root@<local-ip>:/data/
   ssh root@<local-ip> 'cd /data && unzip -o MPC-Sidekick-*.zip && cd MPC-Sidekick-*/ && sh install.sh'
   ```
4. Open `http://<local-ip>:6740` on your iPad, phone or computer. If the page says the script
   is off, Unverified Controller Scripts didn't stick: repeat step 1.
5. In the MPC's **Preferences > MIDI**, turn **Track** off for the "MPC Sidekick" input.

Settings: [docs/settings.md](docs/settings.md). To remove it:
`sh /data/mpc-addins/sidekick/uninstall.sh`, which leaves nothing behind.

## Security

Sidekick is open to your network by default, like a controller you plug in. It can only show
and turn Q-Links and switch banks and modes; it can't touch your files, your screen or
anything else. On your own network, the worst case is someone else turning your knobs.

To keep other devices out, turn on **Settings > Security > Pairing**: a new device then has to
enter a code shown on the MPC's screen. For a password and HTTPS, put it behind
[MPC Gateway](docs/mpc-gateway.md) and turn on **Settings > Security > HTTPS only**. Both are
explained in [docs/security.md](docs/security.md).

> [!WARNING]
> On a network you don't control (a venue, a studio, a hotel, school or public Wi-Fi), turn
> pairing on at least, ideally use MPC Gateway, or better, bring your own network: a travel
> router or your iPad's hotspot.

## Roadmap

Next:

- **Step sequencer timing:** see the time division, change it in a tap and toggle triplets.
- **Real values on Config's dials:** dB, pan and ON/OFF, labelled as the MPC does.

Later:

- **More MPCs and firmware:** [Gen1](#got-a-gen1-mpc) (the One, Live II, X and Force), more Gen2
  models, and newer firmware.
- **The MPC XL's extra buttons** on the Controls tab, for the Live and One.
- **More layouts:** 4x4 (like the Midi Fighter Twister), 8x2 (like the Launch Control XL),
  16x1 (like the MPC XL).

## Contributing

Building from source and the development workflow: [CONTRIBUTING.md](CONTRIBUTING.md). Everything
else, from the API to what we found inside the MPC: [docs/](docs/README.md).

## Credits

Sidekick builds on what others worked out first:

- [open-mpc/mpc-controllers](https://github.com/open-mpc/mpc-controllers): the controller-script
  API reference and community findings (virtual buttons, `RequestModeChange`, track functions
  that take a name).
- [fuzboxz/mpc-launchcontrolxl-mk3](https://github.com/fuzboxz/mpc-launchcontrolxl-mk3): the
  the native Q-Link CC binding (`AddInfiniteCCToQLink`).
- [JoeKays/mpc-oxi-e16](https://github.com/JoeKays/mpc-oxi-e16): device-verified API limits
  (bound Q-Link functions, the popup guard, per-parameter write behavior) and the native CC
  binding as the only Q-Link turn path.
- [jacob-sabella](https://github.com/jacob-sabella)'s addins:
  [MPC Remote](https://github.com/jacob-sabella/mpc-addin-remote) (front-panel injection at
  message boundaries, touch through the evdev node, screen capture),
  [MPC Commander](https://github.com/jacob-sabella/mpc-addin-commander) and
  [MPC Gateway](https://github.com/jacob-sabella/mpc-addin-gateway) (password and HTTPS for
  addin pages).
- [Open MPC](https://open-mpc.github.io): the addin installer and catalog.
- [QEngine](https://github.com/Peyton-C/QEngine): its panel emulation's note map gave the Q-Link
  mode buttons.

## Disclaimer

**Use at your own risk.** Sidekick is unofficial software that runs as root on your MPC and
changes how the MPC software starts. Back up your projects before you install it.

**No warranty.** Sidekick is provided "as is", without warranty of any kind, express or
implied, including the warranties of merchantability, fitness for a particular purpose and
non-infringement.

**No liability.** In no event shall the author or contributors be liable for any claim, damage
or other liability arising from installing, using or removing Sidekick. That includes damaged,
bricked or unusable hardware, lost data or sessions, voided warranties, and lost income or
performances.

**Indemnity.** By installing or using Sidekick, you agree to indemnify and hold harmless the
author and contributors from any claim, loss or expense, including legal fees, arising from
your use of it or your breach of any law or third-party right.

**Your responsibility.** You are responsible for making sure your use of Sidekick complies with
the laws where you live and with any agreement you have with the maker of your device. This
repository does not include any Akai Professional or inMusic software, firmware or keys.

**Trademarks.** Akai Professional, MPC and related names are trademarks of inMusic Brands, Inc.,
used here only to describe what Sidekick works with. This project is not affiliated with or
endorsed by Akai Professional or inMusic.

## License

MIT
