import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { CHAIN_MS, EASE_MS, ScrollEase } from "./scrollEase.ts";

const o = { height: 700, rowPx: 14, still: false };
const p = (top: number) => ({ top, left: 0 });

describe("ScrollEase", () => {
  it("3 行までは、すぐ動かす", () => {
    const e = new ScrollEase();
    assert.deepEqual(e.start(0, p(100), p(142), o), p(142));
    assert.equal(e.active, false);
  });

  it("それより遠ければ、短く動かして着く", () => {
    const e = new ScrollEase();
    assert.deepEqual(e.start(0, p(0), p(700), o), p(0));
    const mid = e.at(EASE_MS / 2)!.top;
    assert.ok(mid > 350 && mid < 700);
    assert.deepEqual(e.at(EASE_MS), p(700));
    assert.equal(e.active, false);
    assert.equal(e.at(EASE_MS + 1), undefined);
  });

  it("動いている間に逆向きの頼みが来たら、今の所から向かい直す", () => {
    const e = new ScrollEase();
    e.start(0, p(100), p(800), o);
    const now = e.at(50)!;
    assert.deepEqual(e.start(50, now, p(100), o), now);
    assert.deepEqual(e.goal, p(100));
    assert.deepEqual(e.at(50 + EASE_MS), p(100));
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
    assert.ok(Math.abs(mean - (14 * 1000) / 60 / 17) < 0.5, `${mean}`);
    for (const d of steady) assert.ok(Math.abs(d - mean) < mean / 3, `${d}`);
    // 行き過ぎも戻りもせず、最後の行にちょうど着く
    assert.ok(moved.every((d) => d >= 0));
    assert.equal(at, 90 * 14);
    assert.equal(active, false);
  });

  it("半画面ずつの頼みが続いても、止まりかけない", () => {
    const asks = Array.from(
      { length: 30 },
      (_, i) => [i * 33, i * 25] as const,
    );
    const steady = frames(asks, 950).moved.slice(20, 50);
    assert.ok(Math.min(...steady) > Math.max(...steady) * 0.6, `${steady}`);
  });

  it("間の空いた頼みは、続きとみなさない", () => {
    const e = new ScrollEase();
    e.start(0, p(0), p(14), o);
    assert.deepEqual(e.start(CHAIN_MS + 1, p(14), p(28), o), p(28));
    assert.equal(e.active, false);
  });

  it("とても遠い所へは、手前まで飛んでから動かす", () => {
    const e = new ScrollEase();
    assert.deepEqual(e.start(0, p(0), p(100_000), o), p(100_000 - 1050));
    assert.deepEqual(e.start(0, p(100_000), p(0), o), p(1050));
  });

  it("動きを減らす設定では、いつもすぐ動かす", () => {
    const e = new ScrollEase();
    assert.deepEqual(e.start(0, p(0), p(7000), { ...o, still: true }), p(7000));
  });
});
