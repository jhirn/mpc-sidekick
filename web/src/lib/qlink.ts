// How one Q-Link cell displays its target: names, value, and which meter (if any).

const METER_RANGES: Record<string, [string, string]> = {
  SWING: ["50", "75"],
  "TIME CORRECT STRENGTH": ["0", "100"],
  "TRACK VELOCITY": ["0", "200"],
  "TRACK TRANSPOSE": ["-24", "+24"],
};
const SHORT_NAMES: Record<string, string> = {
  "METRONOME ENABLE": "MET ENABLE",
  "METRONOME LEVEL": "MET LEVEL",
  "TIME CORRECT": "TC",
  "TIME CORRECT STRENGTH": "TC STRENGTH",
  "CURRENT TRACK": "TRACK",
  "SEQUENCE TEMPO": "SEQ TEMPO",
  "SEQUENCE LENGTH": "SEQ LENGTH",
  "SEQUENCE LOOP START": "LOOP START",
  "SEQUENCE LOOP END": "LOOP END",
  "TRACK VELOCITY": "VELOCITY",
  "TRACK TRANSPOSE": "TRANSPOSE",
  "TIME DIVISION": "DIVISION",
};
const DISCRETE =
  /(?:ENABLE|MODE|DIVISION|REC ARM|CURRENT TRACK|SEQUENCE LENGTH|LOOP START|LOOP END|PLAYHEAD|TIME CORRECT)$/;

const clamp01 = (x: number) => Math.max(0, Math.min(1, x));

// MPC levels (track, metronome, Volume mode): the knob's position x (0-1, 128 steps) maps to
// dB = 6 + 40·log10(x): -INF at the bottom, 0 dB at 70.8%, +6 dB at the top (measured on
// the Live III, docs/findings/FINDINGS.md).
const LEVEL_NAMES = /^(?:TRACK LEVEL|METRONOME LEVEL)$/;
const levelPos = (db: number) => clamp01(10 ** ((db - 6) / 40));
// Sends ("Drum 001 (Send 1)") follow dB = 20·log10(x): -INF to 0 dB, -6 dB half way.
const SEND_NAME = /(?:^|\()SEND [1-4]\)?$/; // "Drum 001 (Send 1)", or "Send 1" in Track mode
const sendPos = (db: number) => clamp01(10 ** (db / 20));
/** Where 0 dB sits on a level meter. */
export const LEVEL_ZERO = levelPos(0);

// Targets with a few named values: a box per value, the current one lit in its color
// (accent unless given). A single box is lit only for its value (REC ARM: red when armed,
// like a DAW's).
export type Tone = "accent" | "ok" | "bad";
const STEPS: Record<string, { values: string[]; tones?: Tone[] }> = {
  "METRONOME ENABLE": { values: ["OFF", "PLAY", "RECORD", "PLAYRECORD"] },
  "TIME CORRECT": { values: ["OFF", "ON"], tones: ["accent", "ok"] },
  "REC ARM": { values: ["ON"], tones: ["bad"] },
};

// Step sequencer Q-Links ("STEP 3\nVELOCITY"): OFF is an empty step, not a switch.
const STEP_SEQ = /^STEP \d+\b/;
/** The MPC step sequencer's velocity colors: yellow when soft, through orange, to red. */
export const velocityColor = (x: number) => `hsl(${Math.round(50 * (1 - clamp01(x)))} 95% 52%)`;

export type Meter = "none" | "bar" | "level" | "send" | "transpose" | "pan";

/**
 * Which tile renders a Q-Link (components/tiles/registry.ts maps each kind to a component).
 * Add a kind here, decide when it applies in tileKind(), and register its component.
 */
export type TileKind = "value" | "toggle" | "bar" | "level" | "send" | "transpose" | "pan";

export interface CellView {
  kind: TileKind;
  empty: boolean;
  name: string; // "—" when empty
  short: string;
  value: string;
  boolean: boolean; // shows an on/off light instead of a meter
  on: boolean;
  meter: Meter;
  left: number; // fill start, 0-1
  width: number; // fill width, 0-1
  min: string; // range labels at the bar's ends
  max: string;
  steps: number; // boxes for a target with a few named values (0: none); replaces the on light
  step: number; // the lit one (-1: none)
  tone: Tone; // its color
  fill: string | null; // the bar's color when not the accent (step velocity)
}

