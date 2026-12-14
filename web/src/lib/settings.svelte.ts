// Browser-local settings, kept in localStorage under "mpc-sidekick.*".

export type Theme = "black" | "retro";
export type Tab = "qlinks" | "controls";
/** How the Q-Links are arranged: as the MPC's screen shows them, or as the Live III's knobs. */
export type Arrange = "screen" | "knobs";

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

class Settings {
  theme = $state<Theme>(get("theme", "black") === "retro" ? "retro" : "black");
  tab = $state<Tab>(get("tab", "qlinks") === "controls" ? "controls" : "qlinks");
  showOverhead = $state(get("overhead", "1") === "1");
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
  setShowOverhead(on: boolean) {
    this.showOverhead = on;
    save("overhead", on ? "1" : "0");
  }
  setTab(t: Tab) {
    this.tab = t;
    save("tab", t);
  }
}

export const settings = new Settings();
