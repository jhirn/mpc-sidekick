// Live data from the relay: Server-Sent Events (/events), polling /state as a fallback.
// Also the Q-Link bank and mode the page shows.

import { shouldSelect } from "./selectSync";
import { settings } from "./settings.svelte";
import { needsPairing, post } from "./api";
import { bankLayout, modeHasOwnLayout } from "./modes";
import { resolveMode } from "./modeGuess";
import { bankOf, bankQLinks, usedBanks } from "./qlinkLayout";
import { validQlinkIndex } from "./qlink";
import type { Assignment, MpcState, Panel, Payload } from "./types";

export type Dot = "" | "ok" | "warn" | "bad";
const CPU_HISTORY = 60; // seconds of overhead history the header graphs
const TURN_MS = 40; // at most one batch of knob turns this often

/** Q-Link modes the MPC learns in: Project 1 (4), Track (5), Pad Scene (6), Project 2 (12), Track FX (13), Pad Param (14). */
const LEARN_MODES = new Set([4, 5, 6, 12, 13, 14]);

class Live {
  // ---- what the page renders
  mpc = $state<MpcState | null>(null);
  panel = $state<Panel | null>(null);
  /** The route the relay uses per capability, e.g. {"qlink.turn": "native"}. */
  routes = $state<Record<string, string> | null>(null);
  /** The MPC routes Sidekick's MIDI input to the current track (Preferences > MIDI, "Track"). */
  midiTrackOn = $state(false);
  /** Sidekick's overhead: the relay's CPU use, % of one core over the last second; null until it has a figure. */
  relayCpu = $state<number | null>(null);
  /** The last minute of relayCpu, one figure a second, oldest first. */
  cpuHistory = $state<number[]>([]);
  private cpuAt = 0;
  /** The relay wants this browser paired first (a code shown on the MPC's screen). */
  needsPairing = $state(false);
  /** The page version the relay served when this page connected. */
  private web = "";
  dot = $state<Dot>("");
  status = $state("Connecting…");
  message = $state(""); // why the dot isn't green
  connected = $state(false);

  // ---- Q-Link bank (0-3) and mode (1-15)
  bank = $state<number | null>(null);
  private pendingMode = $state<number | null>(null);

  /** The MPC's real bank, when the panel add-in reports one. */
  hwBank = $derived(this.panel && Number.isInteger(this.panel.bank) ? this.panel.bank! - 1 : null);
  canSelectBank = $derived(!!this.panel?.can_select_bank);
  canSelectMode = $derived(!!this.panel?.can_select_mode);
  /** The mode to highlight: one just picked here until the MPC confirms it, else the MPC's:
   *  the add-in's, checked against the Q-Link names (a mode changed off the overlay, e.g. on
   *  the Q-Links screen, only shows in the names; see modeGuess.ts). */
  mode = $derived.by(() => {
    if (!this.panel) return null;
    if (this.pendingMode !== null) return this.pendingMode;
    // Exact (MPC OS 3.11): the names lag a switch by a moment and would flash the old mode.
    if (this.panel.mode_exact && Number.isInteger(this.panel.mode)) return this.panel.mode;
    const names = this.mpc?.qlinks?.map((q) => q.n ?? "");
    return resolveMode(names, this.mpc?.track?.name ?? "", this.panel.mode);
  });
  /** The bank layout: MPC's own where the add-in can read it, else the mode's usual one. While a
   *  mode picked here is on its way, that mode's (the MPC still reports the old mode's). */
  layout = $derived(
    (this.pendingMode === null || modeHasOwnLayout(this.pendingMode) ? this.panel?.bank_layout : null) ??
      bankLayout(this.mode, this.mpc?.mode),
  );
  /** Banks (0-3) with at least one Q-Link in use. Volume, Pan and the Sends page by track, 16
   *  to a bank, so a small project has one; the MPC ignores the bank button there. */
  usedBanks = $derived(
    usedBanks(
      (this.mpc?.qlinks ?? []).map((q) => q?.n),
      this.layout,
    ),
  );
  /** More than one bank to switch between. */
  multiBank = $derived(this.usedBanks.size > 1);
  showModes = $derived(!!this.panel && (this.panel.can_select_mode || Number.isInteger(this.panel.mode)));

