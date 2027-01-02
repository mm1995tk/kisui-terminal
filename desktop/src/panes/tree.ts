// Tab の中に Pane を並べる配置（F4）。設計書 docs/design/gui-protocol.md の「ペインの配置」。Pane の中身（App）は知らない。
//
// - 配置は分割の木（PaneLayout）。葉が欄、節は「右に分ける（dir: "right"。a が左、b が右）」か
//   「下に分ける（dir: "down"。a が上、b が下）」。木は Main Window が持つ。
//   欄の数に上限は無い。分けられるかは serve が決める（分けた後の欄が最小の大きさを下回るなら断る）。
// - 木と実際の欄が食い違うとき（欄が増えた・閉じたばかり）は、reconcileLayout で欄に合わせる。
//   無くなった欄は外して隣が埋め、木に無い欄は最後の欄を交互の向き（右・下・右…）に分けて足す。
// - リーダーの h j k l で隣の欄へ移る。隣は、描かれる位置（layoutRects）で決める。
//
// DOM を使わない。

/** 分割の木の節の向き：右（縦の Pane border。a が左、b が右）か下（横の Pane border。a が上、b が下） */
export type TreeDir = "right" | "down";

/** Pane を分ける向き。左と上は木に出ない（子の順番を逆にして、新しい Pane を a にする）ので、木の節の向きは TreeDir。 */
export type SplitDir = TreeDir | "left" | "up";

/** Pane の配置：葉が Pane（pane はその id）、節が分割。ratio は a の割合（0〜1） */
export type PaneLayout =
  | { pane: string }
  | { dir: TreeDir; ratio: number; a: PaneLayout; b: PaneLayout };

/** 隣へ移る向き（リーダーの h j k l）。 */
export type Direction = "left" | "right" | "up" | "down";

/** 欄の位置。カードの左上を原点にした割合（0〜1）。 */
export interface Rect {
  x: number;
  y: number;
  w: number;
  h: number;
}

/** 木の葉の欄の id（左上から順）。 */
export function layoutPanes(n: PaneLayout | undefined): string[] {
  if (!n) return [];
  if ("pane" in n) return [n.pane];
  return [...layoutPanes(n.a), ...layoutPanes(n.b)];
}

function prune(
  n: PaneLayout | undefined,
  live: ReadonlySet<string>,
  seen: Set<string>,
): PaneLayout | undefined {
  if (!n) return undefined;
  if ("pane" in n) {
    if (!live.has(n.pane) || seen.has(n.pane)) return undefined;
    seen.add(n.pane);
    return n;
  }
  const a = prune(n.a, live, seen);
  const b = prune(n.b, live, seen);
  if (!a) return b;
  if (!b) return a;
  return a === n.a && b === n.b ? n : { ...n, a, b };
}

/** 大きさ size の欄を dir に分けても、最小の大きさ（MIN_COLS 列・MIN_ROWS 行）を下回らないか。大きさが分からなければ true。 */
function fits(size: ReturnType<PaneSize>, dir: TreeDir): boolean {
  if (!size) return true;
  return dir === "right"
    ? Math.floor(size.cols / 2) >= MIN_COLS
    : Math.floor(size.rows / 2) >= MIN_ROWS;
}

/**
 * 自動で足すときに分ける欄と向き：最後の葉。深さが偶数なら右、奇数なら下。それでは小さくなりすぎるなら、大きさの分かっている欄のうち、
 * 分けられる一番大きいもの（文字の幅は高さの半分ほどなので、列が行の 2 倍以上なら右、そうでなければ下を先に見る）。
 * どれも分けられなければ、最後の葉のまま。
 */
function autoTarget(
  tree: PaneLayout,
  sizeOf: PaneSize,
): { target: string; dir: TreeDir } {
  let depth = 0;
  let n = tree;
  while (!("pane" in n)) {
    n = n.b;
    depth++;
  }
  const last = { target: n.pane, dir: depth % 2 === 0 ? "right" : "down" } as {
    target: string;
    dir: TreeDir;
  };
  if (fits(sizeOf(last.target), last.dir)) return last;
  let best: { target: string; dir: TreeDir; area: number } | undefined;
  for (const target of layoutPanes(tree)) {
    const size = sizeOf(target);
    if (!size) continue;
    const dirs: TreeDir[] =
      size.cols >= size.rows * 2 ? ["right", "down"] : ["down", "right"];
    const dir = dirs.find((d) => fits(size, d));
    const area = size.cols * size.rows;
    if (dir && (!best || area > best.area)) best = { target, dir, area };
  }
  return best ?? last;
}

