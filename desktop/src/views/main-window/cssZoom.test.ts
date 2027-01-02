import { describe, expect, it } from "vitest";

import { cssToScreen, multiplyZooms, screenToCss } from "./cssZoom.ts";

describe("multiplyZooms", () => {
  it("zoom が無ければ 1", () => {
    expect(multiplyZooms([])).toBe(1);
    expect(multiplyZooms(["1", "1"])).toBe(1);
  });

  it("祖先の zoom を掛け合わせる（サイドバーの 0.84）", () => {
    expect(multiplyZooms(["1", "0.84", "1"])).toBe(0.84);
    expect(multiplyZooms(["0.5", "0.84"])).toBe(0.42);
  });

  it("読めない値・正でない値は 1 とみなす", () => {
    expect(multiplyZooms(["normal", undefined, "", "0", "-2"])).toBe(1);
  });
});

describe("screenToCss / cssToScreen", () => {
  it("画面で測った値を zoom で割って、zoom の中の CSS の値にする（#711）", () => {
    // ポインタが画面で 84px 動いたとき、zoom 0.84 の中の translateY は 100px
    expect(Math.abs(screenToCss(84, 0.84) - 100) < 1e-9).toBeTruthy();
    expect(screenToCss(-42, 0.84)).toBe(-50);
  });

  it("zoom が 1 なら変えない", () => {
    expect(screenToCss(12, 1)).toBe(12);
    expect(cssToScreen(12, 1)).toBe(12);
  });

  it("互いに逆", () => {
    for (const z of [0.84, 0.5, 1.25])
      expect(
        Math.abs(cssToScreen(screenToCss(37, z), z) - 37) < 1e-9,
      ).toBeTruthy();
  });
});
