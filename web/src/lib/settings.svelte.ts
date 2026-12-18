// Browser-local settings, kept in localStorage under "mpc-sidekick.*".

export type Theme = "black" | "retro";
export type Tab = "qlinks" | "controls";
/** How the Q-Links are arranged: as the MPC's screen shows them, or as the Live III's knobs. */
export type Arrange = "screen" | "knobs";
/** When the Q-Link editors (Momentary, Config) show: always in the modes MPC learns in, or only while LEARN is on. */
export type MomentaryShow = "always" | "learn";

const get = (k: string, d: string) => {
  try {
    return localStorage.getItem("mpc-sidekick." + k) ?? d;
  } catch {
    return d;
  }
};
const save = (k: string, v: string) => {
  try {
    localStorage.setItem("mpc-sidekick." + k, v);
  } catch {}
};

// The page is in the URL, so the browser's Back and Forward move between pages: "#controls" for Controls,
// nothing for the Q-Links. A hash works wherever the page is served (/, or /sidekick/ behind MPC Gateway).
const tabFromUrl = (): Tab => (location.hash === "#controls" ? "controls" : "qlinks");

class Settings {
  theme = $state<Theme>(get("theme", "black") === "retro" ? "retro" : "black");
  tab = $state<Tab>(tabFromUrl());
  showOverhead = $state(get("overhead", "1") === "1");
  momentary = $state<MomentaryShow>(get("momentary", "always") === "learn" ? "learn" : "always");
  arrange = $state<Arrange>(get("arrange", "screen") === "knobs" ? "knobs" : "screen");

  setTheme(t: Theme) {
    this.theme = t;
    save("theme", t);
    document.documentElement.dataset.theme = t;
  }
  setArrange(a: Arrange) {
    this.arrange = a;
    save("arrange", a);
  }
  setMomentary(m: MomentaryShow) {
    this.momentary = m;
    save("momentary", m);
  }
  setShowOverhead(on: boolean) {
    this.showOverhead = on;
    save("overhead", on ? "1" : "0");
  }
  /** A new history entry, so Back returns to the page before. */
  setTab(t: Tab) {
    if (t === this.tab) return;
    history.pushState(null, "", t === "qlinks" ? location.pathname + location.search : "#" + t);
    this.tab = t;
  }

  constructor() {
    const follow = () => (this.tab = tabFromUrl());
    addEventListener("popstate", follow);
    addEventListener("hashchange", follow);
  }
}

export const settings = new Settings();
