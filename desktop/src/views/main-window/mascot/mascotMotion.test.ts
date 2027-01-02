import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import type { Mascot, MascotScene } from "../../../features/mascot/mascot.ts";
import { startRest } from "./mascotMotion.ts";

const scene = (
  frames: string[],
  o: Partial<MascotScene> = {},
): MascotScene => ({ frames, frameMs: 100, loop: true, speed: 90, ...o });

const mascot = (o: Partial<Mascot> = {}): Mascot => ({
  peek: null,
  carry: scene(["w1", "w2"]),
  sigh: scene(["sigh"], { loop: false }),
  rest: [],
  restAfterMs: 3000,
  bye: [],
  push: null,
  ...o,
});

describe("startRest（一息つく → 待つ → 休憩の具体 → 一息つくに戻る）", () => {
  beforeEach(() =>
    vi.useFakeTimers({
      toFake: ["setTimeout", "clearTimeout", "setInterval", "clearInterval"],
    }),
  );
  afterEach(() => vi.useRealTimers());

  it("待ち時間が経つまでは一息つく姿のまま", () => {
    const seen: string[] = [];
    const stop = startRest(
      mascot({ rest: [scene(["coffee"], { loop: false })] }),
      (f) => seen.push(f),
      () => 0,
    );
    vi.advanceTimersByTime(2999);
    expect([...new Set(seen)]).toStrictEqual(["sigh"]);
    stop();
  });

  it("くり返さない具体は、終わると一息つくに戻り、また待ってから選び直す", () => {
    const seen: string[] = [];
    const picks: number[] = [];
    const rests = [
      scene(["a1", "a2"], { loop: false }),
      scene(["b1"], { loop: false }),
    ];
    const randoms = [0, 0.9];
    const stop = startRest(
      mascot({ rest: rests }),
      (f) => seen.push(f),
      () => {
        const r = randoms[picks.length] ?? 0;
        picks.push(r);
        return r;
      },
    );
    vi.advanceTimersByTime(3000);
    expect(seen.at(-1)).toBe("a1");
    vi.advanceTimersByTime(200); // a1, a2 を再生し終える
    expect(seen.at(-1)).toBe("sigh");
    vi.advanceTimersByTime(2900);
    expect(picks.length).toBe(1); // まだ待っている
    vi.advanceTimersByTime(100);
    expect(picks.length).toBe(2);
    expect(seen.at(-1)).toBe("b1");
    stop();
  });

  it("くり返す具体は、止めるまでくり返す", () => {
    const seen: string[] = [];
    const stop = startRest(
      mascot({ rest: [scene(["c1", "c2"])] }),
      (f) => seen.push(f),
      () => 0,
    );
    vi.advanceTimersByTime(3000 + 10_000);
    expect(["c1", "c2"].includes(seen.at(-1) ?? "")).toBeTruthy();
    stop();
  });

  it("休憩の具体が無ければ、一息つく姿のまま", () => {
    const seen: string[] = [];
    const stop = startRest(
      mascot(),
      (f) => seen.push(f),
      () => 0,
    );
    vi.advanceTimersByTime(60_000);
    expect([...new Set(seen)]).toStrictEqual(["sigh"]);
    stop();
  });

  it("止めると、待っていても休憩に入らない", () => {
    const seen: string[] = [];
    const stop = startRest(
      mascot({ rest: [scene(["coffee"])] }),
      (f) => seen.push(f),
      () => 0,
    );
    stop();
    vi.advanceTimersByTime(10_000);
    expect([...new Set(seen)]).toStrictEqual(["sigh"]);
  });

  it("待ち時間は restAfterMs", () => {
    const seen: string[] = [];
    const stop = startRest(
      mascot({ rest: [scene(["coffee"])], restAfterMs: 500 }),
      (f) => seen.push(f),
      () => 0,
    );
    vi.advanceTimersByTime(500);
    expect(seen.at(-1)).toBe("coffee");
    stop();
  });
});
