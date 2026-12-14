# MPC Sidekick

**All 16 Q-Links of your MPC Live III, live on an iPad, a phone or any browser, and in your
hands.** See every Q-Link's name and value at once, turn them with a finger, and jump to any
bank or Q-Link mode with a tap.

> **v0.1.0-beta** ([changelog](CHANGELOG.md)). Tested on an MPC Live III with MPC OS 3.10.1.
> Other models and firmware are untested: the page should still show the Q-Links, and bank
> and mode switching turn themselves off.

![Sidekick on an iPad: the 16 Q-Links of the Main screen with their live values and meters, bank A outlined, and the Q-Link mode panel on the right](docs/screenshots/qlinks-row.png)

## What it does

- **See all 16 Q-Links at once.** Names and live values, updated as you play, laid out the way
  the MPC's screen lays them out, or as a 1x4 column per bank to match the Live III's knobs.
- **Meters that read like the MPC.** Levels on the MPC's own curve (-∞ to +6 dB, 0 dB marked),
  sends to 0 dB, pan from the center, transpose, step velocity in the MPC's yellow-to-red, a box
  per value for switches like Metronome Enable, and Rec Arm red when armed.
- **Turn them from the page.** Drag a tile up or down for big moves (faster drags go further),
  slide sideways for single steps, and switch between the two mid-drag. Turns reach the MPC as
  MIDI on Sidekick's own port, exactly like the knob, on any bank.
- **Every bank and every mode, one tap away.** Jump to bank A-D and any of the 15 Q-Link modes
  without holding the Q-Link button and hunting through the overlay.
- **Optional pairing, like a controller.** Turn it on and a device must enter a code shown on
  the MPC's own screen before it can connect: once per device, or again after every reboot.
- **Made for touch.** Full screen in Safari, an iPad Home Screen app, a phone layout, two
  themes. One small page (about 40 KB over the wire) that updates itself; open it on as many
  devices as you like.
- **Light on the MPC.** The relay idles at well under 1% of one core, and a meter in the page
  shows its use live.
- **Leaves no trace.** An [Open MPC](https://open-mpc.github.io) addin: nothing touches the
  system, and uninstalling removes everything Sidekick put on the MPC.
- **Open for your own ideas.** The relay serves a plain JSON/SSE API
  ([docs/API-CONTRACT.md](docs/API-CONTRACT.md)) to build your own workflows on.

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
   turn on **Settings > Pairing** (see Safety).

The controller script normally loads on that first start. If the page says it hasn't, restart
the MPC app once more.

## Settings

Settings are in `/data/mpc-addins/sidekick/sidekick.conf` on the MPC. Upgrades keep your edits.

| Setting | Default | What it does |
|---|---|---|
| `bind` | `0.0.0.0` | Who can open the page: `0.0.0.0` any device on your network, `127.0.0.1` the MPC only (for use behind MPC Gateway). |
| `port` | `6740` | The page's port. |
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

- **Pairing, like a controller's cable.** Off by default. **Settings > Pairing** turns it on:
  **Once per device** or **Every reboot**. A device then can't see or move anything until it
  pairs: it asks for a code, the MPC shows a 6-digit code on its own screen, and you type it in,
  so only someone at the MPC can pair. The device that turns pairing on is paired by doing so.
  Unpair a device in Settings, or forget them all with
  `sh /data/mpc-addins/sidekick/relay.sh unpair-all`. Pairing helps but isn't a guarantee: the
  page is plain HTTP, so someone capturing traffic on the same Wi-Fi could copy a paired
  device's key. At a gig, a network of your own (a travel router or the iPad's hotspot) closes
  that. **On public or shared networks** (venues, studios, hotels, school Wi-Fi), turn pairing on
  or use MPC Gateway.
- **Only what Sidekick does.** The page can show the Q-Links, turn them, and switch banks
  and modes; nothing else on the MPC (no files, no screen, no plug-ins). Requests from other
  websites are refused, so a page open in the same browser can't drive the MPC.
- **For a password and HTTPS, use [MPC Gateway](https://github.com/jacob-sabella/mpc-addin-gateway)**
  by jacob-sabella: one HTTPS address and one password in front of every addin's page. Set
  Sidekick's `bind=127.0.0.1` so it's only reachable through the gateway, and open it at
  `https://<local-ip>:16740`. The gateway's default password is `mpc`: change it first.
  (Not yet tested with Sidekick.)
- **Switching is limited to tested firmware.** On other firmware the page still shows the
  Q-Links, but bank and mode switching turn off. Set `control=0` to turn switching off
  everywhere.
- **Nothing touches the system image.** Everything lives in `/data/mpc-addins/sidekick` and
  the MPC's `Devices` folder.
- **Uninstall:** `sh /data/mpc-addins/sidekick/uninstall.sh`. It removes the addin and its
  settings; the relay then removes the controller script it copied to the Devices folder, its
  runtime files and paired devices, and stops. (The uninstaller may say it kept the addin
  folder because of the paired-devices file; the relay removes both a moment later.) Only the MPC's own memory of the "MPC Sidekick" MIDI input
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
- **Open MPC catalog:** publish Sidekick as an experimental addin.
- **Step sequencer pages and Q-Link Learn** in the strip under the Q-Links, replacing the bank
  buttons there.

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
