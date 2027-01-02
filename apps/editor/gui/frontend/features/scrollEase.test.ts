import { describe, expect, it } from "vitest";

import { CHAIN_MS, EASE_MS, ScrollEase } from "./scrollEase.ts";

const o = { height: 700, rowPx: 14, still: false };
const p = (top: number) => ({ top, left: 0 });

describe("ScrollEase", () => {
  it("3 行までは、すぐ動かす", () => {
    const e = new ScrollEase();
    expect(e.start(0, p(100), p(142), o)).toStrictEqual(p(142));
    expect(e.active).toBe(false);
  });

  it("それより遠ければ、短く動かして着く", () => {
    const e = new ScrollEase();
    expect(e.start(0, p(0), p(700), o)).toStrictEqual(p(0));
    const mid = e.at(EASE_MS / 2)!.top;
    expect(mid > 350 && mid < 700).toBeTruthy();
    expect(e.at(EASE_MS)).toStrictEqual(p(700));
    expect(e.active).toBe(false);
    expect(e.at(EASE_MS + 1)).toBeUndefined();
  });

  it("動いている間に逆向きの頼みが来たら、今の所から向かい直す", () => {
    const e = new ScrollEase();
    e.start(0, p(100), p(800), o);
    const now = e.at(50)!;
    expect(e.start(50, now, p(100), o)).toStrictEqual(now);
    expect(e.goal).toStrictEqual(p(100));
    expect(e.at(50 + EASE_MS)).toStrictEqual(p(100));
  });

  /** 頼み asks（時刻と行）が来る間、60Hz で描いたときの、1 コマごとに動いた px。 */
  const frames = (
    asks: readonly (readonly [number, number])[],
    end: number,
  ) => {
    const e = new ScrollEase();
    const left = [...asks];
    const moved: number[] = [];
    let at = p(0);
    for (let t = 0; t <= end; t += 1000 / 60) {
      const was = at.top;
      while (left.length > 0 && left[0]![0] <= t) {
        const [time, row] = left.shift()!;
        at = e.start(time, at, p(row * 14), o);
      }
      at = e.at(t) ?? at;
      moved.push(at.top - was);
    }
    return { moved, at: at.top, active: e.active };
  };

  it("1 行ずつの頼みが続く間は、届く間隔がばらついても、速さをそろえて動かす", () => {
    // 17ms ごとの頼みが、50ms ごとにまとまって届く
    const asks = Array.from(
      { length: 90 },
      (_, i) => [Math.ceil((i * 17) / 50) * 50, i + 1] as const,
    );
    const { moved, at, active } = frames(asks, 2000);
    const steady = moved.slice(20, 80);
    const mean = steady.reduce((a, b) => a + b) / steady.length;
    expect(
      Math.abs(mean - (14 * 1000) / 60 / 17) < 0.5,
      `${mean}`,
    ).toBeTruthy();
    for (const d of steady)
      expect(Math.abs(d - mean) < mean / 3, `${d}`).toBeTruthy();
    // 行き過ぎも戻りもせず、最後の行にちょうど着く
    expect(moved.every((d) => d >= 0)).toBeTruthy();
    expect(at).toBe(90 * 14);
    expect(active).toBe(false);
  });

  it("半画面ずつの頼みが続いても、止まりかけない", () => {
    const asks = Array.from(
      { length: 30 },
      (_, i) => [i * 33, i * 25] as const,
    );
    const steady = frames(asks, 950).moved.slice(20, 50);
    expect(
      Math.min(...steady) > Math.max(...steady) * 0.6,
      `${steady}`,
    ).toBeTruthy();
  });

  it("続く頼みの出だしで、止まらない", () => {
    const asks = Array.from({ length: 12 }, (_, i) => [i * 33, i + 1] as const);
    // 2 行目が届いてからは、毎コマ動く
    const moving = frames(asks, 400).moved.slice(3, 20);
    expect(Math.min(...moving) > 2, `${moving}`).toBeTruthy();
  });

  /** Ctrl+D を押したままにした後、gap ms 空けて、k で上へ 1 行ずつ動かす。 */
  const turn = (gap: number) => {
    const down = Array.from({ length: 25 }, (_, i) => [i * 16, i + 1] as const);
    const from = 24 * 16 + gap;
    const up = Array.from(
      { length: 9 },
      (_, i) => [from + i * 33, 24 - i] as const,
    );
    return frames([...down, ...up], 1200);
  };

  it("動いている途中に近くへ頼まれたら、飛ばずに、今の速さから向かい直す", () => {
    for (const gap of [20, 60, 100, 180]) {
      const { moved, at, active } = turn(gap);
      // Ctrl+D の間は、1 コマに 1 行ほど（14px）動く
      for (const d of moved)
        expect(Math.abs(d) < 18, `${gap}: ${moved}`).toBeTruthy();
      const jolts = moved.slice(1).map((d, i) => Math.abs(d - moved[i]!));
      expect(
        Math.max(...jolts.slice(20)) < 14,
        `${gap}: ${moved}`,
      ).toBeTruthy();
      expect(at).toBe(16 * 14);
      expect(active).toBe(false);
    }
  });

  it("間の空いた頼みは、続きとみなさない", () => {
    const e = new ScrollEase();
    e.start(0, p(0), p(14), o);
    expect(e.start(CHAIN_MS + 1, p(14), p(28), o)).toStrictEqual(p(28));
    expect(e.active).toBe(false);
  });

  it("とても遠い所へは、手前まで飛んでから動かす", () => {
    const e = new ScrollEase();
    expect(e.start(0, p(0), p(100_000), o)).toStrictEqual(p(100_000 - 1050));
    expect(e.start(0, p(100_000), p(0), o)).toStrictEqual(p(1050));
  });

  it("動きを減らす設定では、いつもすぐ動かす", () => {
    const e = new ScrollEase();
    expect(e.start(0, p(0), p(7000), { ...o, still: true })).toStrictEqual(
      p(7000),
    );
  });
});
