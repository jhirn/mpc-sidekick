# MPC Sidekick

**The missing auxiliary screen for your MPC.** It starts with the Q-Links, on your iPad,
phone or any browser, with more to come.

> **v0.1.0-beta** ([changelog](CHANGELOG.md)). Tested on an MPC Live III with MPC OS 3.10.1.
> Other models and firmware are untested: the page should still show the Q-Links, and bank
> and mode switching turn themselves off.

![Sidekick on an iPad: the 16 Q-Links of the Main screen with their live values and meters, bank A outlined, and the Q-Link mode panel on the right](docs/screenshots/qlinks-row.png)

## What it does

### See every Q-Link at once
All 16 names and live values on your iPad, phone or laptop, with meters that read like the
MPC's own.

### Jump straight to a bank
Tap a row or column and that's your bank.

### Switch Q-Link modes in one tap
No more holding the Q-Link button and hunting through the overlay.

### Turn them with your fingers
Drag up and down for big moves, left and right to nudge one step at a time. Multi-touch, so
you can work several Q-Links at once on an iPad.

<table>
<tr>
<td width="68%"><img src="docs/screenshots/qlinks-column.png" alt="Track mode: banks as columns, with level, pan and send meters"></td>
<td><img src="docs/screenshots/phone.png" alt="The same page on a phone"></td>
</tr>
<tr>
<td>Track mode lays its banks out as columns, as the MPC does: volume, pan, sends.</td>
<td>On a phone.</td>
</tr>
</table>

## Install

