// The Q-Link mode, recognised from the Q-Link names. The panel add-in only sees mode changes
// made on the Q-Link overlay; this catches the rest (the Q-Links screen, mode buttons).
// Patterns measured on a Live III, 3.10.1 (docs/qlink-layouts.md). Modes as in modes.ts.

const SEND_MODE = [2, 10, 3, 11]; // Send 1-4
// Modes whose Q-Links are assigned rather than fixed: Screen, Project 1 and 2, Track FX.
// Their names follow no pattern, so the add-in's mode stands while it is one of these.
const FREE_FORM = [15, 4, 12, 13];
// Modes whose Q-Links can all be empty: Pad Scene, MIDI, Project 2, Track FX, Pad Param, Screen.
const CAN_BE_EMPTY = [6, 7, 12, 13, 14, 15];
const PAD = /^([A-H]\d\d) \((.+)\)$/; // "A15 (Level)"
const PAREN = /^(.*) \(([^()]+)\)$/; // "Drum 001 (Send 1)"

/**
 * The modes these names fit, most likely first; [] when they fit none we know (the caller
 * then trusts the add-in). Empty Q-Links fit Project 2, Track FX and Screen alike.
 */
export function modeCandidates(names: string[], trackName = ""): number[] {
  const all = names.map((n) => n.replace(/\s+/g, " ").trim());
  const set = all.filter((n) => n);
  if (!set.length) return CAN_BE_EMPTY;
  if (/^STEP \d+ /i.test(set[0])) return [8]; // any page: STEP 1-16, 17-32, …
  if (set.some((n) => /^Snd Control \d+$|^Sustain On\/Off$/.test(n))) return [7];
  if (set.some((n) => /^(USB )?Out \d+\/\d+ \(Volume\)$/.test(n))) return [4];
  if (all[0] === "Volume" && all[4] === "Pan" && all[8] === "Solo" && all[12] === "Mute") return [5];

  const pads = set.map((n) => PAD.exec(n));
  if (pads.every((m) => m)) {
    const samePad = pads.every((m) => m![1] === pads[0]![1]);
    const sameParam = pads.every((m) => m![2] === pads[0]![2]);
    if (samePad && set.length > 1) return [6];
    if (sameParam) return [14];
  }

  const parts = set.map((n) => PAREN.exec(n));
  if (parts.every((m) => m)) {
    const param = parts[0]![2];
    if (parts.every((m) => m![2] === param)) {
      const send = /^Send ([1-4])$/.exec(param);
      if (send) return [SEND_MODE[Number(send[1]) - 1]];
      if (param === "Pan") return [9];
    }
    // An insert effect's parameters carry the current track's name: "Audio 004 (Model)".
    if (trackName && parts.every((m) => m![1] === trackName)) return [13];
  }

  // Volume: one Q-Link per track, named after it.
  if (set.every((n) => !n.includes("(")) && trackName && set.includes(trackName)) return [1];
  // Names that fit no fixed pattern: a mode whose Q-Links are assigned (the screen's, a
  // project's, a plug-in's or FX rack's parameters), any of them.
  return FREE_FORM;
}

/**
 * The mode to show: the add-in's when the names agree with it, else the names' best guess.
 * All-empty names fit many modes (Pad Scene, MIDI, Project 2, Track FX, Pad Param on a track
 * without pads or plug-ins, the Q-Link screen in Screen mode), so then the add-in decides.
 */
export function resolveMode(names: string[] | undefined, trackName: string, panelMode: number | null): number | null {
  if (!names?.length) return panelMode;
  const c = modeCandidates(names, trackName);
  if (!c.length || (panelMode !== null && c.includes(panelMode))) return panelMode;
  if (names.every((n) => !n.trim())) return panelMode !== null && CAN_BE_EMPTY.includes(panelMode) ? panelMode : null;
  return c[0];
}
