import { expect, test } from "vite-plus/test";
import { bankOf, qlinkAt, qlinkLayout } from "./layout";

test("banks: bank A is Q-Links 1-4, top to bottom", () => {
  expect([0, 1, 2, 3].map((k) => qlinkAt("banks", 0, k))).toEqual([0, 1, 2, 3]);
  expect([0, 3, 4, 15].map((i) => bankOf("banks", i))).toEqual([0, 0, 1, 3]);
});

test("grid: bank A is Q-Links 13, 9, 5, 1; bank B 14, 10, 6, 2", () => {
  expect([0, 1, 2, 3].map((k) => qlinkAt("grid", 0, k) + 1)).toEqual([13, 9, 5, 1]);
  expect([0, 1, 2, 3].map((k) => qlinkAt("grid", 1, k) + 1)).toEqual([14, 10, 6, 2]);
  expect([0, 12, 1, 15].map((i) => bankOf("grid", i))).toEqual([0, 0, 1, 3]);
});

test("layout follows the Q-Link mode, and the screen in Screen mode", () => {
  expect([4, 5, 12, 13].map((m) => qlinkLayout(m, "Main"))).toEqual(["grid", "grid", "grid", "grid"]);
  expect([1, 6, 8, 14].map((m) => qlinkLayout(m, "Track Edit"))).toEqual(["banks", "banks", "banks", "banks"]);
  expect(qlinkLayout(15, "Track Edit")).toBe("grid");
  expect(qlinkLayout(15, "Main")).toBe("banks");
  expect(qlinkLayout(null, "Track Edit")).toBe("banks");
});