  // ---- connection internals
  private es: EventSource | null = null;
  private pollTimer: ReturnType<typeof setTimeout> | undefined;
  private failures = 0;
  private everConnected = false;
  private lastMsg = 0;
  // bank guessing without the add-in
  private initialBankLoaded = false;
  private touched: number | null = null;
  private lastValues: (string | null)[] = Array(16).fill(null);

  start() {
    this.connect();
    // A stream that silently stalls (iPad sleep, Wi-Fi hop) shows up as missing heartbeats.
    setInterval(() => {
      if (this.es && this.everConnected && Date.now() - this.lastMsg > 3500) {
        this.stopLive();
        this.connect();
      }
    }, 1000);
  }

  // ---------------------------------------------------------------- commands
  async send(action: string, args: Record<string, string> = {}) {
    try {
      const r = await post("cmd", { a: action, ...args });
      if (needsPairing(r)) return void this.pairingNeeded();
      if (!r.ok) throw new Error("HTTP " + r.status);
    } catch (e) {
      this.setStatus("bad", "Command failed", `Couldn't send '${action}': ${(e as Error).message}`);
    }
  }

  // ---- Q-Link values, turned like the MPC's own knobs. The relay picks the route: its own
  // MIDI port bound to the Q-Links, else the add-in turning the real knob (which needs the
  // bank and knob for the current layout), else the script's Twist. See relay/server.go.
  // Turns go out one request at a time, in order; steps that pile up meanwhile are summed.
  /** The Q-Link the keyboard works on (Shift + arrows pick it, arrows turn it); null: none. */
  focused = $state<number | null>(null);
  private turnPending = new Map<number, number>();
  private turnBusy = false;
  /** Turn Q-Link i (0-15) by n knob steps (negative: counter-clockwise). */
  turnQlink(i: number, n: number) {
    n = Math.round(n);
    if (!n) return;
    this.turnPending.set(i, (this.turnPending.get(i) ?? 0) + n);
    void this.flushTurns();
  }
  private async flushTurns() {
    if (this.turnBusy) return;
    this.turnBusy = true;
    try {
      while (this.turnPending.size) {
        const started = Date.now();
        const turns = [...this.turnPending];
        this.turnPending.clear();
        for (const [i, total] of turns) {
          const n = Math.max(-127, Math.min(127, total));
          const bank = bankOf(this.layout, i);
          const knob = bankQLinks(this.layout, bank).indexOf(i) + 1;
          // Only the add-in's route selects the knob's bank on the MPC.
          if (this.routes?.["qlink.turn"] === "panel") this.bank = bank;
          await this.send("turn", { q: String(i), n: String(n), bank: String(bank + 1), knob: String(knob) });
        }
        const wait = TURN_MS - (Date.now() - started);
        if (wait > 0) await new Promise((r) => setTimeout(r, wait));
      }
    } finally {
      this.turnBusy = false;
    }
  }

