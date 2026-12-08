// Q-Link modes, numbered as the panel add-in numbers the MPC's mode overlay (Live III):
// 1-8 its top row, 9-15 the row below. Each has a bank layout (see qlinkLayout.ts);
// Screen mode's depends on the MPC screen.

import type { BankLayout } from "./qlinkLayout";

export interface Mode {
  name: string;
  layout: BankLayout | "screen";
}

export const MODES: Mode[] = [
  { name: "Volume", layout: "row" },
  { name: "Send 1", layout: "row" },
  { name: "Send 3", layout: "row" },
  { name: "Project 1", layout: "column" },
  { name: "Track", layout: "column" },
  { name: "Pad Scene", layout: "row" },
  { name: "MIDI", layout: "row" },
  { name: "Step Seq", layout: "row" },
  { name: "Pan", layout: "row" },
  { name: "Send 2", layout: "row" },
  { name: "Send 4", layout: "row" },
  { name: "Project 2", layout: "column" },
  { name: "Track FX", layout: "column" },
  { name: "Pad Param", layout: "row" },
  { name: "Screen", layout: "screen" },
];
export const modeName = (n: number) => MODES[n - 1]?.name;

/** Screen mode: MPC screens (engineMode.CurrentMode) whose banks are columns. Others: rows. */
export const COLUMN_SCREENS = new Set(["Track Edit"]);

/** The bank layout for a Q-Link mode (1-15) and MPC screen. Unknown mode: rows. */
export function bankLayout(mode: number | null | undefined, screen: string | undefined): BankLayout {
  const m = mode ? MODES[mode - 1] : undefined;
  if (!m) return "row";
  if (m.layout !== "screen") return m.layout;
  return screen && COLUMN_SCREENS.has(screen) ? "column" : "row";
}
