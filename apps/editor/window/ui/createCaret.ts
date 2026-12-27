import { onCleanup } from "solid-js";

import { caretSpot, type Box, type Cell } from "../features/geometry.ts";
import type { TextView } from "../features/wire.ts";
import type { EditorUi } from "./context.ts";

/** スクロールが止まってから、IME の窓を出す所を合わせるまでの時間（ms）。 */
const CARET_SETTLE_MS = 120;

/** 打ちかけの字と IME の窓を出す所を、キーを受けているカーソルに合わせる。 */
export interface Caret extends Pick<EditorUi, "setCaret"> {
  /** 描き終えた後に測って、合わせる */
  sync(): void;
  /** スクロールの間は測らず、止まってから合わせる */
  syncLater(): void;
}

/** 打つ所を、キーを受けているカーソルに合わせるものを作る。Solid の部品の中で呼ぶ（外れると、待っている合わせ直しをやめる）。 */
export function createCaret(o: {
  cell: Cell;
  boxOf(el: HTMLElement): Box;
  text: EditorUi["text"];
  /** キーを受けている文章 */
  focused(): TextView | undefined;
  /** 打つ所を、画面の左上から (x, y) px へ動かす。like があれば、字の大きさをその要素に合わせる */
  moveTo(x: number, y: number, like?: HTMLElement): void;
}): Caret {
  /** キーを受けている入力欄のカーソル。後のものほど上 */
  const fields: HTMLElement[] = [];
  const place = () => {
    const field = fields.at(-1);
    if (field) {
      const b = o.boxOf(field);
      o.moveTo(b.left, b.top, field);
      return;
    }
    const v = o.focused();
    const t = v?.key === undefined ? undefined : o.text(v.key);
    const at = v?.edit?.cursors?.[0];
    if (!t || !at) return;
    const p = caretSpot(at, t.box(), t.surface.seen, o.cell);
    o.moveTo(p.x, p.y);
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
    setCaret: (el, on) => {
      const at = fields.indexOf(el);
      if (at >= 0) fields.splice(at, 1);
      if (on) fields.push(el);
      sync();
    },
  };
}
