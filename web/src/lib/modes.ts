// Q-Link modes, numbered as the panel add-in numbers the MPC's mode overlay (Live III):
// 1-8 its top row, 9-15 the row below.
export const MODES = [
  "Volume",
  "Send 1",
  "Send 3",
  "Project 1",
  "Track",
  "Pad Scene",
  "MIDI",
  "Step Seq",
  "Pan",
  "Send 2",
  "Send 4",
  "Project 2",
  "Track FX",
  "Pad Param",
  "Screen",
] as const;
export const modeName = (n: number) => MODES[n - 1];
