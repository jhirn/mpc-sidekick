import { describe, expect, test } from "vite-plus/test";
import { viewQLink } from "./qlink";

describe("viewQLink", () => {
  test("empty target", () => {
    const v = viewQLink();
    expect(v.empty).toBe(true);
    expect(v.name).toBe("—");
    expect(v.value).toBe("—");
    expect(v.meter).toBe("none");
  });

  test("levels follow the MPC's curve: -INF to +6 dB, 0 dB at 70.8%", () => {
    const v = viewQLink("TRACK LEVEL", "0.00dB", 0.9);
    expect(v.meter).toBe("level");
    expect(v.width).toBeCloseTo(0.708, 3);
    expect([v.min, v.max]).toEqual(["-∞", "+6dB"]);
    expect(viewQLink("METRONOME LEVEL", "-6.04dB").width).toBeCloseTo(0.5, 2);
    expect(viewQLink("METRONOME LEVEL", "+6.00dB").width).toBeCloseTo(1);
  });

  test("a level at -INF is an empty meter without labels", () => {
    const v = viewQLink("TRACK LEVEL", "-INF dB", 0);
    expect(v.meter).toBe("level");
    expect(v.width).toBe(0);
    expect([v.min, v.max]).toEqual(["", ""]);
  });

  test("Volume mode: a track-named dB value on the level curve is a level", () => {
    expect(viewQLink("Drum 001", "-1.75dB", 0.64).meter).toBe("level");
    expect(viewQLink("Drum 001", "-INF dB", 0).meter).toBe("level");
    expect(viewQLink("EQ Gain", "-1.75dB", 0.2).meter).not.toBe("level");
  });

  test("a few named values get a box each, the current one lit", () => {
    const m = viewQLink("METRONOME ENABLE", "Record", 1);
    expect([m.steps, m.step]).toEqual([4, 2]);
    expect(m.meter).toBe("none");
    const t = viewQLink("TIME CORRECT", "ON", 1);
    expect([t.steps, t.step, t.boolean]).toEqual([2, 1, true]);
    expect(viewQLink("SWING", "50%", 0).steps).toBe(0);
  });

  test("sends: -INF to 0 dB on their own curve, empty without labels at -INF", () => {
    const v = viewQLink("Drum 001 (Send 1)", "-6.02dB", 0.5);
    expect([v.meter, v.min, v.max]).toEqual(["send", "-∞", "0dB"]);
    expect(v.width).toBeCloseTo(0.5, 2);
    expect(viewQLink("Drum 001 (Send 2)", "-12.04dB", 0.25).width).toBeCloseTo(0.25, 2);
    expect(viewQLink("Send 2", "-6.02dB", 0.5).meter).toBe("send"); // Track mode's names
    expect(viewQLink("Send 12", "-6.02dB", 0.5).meter).not.toBe("send");
    const off = viewQLink("Audio 001 (Send 4)", "-INF dB", 0);
    expect([off.meter, off.width, off.min, off.max]).toEqual(["send", 0, "", ""]);
  });

  test("pan fills from the center, L to R, and keeps its meter at C", () => {
    const l = viewQLink("Drum 001 (Pan)", "50L", 0);
    expect([l.meter, l.left, l.width, l.min, l.max]).toEqual(["pan", 0, 0.5, "L", "R"]);
    const r = viewQLink("Drum 001 (Pan)", "25R", 0.75);
    expect([r.left, r.width]).toEqual([0.5, 0.25]);
    const c = viewQLink("PAN", "C", 0.5);
    expect([c.meter, c.width]).toEqual(["pan", 0]);
    expect(viewQLink("Key", "C").meter).toBe("none");
  });

  test("step sequencer: OFF is no switch, silent steps have no bar, velocity is colored", () => {
    const off = viewQLink("STEP 2\nVELOCITY", "OFF", 0);
    expect([off.boolean, off.meter]).toEqual([false, "none"]);
    expect(viewQLink("STEP 1\nVELOCITY", "0%", 0).meter).toBe("none");
    const v = viewQLink("STEP 13\nVELOCITY", "100%", 1);
    expect(v.meter).toBe("bar");
    expect(v.fill).toBe("hsl(0 95% 52%)");
    expect(viewQLink("STEP 3\nVELOCITY", "12%", 0.12).fill).toBe("hsl(44 95% 52%)");
  });

  test("REC ARM is one box, red when armed; TIME CORRECT lights OFF red, ON green", () => {
    const armed = viewQLink("REC ARM", "ON", 1);
    expect([armed.steps, armed.step, armed.tone]).toEqual([1, 0, "bad"]);
    const off = viewQLink("REC ARM", "OFF", 0);
    expect([off.steps, off.step]).toEqual([1, -1]);
    expect(viewQLink("TIME CORRECT", "OFF", 0).tone).toBe("accent");
    expect(viewQLink("TIME CORRECT", "ON", 1).tone).toBe("ok");
    expect(viewQLink("Mute", "ON", 1).steps).toBe(0); // other switches keep their light
  });

  test("known range wins over the lagging position", () => {
    const v = viewQLink("SWING", "62%", 0.1);
    expect(v.meter).toBe("bar");
    expect(v.width).toBeCloseTo(12 / 25);
  });

  test("plain numeric values use the position", () => {
    expect(viewQLink("Cutoff", "40%", 0.4).width).toBeCloseTo(0.4);
    expect(viewQLink("Cutoff", "40%", null).meter).toBe("none");
  });

  test("on/off values get a light, not a meter", () => {
    const v = viewQLink("REC ARM", "ON", 1);
    expect(v.boolean).toBe(true);
    expect(v.on).toBe(true);
    expect(v.meter).toBe("none");
    expect(viewQLink("Mute", "Off").on).toBe(false);
  });

  test("discrete targets never show a bar", () => {
    expect(viewQLink("TIME DIVISION", "1/16", 0.5).meter).toBe("none");
    expect(viewQLink("SEQUENCE LENGTH", "2 BARS", 0.5).meter).toBe("none");
  });

  test("transpose is centred on zero and Off reads 0", () => {
    const up = viewQLink("TRACK TRANSPOSE", "+12", 0.75);
    expect(up.meter).toBe("transpose");
    expect(up.left).toBeCloseTo(0.5);
    expect(up.width).toBeCloseTo(0.25); // half way from the middle to the end
    const down = viewQLink("TRACK TRANSPOSE", "-12", 0.25);
    expect(down.left).toBeCloseTo(0.25);
    expect(viewQLink("TRACK TRANSPOSE", "Off").value).toBe("0");
  });

  test("tile kinds", () => {
    expect(viewQLink("TRACK LEVEL", "0.00dB").kind).toBe("level");
    expect(viewQLink("REC ARM", "ON").kind).toBe("toggle");
    expect(viewQLink("SWING", "60%").kind).toBe("bar");
    expect(viewQLink("TRACK TRANSPOSE", "+3", 0.6).kind).toBe("transpose");
    expect(viewQLink("TIME DIVISION", "1/16").kind).toBe("value");
  });

  test("short names", () => {
    expect(viewQLink("TIME CORRECT STRENGTH", "100").short).toBe("TC STRENGTH");
    expect(viewQLink("Vol T1", "-6 dB").short).toBe("Vol T1");
  });
});
