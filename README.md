# MPC Sidekick

An open relay for the Akai MPC Live III, part controller script and part add-on. It serves a
static web page that shows supplemental information from the MPC, mainly its Q-Links, and
that you can build your own workflows on top of.

It started as a way to get more out of the Q-Links: see all 16 at once with their names and
live values on any browser, laid out the way the MPC lays them out, and switch the Q-Link bank
and mode from the page.

Because it's a web page, you can open it in as many browsers as you like, on any device on
your network. It's especially useful on a touch device like an iPad, as an extra control
surface you can extend.

> **Beta.** Tested on an MPC Live III running MPC OS 3.10.1. Other models and firmware
> versions are untested: the page should still show the Q-Links, and bank and mode switching
> turn themselves off.

![Q-Links in Screen mode on an iPad: banks as rows, bank A active, the Q-Link mode panel on the right](docs/screenshots/qlinks-row.png)

<table>
<tr>
<td width="68%"><img src="docs/screenshots/qlinks-column.png" alt="Track mode: banks as columns, matching the MPC's layout for this mode"></td>
<td><img src="docs/screenshots/phone.png" alt="The same page on a phone"></td>
</tr>
<tr>
<td>Track mode lays its banks out as columns, as the MPC does.</td>
<td>On a phone.</td>
</tr>
</table>

## Features

- **Q-Link view:** all 16 Q-Links in a 4x4 grid with their live values: meters for levels,
  on/off indicators for switches. The active bank is highlighted and laid out as a row or a
  column, matching the MPC for the current mode.
- **Adjust Q-Links from the page:** drag a tile to turn it exactly like the MPC's own knob.
  Up/down for big moves (a faster drag turns further), right/left for fine, one-step-at-a-time
  moves, switching as you go: drag up, then slide sideways to fine-tune. The mouse wheel works too. The page selects the knob's bank for you. Tap a tile to select its bank. On
  untested firmware, without the panel add-in's control, some parameters step coarsely.
- **Bank and mode switching:** pick the Q-Link bank (A–D) and any of the 15 Q-Link modes from
  the page. Project 1/2, Track, Pad Scene, Pad Param and Screen switch instantly. The other
  modes briefly flash the MPC's Q-Link overlay while they switch.
- **Controls tab:** a place for extra MPC buttons (planned, see the roadmap).
- **Works everywhere:** a single small web page (~35 KB) with live updates, open on as many
  devices at once as you like. On an iPad, use Share → Add to Home Screen for a full-screen app.

## Install

