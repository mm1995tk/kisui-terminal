// ターミナルの字 1 つの幅（px）。サイドバーの幅の上限（右のターミナルが 20 列残るところまで。panes.ts の sidebarMax）を、ピクセルに直すのに使う。
//
// ターミナルの列の数は coneko-term が決める（Terminal.fit）。その字の幅は、ASCII の印字できる字（0x20〜0x7e）のうち
// いちばん広い送り幅を、デバイスピクセルで切り上げた整数（÷ devicePixelRatio で CSS ピクセル）。ここの上限が列の数とずれないよう、
// 開いているターミナルがあればその実際の字の幅（reportTermCellWidth で TerminalView が知らせる）を使い、
// まだ無いときは同じ式（measuredCellWidth）で測る。canvas の "W" の幅をそのまま使うと、切り上げの分だけ狭く見積もって 18 列で止まる（#501）。

import { createSignal } from "solid-js";

import { MONO_FONT_FAMILY, TERM_FONT_SIZE } from "#ui-kit/styles/monoFont.ts";
import type { PaneLayout } from "../../infrastructure/rpc/protocol.ts";

/** 測れないとき（canvas が無い環境）の、11px の等幅の字のおよその幅。 */
const FALLBACK_CELL_WIDTH = 7;

/** ASCII の印字できる字（0x20〜0x7e。coneko-term の PRINTABLE_ASCII と同じ）。 */
const PRINTABLE_ASCII = Array.from({ length: 0x7f - 0x20 }, (_, i) =>
  String.fromCharCode(0x20 + i),
);

/**
 * 字の幅の測り方（coneko-term の CanvasRenderer.measure と同じ）。advance は字 1 つの送り幅（デバイスピクセル）を返す関数、
 * dpr は devicePixelRatio。いちばん広い送り幅を切り上げ、dpr で割った CSS ピクセルの幅。測れなければ undefined。
 */
export function cellWidthFromAdvances(
  advance: (ch: string) => number,
  dpr: number,
): number | undefined {
  const widest = Math.max(
    0,
    ...PRINTABLE_ASCII.map(advance).filter(Number.isFinite),
  );
  const device = Math.ceil(widest - 1e-6);
  if (!(device > 0) || !(dpr > 0)) return undefined;
  return device / dpr;
}

/** 開いているターミナルの実際の字の幅（CSS ピクセル）。無ければ undefined。 */
const [live, setLive] = createSignal<number | undefined>(undefined);

/** 開いたターミナルの実際の字の幅を知らせる（coneko-term の cellSize().width）。以後の termCellWidth はこれを返す。 */
export function reportTermCellWidth(width: number): void {
  if (Number.isFinite(width) && width > 0) setLive(width);
}

let cached: number | undefined;

/** coneko-term と同じ式で測った字の幅。一度測ったら覚える（字体が読めていないとき・測れないときは覚えない）。 */
function measuredCellWidth(): number {
  if (cached !== undefined) return cached;
  try {
    const ctx = document.createElement("canvas").getContext("2d");
    if (!ctx) return FALLBACK_CELL_WIDTH;
    const dpr = window.devicePixelRatio || 1;
    ctx.font = `${TERM_FONT_SIZE * dpr}px ${MONO_FONT_FAMILY}`;
    const w = cellWidthFromAdvances((t) => ctx.measureText(t).width, dpr);
    if (w === undefined) return FALLBACK_CELL_WIDTH;
    // 字体が読めていないと、並びの次の字体で測った幅が返る。覚えるのは、読めてから
    if (document.fonts?.check(ctx.font)) cached = w;
    return w;
  } catch {
    return FALLBACK_CELL_WIDTH;
  }
}

