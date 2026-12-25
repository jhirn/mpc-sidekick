// Q-Link layout, as three separate ideas. Keep them apart: new controllers change only (3).
//
// 1. Screen grid: where the MPC draws Q-Links 1-16. Always the pad grid (4x4, 1-4 on the
//    bottom row, 13-16 on top), whatever the mode. The page draws it as is.
//
// 2. Bank layout: which Q-Links a bank holds, and in which order its knobs turn them. MPC has
//    four (its "Bank Direction"); the add-in reads the one in use, else modes.ts guesses.
//      row:       a bank is a row of the grid.    Bank A = 1, 2, 3, 4      (bottom row)
//      row-down:  the same, counted from the top. Bank A = 13, 14, 15, 16  (top row)
//      column:    a bank is a column of the grid. Bank A = 13, 9, 5, 1     (left column)
//      column-up: the same, knobs upside down.    Bank A = 1, 5, 9, 13     (left column)
//    The page outlines the bank's row or column and highlights the active one.
//
// 3. Controller: the hardware that turns a bank. Only the MPC Live / One for now: 4 knobs,
//    top to bottom, turning the bank's Q-Links in the order listed in (2).
//    Later: 4x4 (Midi Fighter Twister), 8x2 (Launch Control XL), 16x1 (MPC XL).
//
// Q-Link indexes here are 0-based (Q-Link 1 = 0).

export type BankLayout = "row" | "row-down" | "column" | "column-up";
/** Banks are rows of the grid (else columns). */
export const isRows = (layout: BankLayout) => layout === "row" || layout === "row-down";

/** (1) The screen grid, top row first. */
export const SCREEN_GRID = [
  [12, 13, 14, 15],
  [8, 9, 10, 11],
  [4, 5, 6, 7],
  [0, 1, 2, 3],
];
/** (1) Where Q-Link i sits in the screen grid (0-based row from the top, column from the left). */
export const gridCell = (i: number) => ({ row: 3 - Math.floor(i / 4), col: i % 4 });

/** (2) The Q-Links of bank b (0 = A), in the order the controller's knobs turn them. */
export const bankQLinks = (layout: BankLayout, bank: number) =>
  isRows(layout)
    ? [0, 1, 2, 3].map((k) => (layout === "row" ? bank : 3 - bank) * 4 + k)
    : (layout === "column" ? [3, 2, 1, 0] : [0, 1, 2, 3]).map((r) => r * 4 + bank);
/** The banks (0-3) with at least one named Q-Link. Volume, Pan and the Sends page by track, 16
 *  to a bank, so a small project has only one; the MPC ignores the bank button there. */
export function usedBanks(names: (string | undefined)[], layout: BankLayout): Set<number> {
  const used = new Set<number>();
  for (let b = 0; b < 4; b++) if (bankQLinks(layout, b).some((i) => names[i])) used.add(b);
  return used;
}
/** (2) The bank (0-3) Q-Link i belongs to. */
export const bankOf = (layout: BankLayout, i: number) =>
  layout === "row" ? Math.floor(i / 4) : layout === "row-down" ? 3 - Math.floor(i / 4) : i % 4;

/**
 * (3) Where Q-Link i sits when the page follows the Live III's knobs instead of the screen
 * (Settings > Q-Link layout): bank b is column b, its Q-Links top to bottom in knob order.
 * The column layout looks the same either way; row layouts come out transposed.
 */
export const knobCell = (layout: BankLayout, i: number) => {
  const bank = bankOf(layout, i);
  return { row: bankQLinks(layout, bank).indexOf(i), col: bank };
};

/** (3) A hardware controller's banks and knobs. */
export interface Controller {
  name: string;
  banks: number;
  knobsPerBank: number;
}
export const LIVE_ONE: Controller = { name: "MPC Live / One", banks: 4, knobsPerBank: 4 };

export type Direction = "up" | "down" | "left" | "right";
/** The Q-Link next to i on screen, in a direction, given where each one is drawn; i at an edge. */
export function neighbor(cellOf: (i: number) => { row: number; col: number }, i: number, dir: Direction): number {
  const { row, col } = cellOf(i);
  const want =
    dir === "up"
      ? { row: row - 1, col }
      : dir === "down"
        ? { row: row + 1, col }
        : dir === "left"
          ? { row, col: col - 1 }
          : { row, col: col + 1 };
  for (let j = 0; j < 16; j++) {
    const c = cellOf(j);
    if (c.row === want.row && c.col === want.col) return j;
  }
  return i;
}