/** 木 n を、n と id の 2 つの節に替える。右・下なら id が b（右・下）、左・上なら id が a（左・上）。 */
function splitWhole(n: PaneLayout, id: string, dir: SplitDir): PaneLayout {
  switch (dir) {
    case "right":
    case "down":
      return { dir, ratio: 0.5, a: n, b: { pane: id } };
    case "left":
      return { dir: "right", ratio: 0.5, a: { pane: id }, b: n };
    case "up":
      return { dir: "down", ratio: 0.5, a: { pane: id }, b: n };
  }
}

/** 葉を f で替えた木。どの葉も替わらなければ同じ木を返す。 */
function mapPanes(
  n: PaneLayout,
  f: (leaf: Extract<PaneLayout, { pane: string }>) => PaneLayout,
): PaneLayout {
  if ("pane" in n) return f(n);
  const a = mapPanes(n.a, f);
  const b = mapPanes(n.b, f);
  return a === n.a && b === n.b ? n : { ...n, a, b };
}

/** 欄の id を f で付け替えた木（形と割合は同じ）。どれも替わらなければ同じ木。 */
export function renamePanes(
  n: PaneLayout,
  f: (id: string) => string,
): PaneLayout {
  return mapPanes(n, (x) => {
    const id = f(x.pane);
    return id === x.pane ? x : { pane: id };
  });
}

/** 欄 id の場所に、木 sub を入れた木。id が無ければ同じ木。 */
export function graftPane(
  n: PaneLayout,
  id: string,
  sub: PaneLayout,
): PaneLayout {
  return mapPanes(n, (x) => (x.pane === id ? sub : x));
}

/** 木を、keep の欄だけにしたもの（外した欄は隣が埋める）。1 つも残らなければ undefined。どれも外さなければ同じ木。 */
export function keepPanes(
  n: PaneLayout | undefined,
  keep: (id: string) => boolean,
): PaneLayout | undefined {
  return prune(n, new Set(layoutPanes(n).filter(keep)), new Set());
}

/** 欄 target を dir に分けて、欄 id を足した木。target が無ければ同じ木。 */
export function splitPane(
  n: PaneLayout,
  target: string,
  id: string,
  dir: SplitDir,
): PaneLayout {
  return splitPanes(n, [target], id, dir);
}

/** 欄 panes の全部が占める場所（ほかの欄を含まない）を dir に分けて、欄 id を足した木。そのような場所が無ければ同じ木。 */
export function splitPanes(
  n: PaneLayout,
  panes: readonly string[],
  id: string,
  dir: SplitDir,
): PaneLayout {
  const here = layoutPanes(n);
  if (here.length === panes.length && here.every((x) => panes.includes(x)))
    return splitWhole(n, id, dir);
  if ("pane" in n) return n;
  const a = splitPanes(n.a, panes, id, dir);
  const b = splitPanes(n.b, panes, id, dir);
  return a === n.a && b === n.b ? n : { ...n, a, b };
}

/** 欄 old を、同じ場所で欄 id に替えた木。 */
export function replacePane(
  n: PaneLayout,
  old: string,
  id: string,
): PaneLayout {
  return mapPanes(n, (x) => (x.pane === old ? { pane: id } : x));
}

/**
 * 欄 x と欄 y の場所を入れ替えた木。節の向きと割合は場所のまま変えない（同じ位置は同じ大きさで残る）。
 * どちらかが無い・同じ欄なら undefined。
 */
export function swapPanes(
  n: PaneLayout | undefined,
  x: string,
  y: string,
): PaneLayout | undefined {
  const ids = layoutPanes(n);
  if (!n || x === y || !ids.includes(x) || !ids.includes(y)) return undefined;
  return mapPanes(n, (l) =>
    l.pane === x ? { pane: y } : l.pane === y ? { pane: x } : l,
  );
}

/** 欄 id のきょうだいの場所にある欄と、id がその場所のどちら側にあるか。id が無い・きょうだいが無ければ undefined。 */
export function besidePanes(
  n: PaneLayout | undefined,
  id: string,
): { panes: string[]; dir: SplitDir } | undefined {
  if (!n || "pane" in n) return undefined;
  const { a, b } = n;
  if ("pane" in b && b.pane === id)
    return { panes: layoutPanes(a), dir: n.dir };
  if ("pane" in a && a.pane === id)
    return { panes: layoutPanes(b), dir: n.dir === "right" ? "left" : "up" };
  return besidePanes(a, id) ?? besidePanes(b, id);
}

/** 外から来た値（記録・kisui serve）が正しい木なら、その木。形が違えば undefined。 */
export function readLayout(v: unknown): PaneLayout | undefined {
  if (typeof v !== "object" || v === null) return undefined;
  const n = v as Record<string, unknown>;
  if (typeof n.pane === "string") return n.pane ? { pane: n.pane } : undefined;
  const { dir, ratio } = n;
  if (dir !== "right" && dir !== "down") return undefined;
  if (typeof ratio !== "number" || !(ratio > 0 && ratio < 1)) return undefined;
  const a = readLayout(n.a);
  const b = readLayout(n.b);
  return a && b ? { dir, ratio, a, b } : undefined;
}

