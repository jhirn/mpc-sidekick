# Security

## Why it's open by default

Sidekick is a controller, and on a network it behaves like one: open the page and you can
see the Q-Links and turn them. That's all it can do. It can't read or change your files,
see the screen, load plug-ins or run anything else, and it refuses requests from other
websites, so a page open in the same browser can't drive the MPC.

So the worst case on your own network is someone else on it turning your knobs or switching
your Q-Link mode. Asking everyone to set up a password and certificates to avoid that felt
like the wrong trade, so Sidekick works out of the box and leaves the locks to you.

## Pairing

To keep other devices out, turn on **Settings > Security > Pairing**:

- **Once per device:** a new device has to enter a code from the MPC's screen once.
- **Every reboot:** the same, but every MPC reboot unpairs everything.

<table>
<tr>
<td><img src="screenshots/settings-pairing.png" alt="Settings, Security tab: Never, Once per device or Every reboot"></td>
<td><img src="screenshots/pairing-code.png" alt="A device that isn't paired asks for the 6-digit code shown on the MPC"></td>
</tr>
<tr>
<td>Turn pairing on. The device you do it from stays paired.</td>
<td>Any other device asks for the code the MPC shows on its own screen.</td>
</tr>
</table>

Since the code only appears on the MPC, nobody can pair without being in front of it. Unpair
a device from Settings, or forget them all over SSH with
`sh /data/mpc-addins/sidekick/relay.sh unpair-all`.

Pairing keeps out devices that haven't paired. Over plain HTTP it doesn't encrypt anything:
someone on the same network who captures your traffic could copy a paired device's key. Behind
MPC Gateway it can't be copied (the key only travels over HTTPS), and pairing still applies
there, on top of the gateway's password.

## A password and HTTPS: MPC Gateway

For a real login and an encrypted connection, put Sidekick behind
[MPC Gateway](https://github.com/jacob-sabella/mpc-addin-gateway) by jacob-sabella. It's an
elegant answer to the security questions every add-on with a web page raises: one password and one
HTTPS address in front of all of them, so each add-on doesn't need its own login and
certificates.

Sidekick is already set up for it. It declares its page to the gateway, so it shows up on the
gateway's start page as soon as both are installed, at `https://<MPC>/sidekick/`. The one step
left to you is closing Sidekick's own door: open it through the gateway and turn on
**Settings > Security > HTTPS only**, so plain HTTP is sent to the gateway instead.
Setup: [mpc-gateway.md](mpc-gateway.md).

## Why not HTTPS out of the box?

We tried. A page on your own network can only get a certificate your devices don't trust, so
every iPad has to install and trust one by hand. Even then, iOS kept forgetting it, didn't
reload the page after "visit this website anyway", and Home Screen apps wouldn't open at all.
That's a lot of friction to protect knob turns, so it's parked (branch
`feature/https-password-awake`) until there's a better way. MPC Gateway is the way to get
HTTPS today.

## Untrusted networks

> [!WARNING]
> Don't use Sidekick on a network you don't control (a venue, a studio, a hotel, school or
> public Wi-Fi) without at least turning pairing on, and ideally MPC Gateway. Better still,
> bring your own: a travel router or your iPad's hotspot, with nobody else on it.

## Uninstalling

`sh /data/mpc-addins/sidekick/uninstall.sh` removes Sidekick completely: the add-in, its
settings, the controller script it copied to the Devices folder, its runtime files and paired
devices. (The uninstaller may say it kept the add-in folder; Sidekick removes it a moment
later.) Nothing outside `/data/mpc-addins/sidekick` and the Devices folder is ever touched. The
MPC remembers "MPC Sidekick" in its MIDI preferences, as it does every device it has seen.