Sidekick is an [Open MPC](https://open-mpc.github.io) addin. You need root SSH access to the
MPC.

1. Download `MPC-Sidekick-<version>-mpc-aarch64.zip` from
   [Releases](https://github.com/jhirn/mpc-sidekick/releases).
2. Copy it to the MPC, unzip it, and run its installer:
   ```sh
   scp MPC-Sidekick-*-mpc-aarch64.zip root@<local-ip>:/data/
   ssh root@<local-ip> 'cd /data && unzip -o MPC-Sidekick-*.zip && cd MPC-Sidekick-*/ && sh install.sh'
   ```
   `<local-ip>` is the MPC's IP address on your network (your router lists it). The installer
   restarts the MPC app, so save your project first.
3. Open `http://<local-ip>:6740` on your iPad, phone or computer. To keep other devices out,
   turn on **Settings > Pairing** (see [Security](#security)).

The controller script normally loads on that first start. If the page says it hasn't, restart
the MPC app once more.

## Settings

Settings are in `/data/mpc-addins/sidekick/sidekick.conf` on the MPC. Upgrades keep your edits.

| Setting | Default | What it does |
|---|---|---|
| `bind` | `0.0.0.0` | `0.0.0.0`: any device on your network can open the page. `127.0.0.1`: only the MPC itself (for use behind MPC Gateway). |
| `port` | `6740` | The page's port. |

After changing either, restart the relay (`sh /data/mpc-addins/sidekick/relay.sh restart`)
and then the MPC app. Bank and mode switching has a couple of settings of its own, see
[Bank and mode switching, and firmware](docs/switching-and-firmware.md).

In the MPC's **Preferences > MIDI**, turn **Track** off for the "MPC Sidekick" input. The page
reminds you while it's on: Sidekick's knob turns arrive as MIDI from that input, and with Track
on they may also reach the armed track.

## Security

### Why it's open by default

Sidekick is a controller, and on a network it behaves like one: open the page and you can
see the Q-Links and turn them. That's all it can do. It can't read or change your files,
see the screen, load plug-ins or run anything else, and it refuses requests from other
websites, so a page open in the same browser can't drive the MPC.

So the worst case on your own network is someone else on it turning your knobs or switching
your Q-Link mode. Asking everyone to set up a password and certificates to avoid that felt
like the wrong trade, so Sidekick works out of the box and leaves the locks to you.

### Pairing

To keep other devices out, turn on **Settings > Pairing**:

- **Once per device:** a new device has to enter a code from the MPC's screen once.
- **Every reboot:** the same, but every MPC reboot unpairs everything.

<table>
<tr>
<td><img src="docs/screenshots/settings-pairing.png" alt="Settings, Pairing tab: Never, Once per device or Every reboot"></td>
<td><img src="docs/screenshots/pairing-code.png" alt="A device that isn't paired asks for the 6-digit code shown on the MPC"></td>
</tr>
<tr>
<td>Turn pairing on. The device you do it from stays paired.</td>
<td>Any other device asks for the code the MPC shows on its own screen.</td>
</tr>
</table>

Since the code only appears on the MPC, nobody can pair without being in front of it. Unpair
a device from Settings, or forget them all over SSH with
`sh /data/mpc-addins/sidekick/relay.sh unpair-all`.

Pairing keeps out devices that haven't paired. It doesn't encrypt anything: someone on the
same network who captures your traffic could copy a paired device's key.

### A password and HTTPS: MPC Gateway

For a real login and an encrypted connection, put Sidekick behind
[MPC Gateway](https://github.com/jacob-sabella/mpc-addin-gateway) by jacob-sabella. It's one
password and one HTTPS address in front of every add-in you run.

1. Install MPC Gateway and change its password (the default is `mpc`).
2. In Sidekick's `sidekick.conf`, set `bind=127.0.0.1`, so Sidekick can only be reached
   through the gateway, and restart the relay and the MPC app.
3. Open the gateway at `https://<local-ip>`. Sidekick is listed there, at
   `https://<local-ip>:16740`: the gateway gives each add-in its own port, the add-in's port
   plus 10000.

Not tested with Sidekick yet.

### Why not HTTPS out of the box?

We tried. A page on your own network can only get a certificate your devices don't trust, so
every iPad has to install and trust one by hand. Even then, iOS kept forgetting it, didn't
reload the page after "visit this website anyway", and Home Screen apps wouldn't open at all.
That's a lot of friction to protect knob turns, so it's parked (branch
`feature/https-password-awake`) until there's a better way. MPC Gateway is the way to get
HTTPS today.

### Untrusted networks

> [!WARNING]
> Don't use Sidekick on a network you don't control (a venue, a studio, a hotel, school or
> public Wi-Fi) without at least turning pairing on, and ideally MPC Gateway. Better still,
> bring your own: a travel router or your iPad's hotspot, with nobody else on it.

### Uninstalling

`sh /data/mpc-addins/sidekick/uninstall.sh` removes Sidekick completely: the add-in, its
settings, the controller script it copied to the Devices folder, its runtime files and paired
devices. (The uninstaller may say it kept the add-in folder; Sidekick removes it a moment
later.) Nothing outside `/data/mpc-addins/sidekick` and the Devices folder is ever touched. The
MPC remembers "MPC Sidekick" in its MIDI preferences, as it does every device it has seen.

## Roadmap

Next:

- **Step sequencer pages and Q-Link Learn** in the strip under the Q-Links, where the bank
  buttons are now.
- **Faster mode switching** for the modes that still go through the overlay (Volume, Pan,
  the Sends, MIDI, Step Seq, Track FX).
- **Check the idle CPU.** The MPC showed 5-7% at idle with one drum program; how much of that
  is Sidekick?

Later:

- **More MPCs and firmware:** the Live II, One and X, and newer firmware.
- **Settings without SSH:** from the page, or a tile in the MPC's MENU.
- **More Screen-mode layouts:** only Main and Track Edit are mapped so far
  ([docs/qlink-layouts.md](docs/qlink-layouts.md)).
- **The MPC XL's extra buttons** on the Controls tab, for the Live and One.
- **Other controllers' layouts:** 4x4 (Midi Fighter Twister), 8x2 (Launch Control XL), 16x1
  (MPC XL).
- **The Open MPC catalog**, so Sidekick installs without SSH.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for building from source and the development workflow,
and [docs/overview.md](docs/overview.md) for how the pieces fit together.

## Credits

Sidekick builds on what others worked out first:

- [open-mpc/mpc-controllers](https://github.com/open-mpc/mpc-controllers): the controller-script
  API reference and community findings (virtual buttons, `RequestModeChange`, track functions
  that take a name).
- [fuzboxz/mpc-launchcontrolxl-mk3](https://github.com/fuzboxz/mpc-launchcontrolxl-mk3): the
  script signing scheme and the native Q-Link CC binding (`AddInfiniteCCToQLink`).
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

This project is not affiliated with or endorsed by Akai Professional or inMusic.

## License

MIT
