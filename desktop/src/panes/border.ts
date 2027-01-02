// 欄どうしの Pane border（#18）：どこにあり、割合をどこまで動かせるか。
//
// Pane border は、分割の木（tree.ts）の、割合を持つ節。B 側の左上の葉の欄 id で指す
// （木のどの葉も、ちょうど 1 つの節の「B 側の左上」になるので一意で、ほかの欄を分けても変わらない）。
import {
  firstPane,
  MIN_COLS,
  MIN_ROWS,
  type Direction,
  type PaneLayout,
  type PaneSize,
  type Rect,
  type TreeDir,
} from "./tree.ts";

/** 欄の大きさが分からないときの、割合の下限と上限。 */
const FALLBACK: readonly [number, number] = [0.05, 0.95];

/** 動かせる Pane border 1 つ。 */
export interface Bar {
  /** B 側の左上の葉の欄 id */
  key: string;
  dir: TreeDir;
  /** A の割合 */
  ratio: number;
  /** この節が占める範囲（カードに対する割合） */
  node: Rect;
}

/** 木の Pane border（節）を、根から順に（節、A の中、B の中の順）。 */
export function layoutBars(
  n: PaneLayout | undefined,
  at: Rect = { x: 0, y: 0, w: 1, h: 1 },
  out: Bar[] = [],
): Bar[] {
  if (!n || "pane" in n) return out;
  const r = Math.min(Math.max(n.ratio, 0), 1);
  out.push({ key: firstPane(n.b), dir: n.dir, ratio: r, node: at });
  if (n.dir === "right") {
    layoutBars(n.a, { ...at, w: at.w * r }, out);
    layoutBars(n.b, { ...at, x: at.x + at.w * r, w: at.w * (1 - r) }, out);
  } else {
    layoutBars(n.a, { ...at, h: at.h * r }, out);
    layoutBars(n.b, { ...at, y: at.y + at.h * r, h: at.h * (1 - r) }, out);
  }
  return out;
}

/** key の Pane border の割合を ratio にした木（無ければ同じ木）。 */
export function withRatio(
  n: PaneLayout | undefined,
  key: string,
  ratio: number,
): PaneLayout | undefined {
  if (!n || "pane" in n) return n;
  if (firstPane(n.b) === key) return { ...n, ratio };
  const a = withRatio(n.a, key, ratio) as PaneLayout;
  const b = withRatio(n.b, key, ratio) as PaneLayout;
  return a === n.a && b === n.b ? n : { ...n, a, b };
}

function extent(
  n: PaneLayout,
  horiz: boolean,
  size: PaneSize,
): number | undefined {
  if ("pane" in n) {
    const s = size(n.pane);
    return s && (horiz ? s.cols : s.rows);
  }
  const a = extent(n.a, horiz, size);
  if (a === undefined) return undefined;
  if ((n.dir === "right") !== horiz) return a;
  const b = extent(n.b, horiz, size);
  return b === undefined ? undefined : a + b;
}

function minExtent(n: PaneLayout, horiz: boolean): number {
  if ("pane" in n) return horiz ? MIN_COLS : MIN_ROWS;
  const a = minExtent(n.a, horiz);
  const b = minExtent(n.b, horiz);
  return (n.dir === "right") === horiz ? a + b : Math.max(a, b);
}

/**
 * key の Pane border の割合の下限と上限。両側が最小の大きさ（MIN_COLS 列・MIN_ROWS 行）以上に残る範囲。
 * 大きさが分からなければ固定の範囲、すでに両側を満たせないほど小さければ undefined。
 */
function ratioLimits(
  tree: PaneLayout | undefined,
  key: string,
  size: PaneSize,
): readonly [number, number] | undefined {
  const node = findNode(tree, key);
  if (!node) return undefined;
  const horiz = node.dir === "right";
  const a = extent(node.a, horiz, size);
  const b = extent(node.b, horiz, size);
  if (a === undefined || b === undefined || a + b <= 0) return FALLBACK;
  const lo = minExtent(node.a, horiz) / (a + b);
  const hi = 1 - minExtent(node.b, horiz) / (a + b);
  return lo <= hi ? [lo, hi] : undefined;
}

