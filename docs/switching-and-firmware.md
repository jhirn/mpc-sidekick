# Bank and mode switching, and firmware

Sidekick switches the MPC's Q-Link bank and mode through its panel add-in, which presses the
MPC's own buttons and taps its Q-Link overlay the way you would. That depends on details of
the firmware (button numbers, where the overlay's tiles are), so it only runs on the firmware
it was tested on:

| Device | MPC OS | Build |
|---|---|---|
| MPC Live III (ACVG) | 3.11 | 20261129170449 |

On anything else the page still shows the Q-Links and still turns them (that goes through
Sidekick's MIDI port, not the add-in), but the bank and mode buttons turn themselves off.

On MPC OS 3.11 every Q-Link mode switches at once: the add-in calls MPC's own mode setter
(docs/findings/FINDINGS.md, "MPC OS 3.11"), and it reads the mode and the step sequencer's
edited bar from MPC too. Those addresses are this build's; on another build (with
`untested_firmware=1`) Project 1/2, Track, Pad Scene, Pad Param and Screen switch through mode
buttons and the other modes through the Q-Link overlay, which flashes on the MPC's screen for a
moment while it switches.

## Settings

In `/data/mpc-addins/sidekick/sidekick.conf`; they take effect when the MPC app restarts.

| Setting | Default | What it does |
|---|---|---|
| `control` | `1` | `0`: the page shows banks and modes but can't switch them. |
| `untested_firmware` | `0` | `1`: switch on firmware it wasn't tested on too. At your own risk: on a build where the buttons or the overlay moved, a switch can press the wrong thing. |
