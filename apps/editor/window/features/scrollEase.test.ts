import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { EASE_MS, ScrollEase } from "./scrollEase.ts";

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

  it("動いている間に次の頼みが来たら、今の所から向かい直す", () => {
    const e = new ScrollEase();
    e.start(0, p(0), p(700), o);
    const now = e.at(50)!;
    assert.deepEqual(e.start(50, now, p(1400), o), now);
    assert.deepEqual(e.goal, p(1400));
    assert.deepEqual(e.at(50 + EASE_MS), p(1400));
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
