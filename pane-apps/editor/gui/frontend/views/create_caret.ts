import { onCleanup } from "solid-js";

import {
  caretSpot,
  fieldSpot,
  type Box,
  type Cell,
} from "../features/geometry.ts";
import type { TextView } from "../../schema/wire.ts";
import type { EditorUi } from "./context.ts";
import type { Typing } from "./typing.ts";

/** スクロールが止まってから、IME の窓を出す所を合わせるまでの時間（ms）。 */
const CARET_SETTLE_MS = 120;

/** 打つ相手になる、画面の欄。 */
export interface CaretField {
  box: HTMLElement;
  /** 打ちかけの字の始まる所の要素。字の見た目も、これに合わせる */
  start(): HTMLElement;
  /** 字を桁にそろえて描く欄か */
  readonly grid: boolean;
}

/** 打ちかけの字と IME の窓を出す所を、キーを受けているカーソルに合わせる。 */
export interface Caret extends Pick<EditorUi, "setCaret"> {
  /** 描き終えた後に測って、合わせる */
  sync(): void;
  /** スクロールの間は測らず、止まってから合わせる */
  syncLater(): void;
}

/** 折り返すことのある字の要素 el の、1 行目の場所。at は el の全体の場所。 */
function firstLine(el: HTMLElement, at: Box): Box {
  const [first, all] = [el.getClientRects()[0], el.getBoundingClientRect()];
  if (!first) return at;
  const left = at.left + first.left - all.left;
  const top = at.top + first.top - all.top;
  return {
    left,
    top,
    right: left + first.width,
    bottom: top + first.height,
  };
}

/** 打つ所を、キーを受けているカーソルに合わせるものを作る。Solid の部品の中で呼ぶ（外れると、待っている合わせ直しをやめる）。 */
export function createCaret(o: {
  cell: Cell;
  boxOf(el: HTMLElement): Box;
  text: EditorUi["text"];
  /** キーを受けている文章 */
  focused(): TextView | undefined;
  typing(): Pick<Typing, "place">;
}): Caret {
  /** キーを受けている入力欄。後のものほど上 */
  const fields: CaretField[] = [];
  const place = () => {
    const field = fields.at(-1);
    if (field) {
      cover(field);
      return;
    }
    const v = o.focused();
    const t = v?.key === undefined ? undefined : o.text(v.key);
    const at = v?.edit?.cursors?.[0];
    if (!t || !at) return;
    const p = caretSpot(at, t.box(), t.surface.seen, o.cell);
    o.typing().place.moveTo(p.x, p.y, t.surface.groundOf(at.row));
  };
  const cover = ({ box, start, grid }: CaretField) => {
    const el = start();
    const [inField, own] = [getComputedStyle(box), getComputedStyle(el)];
    const at = firstLine(el, o.boxOf(el));
    const line = parseFloat(inField.lineHeight) || at.bottom - at.top;
    const spot = fieldSpot(o.boxOf(box), at, box.scrollTop, line);
    o.typing().place.cover(spot, grid, {
      // まとめて書く font は、font-kerning を変えた字では空になる
      "font-family": own.fontFamily,
      "font-size": own.fontSize,
      "font-weight": own.fontWeight,
      "font-kerning": own.fontKerning,
      "line-height": `${line}px`,
      color: own.color,
      "white-space": inField.whiteSpace,
      "overflow-wrap": inField.overflowWrap,
    });
  };

  let frame = 0;
  const sync = () => {
    frame ||= requestAnimationFrame(() => {
      frame = 0;
      place();
    });
  };
  let timer: ReturnType<typeof setTimeout> | undefined;
  onCleanup(() => {
    cancelAnimationFrame(frame);
    clearTimeout(timer);
  });
  return {
    sync,
    syncLater: () => {
      clearTimeout(timer);
      timer = setTimeout(sync, CARET_SETTLE_MS);
    },
    setCaret: (field, on) => {
      const at = fields.indexOf(field);
      if (at >= 0) fields.splice(at, 1);
      if (on) fields.push(field);
      sync();
    },
  };
}