/**
 * 木を、いまある欄（ids）に合わせる。無くなった欄は外して隣が埋め、木に無い欄は
 * 自動の場所に足す。木が無ければ全部自動。合っていれば同じ木を返す。
 */
export function reconcileLayout(
  layout: PaneLayout | undefined,
  ids: readonly string[],
  /** 欄の大きさ（自動の場所を選ぶのに使う。渡さなければ、大きさを見ない） */
  sizeOf: PaneSize = () => undefined,
): PaneLayout | undefined {
  const live = new Set(ids);
  let n = prune(layout, live, new Set());
  for (const id of ids) {
    if (!n) n = { pane: id };
    else if (!layoutPanes(n).includes(id)) {
      const t = autoTarget(n, sizeOf);
      n = splitPane(n, t.target, id, t.dir);
    }
  }
  return n;
}

/** 木の欄ごとの位置。 */
export function layoutRects(
  n: PaneLayout | undefined,
  at: Rect = { x: 0, y: 0, w: 1, h: 1 },
  out = new Map<string, Rect>(),
): Map<string, Rect> {
  if (!n) return out;
  if ("pane" in n) {
    out.set(n.pane, at);
    return out;
  }
  const r = Math.min(Math.max(n.ratio, 0), 1);
  if (n.dir === "right") {
    layoutRects(n.a, { ...at, w: at.w * r }, out);
    layoutRects(n.b, { ...at, x: at.x + at.w * r, w: at.w * (1 - r) }, out);
  } else {
    layoutRects(n.a, { ...at, h: at.h * r }, out);
    layoutRects(n.b, { ...at, y: at.y + at.h * r, h: at.h * (1 - r) }, out);
  }
  return out;
}

const EPS = 1e-9;

/** a と b が辺を共有する範囲の長さ（区間 [a0, a0+al] と [b0, b0+bl] の重なり）。 */
function overlap(a0: number, al: number, b0: number, bl: number): number {
  return Math.min(a0 + al, b0 + bl) - Math.max(a0, b0);
}

/**
 * id から dir の向きの隣の欄の id。隣が無ければ undefined。辺が接している欄のうち、今の欄の
 * 上端（左右へ移るとき）か左端（上下へ移るとき）にかかるものを選び、無ければ重なりが一番長いもの。
 */
export function neighbor(
  rects: ReadonlyMap<string, Rect>,
  id: string,
  dir: Direction,
): string | undefined {
  const cur = rects.get(id);
  if (!cur) return undefined;
  const horizontal = dir === "left" || dir === "right";
  let best: { id: string; hit: boolean; len: number } | undefined;
  for (const [other, r] of rects) {
    if (other === id) continue;
    const touching =
      dir === "right"
        ? Math.abs(r.x - (cur.x + cur.w)) < EPS
        : dir === "left"
          ? Math.abs(r.x + r.w - cur.x) < EPS
          : dir === "down"
            ? Math.abs(r.y - (cur.y + cur.h)) < EPS
            : Math.abs(r.y + r.h - cur.y) < EPS;
    if (!touching) continue;
    const len = horizontal
      ? overlap(cur.y, cur.h, r.y, r.h)
      : overlap(cur.x, cur.w, r.x, r.w);
    if (len <= EPS) continue;
    const hit = horizontal
      ? r.y <= cur.y + EPS && cur.y < r.y + r.h - EPS
      : r.x <= cur.x + EPS && cur.x < r.x + r.w - EPS;
    if (
      !best ||
      (hit && !best.hit) ||
      (hit === best.hit && len > best.len + EPS)
    )
      best = { id: other, hit, len };
  }
  return best?.id;
}

/** 欄を分けるときの、分けた後の欄の最小の大きさ（端末の列と行）。serve の minSplitCols・minSplitRows と同じ。 */
export const MIN_COLS = 20;
export const MIN_ROWS = 5;

/** 左上の葉の欄 id。 */
export function firstPane(n: PaneLayout): string {
  while (!("pane" in n)) n = n.a;
  return n.pane;
}

/** 欄の列と行。分からなければ undefined（ターミナルでない欄）。 */
export type PaneSize = (
  id: string,
) => { cols: number; rows: number } | undefined;

/**
 * 木が占める幅が何 px あれば、どの欄も paneWidth（px）以上になるか。割合どおりに分けたとき、いちばん狭い欄が paneWidth になる幅
 * （欄の間の隙間 gap を引いた後の幅。左右の割合が均等でなければ、小さい割合の側で決まる）。木が無ければ（分けていなければ）paneWidth。
 */
