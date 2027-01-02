// CSS の zoom が掛かった要素の大きさを、要素の中の CSS ピクセルに直す。
//
// サイドバーの中身は zoom: 0.84 で描く（sidebar.css の .sidebar）。その中の要素の getBoundingClientRect と
// ポインタの位置（clientX・clientY）は zoom が掛かった画面の値で、CSS の height（行の高さなど）は zoom が掛かる前の値。
// 画面で測った高さをそのまま CSS の値に入れると、0.84 倍に縮んでしまうので、ここで直してから使う。
//
// 決まり（zoom の中のコード。sidebar/ と apps/db-client/ui/views/tree/）:
//   - 画面の値は、このファイルの screenBox・screenPoint で読む。直に読むと oxlint が止める（oxlint.config.ts。#711・#721）。
//   - 画面の値を、zoom の中の要素の style（位置・大きさ・transform）に書くときは、先に screenToCss を通す。
//   - zoom の外（document.body の直下に出すメニューや枠）に書くときは、画面の値のままでよい。
//     その行の近くに「zoom-outside: 理由」のコメントを書く。

/** 画面で測った、要素の位置と大きさ（zoom が掛かった画面の値）。 */
export function screenBox(el: Element): DOMRect {
  return el.getBoundingClientRect();
}

/** ポインタの位置（zoom が掛かった画面の値）。 */
export function screenPoint(e: MouseEvent): { x: number; y: number } {
  return { x: e.clientX, y: e.clientY };
}

/** 祖先から自分までの zoom を掛け合わせたもの。zoom の値（getComputedStyle の zoom）は、読めないもの・正でないものを 1 とみなす。 */
export function multiplyZooms(values: readonly (string | undefined)[]): number {
  let z = 1;
  for (const v of values) {
    const n = v === undefined ? NaN : Number.parseFloat(v);
    if (Number.isFinite(n) && n > 0) z *= n;
  }
  return z;
}

/** el に掛かっている zoom（el と祖先の zoom の積）。 */
export function effectiveZoom(el: Element): number {
  const values: string[] = [];
  for (let n: Element | null = el; n; n = n.parentElement)
    values.push(getComputedStyle(n).zoom);
  return multiplyZooms(values);
}

/** 画面で測った長さ・位置（getBoundingClientRect・clientY など）を、zoom の中の CSS の値（translateY・top など）に直す。 */
export function screenToCss(screenPx: number, zoom: number): number {
  return screenPx / zoom;
}

/** zoom の中の CSS の値（getComputedStyle の top・transform など）を、画面の長さ・位置に直す。screenToCss の逆。 */
export function cssToScreen(cssPx: number, zoom: number): number {
  return cssPx * zoom;
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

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
}
