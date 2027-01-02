import { describe, expect, it } from "vitest";

import type { PaneLayout } from "./tree.ts";
import {
  borderToward,
  clampRatio,
  firstPane,
  layoutBars,
  layoutPanes,
  layoutRects,
  limitedRatio,
  neighbor,
  ratioLimits,
  reconcileLayout,
  widthForPanes,
  withRatio,
} from "./tree.ts";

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

describe("layoutRects", () => {
  it("右は左右、下は上下に分け、入れ子にできる", () => {
    const r = layoutRects(right(leaf("a"), down(leaf("b"), leaf("c"))));
    expect(r.get("a")).toStrictEqual({ x: 0, y: 0, w: 0.5, h: 1 });
    expect(r.get("b")).toStrictEqual({ x: 0.5, y: 0, w: 0.5, h: 0.5 });
    expect(r.get("c")).toStrictEqual({ x: 0.5, y: 0.5, w: 0.5, h: 0.5 });
  });

  it("割合で分ける", () => {
    const r = layoutRects({
      dir: "right",
      ratio: 0.25,
      a: leaf("a"),
      b: leaf("b"),
    });
    expect(r.get("a")).toStrictEqual({ x: 0, y: 0, w: 0.25, h: 1 });
    expect(r.get("b")).toStrictEqual({ x: 0.25, y: 0, w: 0.75, h: 1 });
  });
});

describe("reconcileLayout", () => {
  it("木が無ければ、欄を右・下・右…と交互に分けて並べる。数に上限は無い", () => {
    const ids = ["p", "t1", "t2", "t3", "t4", "t5", "t6", "t7"];
    const n = reconcileLayout(undefined, ids)!;
    expect(layoutPanes(n)).toStrictEqual(ids);
    expect("dir" in n && n.dir).toBe("right");
    expect(layoutRects(n).size).toBe(8);
  });

  it("合っている木は同じ物のまま返す", () => {
    const n = right(leaf("a"), leaf("b"));
    expect(reconcileLayout(n, ["a", "b"])).toBe(n);
  });

  it("閉じた欄は外し、隣がその場所を埋める", () => {
    const n = right(leaf("a"), down(leaf("b"), leaf("c")));
    expect(reconcileLayout(n, ["a", "c"])).toStrictEqual(
      right(leaf("a"), leaf("c")),
    );
    expect(reconcileLayout(n, ["a", "b"])).toStrictEqual(
      right(leaf("a"), leaf("b")),
    );
    expect(reconcileLayout(n, ["b", "c"])).toStrictEqual(
      down(leaf("b"), leaf("c")),
    );
  });

  it("木に無い欄は最後の欄を分けて足す", () => {
    const n = reconcileLayout(right(leaf("a"), leaf("b")), ["a", "b", "c"]);
    expect(n).toStrictEqual(right(leaf("a"), down(leaf("b"), leaf("c"))));
  });
});

describe("neighbor", () => {
  const tree = right(leaf("a"), down(leaf("b"), leaf("c")));
  const rects = layoutRects(tree);

  it("辺が接している欄へ移り、端では動かない", () => {
    expect(neighbor(rects, "a", "right")).toBe("b"); // 上端にかかる欄
    expect(neighbor(rects, "b", "left")).toBe("a");
    expect(neighbor(rects, "c", "left")).toBe("a");
    expect(neighbor(rects, "b", "down")).toBe("c");
    expect(neighbor(rects, "c", "up")).toBe("b");
    expect(neighbor(rects, "a", "left")).toBeUndefined();
    expect(neighbor(rects, "a", "up")).toBeUndefined();
    expect(neighbor(rects, "c", "down")).toBeUndefined();
    expect(neighbor(rects, "c", "right")).toBeUndefined();
  });

  it("上下は、今の欄の左端にかかる欄へ", () => {
    // a b / c c
    const t = down(right(leaf("a"), leaf("b")), leaf("c"));
    const r = layoutRects(t);
    expect(neighbor(r, "c", "up")).toBe("a");
    expect(neighbor(r, "b", "down")).toBe("c");
  });
});

