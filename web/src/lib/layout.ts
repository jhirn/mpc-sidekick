// How the MPC lays out Q-Links 1-16 in a mode, and which ones a bank's four knobs turn
// (top knob first). See docs/qlink-layouts.md for the catalog and how to extend it.
//
//   banks: a bank is four in a row of numbers. Bank A = 1, 2, 3, 4.
//   grid:  the screen shows a 4x4 grid with 1-4 along the bottom; a bank is a column of it.
//          Bank A = 13, 9, 5, 1; bank B = 14, 10, 6, 2; ...

export type QLinkLayout = "banks" | "grid";

/** Q-Link modes (see modes.ts) whose layout is always the grid. */
const GRID_MODES = new Set([4, 5, 12, 13]); // Project 1, Track, Project 2, Track FX
const SCREEN_MODE = 15;
/** In Screen mode the layout follows the MPC screen (engineMode.CurrentMode). */
export const GRID_SCREENS = new Set(["Track Edit"]);

export function qlinkLayout(mode: number | null | undefined, screen: string | undefined): QLinkLayout {
  if (mode && GRID_MODES.has(mode)) return "grid";
  if (mode === SCREEN_MODE && screen && GRID_SCREENS.has(screen)) return "grid";
  return "banks";
}

/** The Q-Link index (0-15) under knob k (0 = top) of bank b (0 = A). */
export const qlinkAt = (layout: QLinkLayout, bank: number, k: number) =>
  layout === "grid" ? (3 - k) * 4 + bank : bank * 4 + k;

/** The bank (0-3) a Q-Link index belongs to. */
export const bankOf = (layout: QLinkLayout, i: number) => (layout === "grid" ? i % 4 : Math.floor(i / 4));
