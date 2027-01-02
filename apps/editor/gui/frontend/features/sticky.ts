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
const ALIGNED_PX = 1;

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

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  // a > b > (c, d), e > f, g
  const nodes = [0, 1, 2, 2, 0, 1, 0].map((depth) => ({ depth }));
  const at = (row: number) => stickyRows(nodes, row * 20, 20);
  const rows = (row: number) => at(row).rows;

  describe("上に固定する親フォルダ", () => {
    it("動かしていなければ、フォルダはそのままの場所にあるので、固定しない", () =>
      expect(rows(0)).toStrictEqual([]));
    it("中身が先頭に来たら、外側から順に固定する", () => {
      expect(rows(1)).toStrictEqual([0, 1]);
      expect(rows(2)).toStrictEqual([0, 1]);
    });
    it("固定した行の下に、もうその中身が無ければ、内側から外れる", () => {
      expect(rows(3)).toStrictEqual([0]);
    });
    it("次のフォルダが先頭に来たら、前のフォルダは外れる", () => {
      expect(rows(4)).toStrictEqual([]);
      expect(rows(5)).toStrictEqual([4]);
    });
    it("終わりより下では、何も固定しない", () =>
      expect(rows(9)).toStrictEqual([]));

    it("行の境目にそろえた位置が、読み返すとわずかにずれても、固定する行は同じ", () => {
      for (let row = 0; row <= nodes.length; row++)
        for (const off of [-0.9, -0.3, 0.3, 0.9])
          expect(
            stickyRows(nodes, row * 20 + off, 20),
            `${row} ${off}`,
          ).toStrictEqual(at(row));
    });

    it("開いているフォルダは、上に隠れ始めたらすぐに固定する（スクロールの途中で、どこにも見えなくならない）", () => {
      expect(at(0.5)).toStrictEqual({ rows: [0, 1], push: 0 });
    });

    it("フォルダの中身が終わるところでは、次の項目が、いちばん内側のフォルダを押し上げる", () => {
      expect(at(2.25)).toStrictEqual({ rows: [0, 1], push: 5 });
      expect(at(2.75)).toStrictEqual({ rows: [0, 1], push: 15 });
      // 1 つ外側のフォルダも、同じところで終わる
      expect(at(3.25)).toStrictEqual({ rows: [0], push: 5 });
    });

    it("どの位置でも、見えている先頭の項目の親は、全部、固定しているか、そのまま見えている", () => {
      for (let top = 0; top < nodes.length * 20; top += 1) {
        const { rows, push } = stickyRows(nodes, top, 20);
        const shown = rows.length * 20 - push;
        // 固定した行のすぐ下に、少しでも見えている項目
        const first = Math.floor((top + shown + 1) / 20);
        let depth = nodes[first]?.depth ?? 0;
        for (let i = first - 1; i >= 0 && depth > 0; i--)
          if (nodes[i]!.depth < depth) {
            depth = nodes[i]!.depth;
            expect(rows.includes(i), `top ${top}: ${i}`).toBeTruthy();
          }
      }
    });
  });

  it("近い方の行の境目", () => {
    expect(nearestRow(29, 20)).toBe(20);
    expect(nearestRow(31, 20)).toBe(40);
  });
}
