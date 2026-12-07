// How one Q-Link cell displays its target: names, value, and which meter (if any).

const METER_RANGES: Record<string, [string, string]> = {
  "TRACK LEVEL": ["-60dB", "+6dB"],
  "METRONOME LEVEL": ["-60dB", "+6dB"],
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

export type Meter = "none" | "bar" | "level" | "transpose";

/**
 * Which tile renders a Q-Link (components/tiles/registry.ts maps each kind to a component).
 * Add a kind here, decide when it applies in tileKind(), and register its component.
 */
export type TileKind = "value" | "toggle" | "bar" | "level" | "transpose";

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
}

const clamp01 = (x: number) => Math.max(0, Math.min(1, x));

export function viewQLink(name = "", val = "", p?: number | null): CellView {
  const key = name.trim().toUpperCase();
  const v = val.trim();
  const value = key === "TRACK TRANSPOSE" && /^off$/i.test(v) ? "0" : val;
  const isBool =
    key !== "METRONOME ENABLE" && key !== "TRACK TRANSPOSE" && /^(on|off|enabled|disabled|true|false)$/i.test(v);
  const on = isBool && /^(on|enabled|true)$/i.test(v);

  const pos = typeof p === "number" ? clamp01(p) : null;
  const db = /^([-+]?\d+(?:\.\d+)?)\s*dB$/i.exec(v);
  const level = /^(?:TRACK LEVEL|METRONOME LEVEL)$/.test(key) && db !== null;
  const discrete = DISCRETE.test(key) || (key.startsWith("METRONOME ") && key !== "METRONOME LEVEL");
  const num = /^([-+]?\d+(?:\.\d+)?)/.exec(v);
  const range = METER_RANGES[key];
  let rangeProgress: number | null = null;
  if (num && range) {
    const lo = Number.parseFloat(range[0]),
      hi = Number.parseFloat(range[1]);
    if (hi > lo) rangeProgress = clamp01((Number(num[1]) - lo) / (hi - lo));
  }
  const bar = !!num && !discrete && !level && !isBool && (pos !== null || rangeProgress !== null);

  let meter: Meter = "none";
  let progress = 0;
  if (level) {
    meter = "level";
    progress = clamp01((Number(db![1]) + 60) / 66);
  } else if (bar) {
    meter = key === "TRACK TRANSPOSE" ? "transpose" : "bar";
    progress = rangeProgress ?? pos ?? 0;
  }
  const left = meter === "transpose" ? Math.min(progress, 0.5) : 0;
  const width = meter === "transpose" ? Math.abs(progress - 0.5) * 2 : progress;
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
    min: shown ? (range?.[0] ?? "") : "",
    max: shown ? (range?.[1] ?? "") : "",
  };
}

export const bankForQlink = (i: number) => Math.floor(i / 4);
export const validQlinkIndex = (i: unknown): i is number =>
  Number.isInteger(i) && (i as number) >= 0 && (i as number) < 16;
