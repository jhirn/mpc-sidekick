# Bank and mode switching, and firmware

Sidekick switches the MPC's Q-Link bank and mode through its panel add-in, which presses the
MPC's own buttons and taps its Q-Link overlay the way you would. That depends on details of
the firmware (button numbers, where the overlay's tiles are), so it only runs on the firmware
it was tested on:

| Device | MPC OS | Build |
|---|---|---|
| MPC Live III (ACVG) | 3.10.1 | 20261106132031 |

On anything else the page still shows the Q-Links and still turns them (that goes through
Sidekick's MIDI port, not the add-in), but the bank and mode buttons turn themselves off.

Project 1/2, Track, Pad Scene, Pad Param and Screen switch at once through mode buttons the
Live III's firmware understands. The other modes go through the Q-Link overlay, which flashes
on the MPC's screen for a moment while it switches.

## Settings

In `/data/mpc-addins/sidekick/sidekick.conf`; they take effect when the MPC app restarts.

| Setting | Default | What it does |
|---|---|---|
| `control` | `1` | `0`: the page shows banks and modes but can't switch them. |
| `untested_firmware` | `0` | `1`: switch on firmware it wasn't tested on too. At your own risk: on a build where the buttons or the overlay moved, a switch can press the wrong thing. |
