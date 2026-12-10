// Browser-local settings, kept in localStorage under "mpc-sidekick.*".

import { setKeepAwake } from "./keepAwake";

export type Theme = "black" | "retro";
export type Tab = "qlinks" | "controls";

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
  keepAwake = $state(get("awake", "0") === "1");

  setTheme(t: Theme) {
    this.theme = t;
    save("theme", t);
    document.documentElement.dataset.theme = t;
  }
  setKeepAwake(on: boolean) {
    this.keepAwake = on;
    save("awake", on ? "1" : "0");
    setKeepAwake(on);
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
setKeepAwake(settings.keepAwake);