Sidekick is an [Open MPC](https://open-mpc.github.io) addin. You need root SSH access to the
MPC.

1. Download `MPC-Sidekick-<version>-mpc-aarch64.zip` from
   [Releases](https://github.com/jhirn/mpc-sidekick/releases).
2. Copy it to the MPC, unzip it, and run its installer:
   ```sh
   scp MPC-Sidekick-*-mpc-aarch64.zip root@<mpc>:/data/
   ssh root@<mpc> 'cd /data && unzip -o MPC-Sidekick-*.zip && cd MPC-Sidekick-*/ && sh install.sh'
   ```
   The installer restarts the MPC app, so save your project first.
3. Choose who can open the page (next section), then open `http://<mpc>:6740`.

If the page says the script hasn't loaded, restart the MPC app once more. The first start
copies the controller script into place.

## Settings

Settings are in `/data/mpc-addins/sidekick/sidekick.conf` on the MPC. Upgrades keep your edits.

| Setting | Default | What it does |
|---|---|---|
| `bind` | `127.0.0.1` | `127.0.0.1`: only reachable through an SSH tunnel (`ssh -N -L 6740:127.0.0.1:6740 root@<mpc>`). `0.0.0.0`: open to every device on your network. |
| `port` | `6740` | The page's port. |
| `pairing` | `1` | `1`: a browser pairs once with a code shown on the MPC's screen before it can see or move anything. `0`: anyone who can reach the page can use it. |
| `pairing_remember` | `1` | `1`: paired devices stay paired across MPC reboots. `0`: every reboot unpairs them all. |
| `control` | `1` | `1`: the page can switch banks and modes. `0`: it only shows them. |
| `untested_firmware` | `0` | `1`: allow bank and mode switching on firmware it wasn't tested on, at your own risk. |

After changing `bind` or `port`, restart the relay
(`sh /data/mpc-addins/sidekick/relay.sh restart`) and then the MPC app: restarting the relay
recreates its MIDI port, and the MPC only reconnects the controller script when it starts.
`control` and `untested_firmware` take effect after the MPC app restarts.

In the MPC's **Preferences > MIDI**, turn **Track** off for the "MPC Sidekick" input. The page
shows a reminder while it's on: drags reach the MPC as MIDI from that input, and with Track on
they may also reach the armed track.

## Safety

- **Pairing, like a controller's cable.** With `pairing=1` (the default) a browser can't see
  or move anything until it pairs: it asks for a code, the MPC shows a 6-digit code on its own
  screen, and you type it in. So only someone at the MPC can pair. Paired browsers stay paired
  until you unpair them (Settings) or forget them all
  (`sh /data/mpc-addins/sidekick/relay.sh unpair-all`); with `pairing_remember=0` every MPC
  reboot unpairs them too. The connection is plain HTTP, so
  someone capturing traffic on the same Wi-Fi could still copy a paired browser's token. For a
  gig, a network of your own (a travel router or the iPad's hotspot) closes that too.
  **Avoid `bind=0.0.0.0` on public or shared networks** (venues, studios, hotels, school Wi-Fi).
- **For a password and HTTPS, use [MPC Gateway](https://github.com/jacob-sabella/mpc-addin-gateway).**
  It's an addin that puts one HTTPS address and one password in front of every addin's page.
  Keep Sidekick at `bind=127.0.0.1` and open it through the gateway at `https://<mpc>:16740`.
  The gateway's default password is `mpc`: change it before opening the gateway to a network.
  (Not yet tested with Sidekick.)
- **Switching is limited to tested firmware.** On other firmware the page still shows the
  Q-Links, but bank and mode switching turn off. Set `control=0` to turn switching off
  everywhere.
- **Nothing touches the system image.** Everything lives in `/data/mpc-addins/sidekick` and
  the MPC's `Devices` folder.
- **Uninstall:** `sh /data/mpc-addins/sidekick/uninstall.sh`. It removes the addin and its
  settings; the relay then removes the controller script it copied to the Devices folder and
  its runtime files, and stops. Only the MPC's own memory of the "MPC Sidekick" MIDI input
  remains in its MIDI preferences, as with any device it has seen.

## Roadmap

- **Idle CPU check:** the MPC showed 5-7% CPU at idle with one drum program loaded. Compare
  with Sidekick removed (add-in, script, relay) to see what part, if any, is Sidekick's.
- **HTTPS, page password, keep screen awake:** built and parked on branch
  `feature/https-password-awake`. iOS didn't keep trusting the certificate, didn't reload past
  the warning, and the Home Screen app failed. Waiting for a better option from Akai.
- **On-device settings app:** an MPC MENU tile, like the Open MPC Plugin Manager's, to turn
  the relay on and off, show its CPU use and change settings without SSH.
- **Settings in the page:** network access, switching on/off and a relay restart, without
  editing `sidekick.conf`.
- **Screen-mode layouts:** in Screen mode the Q-Link layout depends on the MPC screen. Only
  Main and Track Edit are cataloged so far (see [docs/qlink-layouts.md](docs/qlink-layouts.md)).
- **Faster switching for the remaining modes:** Volume, Pan, Sends, MIDI, Step Seq and
  Track FX still switch through the overlay.
- **MPC XL buttons for the Live and One:** a Controls tab with the extra buttons only the
  bigger MPCs have.
- **Other controllers:** layouts for 4x4 (Midi Fighter Twister), 8x2 (Launch Control XL) and
  16x1 (MPC XL) Q-Link hardware.
- **More MPCs and firmware:** test the Live II, One, X and other firmware versions, under
  emulation and on hardware.
- **A password from the MPC:** set or change the page password from the on-device settings app.
- **Open MPC catalog:** publish Sidekick as an experimental addin.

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
