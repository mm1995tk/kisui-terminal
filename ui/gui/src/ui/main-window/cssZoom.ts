// CSS の zoom が掛かった要素の大きさを、要素の中の CSS ピクセルに直す。
//
// サイドバーの中身は zoom: 0.84 で描く（sidebar.css の .sidebar）。その中の要素の getBoundingClientRect と
// ポインタの位置（clientX・clientY）は zoom が掛かった画面の値で、CSS の height（--changes-h など）は zoom が掛かる前の値。
// 画面で測った高さをそのまま CSS の値に入れると、0.84 倍に縮んでしまうので、ここで直してから使う。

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

/** 画面で測った el の高さを、el の中の CSS ピクセルに直したもの。 */
export function cssHeight(el: Element): number {
  return el.getBoundingClientRect().height / effectiveZoom(el);
}

/** 画面で測った長さ・位置（getBoundingClientRect・clientY など）を、zoom の中の CSS の値（translateY・top など）に直す。 */
export function screenToCss(screenPx: number, zoom: number): number {
  return screenPx / zoom;
}

/** zoom の中の CSS の値（getComputedStyle の top・transform など）を、画面の長さ・位置に直す。screenToCss の逆。 */
export function cssToScreen(cssPx: number, zoom: number): number {
  return cssPx * zoom;
}
