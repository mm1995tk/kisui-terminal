// 木の、押した所の項目を決める。

/**
 * 高さ y にある項目の番号。項目の無い所と、木の見えている範囲（view。木の見出しはこの外）の外なら -1。y・view・body は画面の値。
 */
export function rowAt(
  y: number,
  view: { top: number; bottom: number },
  /** 1 つ目の項目の上端（スクロールしていれば、view の上端より上） */
  body: number,
  rowPx: number,
  total: number,
): number {
  if (y < view.top || y >= view.bottom) return -1;
  const row = Math.floor((y - body) / rowPx);
  return row >= 0 && row < total ? row : -1;
}

if (import.meta.vitest) {
  const { expect, test } = import.meta.vitest;

  const view = { top: 120, bottom: 220 };

  test("押した高さの項目。項目の下の余白は -1", () => {
    expect(rowAt(120, view, 120, 20, 3)).toBe(0);
    expect(rowAt(179, view, 120, 20, 3)).toBe(2);
    expect(rowAt(180, view, 120, 20, 3)).toBe(-1);
  });

  test("下へスクロールしていても、見出しの上は、その裏に隠れた項目にならない", () => {
    expect(rowAt(110, view, 20, 20, 50)).toBe(-1);
    expect(rowAt(120, view, 20, 20, 50)).toBe(5);
    expect(rowAt(220, view, 20, 20, 50)).toBe(-1);
  });
}