if (import.meta.vitest) {
  const { afterEach, beforeEach, expect, it, vi } = import.meta.vitest;
  const { createRoot } = await import("solid-js");
  type TextSurface = import("./text_surface.ts").TextSurface;

  /** 次の描画を待っている処理 */
  const frames: (() => void)[] = [];
  const draw = () => frames.splice(0).forEach((run) => run());

  beforeEach(() => {
    vi.stubGlobal("requestAnimationFrame", (run: () => void) =>
      frames.push(run),
    );
    vi.stubGlobal("getComputedStyle", (el: HTMLElement) => el.style);
  });
  afterEach(() => vi.unstubAllGlobals());

  /** 要素の代わり。場所と、getComputedStyle が返す見た目だけを持つ。 */
  function element(box: Box, style: Partial<CSSStyleDeclaration>): HTMLElement {
    const width = box.right - box.left;
    const rect = { ...box, width, height: box.bottom - box.top };
    return {
      style,
      scrollTop: 0,
      getClientRects: () => [rect],
      getBoundingClientRect: () => rect,
    } as unknown as HTMLElement;
  }

  /** 本文の 0 行目の桁 2 にカーソルがある画面。placed は、打つ所を動かした先。 */
  function caret() {
    const placed: unknown[][] = [];
    const surface = {
      seen: { top: 0, left: 0, height: 500, width: 700, gutter: 0 },
      groundOf: (row: number) => `ground of ${row}`,
    } as unknown as TextSurface;
    const at = createRoot(() =>
      createCaret({
        cell: { w: 7, h: 17 },
        boxOf: (el: HTMLElement) => el.getBoundingClientRect(),
        text: () => ({
          surface,
          box: () => ({ left: 0, top: 0, right: 700, bottom: 500 }),
        }),
        focused: () => ({
          key: "main",
          edit: { cursors: [{ row: 0, col: 2 }] },
        }),
        typing: () => ({
          place: {
            moveTo: (...a: unknown[]) => placed.push(["moveTo", ...a]),
            cover: (...a: unknown[]) => placed.push(["cover", ...a]),
          },
        }),
      } as unknown as Parameters<typeof createCaret>[0]),
    );
    return { at, placed };
  }

  function field(grid: boolean): CaretField {
    const start = element(
      { left: 114, top: 43, right: 136, bottom: 57 },
      {
        fontFamily: "mono",
        fontSize: "11px",
        fontWeight: "400",
        fontKerning: "none",
        color: "white",
      },
    );
    const box = element(
      { left: 100, top: 40, right: 300, bottom: 60 },
      { lineHeight: "20px", whiteSpace: "pre", overflowWrap: "normal" },
    );
    return { grid, box, start: () => start };
  }

  it.each([false, true])(
    "画面の欄に打つ間は、欄の行に、欄の字の見た目で重ねる（字を桁にそろえて描く欄か：%s）",
    (grid) => {
      const { at, placed } = caret();
      at.setCaret(field(grid), true);
      draw();
      expect(placed).toStrictEqual([
        [
          "cover",
          { x: 100, y: 40, width: 200, height: 20, indent: 14, above: 0 },
          grid,
          {
            "font-family": "mono",
            "font-size": "11px",
            "font-weight": "400",
            "font-kerning": "none",
            "line-height": "20px",
            color: "white",
            "white-space": "pre",
            "overflow-wrap": "normal",
          },
        ],
      ]);
    },
  );

  it("欄が閉じたら、本文のカーソルの行に、その行の地の色で出す", () => {
    const { at, placed } = caret();
    const closing = field(false);
    at.setCaret(closing, true);
    draw();
    at.setCaret(closing, false);
    draw();
    expect(placed.at(-1)).toStrictEqual(["moveTo", 14, 0, "ground of 0"]);
  });
}
