// Live data from the relay: Server-Sent Events (/events), polling /state as a fallback,
// demo data when no relay answers. Also the Q-Link bank and mode the page shows.

import { Demo } from "./demo";
import { bankLayout } from "./modes";
import { bankOf, LIVE_ONE } from "./qlinkLayout";
import { validQlinkIndex } from "./qlink";
import { settings } from "./settings.svelte";
import type { MpcState, Panel, Payload } from "./types";

export type Dot = "" | "ok" | "warn" | "bad";
const QSET_MS = 60;

class Live {
  // ---- what the page renders
  mpc = $state<MpcState | null>(null);
  panel = $state<Panel | null>(null);
  dot = $state<Dot>("");
  status = $state("Connecting…");
  message = $state(""); // why the dot isn't green
  connected = $state(false);
  demo = $state(false);

  // ---- Q-Link bank (0-3) and mode (1-15)
  bank = $state<number | null>(null);
  private pendingMode = $state<number | null>(null);

  /** The MPC's real bank, when the panel add-in reports one. */
  hwBank = $derived(!this.demo && this.panel && Number.isInteger(this.panel.bank) ? this.panel.bank! - 1 : null);
  canSelectBank = $derived(!this.demo && !!this.panel?.can_select_bank);
  canSelectMode = $derived(!this.demo && !!this.panel?.can_select_mode);
  /** The mode to highlight: one just picked here until the MPC confirms it, else the MPC's. */
  mode = $derived.by(() => {
    if (this.demo || !this.panel) return null;
    return this.pendingMode ?? this.panel.mode;
  });
  /** The current mode's bank layout (in Screen mode, the MPC screen's). */
  layout = $derived(bankLayout(this.mode, this.mpc?.mode));
  showModes = $derived(!this.demo && !!this.panel && (this.panel.can_select_mode || Number.isInteger(this.panel.mode)));

  // ---- connection internals
  private es: EventSource | null = null;
  private pollTimer: ReturnType<typeof setTimeout> | undefined;
  private failures = 0;
  private everConnected = false;
  private lastMsg = 0;
  private autoDemo = false;
  private demoData = new Demo((s) => this.render(s));
  // bank guessing without the add-in
  private initialBankLoaded = false;
  private touched: number | null = null;
  private lastValues: (string | null)[] = Array(16).fill(null);

  start() {
    const params = new URLSearchParams(location.search);
    const fromUrl = params.has("demo") ? params.get("demo") !== "0" : null;
    this.autoDemo = fromUrl === null && settings.demo === "auto";
    if (fromUrl ?? settings.demo === "1") this.startDemo(false);
    else this.connect();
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
    if (this.demo) return this.demoData.command(action);
    try {
      const r = await fetch("/cmd", {
        method: "POST",
        headers: { "Content-Type": "application/x-www-form-urlencoded" },
        body: new URLSearchParams({ a: action, ...args }).toString(),
      });
      if (!r.ok) throw new Error("HTTP " + r.status);
    } catch (e) {
      this.setStatus("bad", "Command failed", `Couldn't send '${action}': ${(e as Error).message}`);
    }
  }

  // ---- Q-Link values. Edits go out one request at a time, so they reach the MPC in order:
  // while one is in flight, newer ones collect (the newest value per Q-Link, twist steps summed)
  // and go out together when it's done, at most every QSET_MS.
  private qsetPending = new Map<number, number>();
  private twistPending = new Map<number, number>();
  private qsetBusy = false;
  /** Set Q-Link i (0-15) to v (0-1 of its range). */
  setQlink(i: number, v: number) {
    v = Math.min(1, Math.max(0, v));
    if (this.demo) return this.demoData.setValue(i, v);
    this.twistPending.delete(i);
    this.qsetPending.set(i, v);
    void this.flushQlinks();
  }
  /** Turn Q-Link i by n steps, like its knob (negative: down). */
  twistQlink(i: number, n: number) {
    n = Math.round(n);
    if (!n) return;
    if (this.demo) return this.demoData.twist(i, Math.max(-127, Math.min(127, n)));
    this.twistPending.set(i, (this.twistPending.get(i) ?? 0) + n);
    void this.flushQlinks();
  }
  private async flushQlinks() {
    if (this.qsetBusy) return;
    this.qsetBusy = true;
    try {
      while (this.qsetPending.size || this.twistPending.size) {
        const started = Date.now();
        const sets = [...this.qsetPending];
        const twists = [...this.twistPending];
        this.qsetPending.clear();
        this.twistPending.clear();
        for (const [i, v] of sets) await this.send("qset", { q: String(i), v: v.toFixed(3) });
        for (const [i, n] of twists) {
          const steps = Math.max(-127, Math.min(127, n));
          if (steps) await this.send("qtwist", { q: String(i), n: String(steps) });
        }
        const wait = QSET_MS - (Date.now() - started);
        if (wait > 0) await new Promise((r) => setTimeout(r, wait));
      }
    } finally {
      this.qsetBusy = false;
    }
  }

