# Settings

Settings are in `/data/mpc-addins/sidekick/sidekick.conf` on the MPC. Upgrades keep your edits.

| Setting | Default | What it does |
|---|---|---|
| `bind` | `0.0.0.0` | `0.0.0.0`: any device on your network can open the page. `127.0.0.1`: only the MPC itself (for use behind MPC Gateway). |
| `port` | `6740` | The page's port. |

After changing either, restart the relay (`sh /data/mpc-addins/sidekick/relay.sh restart`)
and then the MPC app. Bank and mode switching has a couple of settings of its own, see
[Bank and mode switching, and firmware](switching-and-firmware.md).

MPC only loads Sidekick's (unsigned) controller script with **Preferences > Enhancements >
Unverified Controller Scripts** on. The page says so when it's off.

In the MPC's **Preferences > MIDI**, turn **Track** off for the "MPC Sidekick" input. The page
reminds you while it's on: Sidekick's knob turns arrive as MIDI from that input, and with Track
on they may also reach the armed track.

