// サイドバーとターミナルの境目の大きさ（#526）。マウスのドラッグとリサイズモード（Cmd+R / Ctrl+Shift+R）が動かす境目の値と、その決まり。
// DOM には触らない（テストできるように）。キーは TUI の apps/editor/tui/resize.go と同じ。
//
// - sidebar：サイドバーとその右の境目（サイドバーの幅 px）。値は覚えておき、GUI を起動し直しても残す。
// - tabs：サイドバーの中の、タブの段とその下の境目（#284）。決めるのはタブの段の高さ（サイドバーの高さに対する %）で、下へ動かすと高くなる。値は覚えておく。決めていなければ、元の大きさを上限に中身の高さまで縮む（#634）。元の大きさは設定の [gui.sidebar] tabs-height（無ければ 40）。
// - 右の欄の中の、欄どうしの Pane border（#18）：割合は、Main Window の持つ分割の木にある（desktop/src/features/serve-panes/layouts.ts）。ここは動かすキーだけを決める。
// キー：Tab / Shift+Tab で動かす Pane border を替え、←→（h l）か↑↓（k j）で動かす。縦の Pane border は左右、横の Pane border は上下だけ効く。

import {
  TERM_PADDING_X,
  TERM_SCROLLBAR_WIDTH,
} from "#ui-kit/styles/monoFont.ts";
import { widthForPanes } from "../../panes/tree.ts";
import type { PaneLayout } from "../../infrastructure/rpc/protocol.ts";
import type { KeyValueStore } from "../../features/keyValueStore.ts";

/** 動かせる境目。サイドバーの右（sidebar）と、サイドバーの中の、タブの段とその下の境目（tabs）。 */
export type Border = "sidebar" | "tabs";

/** Pane border の、決めた値。無いものは元の大きさ。 */
export type PaneSizes = Partial<Record<Border, number>>;

/** 元の大きさ。 */
export const DEFAULT_SIZES: Readonly<Record<Border, number>> = {
  sidebar: 300,
  tabs: 40, // サイドバーの高さの %（設定の [gui.sidebar] tabs-height で変えられる）
};

/**
 * 境目ごとの下限と上限。サイドバーの幅の上限は固定の値を持たず（無限）、
 * Window の大きさで決まる上限（sidebarMax）だけが効く（#501）。
 */
export const LIMITS: Readonly<Record<Border, readonly [number, number]>> = {
  sidebar: [200, Number.POSITIVE_INFINITY],
  tabs: [10, 90], // %。native/src/config.rs の TABS_HEIGHT_RANGE と同じ
};

/** キーを 1 回押したときに Pane border が動く量（px）。 */
export const KEY_STEP: Readonly<Record<Border, number>> = {
  sidebar: 20,
  tabs: 5, // %
};

/** 右のターミナルに最低限残す列の数（ペインを分けるときの最小の幅。desktop/src/panes/tree.ts の MIN_COLS・core/server/internal/workspace/place.go の minSplitCols と同じ）。 */
export const MIN_TERM_COLS = 20;
/** 右のターミナルの、字の列の外側の幅（左右の余白と、スクロールバー。coneko-term の fit が幅から引くものと同じ。styles/monoFont.ts）。 */
export const TERM_CHROME_WIDTH = TERM_PADDING_X * 2 + TERM_SCROLLBAR_WIDTH;

/**
 * どのペインも MIN_TERM_COLS 列以上になる、ペインを並べる場所の幅（px。外側のすき間は含まない）。cellWidth は字 1 つの幅、
 * gap はペインのすき間、tree は欄の配置（分けていなければ undefined）。
 * 左右の割合が均等でなければ、いちばん狭いペインで決まる（desktop/src/panes/tree.ts の widthForPanes。ペインの間のすき間も引く）。
 */
function gridMinWidth(
  cellWidth: number,
  gap: number,
  tree?: PaneLayout,
): number {
  return Math.ceil(
    widthForPanes(
      tree,
      Math.ceil(MIN_TERM_COLS * cellWidth) + TERM_CHROME_WIDTH,
      gap,
    ),
  );
}

/**
 * Window の端と、サイドバー・Pane の間（px）。Pane どうしのすき間 gap より広く、Pane の並びを Window の縁から離す（tokens.css の --window-edge）。
 * すき間を無くす設定なら、ここも無くなる。狭くする設定では、すき間の 2 倍までにする。
 */
export const windowEdge = (gap: number): number => Math.min(8, gap * 2);
/** サイドバーと Pane の間（px）。Pane どうしのすき間 gap より、いつも同じだけ広い（tokens.css の --sidebar-gap）。 */
export const sidebarGap = (gap: number): number => gap + 2;
/** Window の幅のうち、サイドバーの幅にも、Pane を並べる場所にも入らない分（layout.css・sidebar.css の余白）。 */
const margins = (gap: number): number => windowEdge(gap) * 2 + sidebarGap(gap);

/** プロキシのパネルを開いている間、パネルが右の欄から取る幅（content/proxy/ProxyPanel.module.css・layout.css の --proxy-panel-w: clamp(280px, 45%, 70%)）の、いちばん狭い幅（px）。 */
export const PROXY_PANEL_MIN_WIDTH = 280;
/** 同じく、パネルが右の欄の幅に対して取る割合（ターミナルに残る割合は 1 から引く）。 */
export const PROXY_PANEL_RATIO = 0.45;