/** 字 1 つの幅（px）。開いているターミナルの実際の値があればそれ、無ければ同じ式で測った値。 */
export function termCellWidth(): number {
  return live() ?? measuredCellWidth();
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const assert: typeof import("vitest").assert = import.meta.vitest.assert;
  const { readFileSync } = await import("node:fs");
  const { proposeDimensions } = await import("coneko-term");
  const { layoutRects } = await import("../../panes/tree.ts");
  const { TERM_PADDING_X, TERM_SCROLLBAR_WIDTH } =
    await import("#ui-kit/styles/monoFont.ts");
  const {
    MIN_TERM_COLS,
    PROXY_PANEL_MIN_WIDTH,
    PROXY_PANEL_RATIO,
    rightMinWidth,
    sidebarGap,
    windowEdge,
    sidebarMax,
    TERM_CHROME_WIDTH,
  } = await import("./panes.ts");

  const pane = (id: string): PaneLayout => ({ pane: id });
  const split = (
    dir: "right" | "down",
    ratio: number,
    a: PaneLayout,
    b: PaneLayout,
  ): PaneLayout => ({ dir, ratio, a, b });

  const LAYOUTS: Record<string, PaneLayout | undefined> = {
    分けていない: undefined,
    "左右に 2 つ（均等）": split("right", 0.5, pane("a"), pane("b")),
    "左右に 2 つ（0.3）": split("right", 0.3, pane("a"), pane("b")),
    "左右に 2 つ（0.8）": split("right", 0.8, pane("a"), pane("b")),
    "上下に 2 つ": split("down", 0.5, pane("a"), pane("b")),
    "左右に 3 つ": split(
      "right",
      0.4,
      pane("a"),
      split("right", 0.5, pane("b"), pane("c")),
    ),
    左右の中で上下: split(
      "right",
      0.5,
      split("down", 0.5, pane("a"), pane("b")),
      pane("c"),
    ),
  };

  describe("字の幅（coneko-term の CanvasRenderer.measure と同じ式）", () => {
    it("いちばん広い送り幅を、デバイスピクセルで切り上げて dpr で割る", () => {
      // 11px の JetBrains Mono の送り幅は 6.6px。切り上げて 7px（"W" の幅 6.6 のままでは 18 列で止まる）
      expect(cellWidthFromAdvances(() => 6.6, 1)).toBe(7);
      // dpr 2：13.2 デバイスピクセルを 14 に切り上げ、CSS ピクセルで 7
      expect(cellWidthFromAdvances(() => 13.2, 2)).toBe(7);
      // 広い字があれば、そちらで決まる。測れない字（NaN）は飛ばす
      expect(
        cellWidthFromAdvances((c) => (c === "W" ? 9 : c === "a" ? NaN : 6), 1),
      ).toBe(9);
    });

    it("測れなければ undefined", () => {
      expect(cellWidthFromAdvances(() => NaN, 1)).toBeUndefined();
      expect(cellWidthFromAdvances(() => 7, 0)).toBeUndefined();
    });
  });

  describe("サイドバーの幅の上限と、ターミナルの列の数（#501）", () => {
    it("字の列の外側の幅は、terminal.css の余白とスクロールバーの幅と同じ", () => {
      const css = readFileSync("apps/terminal/ui/views/terminal.css", "utf8");
      const m = /\.terminal-host\s*\{[^}]*?margin:\s*(\d+)px\s+(\d+)px/.exec(
        css,
      );
      assert(m, ".terminal-host の margin が見つからない");
      expect(Number(m[2])).toBe(TERM_PADDING_X);
      expect(TERM_CHROME_WIDTH).toBe(TERM_PADDING_X * 2 + TERM_SCROLLBAR_WIDTH);
    });

    for (const [name, tree] of Object.entries(LAYOUTS)) {
      it(`上限いっぱいまで広げても、どのペインも coneko-term の fit で ${MIN_TERM_COLS} 列以上になる：${name}`, () => {
        for (const dpr of [1, 2, 3]) {
          for (let adv = 5; adv <= 14; adv += 0.35) {
            const cell = cellWidthFromAdvances(() => adv * dpr, dpr)!;
            for (const [windowWidth, proxyPanel, gap] of [
              800, 1024, 1440,
            ].flatMap((w) =>
              [0, 8, 40].flatMap(
                (g) =>
                  [
                    [w, false, g],
                    [w, true, g],
                  ] as const,
              ),
            )) {
              // サイドバーの幅と、ペインを並べる場所のほかに、まわりの余白がある（layout.css）
              const margins = windowEdge(gap) * 2 + sidebarGap(gap);
              const rightPane =
                windowWidth -
                sidebarMax(windowWidth, cell, gap, proxyPanel, tree) -
                margins;
              // 上限は下限（200px）で止まるので、右の欄が足りるときだけ確かめる
              if (
                rightPane + margins <
                rightMinWidth(cell, gap, proxyPanel, tree)
              )
                continue;
              // プロキシのパネルは右の欄の右を取る（layout.css の clamp(280px, 45%, 70%)）。すき間を空けた残りがターミナル
              const right = proxyPanel
                ? rightPane -
                  gap -
                  Math.max(
                    PROXY_PANEL_MIN_WIDTH,
                    Math.min(PROXY_PANEL_RATIO * rightPane, 0.7 * rightPane),
                  )
                : rightPane;
              for (const [id, r] of layoutRects(tree ?? pane("p"))) {
                // 欄の間のすき間は、内側の辺の半分ずつを欄から引く
                const left = r.x > 0 ? gap / 2 : 0;
                const rightEdge = r.x + r.w < 1 - 1e-9 ? gap / 2 : 0;
                const w = r.w * right - left - rightEdge;
                const dims = proposeDimensions({
                  width: w - TERM_PADDING_X * 2,
                  height: 400,
                  cellWidth: cell,
                  cellHeight: 15,
                  scrollbarWidth: TERM_SCROLLBAR_WIDTH,
                });
                expect(
                  dims && dims.cols >= MIN_TERM_COLS,
                  `${name} ${id} dpr=${dpr} 字=${cell} Window=${windowWidth} パネル=${proxyPanel} すき間=${gap}：${dims?.cols} 列`,
                ).toBeTruthy();
              }
            }
          }
        }
      });
    }
  });

  describe("開いているターミナルの実際の字の幅（#501）", () => {
    it("知らせた字の幅を、式で測った値より優先して返す。数でない値・0 は無視する", () => {
      // node には canvas が無いので、知らせる前は測れない場合の見積もり
      const before = termCellWidth();
      expect(before).not.toBe(7.5);
      reportTermCellWidth(7.5);
      expect(termCellWidth()).toBe(7.5);
      reportTermCellWidth(Number.NaN);
      reportTermCellWidth(0);
      reportTermCellWidth(-3);
      expect(termCellWidth()).toBe(7.5);
      // 字体や dpr が変わって測り直した値が知らされたら、それに替わる
      reportTermCellWidth(8);
      expect(termCellWidth()).toBe(8);
    });
  });
}
