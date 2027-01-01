import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { samePlace } from "./placement.ts";

describe("内蔵ブラウザのページを置く場所の比べ方", () => {
  it("同じ場所か（viewport の大きさが変わっても、違う場所）", () => {
    const place = { x: 300, y: 0, w: 900, h: 800, vw: 1200, vh: 800, r: 17 };
    assert.ok(samePlace(null, null));
    assert.ok(!samePlace(place, null));
    assert.ok(!samePlace(null, place));
    assert.ok(samePlace(place, { ...place }));
    assert.ok(!samePlace(place, { ...place, h: 1 }));
    assert.ok(!samePlace(place, { ...place, vh: 828 }));
    assert.ok(!samePlace(place, { ...place, r: 0 }));
  });
});
