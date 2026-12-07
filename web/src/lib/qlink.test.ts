import { describe, expect, test } from "vite-plus/test";
import { bankForQlink, viewQLink } from "./qlink";

describe("viewQLink", () => {
  test("empty target", () => {
    const v = viewQLink();
    expect(v.empty).toBe(true);
    expect(v.name).toBe("—");
    expect(v.value).toBe("—");
    expect(v.meter).toBe("none");
  });

  test("track level is a dB meter on a -60..+6 scale", () => {
    const v = viewQLink("TRACK LEVEL", "0.00dB", 0.9);
    expect(v.meter).toBe("level");
    expect(v.width).toBeCloseTo(60 / 66);
    expect([v.min, v.max]).toEqual(["-60dB", "+6dB"]);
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
    expect(up.width).toBeCloseTo(0.5);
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

test("banks group sequential Q-Links", () => {
  expect([0, 3, 4, 15].map(bankForQlink)).toEqual([0, 0, 1, 3]);
});
