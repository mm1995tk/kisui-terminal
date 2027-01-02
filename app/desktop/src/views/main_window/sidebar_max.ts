// サイドバーの幅の上限（#501）。Window の幅から、右の欄（Pane の並びと、プロキシのパネル）に残す幅と、まわりの余白を引いて決める。
// DOM には触らない（字の幅は term_cell.ts が測って渡す）。
import {
  TERM_PADDING_X,
  TERM_SCROLLBAR_WIDTH,
} from "#support/ui/styles/mono_font.ts";
import type { PaneLayout } from "../../infrastructure/rpc/protocol.ts";
import { widthForPanes } from "../../panes/tree.ts";
import { LIMITS } from "./panes.ts";

/** 右のターミナルに最低限残す列の数（ペインを分けるときの最小の幅。app/desktop/src/panes/tree.ts の MIN_COLS・app/core/server/internal/workspace/place.go の minSplitCols と同じ）。 */
const MIN_TERM_COLS = 20;
/** 右のターミナルの、字の列の外側の幅（左右の余白と、スクロールバー。coneko-term の fit が幅から引くものと同じ。styles/mono_font.ts）。 */
const TERM_CHROME_WIDTH = TERM_PADDING_X * 2 + TERM_SCROLLBAR_WIDTH;

/**
 * どのペインも MIN_TERM_COLS 列以上になる、ペインを並べる場所の幅（px。外側のすき間は含まない）。cellWidth は字 1 つの幅、
 * gap はペインのすき間、tree は欄の配置（分けていなければ undefined）。
 * 左右の割合が均等でなければ、いちばん狭いペインで決まる（app/desktop/src/panes/tree.ts の widthForPanes。ペインの間のすき間も引く）。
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

/** プロキシのパネルを開いている間、パネルが右の欄から取る幅（content/proxy/proxy_panel.module.css・layout.css の --proxy-panel-w: clamp(280px, 45%, 70%)）の、いちばん狭い幅（px）。 */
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

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { proposeDimensions } = await import("coneko-term");
  const { layoutRects } = await import("../../panes/tree.ts");

  const split = (
    dir: "right" | "down",
    ratio: number,
    a: PaneLayout = { pane: "a" },
    b: PaneLayout = { pane: "b" },
  ): PaneLayout => ({ dir, ratio, a, b });

  it("Window の端の余白は、すき間が無ければ無く、狭ければ 2 倍、ふつうは 8px。サイドバーとの間は、いつも Pane どうしの間より広い", () => {
    const gaps = [0, 1, 3, 4, 6, 40];
    expect(gaps.map(windowEdge)).toStrictEqual([0, 2, 6, 8, 8, 8]);
    expect(gaps.map((g) => sidebarGap(g) - g)).toStrictEqual(gaps.map(() => 2));
  });

  describe("右に残す幅", () => {
    const gap = 6;
    // 字の幅 7px：20 列は 140px に、余白とスクロールバーの 32px を足した 172px
    const one = 172;
    /** まわりの余白を除いた、右の欄に残す幅 */
    const inner = (proxyPanel: boolean, tree?: PaneLayout) =>
      rightMinWidth(7, gap, proxyPanel, tree) - margins(gap);

    it("20 列ぶんにまわりの余白を足す。字が広ければ広がり、すき間が無くてもサイドバーとの間は残る", () => {
      expect(rightMinWidth(7, gap)).toBe(one + 8 * 2 + 8);
      expect(rightMinWidth(8, gap)).toBe(one + 20 + 8 * 2 + 8);
      expect(rightMinWidth(7, 0)).toBe(one + 2);
    });

    it("左右に分けていれば、いちばん狭い Pane で決まる。上下に分けても変わらない", () => {
      expect(inner(false, split("right", 0.5))).toBe(one * 2 + gap);
      expect(inner(false, split("right", 0.7))).toBe(
        Math.ceil((one + gap / 2) / 0.3),
      );
      expect(inner(false, split("down", 0.5))).toBe(one);
    });

    it("プロキシのパネルを開いている間は、パネル（右の欄の 45%、狭くても 280px）と、その左のすき間を足す", () => {
      expect(inner(true)).toBe(one + gap + 280);
      expect(inner(true, split("right", 0.5))).toBe(
        Math.ceil((one * 2 + gap + gap) / 0.55),
      );
    });
  });

  describe("サイドバーの幅の上限", () => {
    it("右に残す幅のほかは、全部広げられる。狭い Window でも、下限より狭くならない", () => {
      // 前にあった 640px と、Window の幅の半分の制限は無い
      expect(sidebarMax(2000, 7, 6)).toBe(2000 - rightMinWidth(7, 6));
      expect([sidebarMax(300, 7, 6), sidebarMax(0, 7, 6)]).toStrictEqual([
        200, 200,
      ]);
    });

    const three = split("right", 0.5, { pane: "b" }, { pane: "c" });
    it.each<[string, PaneLayout | undefined]>([
      ["分けていない", undefined],
      ["左右に 2 つ（均等）", split("right", 0.5)],
      ["左右に 2 つ（0.3）", split("right", 0.3)],
      ["左右に 2 つ（0.8）", split("right", 0.8)],
      ["上下に 2 つ", split("down", 0.5)],
      ["左右に 3 つ", split("right", 0.4, { pane: "a" }, three)],
      [
        "左右の中で上下",
        split("right", 0.5, split("down", 0.5), { pane: "c" }),
      ],
    ])(
      "上限まで広げても、どの Pane も coneko-term の fit で 20 列以上になる：%s",
      (_, tree) => {
        for (const windowWidth of [800, 1024, 1440])
          for (const gap of [0, 8, 40])
            for (const proxyPanel of [false, true])
              for (const dpr of [1, 2, 3])
                for (let n = 5 * dpr; n <= 14 * dpr; n++) {
                  const cellWidth = n / dpr;
                  // 下限で止まって、右の欄が足りない Window は除く
                  const need = rightMinWidth(cellWidth, gap, proxyPanel, tree);
                  if (windowWidth - LIMITS.sidebar[0] < need) continue;
                  const right =
                    windowWidth -
                    sidebarMax(windowWidth, cellWidth, gap, proxyPanel, tree) -
                    margins(gap);
                  // パネルの幅は layout.css の clamp(280px, 45%, 70%)
                  const panel = Math.max(
                    PROXY_PANEL_MIN_WIDTH,
                    PROXY_PANEL_RATIO * right,
                  );
                  const panes = proxyPanel ? right - gap - panel : right;
                  for (const r of layoutRects(tree ?? { pane: "a" }).values()) {
                    // すき間は、隣のある辺から半分ずつ引く
                    const sides =
                      (r.x > 0 ? 1 : 0) + (r.x + r.w < 0.999 ? 1 : 0);
                    const width =
                      r.w * panes - (sides * gap) / 2 - TERM_PADDING_X * 2;
                    const dims = proposeDimensions({
                      width,
                      height: 400,
                      cellWidth,
                      cellHeight: 15,
                      scrollbarWidth: TERM_SCROLLBAR_WIDTH,
                    });
                    expect(
                      dims?.cols,
                      `Window=${windowWidth} 字=${cellWidth} すき間=${gap} パネル=${proxyPanel}`,
                    ).toBeGreaterThanOrEqual(MIN_TERM_COLS);
                  }
                }
      },
    );
  });
}
