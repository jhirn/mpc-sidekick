import type { MpcState } from "./types";

// Simulated MPC data, for a page that isn't served by the relay (or demo mode).
const PAGES: Record<string, string[]> = {
  Mixer: [
    "Vol T1",
    "Vol T2",
    "Vol T3",
    "Vol T4",
    "Pan T1",
    "Pan T2",
    "Pan T3",
    "Pan T4",
    "Send 1 T1",
    "Send 1 T2",
    "Send 1 T3",
    "Send 1 T4",
    "Send 2 T1",
    "Send 2 T2",
    "Send 2 T3",
    "Send 2 T4",
  ],
  "Program Edit": [
    "Tune",
    "Fine",
    "Cutoff",
    "Resonance",
    "Env Amt",
    "Attack",
    "Decay",
    "Release",
    "Layer 1 Lvl",
    "Layer 2 Lvl",
    "Layer 3 Lvl",
    "Layer 4 Lvl",
    "Pan",
    "Velo Sens",
    "Send 1",
    "Send 2",
  ],
  "Insert FX": [
    "Comp Thresh",
    "Comp Ratio",
    "Comp Attack",
    "Comp Release",
    "Low Gain",
    "Mid Gain",
    "Mid Freq",
    "High Gain",
    "Rev Size",
    "Rev Mix",
    "Dly Time",
    "Dly Feedback",
    "Dly Mix",
    "Drive",
    "Width",
    "Output",
  ],
};
const PAGE_NAMES = Object.keys(PAGES);

const fmt = (name: string, x: number) =>
  /Vol|Gain|Thresh|Output|Lvl/.test(name)
    ? x < 0.01
      ? "-inf"
      : (40 * Math.log10(x) + 6).toFixed(1) + " dB"
    : /Pan|Width/.test(name)
      ? Math.abs(x - 0.5) < 0.02
        ? "C"
        : (x < 0.5 ? "L" : "R") + Math.round(Math.abs(x - 0.5) * 200)
      : /Freq/.test(name)
        ? Math.round(200 * Math.pow(50, x)) + " Hz"
        : /Time|Attack|Decay|Release/.test(name)
          ? Math.round(5 + x * 995) + " ms"
          : /Ratio/.test(name)
            ? (1 + x * 19).toFixed(1) + ":1"
            : /Tune/.test(name)
              ? Math.round((x - 0.5) * 48) + " st"
              : Math.round(x * 100) + "%";

export class Demo {
  private tracks = ["Drums", "Bass", "Keys", "Vox Chop"];
  private page = 0;
  private tick = 0;
  private vals: number[] = [];
  private timer: ReturnType<typeof setInterval> | undefined;
  private state: MpcState = { mode: "", track: { name: "Drums", index: 0, count: 4 }, qlinks: [] };

  constructor(private onState: (s: MpcState) => void) {}

  start() {
    this.tick = 0;
    this.page = 0;
    this.newPage();
    clearInterval(this.timer);
    this.timer = setInterval(() => {
      this.tick++;
      if (this.tick % 60 === 0) {
        this.page = (this.page + 1) % PAGE_NAMES.length;
        return this.newPage();
      }
      const i = Math.floor(Math.random() * 16);
      this.vals[i] = Math.max(0, Math.min(1, this.vals[i] + (Math.random() - 0.5) * 0.15));
      this.emit();
    }, 140);
  }
  stop() {
    clearInterval(this.timer);
  }
  command(action: string) {
    if (action !== "new") return;
    const t = this.state.track!;
    this.tracks.push("Track " + (t.count! + 1));
    t.count!++;
    t.index = t.count! - 1;
    t.name = this.tracks[t.index];
    this.newPage();
  }
  setValue(i: number, v: number) {
    this.vals[i] = v;
    this.emit();
  }
  twist(i: number, n: number) {
    this.setValue(i, Math.max(0, Math.min(1, this.vals[i] + n / 128)));
  }
  private newPage() {
    this.vals = Array.from({ length: 16 }, () => Math.random());
    this.emit();
  }
  private emit() {
    const name = PAGE_NAMES[this.page];
    this.state = {
      ...this.state,
      mode: name,
      qlinks: PAGES[name].map((n, i) => ({ n, v: fmt(n, this.vals[i]), p: this.vals[i] })),
    };
    this.onState(this.state);
  }
}
