# Q-Link layouts

The code (`web/src/lib/qlinkLayout.ts`) keeps three ideas apart:

1. **Screen grid**: where the MPC draws Q-Links 1-16. It is always the pad grid: 4x4, with 1-4 on the bottom row and 13-16 on top. The page draws this grid as is.
2. **Bank layout**: which Q-Links a bank holds, and in which order its knobs turn them. MPC has four:

   | Layout | MPC's name (value) | Bank A (knobs top to bottom) | Bank B | On the grid |
   |---|---|---|---|---|
   | **row** | Row, Row BottomUp (0) | 1, 2, 3, 4 | 5, 6, 7, 8 | A row, with A at the bottom |
   | **row-down** | RowTopDown (1) | 13, 14, 15, 16 | 9, 10, 11, 12 | A row, with A on top |
   | **column** | Column (2) | 13, 9, 5, 1 | 14, 10, 6, 2 | A column, with A on the left |
   | **column-up** | ColumnBottomUp (3) | 1, 5, 9, 13 | 2, 6, 10, 14 | A column, with A on the left, knobs upside down |

3. **Controller**: the hardware that turns a bank. Today this is only the MPC Live / One (4 knobs, 4 banks). A 4x4 (Twister), 8x2 (Launch Control XL) or 16x1 (MPC XL) controller would be added here without touching (1) or (2).

## Where the layout comes from

**In Screen mode it's up to what's on the screen, page by page.** A plug-in declares it for each of its pages, as `"Bank Direction"` in `Plugin Skins/Q-Links.json`. The factory plug-ins alone use three of the four: Fabric XL is `RowTopDown` on all 18 pages, OPx-4 is `Column`, and Organ has both. So neither a list of screens nor a list of plug-ins can be right, third-party plug-ins included.

**On MPC OS 3.11 the add-in reads the layout MPC is using** (`bl_read` in `addin/panel.c`) and reports it as `bank_layout` in `panel.json`, in every Q-Link mode. The page draws what it says. MPC keeps it in its hardware Q-Links object:

- `QLinkModeController + 0x178` points to it (class `ACV7QLinks`, vtable `0x7ca7348`);
- the layout is the int at `+0x12c`, the active bank (0-3) the int at `+0xcc`;
- MPC's own knob-to-Q-Link function (`0x1bdf3ac`: knob, bank, hardware type, layout) uses that value. `qlinkLayout.test.ts` checks the page against its formula.

The add-in only reads, and only when the object is of that class. Otherwise `bank_layout` is null and the page guesses, as below.

## Without it (other MPC OS builds)

`web/src/lib/modes.ts` has each mode's usual layout. On 3.11 MPC's own value matches it in all 14 fixed modes.

| Q-Link mode | Layout |
|---|---|
| Project 1, Project 2, Track, Track FX | column |
| Volume, Pan, Send 1-4, Pad Scene, Pad Param, MIDI, Step Seq | row |
| Screen | a guess: column in Track Edit (`COLUMN_SCREENS`), otherwise row |
