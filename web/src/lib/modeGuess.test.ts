import { expect, test } from "vite-plus/test";
import { modeCandidates, resolveMode } from "./modeGuess";

// Q-Link names per mode, as the Live III showed them (3.10.1, a project with 4 tracks).
const pad16 = (f: (i: number) => string) => Array.from({ length: 16 }, (_, i) => f(i));
const tracks = (suffix: string) =>
  [`Drum 001${suffix}`, `Audio 001${suffix}`, `Audio 002${suffix}`, `Audio 003${suffix}`].concat(Array(12).fill(""));
const NAMES: Record<number, string[]> = {
  1: tracks(""),
  2: tracks(" (Send 1)"),
  3: tracks(" (Send 3)"),
  4: ["Out 1/2 (Volume)", "Out 3/4 (Volume)", "Out 5/6 (Volume)", "USB Out 1/2 (Volume)", "Out 1/2 (Pan)"].concat(
    Array(11).fill(""),
  ),
  5: [
    "Volume",
    "Send 4",
    "Global Semi Tune",
    "",
    "Pan",
    "Send 3",
    "",
    "",
    "Solo",
    "Send 2",
    "",
    "",
    "Mute",
    "Send 1",
    "",
    "",
  ],
  6: ["A15 (Level)", "A15 (Pan)", "A15 (Pad Solo)", "A15 (Pad Mute)"].concat(Array(12).fill("")),
  7: ["Drum 001 (Pitchbend)", "Drum 001 (Modulation)", "Soft Ped On/Off", "Sustain On/Off", "Snd Control 1"].concat(
    Array(11).fill(""),
  ),
  8: pad16((i) => `STEP ${i + 1}\nVELOCITY`),
  9: tracks(" (Pan)"),
  10: tracks(" (Send 2)"),
  11: tracks(" (Send 4)"),
  14: pad16((i) => `A${String(i + 1).padStart(2, "0")} (Level)`),
};

test("each mode is recognised from its names", () => {
  for (const [mode, names] of Object.entries(NAMES)) expect(modeCandidates(names, "Drum 001")[0]).toBe(Number(mode));
});

test("empty Q-Links fit Pad Scene, MIDI, Project 2, Track FX, Pad Param and Screen", () => {
  expect(modeCandidates(Array(16).fill(""), "Drum 001")).toEqual([6, 7, 12, 13, 14, 15]);
});

test("any step sequencer page means Step Seq", () => {
  expect(
    modeCandidates(
      pad16((i) => `STEP ${i + 17}\nVELOCITY`),
      "Drum 001",
    ),
  ).toEqual([8]);
});

test("insert-effect parameters mean Track FX; other screens mean Screen", () => {
  expect(modeCandidates(["Audio 004 (Model)", "Audio 004 (Gain)", ""], "Audio 004")).toEqual([13]);
  expect(modeCandidates(["TRACK LEVEL", "PLAYHEAD", "METRONOME ENABLE"], "Drum 001")[0]).toBe(15);
  expect(modeCandidates(["Program Polyphony", "Velocity Scaling"], "Drum 001")[0]).toBe(15);
});

test("the add-in's mode wins when the names agree, the names win when they don't", () => {
  expect(resolveMode(NAMES[8], "Drum 001", 15)).toBe(8); // changed on the Q-Links screen
  expect(resolveMode(NAMES[14], "Drum 001", 14)).toBe(14);
  expect(resolveMode(Array(16).fill(""), "Drum 001", 13)).toBe(13); // empty: trust the add-in
  for (const m of [6, 7, 12, 14, 15]) expect(resolveMode(Array(16).fill(""), "Audio 001", m)).toBe(m);
  expect(resolveMode(Array(16).fill(""), "Drum 001", 8)).toBe(null); // empty and it can't be 8
  expect(resolveMode(undefined, "", 7)).toBe(7);
});

test("an FX rack's plain parameter names keep Track FX (or any assigned mode) the add-in knows", () => {
  const rack = [
    "Low Gain",
    "Low Mid Gain",
    "High Mid Gain",
    "High Gain",
    "Threshold",
    "Ratio",
    "Voices",
    "Pitch Vari",
  ].concat(Array(8).fill(""));
  expect(resolveMode(rack, "Drum 001", 13)).toBe(13);
  expect(resolveMode(rack, "Drum 001", 12)).toBe(12);
  expect(resolveMode(rack, "Drum 001", 4)).toBe(4);
  // ...but a mode with a fixed pattern that the names don't show is stale: Screen.
  expect(resolveMode(rack, "Drum 001", 8)).toBe(15);
  expect(resolveMode(rack, "Drum 001", null)).toBe(15);
});
