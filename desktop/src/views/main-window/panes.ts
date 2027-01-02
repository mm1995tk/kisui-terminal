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

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { borderToward } = await import("../../panes/tree.ts");
  const { directionOf } =
    await import("../../features/serve-panes/resizeKeys.ts");
  const { nextBorder } =
    await import("../../features/serve-panes/resizeKeys.ts");
  const { resizeAction } =
    await import("../../features/serve-panes/resizeKeys.ts");
  const { resizeKeyName } =
    await import("../../features/serve-panes/resizeKeys.ts");

  function memory(init: Record<string, string> = {}) {
    const m = new Map(Object.entries(init));
    return {
      getItem: (k: string) => m.get(k) ?? null,
      setItem: (k: string, v: string) => void m.set(k, v),
    };
  }

  const key = (k: string, o: Record<string, unknown> = {}) => ({
    key: k,
    ctrlKey: false,
    shiftKey: false,
    altKey: false,
    metaKey: false,
    ...o,
  });

  describe("覚えておく大きさ", () => {
    it("保存したものを読み戻す。壊れた値と範囲外と前の版の Pane border は捨てる", () => {
      const s = memory();
      saveSizes(s, { sidebar: 280 });
      expect(loadSizes(s)).toStrictEqual({ sidebar: 280 });
      expect(
        loadSizes(memory({ "shijimi.paneSizes": "not json" })),
      ).toStrictEqual({});
      expect(
        loadSizes(
          memory({
            "shijimi.paneSizes": JSON.stringify({ sidebar: 10, term: 200 }),
          }),
        ),
      ).toStrictEqual({});
      expect(
        loadSizes(
          memory({
            "shijimi.paneSizes": JSON.stringify({
              sidebar: 400,
              term: 200,
              diff: 30,
            }),
          }),
        ),
      ).toStrictEqual({ sidebar: 400 });
    });

    it("保存できなくても例外にしない", () => {
      const s = {
        getItem: () => {
          throw new Error("blocked");
        },
        setItem: () => {
          throw new Error("blocked");
        },
      };
      expect(loadSizes(s)).toStrictEqual({});
      expect(() => saveSizes(s, {})).not.toThrow();
    });

    it("範囲に収め、元の大きさに戻せる", () => {
      expect(clampBorder("sidebar", 10)).toBe(200);
      expect(clampBorder("sidebar", 9999)).toBe(9999);
      expect(clampBorder("sidebar", 9999, 700)).toBe(700);
      const s = withSize({}, "sidebar", 250.4);
      expect(sizeOf(s, "sidebar")).toBe(250);
      expect(sizeOf({}, "sidebar")).toBe(300);
      expect(withoutSize(s, "sidebar")).toStrictEqual({});
      expect(withoutSize(s)).toStrictEqual({});
    });
  });

  describe("リサイズモードのキー", () => {
    it("←→↑↓（h l k j）は選んでいる Pane border を動かす", () => {
      expect(resizeAction("right")).toStrictEqual({
        kind: "nudge",
        axis: "x",
        sign: 1,
      });
      expect(resizeAction("h")).toStrictEqual({
        kind: "nudge",
        axis: "x",
        sign: -1,
      });
      expect(resizeAction("up")).toStrictEqual({
        kind: "nudge",
        axis: "y",
        sign: -1,
      });
      expect(resizeAction("j")).toStrictEqual({
        kind: "nudge",
        axis: "y",
        sign: 1,
      });
      expect(resizeAction(">")).toStrictEqual({ kind: "none" });
    });

    it("Tab・Shift+Tab は動かす Pane border を替える", () => {
      expect(resizeAction("tab")).toStrictEqual({ kind: "select", step: 1 });
      expect(resizeAction("shift+tab")).toStrictEqual({
        kind: "select",
        step: -1,
      });
    });

    it("= は選んでいる Pane border を戻し、Esc Enter q Cmd+R は出る", () => {
      expect(resizeAction("=")).toStrictEqual({ kind: "reset" });
      for (const k of ["esc", "enter", "q", "mod+r"])
        expect(resizeAction(k)).toStrictEqual({ kind: "exit" });
      expect(resizeAction("x")).toStrictEqual({ kind: "none" });
    });

    it("Tab をキーの名前にする", () => {
      expect(resizeKeyName(key("Tab"))).toBe("tab");
      expect(resizeKeyName(key("Tab", { shiftKey: true }))).toBe("shift+tab");
      expect(resizeKeyName(key("Tab", { ctrlKey: true }))).toBeNull();
    });

    it("KeyboardEvent をキーの名前にする", () => {
      expect(resizeKeyName(key("ArrowLeft"))).toBe("left");
      expect(resizeKeyName(key("Escape"))).toBe("esc");
      expect(resizeKeyName(key("<", { shiftKey: true }))).toBe("<");
      // Mac は Cmd+R、Linux は Ctrl+Shift+R で入る。Alt+R は端末に渡すので名前にしない
      expect(
        resizeKeyName(key("r", { metaKey: true, code: "KeyR" }), true),
      ).toBe("mod+r");
      expect(
        resizeKeyName(
          key("R", { ctrlKey: true, shiftKey: true, code: "KeyR" }),
        ),
      ).toBe("mod+r");
      expect(
        resizeKeyName(key("r", { metaKey: true, code: "KeyR" })),
      ).toBeNull();
      expect(
        resizeKeyName(key("r", { ctrlKey: true, shiftKey: true }), true),
      ).toBeNull();
      expect(
        resizeKeyName(key("r", { altKey: true, code: "KeyR" })),
      ).toBeNull();
      expect(
        resizeKeyName(key("®", { altKey: true, code: "KeyR" }), true),
      ).toBeNull();
      expect(resizeKeyName(key("c", { ctrlKey: true }))).toBeNull();
      expect(resizeKeyName(key("Shift"))).toBeNull();
    });
  });

  describe("動かす", () => {
    it("端を超えない", () => {
      expect(sizeOf(applyMove({}, "sidebar", 20), "sidebar")).toBe(320);
      expect(
        sizeOf(applyMove({ sidebar: 205 }, "sidebar", -20), "sidebar"),
      ).toBe(200);
    });
  });

  describe("今の画面で効く上限", () => {
    it("上限を超えて溜めず、超えた値からも動き出せる", () => {
      expect(
        sizeOf(applyMove({ sidebar: 300 }, "sidebar", 20, 350), "sidebar"),
      ).toBe(320);
      expect(
        sizeOf(applyMove({ sidebar: 340 }, "sidebar", 20, 350), "sidebar"),
      ).toBe(350);
      // 上限を超えて保存されていても、上限から動かす
      expect(
        sizeOf(applyMove({ sidebar: 600 }, "sidebar", -20, 350), "sidebar"),
      ).toBe(330);
      expect(clampBorder("sidebar", 900, 500)).toBe(500);
    });
  });

  describe("サイドバーの開け閉め", () => {
    it("覚えていなければ開いている。閉じたことと開いたことを読み戻す", () => {
      const s = memory();
      expect(loadSidebarOpen(s)).toBe(true);
      saveSidebarOpen(s, false);
      expect(loadSidebarOpen(s)).toBe(false);
      saveSidebarOpen(s, true);
      expect(loadSidebarOpen(s)).toBe(true);
      expect(loadSidebarOpen(memory({ "kisui.sidebarOpen": "x" }))).toBe(true);
      expect(loadSidebarOpen(undefined)).toBe(true);
    });
  });

  describe("タブの段とその下の境目（#284）", () => {
    it("高さの上限は 10〜90% に収め、決めていなければ 40%。設定の値があればそれが元の大きさ", () => {
      expect(sizeOf({}, "tabs")).toBe(40);
      expect(sizeOf({}, "tabs", 25)).toBe(25);
      expect(sizeOf({ tabs: 60 }, "tabs", 25)).toBe(60);
      expect(clampBorder("tabs", 3)).toBe(10);
      expect(clampBorder("tabs", 99)).toBe(90);
      expect(clampBorder("tabs", 33.4)).toBe(33);
    });

    it("1 回のキーで 5% 動き、端を超えない。戻すと元の大きさ（設定の値）", () => {
      expect(sizeOf(applyMove({}, "tabs", 5), "tabs")).toBe(45);
      expect(sizeOf(applyMove({ tabs: 12 }, "tabs", -5), "tabs")).toBe(10);
      expect(sizeOf(applyMove({ tabs: 88 }, "tabs", 5), "tabs")).toBe(90);
      const s = withSize({ sidebar: 280 }, "tabs", 70);
      expect(withoutSize(s, "tabs")).toStrictEqual({ sidebar: 280 });
      expect(sizeOf(withoutSize(s, "tabs"), "tabs", 25)).toBe(25);
    });

    it("覚えて読み戻す。範囲外の値は捨てる", () => {
      const s = memory();
      saveSizes(s, { tabs: 55 });
      expect(loadSizes(s)).toStrictEqual({ tabs: 55 });
      expect(
        loadSizes(memory({ "shijimi.paneSizes": '{"tabs":95}' })),
      ).toStrictEqual({});
    });
  });

  describe("Dialog の大きさで決まる上限（#501）", () => {
    // ペインのすき間
    const gap = 6;
    // まわりの余白：Window の左右の端と、サイドバーと Pane の間
    const edges = windowEdge(gap) * 2 + sidebarGap(gap);

    it("サイドバーと Pane の間は、すき間の設定を変えても、Pane どうしの間より広い", () => {
      for (const g of [0, 6, 40]) expect(sidebarGap(g)).toBe(g + 2);
    });

    it("Window の端の余白は、すき間が無ければ無く、狭ければ 2 倍、ふつうは 8px で、広い設定でも増えない", () => {
      expect([0, 1, 3, 4, 6, 40].map((g) => windowEdge(g))).toStrictEqual([
        0, 2, 6, 8, 8, 8,
      ]);
    });

    it("サイドバーの幅は、右のターミナルが 20 列残るところまで広げられる（640px で止まらない）", () => {
      // 字の幅 7px：20 列は 140px に、余白とスクロールバーの 32px を足した 172px。まわりの余白が付く
      expect(rightMinWidth(7, gap)).toBe(172 + edges);
      expect(sidebarMax(2000, 7, gap)).toBe(2000 - 172 - edges);
      expect(sidebarMax(2000, 7, gap) > 640).toBeTruthy();
      // 字が広ければ、残す幅も広がる
      expect(sidebarMax(2000, 8, gap)).toBe(2000 - rightMinWidth(8, gap));
      // Window の幅の半分の制限は無い
      expect(sidebarMax(1000, 7, gap) > 500).toBeTruthy();
      // すき間が無ければ、Window の端の余白も無い（サイドバーとの間は残る）
      expect(rightMinWidth(7, 0)).toBe(172 + sidebarGap(0));
    });

    it("プロキシのパネルを開いている間は、パネルを引いたあとのターミナルが 20 列残る", () => {
      // 20 列 172px。パネルは右の欄の 45%（いちばん狭くて 280px）で、ターミナルとの間にすき間がある
      expect(rightMinWidth(7, gap, true)).toBe(172 + gap + 280 + edges);
      expect(sidebarMax(2000, 7, gap, true)).toBe(
        2000 - (172 + gap + 280) - edges,
      );
      // 広い欄では 45% のほうが効き、残る 55% が 20 列以上になる
      const inner = rightMinWidth(30, gap, true) - edges;
      expect(inner * 0.55 - gap >= rightMinWidth(30, gap) - edges).toBeTruthy();
      expect(sidebarMax(300, 7, gap, true)).toBe(200);
    });

    it("右の欄を左右に分けているときは、どのペインにも 20 列残す", () => {
      const pane = (id: string): PaneLayout => ({ pane: id });
      const split = (ratio: number): PaneLayout => ({
        dir: "right",
        ratio,
        a: pane("a"),
        b: pane("b"),
      });
      // 1 ペインは 172px。均等な 2 ペインは 172 × 2 に、ペインの間のすき間を足す
      const two = 172 * 2 + gap;
      expect(rightMinWidth(7, gap, false, split(0.5))).toBe(two + edges);
      expect(sidebarMax(2000, 7, gap, false, split(0.5))).toBe(
        2000 - two - edges,
      );
      // 0.7 : 0.3 は、狭い 0.3 の側で決まる
      const uneven = Math.ceil((172 + gap / 2) / 0.3);
      expect(rightMinWidth(7, gap, false, split(0.7))).toBe(uneven + edges);
      expect(uneven > two).toBeTruthy();
      // 上下に分けるだけなら、幅は 1 ペインぶん
      expect(rightMinWidth(7, gap, false, { ...split(0.5), dir: "down" })).toBe(
        172 + edges,
      );
      // プロキシのパネルの分を足す（パネルは 280px 以上で、残るのは右の欄の 55% 以下）
      expect(rightMinWidth(7, gap, true, split(0.5))).toBe(
        Math.ceil((two + gap) / 0.55) + edges,
      );
      expect(rightMinWidth(7, gap, true, split(0.3))).toBe(
        Math.ceil((uneven + gap) / 0.55) + edges,
      );
    });

    it("Dialog が狭くても、下限（200px）より狭くならない", () => {
      expect(sidebarMax(300, 7, gap)).toBe(200);
      expect(sidebarMax(0, 7, gap)).toBe(200);
    });

    it("Window を小さくしたとき、覚えた幅はその Window の上限に収まる", () => {
      const wide = withSize({}, "sidebar", 1200, sidebarMax(2000, 7, gap));
      expect(sizeOf(wide, "sidebar")).toBe(1200);
      // Dialog が狭くなった後に動かすと、その Dialog の上限から動く
      const max = sidebarMax(800, 7, gap);
      expect(sizeOf(applyMove(wide, "sidebar", 20, max), "sidebar")).toBe(max);
    });

    it("覚えておいた大きな値は捨てない", () => {
      const s = memory({
        "shijimi.paneSizes": JSON.stringify({ sidebar: 1200, tabs: 80 }),
      });
      expect(loadSizes(s)).toStrictEqual({ sidebar: 1200, tabs: 80 });
    });
  });

  describe("リサイズモードの h・j・k・l が動かす、フォーカスしているペインの境目", () => {
    // 左に a、右を上下に b（上）と c（下）
    const pane = (id: string): PaneLayout => ({ pane: id });
    const tree: PaneLayout = {
      dir: "right",
      ratio: 0.5,
      a: pane("a"),
      b: { dir: "down", ratio: 0.5, a: pane("b"), b: pane("c") },
    };
    const toward = (id: string, key: string) => {
      const a = resizeAction(key);
      expect(a.kind).toBe("nudge");
      if (a.kind !== "nudge") return undefined;
      return borderToward(tree, id, directionOf(a.axis, a.sign));
    };

    it("キーの向きを、ペインの向きに直す", () => {
      expect(directionOf("x", -1)).toBe("left");
      expect(directionOf("x", 1)).toBe("right");
      expect(directionOf("y", -1)).toBe("up");
      expect(directionOf("y", 1)).toBe("down");
    });

    it("右下のペインは、h で左右の境目、k で上下の境目を動かす（サイドバーではない）", () => {
      // 右下 c：左に面した境目は左右の節（key は右側の先頭の b）、上に面した境目は上下の節（key は c）
      expect(toward("c", "h")).toStrictEqual({ key: "b", sign: -1 });
      expect(toward("c", "k")).toStrictEqual({ key: "c", sign: -1 });
      // 右端・下端なので、l と j は反対側の境目を、その向きへ動かす
      expect(toward("c", "l")).toStrictEqual({ key: "b", sign: 1 });
      expect(toward("c", "j")).toStrictEqual({ key: "c", sign: 1 });
    });

    it("その向きに境目が無いとき、ペインが 1 つだけのときは、何も動かさない", () => {
      expect(toward("a", "j")).toBeUndefined();
      expect(borderToward(pane("a"), "a", "right")).toBeUndefined();
      expect(borderToward(undefined, "a", "right")).toBeUndefined();
    });
  });

  describe("Tab で選ぶ境目", () => {
    const order = [null, "@tabs", "b", "c"];
    it("入った直後（フォーカスしているペインの境目を動かしている間）の Tab・Shift+Tab は、サイドバーの幅を選ぶ", () => {
      expect(nextBorder(order, null, 1, true)).toBeNull();
      expect(nextBorder(order, null, -1, true)).toBeNull();
    });
    it("選んだあとは、順に回る", () => {
      expect(nextBorder(order, null, 1, false)).toBe("@tabs");
      expect(nextBorder(order, "c", 1, false)).toBeNull();
      expect(nextBorder(order, null, -1, false)).toBe("c");
    });
  });
}