describe("欄どうしの Pane border（#18）", () => {
  // a | (b / c)
  const tree = right(leaf("a"), down(leaf("b"), leaf("c")));

  it("Pane border は B 側の左上の欄で指し、根から順に並ぶ", () => {
    expect(firstPane(tree)).toBe("a");
    const bars = layoutBars(tree);
    expect(bars.map((b) => [b.key, b.dir])).toStrictEqual([
      ["b", "right"],
      ["c", "down"],
    ]);
    // 内側の Pane border の範囲は、右半分
    expect(bars[1]!.node).toStrictEqual({ x: 0.5, y: 0, w: 0.5, h: 1 });
    expect(layoutBars(leaf("a"))).toStrictEqual([]);
  });

  it("割合を変えた木を返し、元の木は変えない。無い Pane border は同じ木", () => {
    const t = withRatio(tree, "c", 0.25) as Extract<
      PaneLayout,
      { dir: string }
    >;
    expect((t.b as { ratio: number }).ratio).toBe(0.25);
    expect(t.ratio).toBe(0.5);
    expect((tree as { b: { ratio: number } }).b.ratio).toBe(0.5);
    expect(withRatio(tree, "a", 0.1)).toBe(tree);
    // 割合を変えると、欄の位置も変わる
    expect(layoutRects(withRatio(tree, "b", 0.25)).get("a")!.w).toBe(0.25);
  });

  const size = (cols: number, rows: number) => () => ({ cols, rows });

  it("両側が最小の大きさ（20 列・5 行）を下回らない範囲に収める", () => {
    const t = right(leaf("a"), leaf("b"));
    const [lo, hi] = ratioLimits(t, "b", size(80, 24))!;
    expect(lo).toBe(20 / 160);
    expect(hi).toBe(1 - 20 / 160);
    expect(limitedRatio(t, "b", 0.01, size(80, 24))).toBe(0.125);
    expect(limitedRatio(t, "b", 0.99, size(80, 24))).toBe(0.875);
    expect(limitedRatio(t, "b", 0.3333, size(80, 24))).toBe(0.333);
    // 下に分ける Pane border は行で見る
    const d = down(leaf("a"), leaf("b"));
    expect(limitedRatio(d, "b", 0.01, size(80, 24))).toBe(0.105); // 5 / 48 = 0.1041…。切り上げて範囲の中に残す
  });

  it("入れ子の側は、中の欄の最小の大きさの分だけ残す", () => {
    // (a | b) | c の外側の Pane border：A 側は 2 枚が横に並ぶので 40 列は要る
    const t = right(right(leaf("a"), leaf("b")), leaf("c"));
    const [lo] = ratioLimits(t, "c", size(80, 24))!;
    expect(lo).toBe(40 / 240);
  });

  it("大きさが分からない欄は固定の範囲。すでに小さすぎれば動かせない", () => {
    const t = right(leaf("a"), leaf("x"));
    const some = (id: string) =>
      id === "a" ? { cols: 80, rows: 24 } : undefined;
    expect(ratioLimits(t, "x", some)).toStrictEqual([0.05, 0.95]);
    expect(limitedRatio(t, "x", 0.5, size(15, 24))).toBeUndefined();
    expect(limitedRatio(t, "zz", 0.5, size(80, 24))).toBeUndefined();
  });

  it("丸めても範囲の中に残す", () => {
    expect(clampRatio(0.12345, 0.1, 0.9)).toBe(0.123);
    expect(clampRatio(0, 0.1234, 0.9)).toBe(0.124);
    expect(clampRatio(1, 0.1, 0.8765)).toBe(0.876);
  });
});

