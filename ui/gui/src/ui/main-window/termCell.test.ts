import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { describe, it } from "node:test";

import { proposeDimensions } from "coneko-term";

import { layoutRects } from "#base/panes/tree.ts";
import type { PaneLayout } from "../../infrastructure/rpc/protocol.ts";
import { TERM_PADDING_X, TERM_SCROLLBAR_WIDTH } from "../styles/monoFont.ts";
import {
  MIN_TERM_COLS,
  PROXY_PANEL_MIN_WIDTH,
  PROXY_PANEL_RATIO,
  PLATE_BETWEEN,
  PLATE_PAD,
  rightMinWidth,
  WINDOW_EDGE,
  sidebarMax,
  TERM_CHROME_WIDTH,
} from "./panes.ts";
import {
  cellWidthFromAdvances,
  reportTermCellWidth,
  termCellWidth,
} from "./termCell.ts";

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
    assert.equal(
      cellWidthFromAdvances(() => 6.6, 1),
      7,
    );
    // dpr 2：13.2 デバイスピクセルを 14 に切り上げ、CSS ピクセルで 7
    assert.equal(
      cellWidthFromAdvances(() => 13.2, 2),
      7,
    );
    // 広い字があれば、そちらで決まる。測れない字（NaN）は飛ばす
    assert.equal(
      cellWidthFromAdvances((c) => (c === "W" ? 9 : c === "a" ? NaN : 6), 1),
      9,
    );
  });

  it("測れなければ undefined", () => {
    assert.equal(
      cellWidthFromAdvances(() => NaN, 1),
      undefined,
    );
    assert.equal(
      cellWidthFromAdvances(() => 7, 0),
      undefined,
    );
  });
});

describe("サイドバーの幅の上限と、ターミナルの列の数（#501）", () => {
  it("字の列の外側の幅は、terminal.css の余白とスクロールバーの幅と同じ", () => {
    const css = readFileSync(
      new URL("../../../../../apps/terminal/ui/terminal.css", import.meta.url),
      "utf8",
    );
    const m = /\.terminal-host\s*\{[^}]*?margin:\s*(\d+)px\s+(\d+)px/.exec(css);
    assert.ok(m, ".terminal-host の margin が見つからない");
    assert.equal(Number(m[2]), TERM_PADDING_X);
    assert.equal(TERM_CHROME_WIDTH, TERM_PADDING_X * 2 + TERM_SCROLLBAR_WIDTH);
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
            // サイドバーの幅と、ペインを並べる場所のほかに、2 枚の面のまわりの余白がある（layout.css）
            const margins =
              Math.min(WINDOW_EDGE, gap) * 2 + PLATE_BETWEEN + PLATE_PAD * 2;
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
              assert.ok(
                dims && dims.cols >= MIN_TERM_COLS,
                `${name} ${id} dpr=${dpr} 字=${cell} Window=${windowWidth} パネル=${proxyPanel} すき間=${gap}：${dims?.cols} 列`,
              );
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
    assert.notEqual(before, 7.5);
    reportTermCellWidth(7.5);
    assert.equal(termCellWidth(), 7.5);
    reportTermCellWidth(Number.NaN);
    reportTermCellWidth(0);
    reportTermCellWidth(-3);
    assert.equal(termCellWidth(), 7.5);
    // 字体や dpr が変わって測り直した値が知らされたら、それに替わる
    reportTermCellWidth(8);
    assert.equal(termCellWidth(), 8);
  });
});
