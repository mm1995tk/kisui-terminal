import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { multiplyZooms } from "./cssZoom.ts";

describe("multiplyZooms", () => {
  it("zoom が無ければ 1", () => {
    assert.equal(multiplyZooms([]), 1);
    assert.equal(multiplyZooms(["1", "1"]), 1);
  });

  it("祖先の zoom を掛け合わせる（サイドバーの 0.84）", () => {
    assert.equal(multiplyZooms(["1", "0.84", "1"]), 0.84);
    assert.equal(multiplyZooms(["0.5", "0.84"]), 0.42);
  });

  it("読めない値・正でない値は 1 とみなす", () => {
    assert.equal(multiplyZooms(["normal", undefined, "", "0", "-2"]), 1);
  });
});
