import { describe, expect, it } from "vitest";
import {
  addSample,
  bufferedAhead,
  canRelease,
  correction,
  expected,
  offset,
  sample,
  type Sample,
  type State,
} from "../../src/sync/math";
describe("clock discipline", () => {
  it("removes server processing and selects the least delayed recent sample", () => {
    expect(sample(100, 130, 135, 125)).toEqual({ rtt: 20, offset: 20 });
    let window: Sample[] = [{ rtt: 1, offset: 90 }];
    for (let i = 0; i < 8; i++)
      window = addSample(window, { rtt: 50 - i, offset: i });
    expect(window).toHaveLength(8);
    expect(offset(window)).toBe(7);
  });
  it("projects only after the scheduled start", () => {
    const state: State = {
      version: 4,
      status: "playing",
      mediaTime: 30,
      serverTime: 20500,
    };
    expect(expected(state, 20000)).toBe(30);
    expect(expected(state, 21000)).toBe(30.5);
    expect(expected({ ...state, status: "waiting" }, 21000)).toBe(30);
  });
});
describe("drift controller", () => {
  it("enters and leaves the soft correction band with hysteresis", () => {
    expect(correction(0.299, false, true)).toBe(1);
    expect(correction(0.3, false, true)).toBe(1.04);
    expect(correction(-0.15, true, true)).toBe(0.96);
    expect(correction(0.099, true, true)).toBe(1);
    expect(correction(-1.5, false, true)).toBe(0.96);
    expect(correction(1.501, false, true)).toBe("seek");
    expect(correction(2, true, false)).toBe(1);
  });
  it("requires contiguous buffered media and permits a short final segment", () => {
    const buffered = {
      length: 2,
      start: (i: number) => [0, 12][i],
      end: (i: number) => [5, 15][i],
    };
    expect(bufferedAhead(buffered, 3)).toBe(2);
    expect(bufferedAhead(buffered, 7)).toBe(0);
    expect(canRelease(2, 10, 1, 20)).toBe(false);
    expect(canRelease(3, 4, 1, 20)).toBe(false);
    expect(canRelease(3, 5, 1, 20)).toBe(true);
    expect(canRelease(3, 0.8, 19.2, 20)).toBe(true);
  });
});

it("accepts a bounded initial frame-reordering gap", () => {
  expect(
    bufferedAhead({ length: 1, start: () => 0.08, end: () => 12 }, 0),
  ).toBe(12);
  expect(bufferedAhead({ length: 1, start: () => 0.5, end: () => 12 }, 0)).toBe(
    0,
  );
});
