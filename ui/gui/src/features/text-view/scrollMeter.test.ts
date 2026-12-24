import assert from "node:assert/strict";
import { it } from "node:test";

import { ScrollMeter } from "./scrollMeter.ts";

it("止まったときに、更新の回数・いちばん長い間隔・空白を 1 回だけ返す", () => {
  const m = new ScrollMeter();
  m.move(0);
  for (let t = 10; t <= 1000; t += 10) {
    if (t === 500) continue; // 1 回抜けた
    m.move(t);
    assert.equal(m.frame(t, t === 700), undefined);
  }
  assert.deepEqual(m.frame(1200, false), { fps: 99, worstMs: 20, blank: 1 });
  assert.equal(m.active, false);
  assert.equal(m.frame(1210, false), undefined);
});

it("短すぎる動きは出さない", () => {
  const m = new ScrollMeter();
  m.move(0);
  m.frame(16, false);
  assert.equal(m.frame(300, false), undefined);
  assert.equal(m.active, false);
});