  selectBank(bank: number) {
    this.bank = bank;
    if (this.canSelectBank) this.send("bank-" + (bank + 1));
  }
  stepBank(dir: "next" | "prev") {
    if (this.canSelectBank) return this.send(dir === "next" ? "bank-next" : "bank-prev");
    const n = LIVE_ONE.banks;
    this.bank = ((this.bank ?? 0) + (dir === "next" ? 1 : n - 1)) % n;
  }
  selectMode(m: number) {
    if (!this.canSelectMode || this.mode === m) return;
    // Shown until the MPC confirms it. Switches are spaced ~2 s apart on the MPC, so one
    // queued behind another can take a few seconds.
    this.pendingMode = m;
    setTimeout(() => {
      if (this.pendingMode === m) this.pendingMode = null;
    }, 6000);
    this.send("mode-" + m);
  }

  // ------------------------------------------------------------------ demo
  setDemo(on: boolean) {
    if (on === this.demo) return;
    this.autoDemo = false;
    settings.setDemo(on ? "1" : "0");
    if (on) this.startDemo(false);
    else {
      this.stopLive();
      this.stopDemo();
    }
  }
  private startDemo(auto: boolean) {
    this.demo = true;
    this.stopLive();
    this.demoData.start();
    this.setStatus(
      "warn",
      "Demo",
      auto
        ? "No MPC relay found, so this is demo data. Run the relay on the MPC and open this page from it."
        : "Demo mode — data is simulated.",
      true,
    );
  }
  private stopDemo() {
    this.demo = false;
    this.demoData.stop();
    this.failures = 0;
    this.everConnected = false;
    this.initialBankLoaded = false;
    this.touched = null;
    this.setStatus("", "Connecting…");
    this.connect();
  }

  // ------------------------------------------------------------ connection
  private setStatus(dot: Dot, text: string, message = "", connected = false) {
    this.dot = dot;
    this.status = text;
    this.message = message;
    this.connected = connected;
  }
  private apply(j: Payload) {
    this.failures = 0;
    this.everConnected = true;
    this.lastMsg = Date.now();
    this.panel = j.panel ?? null;
    if (this.pendingMode !== null && this.panel?.mode === this.pendingMode) this.pendingMode = null;
    if (j.state) this.render(j.state);
    if (!j.state)
      this.setStatus(
        "warn",
        "Relay up",
        "Relay is running but the MPC script hasn't written any state yet. Check the script loaded (mise run mpc:logs).",
      );
    else if ((j.age_ms ?? 0) > 3000)
      this.setStatus(
        "warn",
        "Stale " + Math.round(j.age_ms! / 1000) + "s",
        "No fresh data from the MPC script. Is a project open and the script loaded?",
      );
    else this.setStatus("ok", this.es ? "Live" : "Live (polling)", "", true);
  }
  private offline() {
    this.failures++;
    if (this.autoDemo && !this.everConnected && this.failures >= 2) {
      this.stopLive();
      this.startDemo(true);
      return true;
    }
    this.setStatus("bad", "Offline", "Can't reach the MPC relay. Check the connection and try again.");
    return false;
  }
  private connect() {
    if (this.demo) return;
    if (!window.EventSource) return void this.poll();
    const es = (this.es = new EventSource("/events"));
    es.onmessage = (e) => {
      try {
        this.apply(JSON.parse(e.data));
      } catch {}
    };
    es.onerror = () => {
      // EventSource retries on its own; give up on it only if it never worked.
      if (!this.everConnected) {
        es.close();
        this.es = null;
        if (!this.offline()) this.poll();
      } else this.setStatus("bad", "Reconnecting…", "The connection to the relay was interrupted. Reconnecting…");
    };
  }
  private async poll() {
    if (this.demo) return;
    try {
      const r = await fetch("/state", { cache: "no-store" });
      if (!r.ok) throw new Error("HTTP " + r.status);
      this.apply(await r.json());
    } catch {
      if (this.offline()) return;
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
