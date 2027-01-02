// 内蔵ブラウザのタブのページを置く場所（native 側に渡す Placement）の比べ方。DOM も Tauri も使わない。
// ページを置く画面（Main Window の画面と、Detached Window の画面）が、どちらもこれで比べる。

import type { Placement } from "./os.ts";

/** 同じ場所か（変わったときだけ native 側に送る）。viewport の大きさが変わったときも、native 側が決め直せるように送る。 */
export function samePlace(a: Placement | null, b: Placement | null): boolean {
  if (a === null || b === null) return a === b;
  return (
    a.x === b.x &&
    a.y === b.y &&
    a.w === b.w &&
    a.h === b.h &&
    a.vw === b.vw &&
    a.r === b.r &&
    a.vh === b.vh
  );
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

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
}