function findNode(
  n: PaneLayout | undefined,
  key: string,
): Extract<PaneLayout, { dir: TreeDir }> | undefined {
  if (!n || "pane" in n) return undefined;
  if (firstPane(n.b) === key) return n;
  return findNode(n.a, key) ?? findNode(n.b, key);
}

/** ratio を [lo, hi] に収め、0.1% の細かさに丸める（丸めても範囲の中に残す）。 */
function clampRatio(ratio: number, lo: number, hi: number): number {
  const r = Math.min(Math.max(ratio, lo), hi);
  let q = Math.round(r * 1000) / 1000;
  if (q < lo) q = Math.ceil(lo * 1000) / 1000;
  if (q > hi) q = Math.floor(hi * 1000) / 1000;
  return q;
}

/**
 * key の Pane border を ratio にしたときの割合（範囲に収めたもの）。動かせない（Pane border が無い・すでに小さすぎる）なら undefined。
 */
export function limitedRatio(
  tree: PaneLayout | undefined,
  key: string,
  ratio: number,
  size: PaneSize,
): number | undefined {
  const lim = ratioLimits(tree, key, size);
  return lim ? clampRatio(ratio, lim[0], lim[1]) : undefined;
}

/** リサイズモードで、欄どうしの境界を 1 回のキーで動かす割合（動かす節の幅か高さに対する割合。`kisui pane resize` の 1 回分も同じ）。 */
export const SPLIT_KEY_STEP = 0.02;

/** 木 n の中に、欄 id があるか。 */
function hasPane(n: PaneLayout, id: string): boolean {
  return "pane" in n ? n.pane === id : hasPane(n.a, id) || hasPane(n.b, id);
}

/**
 * 欄 pane の、dir の向きに面した境界（`kisui pane resize`）と、その境界を動かす向き（割合に足す符号。右・下が正）。
 * 面した境界は、欄から根へさかのぼって最初に見つかる、その向きの軸の節で、欄が右・下の向きの側にあるもの
 * （右なら、欄が a の側にある "right" の節）。無ければ（その向きの端にいる）、反対側の境界（欄が b の側にある節）を、その向きへ動かす
 * （欄は小さくなる）。どちらも無ければ undefined。境界は、B 側の左上の欄 id（layoutBars の key）で返す。
 */
