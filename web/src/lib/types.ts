import type { BankLayout } from "./qlinkLayout";

// What the relay serves (relay/server.go): GET /state and each /events message.
export interface QLink {
  n?: string; // target name
  v?: string; // value as the MPC shows it
  p?: number | null; // normalized position 0-1
}
export interface MpcState {
  mode?: string;
  track?: { name?: string; index?: number; count?: number };
  touched_qlink?: number | null;
  last_touched_qlink?: number | null;
  qlinks?: QLink[];
}
// The panel add-in (addin/panel.c), when it runs.
export interface Panel {
  version: string;
  firmware: string;
  tested: boolean;
  bank: number | null; // 1-4
  /** Which Q-Links a bank holds right now, read from MPC (MPC OS 3.11); null: unknown. */
  bank_layout?: BankLayout | null;
  can_select_bank: boolean;
  mode: number | null; // 1-15, see MODES
  /** The mode is MPC's own (the add-in hooks its mode setter, MPC OS 3.11): no guessing needed. */
  mode_exact?: boolean;
  /** MPC's Unverified Controller Scripts enhancement (needed for the unsigned script); null: unknown. */
  scripts_allowed?: boolean | null;
  /** MPC's Q-Link LEARN button (MPC OS 3.11); null: not found. */
  learn?: boolean | null;
  /** LEARN's ▼ boxes: Add, Range, and Toggle or Trigger (or neither). null: unknown. */
  learn_add?: boolean | null;
  learn_range?: boolean | null;
  learn_behaviour?: "none" | "toggle" | "trigger" | null;
  /** The add-in can clear a Q-Link's assignments (MPC OS 3.11). */
  learn_clear?: boolean;
  /** Each Q-Link's Momentary setting in the current mode: 0 off, 1 go to previous, 2 go to minimum. */
  momentary?: number[] | null;
  /** The picked Q-Link's assignments (MPC OS 3.11): what Q-Link Edit lists for it. */
  assign?: { q: number; targets: Assignment[] } | null;
  /** The last Q-Link knob touched on the MPC: bank 1-4, knob 1-4, and a running count of touches. */
  knob?: { bank: number; knob: number; n: number } | null;
  /** Step sequencer: the bar being edited (1-based), the bar count and its 16-step pages, where known. */
  step_seq?: { bar: number; bars?: number; page?: number; pages?: number };
  can_select_mode: boolean;
}
export interface Payload {
  age_ms: number | null;
  state: MpcState | null;
  panel?: Panel | null;
  routes?: Record<string, string>; // capability -> route the relay uses
  midi?: { track: "on" | "off" } | null; // the MPC's Track setting for Sidekick's MIDI input
  web?: string; // fingerprint of the page the relay serves; changes on a deploy
  cpu?: { relay: number } | null; // the relay's CPU use, % of one core over the last second
}

/** One assignment of a Q-Link, as MPC stores it. Ranges are 0-1 (normalised). */
export interface Assignment {
  track: string;
  /** The parameter's name, from MPC's parameter registry ("" when it has none). */
  name: string;
  /** MPC's parameter id; 2147483647 marks an empty Q-Link's placeholder. */
  param: number;
  type: number;
  /** Control Input min, max. */
  in: [number, number];
  /** Parameter Range min, max. */
  range: [number, number];
  /** Control Input curve: 1 Linear, 1.8 Logarithmic, 0.5 Exponential. */
  curve: number;
  flip: number;
  /** 0 Off, 1 Toggle, 2 Trigger Max. */
  toggle: number;
}