/**
 * サイドバーの幅のほかに、残したい幅（px）。ペイン 1 つずつが 20 列残る幅に、まわりの余白を足す。
 * プロキシのパネルを開いている間は、パネルと、その左のすき間が右の欄の右を取るので、それを引いたあとのターミナルが 20 列残る幅にする。
 */
export function rightMinWidth(
  cellWidth: number,
  gap: number,
  proxyPanel = false,
  tree?: PaneLayout,
): number {
  const term = gridMinWidth(cellWidth, gap, tree);
  const inner = proxyPanel
    ? Math.max(
        term + gap + PROXY_PANEL_MIN_WIDTH,
        Math.ceil((term + gap) / (1 - PROXY_PANEL_RATIO)),
      )
    : term;
  return inner + margins(gap);
}

/**
 * Window の幅 windowWidth で、サイドバーの幅の上限。右のターミナルが MIN_TERM_COLS 列残る幅まで（下限より狭くはならない）。
 * gap はペインのすき間、proxyPanel は、プロキシのパネルを開いているか。tree は、欄の配置（どのペインも 20 列残す）。
 */
export function sidebarMax(
  windowWidth: number,
  cellWidth: number,
  gap: number,
  proxyPanel = false,
  tree?: PaneLayout,
): number {
  return Math.max(
    LIMITS.sidebar[0],
    Math.floor(windowWidth - rightMinWidth(cellWidth, gap, proxyPanel, tree)),
  );
}

const STORAGE_KEY = "shijimi.paneSizes";

/**
 * v を Pane border b の範囲に収め、整数に丸める。max は今の画面で効く上限（Dialog の大きさで決まる。LIMITS より小さいときだけ効く）。
 */
export function clampBorder(b: Border, v: number, max?: number): number {
  const [lo, hi] = LIMITS[b];
  const top = Math.max(lo, Math.min(hi, max ?? hi));
  return Math.min(top, Math.max(lo, Math.round(v)));
}

/** 覚えておいた大きさを読む。壊れていたり範囲外のものは捨てる（前の版が覚えた、今は無い境目の値も捨てる）。 */
export function loadSizes(store: KeyValueStore | undefined): PaneSizes {
  let raw: unknown;
  try {
    const s = store?.getItem(STORAGE_KEY);
    raw = s ? JSON.parse(s) : null;
  } catch {
    return {};
  }
  const out: PaneSizes = {};
  if (typeof raw !== "object" || raw === null) return out;
  for (const b of Object.keys(LIMITS) as Border[]) {
    const v = (raw as Record<string, unknown>)[b];
    if (typeof v !== "number" || !Number.isFinite(v)) continue;
    const [lo, hi] = LIMITS[b];
    if (v >= lo && v <= hi) out[b] = v;
  }
  return out;
}

/** 大きさを覚えておく。書けなくても例外にしない。 */
export function saveSizes(
  store: KeyValueStore | undefined,
  sizes: PaneSizes,
): void {
  try {
    store?.setItem(STORAGE_KEY, JSON.stringify(sizes));
  } catch {
    // 覚えられなくても、今の画面は変わらない
  }
}

/** Pane border b の今の値（決めていなければ fallback、それも無ければ元の大きさ。fallback は設定ファイルで決めた元の大きさ）。 */
export function sizeOf(sizes: PaneSizes, b: Border, fallback?: number): number {
  return sizes[b] ?? fallback ?? DEFAULT_SIZES[b];
}

/** sizes の b を v にしたもの（範囲に収める）。 */
export function withSize(
  sizes: PaneSizes,
  b: Border,
  v: number,
  max?: number,
): PaneSizes {
  return { ...sizes, [b]: clampBorder(b, v, max) };
}

/** Pane border b を元の大きさに戻したもの。 */
export function withoutSize(sizes: PaneSizes, b?: Border): PaneSizes {
  if (!b) return {};
  const { [b]: _, ...rest } = sizes;
  return rest;
}

export {
  directionOf,
  nextBorder,
  resizeAction,
  resizeKeyName,
  type ResizeAction,
} from "../../features/serve-panes/resizeKeys.ts";

/**
 * sizes の動きを当てる。max は今の画面で効く上限。
 * 値が上限を超えていたら（Dialog を狭めたあとなど）上限から動かす（見えない分を動かして反応が無くならないように）。
 */
export function applyMove(
  sizes: PaneSizes,
  border: Border,
  step: number,
  max?: number,
): PaneSizes {
  let cur = sizeOf(sizes, border);
  if (max !== undefined) cur = Math.min(cur, max);
  return withSize(sizes, border, cur + step, max);
}

/** リサイズモードで、欄どうしの Pane border を 1 回のキーで動かす割合（動かす節の幅か高さに対する割合。`kisui pane resize` と同じ値）。 */
export { SPLIT_KEY_STEP } from "../../panes/tree.ts";

const SIDEBAR_OPEN_KEY = "kisui.sidebarOpen";

/** サイドバーが開いているか（リーダーの b で開け閉めする）。覚えていなければ・壊れていれば開いている。 */
export function loadSidebarOpen(store: KeyValueStore | undefined): boolean {
  try {
    return store?.getItem(SIDEBAR_OPEN_KEY) !== "0";
  } catch {
    return true;
  }
}

/** サイドバーの開け閉めを覚えておく。書けなくても例外にしない。 */
export function saveSidebarOpen(
  store: KeyValueStore | undefined,
  open: boolean,
): void {
  try {
    store?.setItem(SIDEBAR_OPEN_KEY, open ? "1" : "0");
  } catch {
    // 覚えられなくても、今の画面は変わらない
  }
}