describe("widthForPanes", () => {
  const w = 100;
  const gap = 6;
  const rt = (ratio: number, a: PaneLayout, b: PaneLayout): PaneLayout => ({
    dir: "right",
    ratio,
    a,
    b,
  });
  it("分けていなければ、欄 1 つぶん", () => {
    expect(widthForPanes(undefined, w, gap)).toBe(w);
    expect(widthForPanes(leaf("a"), w, gap)).toBe(w);
    expect(widthForPanes(down(leaf("a"), leaf("b")), w, gap)).toBe(w);
  });

  it("均等に分けていれば、欄の数ぶんに隙間（gap）を足した幅", () => {
    expect(widthForPanes(right(leaf("a"), leaf("b")), w, gap)).toBe(
      2 * w + gap,
    );
  });

  it("割合が均等でなければ、いちばん狭い欄が paneWidth になる幅", () => {
    // 0.7 : 0.3 は、狭い 0.3 の側で決まる（右の欄の左の隙間 gap / 2 を足してから 0.3 で割る）
    const near = (x: number, y: number) =>
      expect(Math.abs(x - y) < 1e-6).toBeTruthy();
    near(
      widthForPanes(rt(0.7, leaf("a"), leaf("b")), w, gap),
      (w + gap / 2) / 0.3,
    );
    near(
      widthForPanes(rt(0.2, leaf("a"), leaf("b")), w, gap),
      (w + gap / 2) / 0.2,
    );
  });

  it("入れ子の割合も、どの欄も paneWidth 以上になるように求める", () => {
    // 左 0.5 の欄 a、右 0.5 の中を 0.5 : 0.5 に分ける：右の中の狭い欄は全体の 0.25
    const t = rt(0.5, leaf("a"), rt(0.5, leaf("b"), leaf("c")));
    const need = widthForPanes(t, w, gap);
    const rects = layoutRects(t);
    for (const id of ["a", "b", "c"]) {
      const r = rects.get(id)!;
      // 隣と接している辺の隙間の半分ずつを引いた幅
      const gaps = id === "a" ? gap / 2 : id === "b" ? gap : gap / 2;
      expect(r.w * need - gaps >= w - 1e-6, id).toBeTruthy();
    }
  });
});

describe("borderToward", () => {
  // 左（上 a1・下 a2）と右 b
  const tree = right(down(leaf("a1"), leaf("a2")), leaf("b"));

  it("欄の、その向きに面した境界を、その向きへ動かす", () => {
    expect(borderToward(tree, "a1", "right")).toStrictEqual({
      key: "b",
      sign: 1,
    });
    expect(borderToward(tree, "a1", "down")).toStrictEqual({
      key: "a2",
      sign: 1,
    });
    expect(borderToward(tree, "b", "left")).toStrictEqual({
      key: "b",
      sign: -1,
    });
    expect(borderToward(tree, "a2", "up")).toStrictEqual({
      key: "a2",
      sign: -1,
    });
  });

  it("その向きの端にいる欄は、反対側の境界をその向きへ動かす", () => {
    expect(borderToward(tree, "b", "right")).toStrictEqual({
      key: "b",
      sign: 1,
    });
    expect(borderToward(tree, "a1", "left")).toStrictEqual({
      key: "b",
      sign: -1,
    });
    expect(borderToward(tree, "a1", "up")).toStrictEqual({
      key: "a2",
      sign: -1,
    });
    expect(borderToward(tree, "a2", "down")).toStrictEqual({
      key: "a2",
      sign: 1,
    });
  });

  it("入れ子の中では、欄にいちばん近い境界を選ぶ", () => {
    const t = right(leaf("p"), right(leaf("q"), leaf("r")));
    expect(borderToward(t, "p", "right")).toStrictEqual({ key: "q", sign: 1 });
    expect(borderToward(t, "q", "right")).toStrictEqual({ key: "r", sign: 1 });
    expect(borderToward(t, "q", "left")).toStrictEqual({ key: "q", sign: -1 });
    expect(borderToward(t, "r", "left")).toStrictEqual({ key: "r", sign: -1 });
  });

  it("その軸の分割が無い・欄が木に無い・木が無いときは undefined", () => {
    expect(
      borderToward(right(leaf("a"), leaf("b")), "a", "down"),
    ).toBeUndefined();
    expect(borderToward(tree, "zzz", "right")).toBeUndefined();
    expect(borderToward(leaf("a"), "a", "right")).toBeUndefined();
    expect(borderToward(undefined, "a", "right")).toBeUndefined();
  });
});