  selectBank(bank: number) {
    if (this.mpc?.qlinks && !this.usedBanks.has(bank)) return; // nothing there to switch to
    this.bank = bank;
    if (this.canSelectBank) this.send("bank-" + (bank + 1));
  }
  // ---- Q-Link Learn: the modes the MPC learns in (Project 1 and 2, Track, Pad Scene, Pad Param,
  // Track FX). With LEARN on, touch
  // a control on the MPC, then a Q-Link (a tile here) to map it.
  /** Shown until the MPC confirms it. */
  private pendingLearn = $state<boolean | null>(null);
  learnModes = $derived(LEARN_MODES.has(this.mode ?? 0));
  canLearn = $derived(typeof this.panel?.learn === "boolean");
  learning = $derived(this.pendingLearn ?? this.panel?.learn === true);
  setLearn(on: boolean) {
    if (!this.canLearn) return;
    this.pendingLearn = on;
    setTimeout(() => {
      if (this.pendingLearn === on) this.pendingLearn = null;
    }, 2000);
    this.send(on ? "learn-on" : "learn-off");
  }
  /** The Q-Link Learn assigns to: the last one touched, on the MPC or tapped here. */
  learnTarget = $state<number | null>(null);
  private knobTouches = -1;
  /** Touch Q-Link i's knob, as Learn takes it. */
  touchQlink(i: number) {
    this.learnTarget = i;
    this.send("qtouch", { q: String(i) });
  }
  /** LEARN's ▼ boxes. Toggle and Trigger exclude each other, as on the MPC. */
  setLearnOption(box: "add" | "range" | "toggle" | "trigger", on: boolean) {
    if (box === "add" || box === "range") return this.send(`learn-${box}-${on ? "on" : "off"}`);
    this.send(`learn-behaviour-${on ? box : "none"}`);
  }
  /** The Q-Link Learn and Momentary act on is outlined: while learning, or while Momentary shows. */
  showsTarget = $derived(
    this.learning || (this.learnModes && this.panel?.learn_clear === true && settings.momentary === "always"),
  );
  /** The add-in can clear a Q-Link (MPC OS 3.11). */
  canClear = $derived(this.panel?.learn_clear === true);
  /** Remove every assignment from the Q-Link Learn assigns to. */
  clearLearnTarget() {
    if (!this.canClear || this.learnTarget === null) return;
    this.send("learn-clear-" + (this.learnTarget + 1));
  }
  /** Momentary for the Q-Link Learn assigns to: 0 off, 1 go to previous, 2 go to minimum; null unknown. */
  /** The last report for each Q-Link, so the panel keeps showing it while a new one is on its way. */
  private assignSeen = $state<Record<number, (Assignment & { index: number })[]>>({});
  /** The picked Q-Link's assignments (empty placeholders left out); null until one report for it has come. */
  assignments = $derived(this.learnTarget === null ? null : (this.assignSeen[this.learnTarget] ?? null));
  private keepAssign() {
    const a = this.panel?.assign;
    if (!a) return;
    const list = a.targets
      .map((t: Assignment, i: number) => ({ ...t, index: i }))
      .filter((t) => t.param !== 2147483647);
    const old = this.assignSeen[a.q];
    if (!old || JSON.stringify(old) !== JSON.stringify(list)) this.assignSeen = { ...this.assignSeen, [a.q]: list };
  }
  /** An assignment's Toggle: 0 Off, 1 Toggle, 2 Trigger Max (index: MPC's, from `assignments`). */
  setToggle(index: number, v: 0 | 1 | 2) {
    const q = this.learnTarget;
    if (q === null) return;
    this.send(`learn-toggle-${q + 1}-${index + 1}-${v}`);
  }
  /** An assignment's Parameter Range (k "p": lo, hi, flip, curve) or Control Input (k "i": lo, hi); lo, hi 0-1. Fields left out keep the MPC's value. */
  setRange(index: number, k: "p" | "i", f: { lo?: number; hi?: number; flip?: 0 | 1; curve?: 0 | 1 | 2 }) {
    const q = this.learnTarget;
    if (q === null) return;
    const n = (v: number | undefined) =>
      v === undefined ? "-" : String(Math.round(Math.max(0, Math.min(1, v)) * 1000));
    this.send("learn-span", {
      q: String(q + 1),
      t: String(index + 1),
      k,
      lo: n(f.lo),
      hi: n(f.hi),
      flip: f.flip === undefined ? "-" : String(f.flip),
      curve: f.curve === undefined ? "-" : String(f.curve),
    });
  }
  /** Remove one assignment (index: MPC's), as Q-Link Edit's trash can does. */
  removeAssignment(index: number) {
    const q = this.learnTarget;
    if (q === null) return;
    this.send(`learn-remove-${q + 1}-${index + 1}`);
  }
  private selectedSent = -1;
  private selectedAt = 0;
  /** Tell the add-in which Q-Link to report, when it needs telling (see shouldSelect). */
  syncSelected() {
    if (this.panel?.learn_clear !== true) return;
    const q = this.learnTarget === null ? 0 : this.learnTarget + 1;
    const a = this.panel?.assign;
    const reported = a ? a.q + 1 : null;
    const sinceSent = Date.now() - this.selectedAt;
    if (!shouldSelect({ q, sent: this.selectedSent, sinceSent, reported, learnMode: this.learnModes })) return;
    this.selectedSent = q;
    this.selectedAt = Date.now();
    this.send("learn-select-" + q);
  }
  /** A change sent from here, shown until the MPC confirms it (or for 2 s). */
  private pendingMomentary = $state<{ q: number; v: number } | null>(null);
  momentary = $derived.by(() => {
    const q = this.learnTarget;
    if (q === null) return null;
    const p = this.pendingMomentary;
    if (p && p.q === q) return p.v;
    return this.panel?.momentary?.[q] ?? null;
  });
  setMomentary(v: 0 | 1 | 2) {
    const q = this.learnTarget;
    if (q === null || this.momentary === null) return;
    const p = { q, v };
    this.pendingMomentary = p;
    setTimeout(() => {
      if (this.pendingMomentary === p) this.pendingMomentary = null;
    }, 2000);
    this.send(`learn-momentary-${q + 1}-${v}`);
  }
  openQlinkEdit() {
    this.send("qedit");
  }

