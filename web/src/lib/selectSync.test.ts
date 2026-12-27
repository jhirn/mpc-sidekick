import { expect, test } from "vite-plus/test";
import { shouldSelect } from "./selectSync";

const base = { q: 12, sent: 12, sinceSent: 60_000, reported: null, learnMode: true };

test("a new pick is sent at once, in any mode", () => {
  for (const learnMode of [true, false]) {
    expect(shouldSelect({ ...base, sent: 3, sinceSent: 0, learnMode })).toBe(true);
    expect(shouldSelect({ ...base, q: 0, sinceSent: 0, learnMode })).toBe(true); // none picked any more
    expect(shouldSelect({ ...base, sent: -1, sinceSent: 0, learnMode })).toBe(true); // the first one
  }
});

test("asked again when it isn't reported (MPC restarted), but not before 2 s", () => {
  expect(shouldSelect(base)).toBe(true);
  expect(shouldSelect({ ...base, sinceSent: 1999 })).toBe(false);
  expect(shouldSelect({ ...base, reported: 4 })).toBe(true); // another page picked another
});

test("not asked again once reported, with none picked, or in a mode with nothing to report", () => {
  expect(shouldSelect({ ...base, reported: 12 })).toBe(false);
  expect(shouldSelect({ ...base, q: 0, sent: 0 })).toBe(false);
  expect(shouldSelect({ ...base, learnMode: false })).toBe(false); // Screen, Volume, …
});