export function viewQLink(name = "", val = "", p?: number | null): CellView {
  const key = name.trim().toUpperCase();
  const v = val.trim();
  const value = key === "TRACK TRANSPOSE" && /^off$/i.test(v) ? "0" : val;
  const stepSeq = STEP_SEQ.test(key);
  const isBool =
    !stepSeq &&
    key !== "METRONOME ENABLE" &&
    key !== "TRACK TRANSPOSE" &&
    /^(on|off|enabled|disabled|true|false)$/i.test(v);
  const on = isBool && /^(on|enabled|true)$/i.test(v);

  const pos = typeof p === "number" ? clamp01(p) : null;
  const db = /^([-+]?\d+(?:\.\d+)?|-INF)\s*dB$/i.exec(v);
  const dbValue = db ? (/INF/i.test(db[1]) ? -Infinity : Number(db[1])) : null;
  // A level by name, or any dB value whose position follows the level curve (Volume mode,
  // where each Q-Link is named after its track).
  const send = dbValue !== null && SEND_NAME.test(key);
  const level =
    dbValue !== null && !send && (LEVEL_NAMES.test(key) || (pos !== null && Math.abs(levelPos(dbValue) - pos) < 0.02));
  const discrete = DISCRETE.test(key) || (key.startsWith("METRONOME ") && key !== "METRONOME LEVEL");
  const num = /^([-+]?\d+(?:\.\d+)?)/.exec(v);
  // Pan: 50L … C … 50R.
  const panLR = /^(\d+)\s*([LR])$/i.exec(v);
  const pan = /\bPAN\b/.test(key) && (panLR !== null || /^C$/i.test(v));
  const panPos = pan ? (panLR ? 0.5 + (panLR[2].toUpperCase() === "R" ? 1 : -1) * (Number(panLR[1]) / 100) : 0.5) : 0;
  const stepSpec = STEPS[key];
  const step = stepSpec ? stepSpec.values.indexOf(v.toUpperCase()) : -1;
  const steps = stepSpec && (step >= 0 || stepSpec.values.length === 1) ? stepSpec.values.length : 0;
  const range = METER_RANGES[key];
  let rangeProgress: number | null = null;
  if (num && range) {
    const lo = Number.parseFloat(range[0]),
      hi = Number.parseFloat(range[1]);
    if (hi > lo) rangeProgress = clamp01((Number(num[1]) - lo) / (hi - lo));
  }
  const bar =
    !!num &&
    !discrete &&
    !level &&
    !send &&
    !isBool &&
    (pos !== null || rangeProgress !== null) &&
    !(stepSeq && Number(num[1]) === 0); // an empty or silent step: no bar

  let meter: Meter = "none";
  let progress = 0;
  if (send) {
    meter = "send";
    progress = sendPos(dbValue!);
  } else if (pan) {
    meter = "pan";
    progress = clamp01(panPos);
  } else if (level) {
    meter = "level";
    progress = levelPos(dbValue!);
  } else if (bar) {
    meter = key === "TRACK TRANSPOSE" ? "transpose" : "bar";
    progress = rangeProgress ?? pos ?? 0;
  }
  // Centered meters fill from the middle toward the value.
  const centered = meter === "transpose" || meter === "pan";
  const left = centered ? Math.min(progress, 0.5) : 0;
  const width = centered ? Math.abs(progress - 0.5) : progress;
  const shown = meter !== "none";

  return {
    kind: isBool ? "toggle" : meter === "none" ? "value" : meter,
    empty: !name,
    name: name || "—",
    short: SHORT_NAMES[key] || name || "—",
    value: value || "—",
    boolean: isBool,
    on,
    meter,
    left,
    width,
    // A level at -INF shows an empty meter, without its labels.
    min: pan ? "L" : level || send ? (dbValue! > -Infinity ? "-∞" : "") : shown ? (range?.[0] ?? "") : "",
    max: pan
      ? "R"
      : level || send
        ? dbValue! > -Infinity
          ? level
            ? "+6dB"
            : "0dB"
          : ""
        : shown
          ? (range?.[1] ?? "")
          : "",
    steps,
    step,
    tone: (step >= 0 && stepSpec?.tones?.[step]) || "accent",
    fill: stepSeq && /VELOCITY/.test(key) && meter === "bar" ? velocityColor(progress) : null,
  };
}

export const validQlinkIndex = (i: unknown): i is number =>
  Number.isInteger(i) && (i as number) >= 0 && (i as number) < 16;