export function borderToward(
  tree: PaneLayout | undefined,
  pane: string,
  dir: Direction,
): { key: string; sign: 1 | -1 } | undefined {
  if (!tree) return undefined;
  const axis: TreeDir = dir === "left" || dir === "right" ? "right" : "down";
  const sign = dir === "right" || dir === "down" ? 1 : -1;
  // 根から欄までの、その軸の節（根に近い順）と、欄がある側
  const path: { n: Extract<PaneLayout, { dir: TreeDir }>; inA: boolean }[] = [];
  for (let n = tree; !("pane" in n);) {
    const inA = hasPane(n.a, pane);
    if (!inA && !hasPane(n.b, pane)) return undefined;
    if (n.dir === axis) path.push({ n, inA });
    n = inA ? n.a : n.b;
  }
  const near = (inA: boolean) => [...path].reverse().find((x) => x.inA === inA);
  // 右・下に面した境界は、欄が a の側にある節。左・上に面した境界は、欄が b の側にある節
  const faced = near(sign === 1);
  const hit = faced ?? near(sign !== 1);
  return hit ? { key: firstPane(hit.n.b), sign } : undefined;
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const leaf = (pane: string): PaneLayout => ({ pane });
  const right = (a: PaneLayout, b: PaneLayout): PaneLayout => ({
    dir: "right",
    ratio: 0.5,
    a,
    b,
  });
  const down = (a: PaneLayout, b: PaneLayout): PaneLayout => ({
    dir: "down",
    ratio: 0.5,
    a,
    b,
  });
  /** a | (b / c) */
  const tree = right(leaf("a"), down(leaf("b"), leaf("c")));

  it("Pane border は B 側の左上の欄で指し、根から順に並ぶ。内側のものの範囲は、その節の中", () => {
    expect(layoutBars(tree)).toStrictEqual([
      { key: "b", dir: "right", ratio: 0.5, node: { x: 0, y: 0, w: 1, h: 1 } },
      {
        key: "c",
        dir: "down",
        ratio: 0.5,
        node: { x: 0.5, y: 0, w: 0.5, h: 1 },
      },
    ]);
    expect(layoutBars(leaf("a"))).toStrictEqual([]);
  });

  it("割合を変えた木を返す。無い Pane border なら同じ木", () => {
    expect(withRatio(tree, "c", 0.25)).toStrictEqual(
      right(leaf("a"), {
        dir: "down",
        ratio: 0.25,
        a: leaf("b"),
        b: leaf("c"),
      }),
    );
    expect(withRatio(tree, "a", 0.1)).toBe(tree);
  });

  describe("動かせる範囲（両側の欄が、最小の大きさ 20 列・5 行を下回らない）", () => {
    const size = (cols: number, rows: number) => () => ({ cols, rows });
    const pair = right(leaf("a"), leaf("b"));

    it("右に分ける Pane border は列、下に分けるものは行で見る。入れ子の側は、中の欄の分だけ残す", () => {
      expect(ratioLimits(pair, "b", size(80, 24))).toStrictEqual([
        20 / 160,
        1 - 20 / 160,
      ]);
      expect(
        ratioLimits(down(leaf("a"), leaf("b")), "b", size(80, 24)),
      ).toStrictEqual([5 / 48, 1 - 5 / 48]);
      // (a | b) | c の外側：A 側は 2 枚が横に並ぶので 40 列は要る
      expect(ratioLimits(right(pair, leaf("c")), "c", size(80, 24))?.[0]).toBe(
        40 / 240,
      );
    });

    it("範囲に収め、0.1% の細かさに丸める（丸めても範囲の中に残す）", () => {
      for (const [ratio, got] of [
        [0.01, 0.125],
        [0.99, 0.875],
        [0.3333, 0.333],
      ] as const)
        expect(limitedRatio(pair, "b", ratio, size(80, 24))).toBe(got);
      expect(clampRatio(0, 0.1234, 0.9)).toBe(0.124);
      expect(clampRatio(1, 0.1, 0.8765)).toBe(0.876);
    });

    it("大きさが分からない欄があれば固定の範囲。すでに小さすぎる・無い Pane border は動かせない", () => {
      const some: PaneSize = (id) =>
        id === "a" ? { cols: 80, rows: 24 } : undefined;
      expect(ratioLimits(pair, "b", some)).toStrictEqual([0.05, 0.95]);
      expect(limitedRatio(pair, "b", 0.5, size(15, 24))).toBeUndefined();
      expect(limitedRatio(pair, "zz", 0.5, size(80, 24))).toBeUndefined();
    });
  });

  describe("borderToward（`kisui pane resize` が動かす境界と向き）", () => {
    const corner = right(down(leaf("a1"), leaf("a2")), leaf("b"));
    const row = right(leaf("p"), right(leaf("q"), leaf("r")));

    it.each([
      {
        rule: "面した境界を、その向きへ動かす",
        layout: corner,
        moves: [
          "a1 right → b 1",
          "a1 down → a2 1",
          "b left → b -1",
          "a2 up → a2 -1",
        ],
      },
      {
        rule: "その向きの端にいれば、反対側の境界を、その向きへ動かす",
        layout: corner,
        moves: [
          "b right → b 1",
          "a1 left → b -1",
          "a1 up → a2 -1",
          "a2 down → a2 1",
        ],
      },
      {
        rule: "入れ子の中では、いちばん近い境界を動かす",
        layout: row,
        moves: [
          "p right → q 1",
          "q right → r 1",
          "q left → q -1",
          "r left → r -1",
        ],
      },
    ])("$rule", ({ layout, moves }) => {
      for (const move of moves) {
        const [pane, dir] = move.split(" ") as [string, Direction];
        const to = borderToward(layout, pane, dir);
        expect(`${pane} ${dir} → ${to?.key} ${to?.sign}`).toBe(move);
      }
    });

    it("その軸の分割が無い・欄が木に無い・木が無いときは undefined", () => {
      for (const [layout, pane, dir] of [
        [right(leaf("a"), leaf("b")), "a", "down"],
        [tree, "zzz", "right"],
        [leaf("a"), "a", "right"],
        [undefined, "a", "right"],
      ] as const)
        expect(borderToward(layout, pane, dir)).toBeUndefined();
    });
  });
}