  /** Step sequencer: the edited bar, as the MPC's Previous / Next buttons. */
  stepPage(dir: "next" | "prev") {
    if (this.canSelectBank) this.send(dir === "next" ? "page-next" : "page-prev");
  }
  selectMode(m: number) {
    if (!this.canSelectMode) return;
    // Always send, even to the mode shown: what the page shows can be wrong, and the MPC
    // ignores a switch to its current mode. Except Project 1: its button toggles 1 <-> 2.
    if (m === 4 && this.mode === 4) return;
    // Shown until the MPC confirms it. Switches are spaced ~2 s apart on the MPC, so one
    // queued behind another can take a few seconds.
    this.pendingMode = m;
    setTimeout(() => {
      if (this.pendingMode === m) this.pendingMode = null;
    }, 6000);
    this.send("mode-" + m);
  }

  // ------------------------------------------------------------ connection
  private setStatus(dot: Dot, text: string, message = "", connected = false) {
    this.dot = dot;
    this.status = text;
    this.message = message;
    this.connected = connected;
  }
  private apply(j: Payload) {
    // A deploy changed the page: load the new one (the relay serves it with no-store).
    if (j.web) {
      if (this.web && j.web !== this.web) return void location.reload();
      this.web = j.web;
    }
    this.failures = 0;
    this.everConnected = true;
    this.lastMsg = Date.now();
    this.panel = j.panel ?? null;
    this.routes = j.routes ?? null;
    this.midiTrackOn = j.midi?.track === "on";
    this.relayCpu = j.cpu?.relay ?? null;
    if (this.relayCpu !== null && Date.now() - this.cpuAt >= 900) {
      this.cpuAt = Date.now();
      this.cpuHistory = [...this.cpuHistory.slice(-(CPU_HISTORY - 1)), this.relayCpu];
    }
    if (this.pendingMode !== null && this.panel?.mode === this.pendingMode) this.pendingMode = null;
    if (this.pendingLearn !== null && this.panel?.learn === this.pendingLearn) this.pendingLearn = null;
    this.keepAssign();
    const pm = this.pendingMomentary;
    if (pm && this.panel?.momentary?.[pm.q] === pm.v) this.pendingMomentary = null;
    const k = this.panel?.knob;
    if (k && k.n !== this.knobTouches) {
      if (this.knobTouches >= 0) this.learnTarget = bankQLinks(this.layout, k.bank - 1)[k.knob - 1] ?? null;
      this.knobTouches = k.n;
    }
    if (j.state) this.render(j.state);
    const scriptsOff =
      "MPC won't load Sidekick's script: turn on Preferences > Enhancements > Unverified Controller Scripts, then restart MPC.";
    if (j.panel?.scripts_allowed === false && (!j.state || (j.age_ms ?? 0) > 3000))
      this.setStatus("warn", "Script off", scriptsOff);
    else if (!j.state)
      this.setStatus(
        "warn",
        "Relay up",
        "The MPC hasn't loaded Sidekick's script. If it's still starting, give it a minute; if not, turn it off and on. Still stuck? Report it at github.com/jhirn/mpc-sidekick/issues with the MPC's /tmp/addin-restore.log.",
      );
    else if ((j.age_ms ?? 0) > 3000)
      this.setStatus(
        "warn",
        "Stale " + Math.round(j.age_ms! / 1000) + "s",
        "No fresh data from the MPC script. Is a project open and the script loaded?",
      );
    else this.setStatus("ok", this.es ? "Live" : "Live (polling)", "", true);
  }
  private pairingNeeded() {
    this.es?.close();
    this.es = null;
    clearTimeout(this.pollTimer);
    this.needsPairing = true;
    this.setStatus("warn", "Not paired", "Pair this device with a code shown on the MPC's screen.");
  }
  private offline() {
    this.failures++;
    this.setStatus("bad", "Offline", "Can't reach the MPC relay. Check the connection and try again.");
  }
  private connect() {
    if (!window.EventSource) return void this.poll();
    const es = (this.es = new EventSource("events"));
    es.onmessage = (e) => {
      try {
        this.apply(JSON.parse(e.data));
      } catch {}
    };
    es.onerror = () => {
      // A refusal looks like any other failure here: ask whether pairing is what's missing.
      void fetch("pair", { cache: "no-store" })
        .then((r) => (r.ok ? r.json() : null))
        .then((p) => p && p.mode !== "never" && !p.paired && this.pairingNeeded())
        .catch(() => {});
      // EventSource retries on its own; give up on it only if it never worked.
      if (!this.everConnected) {
        es.close();
        this.es = null;
        this.offline();
        this.poll();
      } else this.setStatus("bad", "Reconnecting…", "The connection to the relay was interrupted. Reconnecting…");
    };
  }
  private async poll() {
    try {
      const r = await fetch("state", { cache: "no-store" });
      if (needsPairing(r)) return void this.pairingNeeded();
      if (!r.ok) throw new Error("HTTP " + r.status);
      this.apply(await r.json());
    } catch {
      this.offline();
    }
    this.pollTimer = setTimeout(() => this.poll(), 120);
  }
  private stopLive() {
    this.es?.close();
    this.es = null;
    clearTimeout(this.pollTimer);
  }

  // ------------------------------------------------------- state + bank guess
  private render(s: MpcState) {
    const layout = bankLayout(this.mode, s.mode);
    // Without the add-in the bank is a guess: the touched or last-changed Q-Link's bank.
    if (!this.initialBankLoaded) {
      if (validQlinkIndex(s.last_touched_qlink)) this.bank = bankOf(layout, s.last_touched_qlink);
      this.initialBankLoaded = true;
    }
    if (validQlinkIndex(s.touched_qlink)) {
      if (s.touched_qlink !== this.touched) this.bank = bankOf(layout, s.touched_qlink);
      this.touched = s.touched_qlink;
    } else this.touched = null;
    const q = s.qlinks ?? [];
    for (let i = 0; i < 16; i++) {
      const v = q[i]?.v ?? "";
      if (this.lastValues[i] !== null && this.lastValues[i] !== v) this.bank = bankOf(layout, i);
      this.lastValues[i] = v;
    }
    if (this.hwBank !== null) this.bank = this.hwBank;
    this.mpc = s;
  }
}

export const live = new Live();
