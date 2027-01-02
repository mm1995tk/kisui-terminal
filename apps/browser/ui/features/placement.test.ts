import { describe, expect, it } from "vitest";

import { samePlace } from "./placement.ts";

describe("内蔵ブラウザのページを置く場所の比べ方", () => {
  it("同じ場所か（viewport の大きさが変わっても、違う場所）", () => {
    const place = { x: 300, y: 0, w: 900, h: 800, vw: 1200, vh: 800, r: 17 };
    expect(samePlace(null, null)).toBeTruthy();
    expect(!samePlace(place, null)).toBeTruthy();
    expect(!samePlace(null, place)).toBeTruthy();
    expect(samePlace(place, { ...place })).toBeTruthy();
    expect(!samePlace(place, { ...place, h: 1 })).toBeTruthy();
    expect(!samePlace(place, { ...place, vh: 828 })).toBeTruthy();
    expect(!samePlace(place, { ...place, r: 0 })).toBeTruthy();
  });
});
