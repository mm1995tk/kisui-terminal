// 木をスクロールしている間、見えている先頭の項目の親フォルダを、上に固定して出すための計算。

/** 固定して出す項目の番号（上から、外側のフォルダから順に）。top は見えている先頭の位置（px）、rowPx は行の高さ。 */
export function stickyRows(
  nodes: readonly { depth: number }[],
  top: number,
  rowPx: number,
): number[] {
  const out: number[] = [];
  for (let depth = 0; ; depth++) {
    // 固定した行の下に見える項目が、まだ深ければ、その深さの親も固定する
    const at = Math.floor((top + depth * rowPx) / rowPx);
    const under = nodes[at];
    if (!under || under.depth <= depth) return out;
    let i = at - 1;
    while (i >= 0 && nodes[i]!.depth > depth) i--;
    if (i < 0) return out;
    out.push(i);
  }
}
