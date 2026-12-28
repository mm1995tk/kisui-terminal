import assert from "node:assert/strict";
import { afterEach, beforeEach, it } from "node:test";
import { createRoot } from "solid-js";

import type { Box } from "../features/geometry.ts";
import type { TextSurface } from "./textSurface.ts";
import type { TextView } from "../features/wire.ts";
import { createCaret, type CaretField } from "./createCaret.ts";

const real = {
  requestAnimationFrame: globalThis.requestAnimationFrame,
  cancelAnimationFrame: globalThis.cancelAnimationFrame,
  getComputedStyle: globalThis.getComputedStyle,
};

/** 要素の代わり。場所と、getComputedStyle が返す見た目だけを持つ。 */
function element(
  box: Box,
  style: Partial<CSSStyleDeclaration>,
  wide?: HTMLElement,
): HTMLElement {
  const rect = {
    ...box,
    width: box.right - box.left,
    height: box.bottom - box.top,
  };
  return {
    box,
    style,
    scrollTop: 0,
    getClientRects: () => [rect],
    getBoundingClientRect: () => rect,
    querySelector: () => wide ?? null,
  } as unknown as HTMLElement;
}

/** 次の描画を待っている処理 */
const frames: (() => void)[] = [];
const draw = () => frames.splice(0).forEach((run) => run());

function caret() {
  const calls: unknown[][] = [];
  const view = {
    key: "main",
    edit: { cursors: [{ row: 0, col: 2 }] },
  } as unknown as TextView;
  const surface = {
    seen: { top: 0, left: 0, height: 500, width: 700, gutter: 0 },
    groundOf: (row: number) => `ground of ${row}`,
  } as unknown as TextSurface;
  const at = createRoot(() =>
    createCaret({
      cell: { w: 7, h: 17 },
      boxOf: (el) => (el as unknown as { box: Box }).box,
      text: () => ({
        surface,
        box: () => ({ left: 0, top: 0, right: 700, bottom: 500 }),
      }),
      focused: () => view,
      typing: () => ({
        moveTo: (...a) => calls.push(["moveTo", ...a]),
        cover: (...a) => calls.push(["cover", ...a]),
      }),
    } as Parameters<typeof createCaret>[0]),
  );
  return { at, calls };
}

beforeEach(() =>
  Object.assign(globalThis, {
    requestAnimationFrame: (run: () => void) => frames.push(run),
    cancelAnimationFrame: () => {},
    getComputedStyle: (el: { style: CSSStyleDeclaration }) => el.style,
  }),
);
afterEach(() => Object.assign(globalThis, real));

const BOX = { left: 100, top: 40, right: 300, bottom: 60 };
const START = { left: 114, top: 43, right: 136, bottom: 57 };

/** 全角の字の間が gap の欄。gap が無ければ、全角の字が無い */
function fieldWith(gap?: string): CaretField {
  const wide = gap && element(START, { letterSpacing: gap });
  const start = element(
    START,
    {
      fontFamily: "mono",
      fontSize: "11px",
      fontWeight: "400",
      fontKerning: "none",
      color: "white",
    },
    wide || undefined,
  );
  return {
    box: element(BOX, {
      lineHeight: "20px",
      whiteSpace: "pre",
      overflowWrap: "normal",
    }),
    start: () => start,
  };
}

it("画面の欄に打つ間は、欄の行に、欄の字の見た目で重ねる", () => {
  const { at, calls } = caret();
  at.setCaret(fieldWith("normal"), true);
  draw();
  assert.deepEqual(calls, [
    [
      "cover",
      { x: 100, y: 40, width: 200, height: 20, indent: 14, above: 0 },
      {
        "font-family": "mono",
        "font-size": "11px",
        "font-weight": "400",
        "font-kerning": "none",
        "line-height": "20px",
        "letter-spacing": "normal",
        color: "white",
        "white-space": "pre",
        "overflow-wrap": "normal",
      },
    ],
  ]);
});

it("全角の字の間は、その欄が空ける分だけ空ける", () => {
  const spacing = (gap?: string) => {
    const { at, calls } = caret();
    at.setCaret(fieldWith(gap), true);
    draw();
    return (calls[0]![2] as Record<string, string>)["letter-spacing"];
  };
  assert.equal(spacing("3px"), "3px");
  assert.equal(spacing(), "normal");
});

it("欄が閉じたら、本文のカーソルの行に、その行の地の色で出す", () => {
  const { at, calls } = caret();
  const field = fieldWith();
  at.setCaret(field, true);
  draw();
  at.setCaret(field, false);
  draw();
  assert.deepEqual(calls.at(-1), ["moveTo", 14, 0, "ground of 0"]);
});
