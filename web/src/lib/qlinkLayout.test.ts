import { describe, expect, test } from "vite-plus/test";
import { bankLayout } from "./modes";
import { bankOf, bankQLinks, gridCell, knobCell, neighbor, SCREEN_GRID, usedBanks } from "./qlinkLayout";

const oneBased = (a: number[]) => a.map((i) => i + 1);

test("screen grid: 1-4 on the bottom row, 13-16 on top", () => {
  expect(oneBased(SCREEN_GRID[0])).toEqual([13, 14, 15, 16]);
  expect(oneBased(SCREEN_GRID[3])).toEqual([1, 2, 3, 4]);
  for (let i = 0; i < 16; i++) expect(SCREEN_GRID[gridCell(i).row][gridCell(i).col]).toBe(i);
});

test("row banks: A = 1-4, B = 5-8", () => {
  expect(oneBased(bankQLinks("row", 0))).toEqual([1, 2, 3, 4]);
  expect(oneBased(bankQLinks("row", 1))).toEqual([5, 6, 7, 8]);
  expect([0, 3, 4, 15].map((i) => bankOf("row", i))).toEqual([0, 0, 1, 3]);
});

test("column banks: A = 13, 9, 5, 1; B = 14, 10, 6, 2", () => {
  expect(oneBased(bankQLinks("column", 0))).toEqual([13, 9, 5, 1]);
  expect(oneBased(bankQLinks("column", 1))).toEqual([14, 10, 6, 2]);
  expect([0, 12, 1, 15].map((i) => bankOf("column", i))).toEqual([0, 0, 1, 3]);
});

test("row-down banks (Fabric XL): A = the top row, 13-16; B = 9-12", () => {
  expect(oneBased(bankQLinks("row-down", 0))).toEqual([13, 14, 15, 16]);
  expect(oneBased(bankQLinks("row-down", 1))).toEqual([9, 10, 11, 12]);
  expect([12, 15, 8, 0].map((i) => bankOf("row-down", i))).toEqual([0, 0, 1, 3]);
});

test("column-up banks: column's, knobs upside down: A = 1, 5, 9, 13", () => {
  expect(oneBased(bankQLinks("column-up", 0))).toEqual([1, 5, 9, 13]);
  expect([0, 12, 1, 15].map((i) => bankOf("column-up", i))).toEqual([0, 0, 1, 3]);
});

test("every layout: MPC's own knob-to-Q-Link formula (3.11, 0x1bdf3ac; its knob 0 is the bottom one)", () => {
  const mpc = {
    row: (k: number, b: number) => b * 4 + 3 - k,
    "row-down": (k: number, b: number) => (3 - b) * 4 + 3 - k,
    column: (k: number, b: number) => b + k * 4,
    "column-up": (k: number, b: number) => b + (3 - k) * 4,
  };
  for (const layout of ["row", "row-down", "column", "column-up"] as const)
    for (let b = 0; b < 4; b++) {
      expect(bankQLinks(layout, b)).toEqual([3, 2, 1, 0].map((k) => mpc[layout](k, b)));
      for (const i of bankQLinks(layout, b)) expect(bankOf(layout, i)).toBe(b);
    }
});

test("each mode's layout", () => {
  const cols = [4, 5, 12, 13]; // Project 1, Track, Project 2, Track FX
  for (let m = 1; m <= 14; m++) expect(bankLayout(m, "Track Edit")).toBe(cols.includes(m) ? "column" : "row");
  expect(bankLayout(7, "Main Mode")).toBe("row"); // MIDI
  expect(bankLayout(15, "Main Mode")).toBe("row"); // Screen, on Main
  expect(bankLayout(15, "Track Edit")).toBe("column");
  expect(bankLayout(null, "Track Edit")).toBe("row");
});

test("knob layout: each bank a column in knob order; row banks transposed", () => {
  // Row mode: bank A (Q-Links 1-4, the bottom row) becomes column A, 1 on top.
  expect([0, 1, 2, 3].map((i) => knobCell("row", i))).toEqual([0, 1, 2, 3].map((r) => ({ row: r, col: 0 })));
  expect(knobCell("row", 4)).toEqual({ row: 0, col: 1 }); // Q-Link 5 tops column B
  expect(knobCell("row", 15)).toEqual({ row: 3, col: 3 });
  // Column mode already matches the screen.
  for (let i = 0; i < 16; i++) expect(knobCell("column", i)).toEqual(gridCell(i));
});

describe("usedBanks", () => {
  const names = (named: number[]) => Array.from({ length: 16 }, (_, i) => (named.includes(i) ? `Q${i + 1}` : ""));
  test("a small project in Volume mode: one track, one bank", () => {
    expect([...usedBanks(names([0]), "row")]).toEqual([0]);
  });
  test("Screen mode: every bank", () => {
    expect([...usedBanks(names([...Array(16).keys()]), "row")]).toEqual([0, 1, 2, 3]);
  });
  test("by column: a bank is a column", () => {
    expect([...usedBanks(names([0, 4, 8]), "column")]).toEqual([0]);
    expect([...usedBanks(names([1, 3]), "column")]).toEqual([1, 3]);
  });
  test("nothing assigned: no banks", () => {
    expect(usedBanks(names([]), "row").size).toBe(0);
  });
});

describe("neighbor", () => {
  test("moves around the MPC's screen grid (Q-Link 1 bottom left) and stops at the edges", () => {
    expect(neighbor(gridCell, 0, "up")).toBe(4);
    expect(neighbor(gridCell, 0, "right")).toBe(1);
    expect(neighbor(gridCell, 0, "down")).toBe(0);
    expect(neighbor(gridCell, 0, "left")).toBe(0);
    expect(neighbor(gridCell, 15, "up")).toBe(15);
    expect(neighbor(gridCell, 15, "left")).toBe(14);
  });
  test("follows the knob layout too", () => {
    const cell = (i: number) => knobCell("row", i);
    const below = neighbor(cell, 0, "down");
    expect(knobCell("row", below)).toEqual({ ...knobCell("row", 0), row: knobCell("row", 0).row + 1 });
  });
});
