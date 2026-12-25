// Q-Link modes, numbered as the panel add-in numbers the MPC's mode overlay (Live III):
// 1-8 its top row, 9-15 the row below. Each has a bank layout (see qlinkLayout.ts), except
// Screen mode, where every page of every plug-in picks its own. The add-in reads the layout in
// use from MPC (panel.bank_layout, MPC OS 3.11); the layouts here are for when it can't.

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
/** Screen mode: the layout is up to what's on the MPC's screen. */
export const modeHasOwnLayout = (n: number) => MODES[n - 1]?.layout === "screen";
export const modeName = (n: number) => MODES[n - 1]?.name;

/** Screen mode: MPC screens (engineMode.CurrentMode) whose banks are usually columns. A guess: in
 *  Track Edit it's up to the plug-in (Fabric XL has rows, bank A on top). Others: rows. */
export const COLUMN_SCREENS = new Set(["Track Edit"]);

/** The bank layout for a Q-Link mode (1-15) and MPC screen, without the MPC's own. Unknown mode: rows. */
export function bankLayout(mode: number | null | undefined, screen: string | undefined): BankLayout {
  const m = mode ? MODES[mode - 1] : undefined;
  if (!m) return "row";
  if (m.layout !== "screen") return m.layout;
  return screen && COLUMN_SCREENS.has(screen) ? "column" : "row";
}