export function widthForPanes(
  n: PaneLayout | undefined,
  paneWidth: number,
  gap: number,
  left = 0,
  right = 0,
): number {
  if (!n || "pane" in n) return paneWidth + left + right;
  if (n.dir === "down") {
    return Math.max(
      widthForPanes(n.a, paneWidth, gap, left, right),
      widthForPanes(n.b, paneWidth, gap, left, right),
    );
  }
  const r = Math.min(Math.max(n.ratio, 0.001), 0.999);
  return Math.max(
    widthForPanes(n.a, paneWidth, gap, left, gap / 2) / r,
    widthForPanes(n.b, paneWidth, gap, gap / 2, right) / (1 - r),
  );
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const leaf = (pane: string): PaneLayout => ({ pane });
  const right = (a: PaneLayout, b: PaneLayout, ratio = 0.5): PaneLayout => ({
    dir: "right",
    ratio,
    a,
    b,
  });
  const down = (a: PaneLayout, b: PaneLayout): PaneLayout => ({
    dir: "down",
    ratio: 0.5,
    a,
    b,
  });
  const [a, b, c] = ["a", "b", "c"].map(leaf) as [
    PaneLayout,
    PaneLayout,
    PaneLayout,
  ];
  /** a | (b / c) */
  const tree = right(a, down(b, c));

  it("layoutRects：右は左右、下は上下に、割合で分け、入れ子にできる", () => {
    expect(
      Object.fromEntries(layoutRects({ ...tree, ratio: 0.25 })),
    ).toStrictEqual({
      a: { x: 0, y: 0, w: 0.25, h: 1 },
      b: { x: 0.25, y: 0, w: 0.75, h: 0.5 },
      c: { x: 0.25, y: 0.5, w: 0.75, h: 0.5 },
    });
  });

  describe("reconcileLayout（木を、いまある欄に合わせる）", () => {
    it("木が無ければ、欄を右・下・右…と交互に分けて並べる。数に上限は無い", () => {
      const ids = ["p", "t1", "t2", "t3", "t4", "t5", "t6", "t7"];
      const n = reconcileLayout(undefined, ids);
      expect(layoutPanes(n)).toStrictEqual(ids);
      expect(n).toMatchObject({
        dir: "right",
        b: { dir: "down", b: { dir: "right" } },
      });
    });

    it("合っている木は同じ物のまま返す。閉じた欄は外して隣が埋め、木に無い欄は最後の欄を分けて足す", () => {
      expect(reconcileLayout(tree, ["a", "b", "c"])).toBe(tree);
      expect(reconcileLayout(tree, ["a", "c"])).toStrictEqual(right(a, c));
      expect(reconcileLayout(tree, ["b", "c"])).toStrictEqual(down(b, c));
      expect(reconcileLayout(right(a, b), ["a", "b", "c"])).toStrictEqual(tree);
    });
  });

  it("neighbor：辺が接している欄のうち、今の欄の上端か左端にかかる欄へ移り、端では動かない", () => {
    const around = (layout: PaneLayout, id: string) =>
      (["left", "right", "up", "down"] as const).map((dir) =>
        neighbor(layoutRects(layout), id, dir),
      );
    const no = undefined;
    expect(around(tree, "a")).toStrictEqual([no, "b", no, no]);
    expect(around(tree, "b")).toStrictEqual(["a", no, no, "c"]);
    expect(around(tree, "c")).toStrictEqual(["a", no, "b", no]);
    // a b / c c
    const wide = down(right(a, b), c);
    expect(around(wide, "c")).toStrictEqual([no, no, "a", no]);
    expect(around(wide, "b")).toStrictEqual(["a", no, no, "c"]);
  });

  describe("widthForPanes（どの欄も 100px 以上になる幅。すき間は 6px）", () => {
    const width = (n?: PaneLayout) => widthForPanes(n, 100, 6);

    it("横に並ぶ欄の数と割合で決まる。割合が均等でなければ、いちばん狭い欄で決まる", () => {
      for (const n of [undefined, a, down(a, b)]) expect(width(n)).toBe(100);
      expect(width(right(a, b))).toBe(206);
      // 狭い側の幅に、すき間の半分を足してから、割合で割る
      expect(width(right(a, b, 0.7))).toBeCloseTo(103 / 0.3);
      expect(width(right(a, b, 0.2))).toBeCloseTo(103 / 0.2);
    });

    it("入れ子でも、すき間を引いたどの欄も 100px 以上で、どれかはちょうど 100px になる", () => {
      const n = right(a, right(b, c, 0.3));
      const need = width(n);
      const rects = layoutRects(n);
      // b は両側に隣がある
      const widths = { a: 3, b: 6, c: 3 };
      const left = Object.entries(widths).map(
        ([id, gap]) => rects.get(id)!.w * need - gap,
      );
      expect(Math.min(...left)).toBeCloseTo(100);
    });
  });
}
