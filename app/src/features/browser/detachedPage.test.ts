import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { pagePlacement, samePlacement } from "./detachedPage.ts";

describe("Detached Window に置いたページの場所", () => {
  it("画面の四角いっぱいに置き、測ったときの viewport の大きさを添える", () => {
    assert.deepEqual(
      pagePlacement({ x: 0, y: 0, w: 1000, h: 700 }, { w: 1000, h: 700 }),
      { x: 0, y: 0, w: 1000, h: 700, vw: 1000, vh: 700 },
    );
  });

  it("端数は丸める（殻に渡すのは論理ピクセルの整数）", () => {
    assert.deepEqual(
      pagePlacement(
        { x: 0.4, y: 31.6, w: 999.5, h: 668.4 },
        { w: 999.5, h: 700 },
      ),
      { x: 0, y: 32, w: 1000, h: 668, vw: 1000, vh: 700 },
    );
  });

  it("同じ場所かを見分ける（viewport の大きさだけが変わっても、違う場所）", () => {
    const a = pagePlacement({ x: 0, y: 0, w: 10, h: 10 }, { w: 10, h: 10 });
    assert.equal(samePlacement(null, a), false);
    assert.equal(samePlacement(a, { ...a }), true);
    assert.equal(samePlacement(a, { ...a, w: 11 }), false);
    assert.equal(samePlacement(a, { ...a, vh: 11 }), false);
  });
});
