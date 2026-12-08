# Q-Link layouts

The code (`web/src/lib/qlinkLayout.ts`) keeps three ideas apart:

1. **Screen grid**: where the MPC draws Q-Links 1-16. It is always the pad grid: 4x4, with 1-4 on the bottom row and 13-16 on top. The page draws this grid as is.
2. **Bank layout**: which Q-Links a bank holds. Each Q-Link mode sets one in `web/src/lib/modes.ts`.

   | Layout | Bank A (knobs top to bottom) | Bank B | On the grid |
   |---|---|---|---|
   | **row** | 1, 2, 3, 4 | 5, 6, 7, 8 | A row, with A at the bottom |
   | **column** | 13, 9, 5, 1 | 14, 10, 6, 2 | A column, with A on the left |

3. **Controller**: the hardware that turns a bank. Today this is only the MPC Live / One (4 knobs, 4 banks). A 4x4 (Twister), 8x2 (Launch Control XL) or 16x1 (MPC XL) controller would be added here without touching (1) or (2).

## Catalog (MPC Live III, firmware 3.10.1)

| Q-Link mode | Layout |
|---|---|
| Project 1, Project 2, Track, Track FX | column |
| Volume, Pan, Send 1-4, Pad Scene, Pad Param, MIDI, Step Seq | row |
| Screen | depends on the screen: `COLUMN_SCREENS` in `modes.ts`, otherwise row |

Screen mode screens (names come from `engineMode.CurrentMode`):

| Screen | Layout |
|---|---|
| Main Mode | row |
| Track Edit | column (seen on a drum track) |

Still to check: Sample Edit, Program Edit, Pad Mixer, Channel Mixer, XYFX, Step Sequencer, Grid View, List Editor, Looper, Song, Next Sequence, Track View, Clip Launch, Pad Perform.

## Adding to the catalog

1. Run `mise run mpc:qlink-probe`.
2. On each screen or mode, select bank A and turn its **second** knob from the top. A row layout reports Q-Link 2 and a column layout reports Q-Link 9.
3. Set the mode's layout in `MODES`, or add the screen to `COLUMN_SCREENS`. Add a test case to `qlinkLayout.test.ts`.
