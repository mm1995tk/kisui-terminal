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
