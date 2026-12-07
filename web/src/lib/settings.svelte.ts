// Browser-local settings, kept in localStorage under "mpc-sidekick.*".

export type Theme = "black" | "retro";
export type Layout = "columns" | "rows";
export type DemoPref = "auto" | "1" | "0";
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
  layout = $state<Layout>(get("layout", "columns") === "rows" ? "rows" : "columns");
  demo = $state<DemoPref>(get("demo", "auto") as DemoPref);
  tab = $state<Tab>(get("tab", "qlinks") === "controls" ? "controls" : "qlinks");

  setTheme(t: Theme) {
    this.theme = t;
    save("theme", t);
    document.documentElement.dataset.theme = t;
  }
  setLayout(l: Layout) {
    this.layout = l;
    save("layout", l);
  }
  setTab(t: Tab) {
    this.tab = t;
    save("tab", t);
  }
  setDemo(d: DemoPref) {
    this.demo = d;
    save("demo", d);
  }
}

export const settings = new Settings();
