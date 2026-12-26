// 木をスクロールしている間、中身が見えているフォルダを、上に固定して出すための計算。

/** 固定して出すもの。 */
export interface Sticky {
  /** 項目の番号（上から、外側のフォルダから順に） */
  rows: readonly number[];
  /** いちばん下の 1 つを、次の項目が押し上げている高さ（px） */
  push: number;
}

/**
 * これより小さいずれ（px）は、行の境目にそろっているものとして扱う。サイドバーは縮めて描くので、scrollTop に行の高さの倍数を入れても、
 * 読み返すと 1px 弱ずれる。
 */
export const ALIGNED_PX = 1;

/** 位置 top に近い、行の境目。 */
export const nearestRow = (top: number, rowPx: number): number =>
  Math.round(top / rowPx) * rowPx;

/** 上に固定するもの。top は見えている先頭の位置（px）、rowPx は行の高さ。 */
export function stickyRows(
  nodes: readonly { depth: number }[],
  top: number,
  rowPx: number,
): Sticky {
  const near = nearestRow(top, rowPx);
  const from = Math.abs(top - near) <= ALIGNED_PX ? near : top;
  const first = Math.floor(from / rowPx);
  /** 先頭の行の、上に隠れている高さ */
  const cut = from - first * rowPx;
  const rows: number[] = [];
  for (let depth = 0; ; depth++) {
    // 深さ depth のフォルダを固定する場所に、今ある項目と、その次の項目
    const at = first + depth;
    const under = nodes[at];
    const next = nodes[at + 1];
    if (!under) return { rows, push: 0 };
    if (under.depth > depth) {
      let i = at - 1;
      while (i >= 0 && nodes[i]!.depth > depth) i--;
      if (i < 0) return { rows, push: 0 };
      rows.push(i);
      // フォルダの中身がここで終わるなら、次の項目に押し上げられて消える
      if (cut > 0 && (!next || next.depth <= depth)) return { rows, push: cut };
    } else if (under.depth === depth && cut > 0 && next && next.depth > depth) {
      // 開いているフォルダが、隠れ始めた
      rows.push(at);
    } else return { rows, push: 0 };
  }
}
