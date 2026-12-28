import { onCleanup } from "solid-js";

import {
  caretSpot,
  fieldSpot,
  type Box,
  type Cell,
} from "../features/geometry.ts";
import type { TextView } from "../features/wire.ts";
import type { EditorUi } from "./context.ts";
import type { Typing } from "./typing.ts";

/** スクロールが止まってから、IME の窓を出す所を合わせるまでの時間（ms）。 */
const CARET_SETTLE_MS = 120;

/** 打つ相手になる、画面の欄。 */
export interface CaretField {
  box: HTMLElement;
  /** 打ちかけの字の始まる所の要素。字の見た目も、これに合わせる */
  start(): HTMLElement;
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
  typing(): Pick<Typing, "moveTo" | "cover">;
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
    o.typing().moveTo(p.x, p.y, t.surface.groundOf(at.row));
  };
  const cover = ({ box, start }: CaretField) => {
    const el = start();
    const [inField, own] = [getComputedStyle(box), getComputedStyle(el)];
    const at = firstLine(el, o.boxOf(el));
    const line = parseFloat(inField.lineHeight) || at.bottom - at.top;
    // 全角の字の間は、等幅の桁にそろえる欄だけが空ける（.ed-wide）
    const wide = el.querySelector(".ed-wide");
    o.typing().cover(fieldSpot(o.boxOf(box), at, box.scrollTop, line), {
      // まとめて書く font は、font-kerning を変えた字では空になる
      "font-family": own.fontFamily,
      "font-size": own.fontSize,
      "font-weight": own.fontWeight,
      "font-kerning": own.fontKerning,
      "line-height": `${line}px`,
      "letter-spacing": wide ? getComputedStyle(wide).letterSpacing : "normal",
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
