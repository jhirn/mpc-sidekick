# Q-Link layouts

The MPC lays out Q-Links 1-16 in one of two ways. Which Q-Links a bank's four knobs turn depends on the layout:

| Layout | Bank A knobs, top to bottom | Bank B | How the screen shows it |
|---|---|---|---|
| **banks** | 1, 2, 3, 4 | 5, 6, 7, 8 | One column per bank |
| **grid** | 13, 9, 5, 1 | 14, 10, 6, 2 | 4x4 grid with 1-4 on the bottom row; a bank is one column |

The page always draws one column per bank, with the top knob first. Only the mapping from (bank, knob) to Q-Link changes. The layout comes from `web/src/lib/layout.ts`.

## Catalog (MPC Live III, firmware 3.10.1)

### Q-Link modes

| Mode | Layout |
|---|---|
| Volume, Pan, Send 1-4 | banks (to confirm) |
| Project 1, Project 2 | grid |
| Track | grid |
| Track FX | grid |
| Pad Scene, Pad Param, Step Seq | banks |
| MIDI | banks (to confirm) |
| Screen | depends on the screen; see below |

### Screen mode

The screen name is the script's `engineMode.CurrentMode` (the `mode` field in `state.json`). Screens not listed fall back to **banks**.

| Screen | Layout | Notes |
|---|---|---|
| Main Mode | banks | |
| Track Edit | grid | Seen on a drum track; check keygroup and plugin tracks |

To check: Sample Edit, Program Edit, Pad Mixer, Channel Mixer, XYFX, Step Sequencer, Grid View, List Editor, Looper, Song, Next Sequence, Track View, Clip Launch, Pad Perform.

## Adding to the catalog

1. Run `mise run mpc:qlink-probe`.
2. On each screen or mode, select bank A and turn its **second** knob from the top. The banks layout gives Q-Link 2 and the grid gives Q-Link 9, so the result is never ambiguous.
3. Every line the probe prints shows the mode, screen, bank, Q-Link and layout. Add a grid screen to `GRID_SCREENS`, or a grid mode to `GRID_MODES`, in `web/src/lib/layout.ts`, then update this table.
