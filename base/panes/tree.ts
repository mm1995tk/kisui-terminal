// Tab の中に Pane を並べる配置（F4）。設計書 docs/design/gui-protocol.md の「ペインの配置」。Pane の中身（App）は知らない。
//
// - 配置は分割の木（PaneLayout）。葉が欄、節は「右に分ける（dir: "right"。a が左、b が右）」か
//   「下に分ける（dir: "down"。a が上、b が下）」。木は Main Window が持つ。
//   欄の数に上限は無い。分けられるかは serve が決める（分けた後の欄が最小の大きさを下回るなら断る）。
// - 木と実際の欄が食い違うとき（欄が増えた・閉じたばかり）は、reconcileLayout で欄に合わせる。
//   無くなった欄は外して隣が埋め、木に無い欄は最後の欄を交互の向き（右・下・右…）に分けて足す。
// - リーダーの h j k l で隣の欄へ移る。隣は、描かれる位置（layoutRects）で決める。
//
// DOM を使わないので node --test で確かめられる。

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

// ---- 欄どうしの Pane border（#18）----
//
// Pane border は、割合を持つ節。B 側の左上の葉の欄 id で指す
// （木のどの葉も、ちょうど 1 つの節の「B 側の左上」になるので一意で、ほかの欄を分けても変わらない）。

/** 欄を分けるときの、分けた後の欄の最小の大きさ（端末の列と行）。serve の minSplitCols・minSplitRows と同じ。 */
const MIN_COLS = 20;
const MIN_ROWS = 5;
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

/** 左上の葉の欄 id。 */
export function firstPane(n: PaneLayout): string {
  while (!("pane" in n)) n = n.a;
  return n.pane;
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

/** 欄の列と行。分からなければ undefined（ターミナルでない欄）。 */
export type PaneSize = (
  id: string,
) => { cols: number; rows: number } | undefined;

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
export function ratioLimits(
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
export function clampRatio(ratio: number, lo: number, hi: number): number {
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
