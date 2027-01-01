// 浮かせた Pane をつかんで動かす・大きさを変える仕組み（PaneGrid が使う）。
import { fitFloat, sizeFloat } from "./float.ts";
import type { Rect } from "./tree.ts";

/** 押してからこれだけ動いたら、動かし始める（px）。帯を押しただけでは動かさない */
const START = 3;

/** ボタンを離した後の動きが先に届いたとき、離したことが届くのを待つ時間（ms） */
export const RELEASE_MS = 100;

/** window で受けるときの付け方。途中の要素が止めても受ける */
const CAPTURE = { capture: true };

/** 押したら自分の動きをするもの。そこからは、つかんで動かさない */
const PRESSABLE =
  "button, a, input, select, textarea, summary, [role=button], [role=tab], [contenteditable]";

/** createFloatDrag が返す持ち物。 */
export interface FloatDrag {
  /** 帯を押した（pointerdown）。帯の中のボタンや入力欄を押したときは、何もしない */
  move: (e: PointerEvent) => void;
  /** 角のつまみを押した（pointerdown） */
  size: (e: PointerEvent) => void;
}

/** つかんで動かす持ち物を作る。grid は並びの要素、rect は今の場所、onRect は場所を変える操作。 */
export function createFloatDrag(deps: {
  grid: () => HTMLElement;
  rect: () => Rect | undefined;
  onRect: (rect: Rect) => void;
}): FloatDrag {
  function track(
    e: PointerEvent,
    slack: number,
    next: (from: Rect, x: number, y: number) => Rect,
  ) {
    const from = deps.rect();
    if (e.button !== 0 || !from) return;
    const el = e.currentTarget as HTMLElement;
    const grid = deps.grid();
    const [w, h] = [grid.clientWidth || 1, grid.clientHeight || 1];
    let started = slack === 0;
    if (started) el.setPointerCapture(e.pointerId);
    /** ポインタのある所 ev まで動かす */
    const follow = (ev: PointerEvent) => {
      const [x, y] = [ev.clientX - e.clientX, ev.clientY - e.clientY];
      if (!started) {
        if (Math.hypot(x, y) < slack) return;
        started = true;
        el.setPointerCapture(e.pointerId);
      }
      deps.onRect(next(from, x / w, y / h));
    };
    let released: ReturnType<typeof setTimeout> | undefined;
    const move = (ev: PointerEvent) => {
      if (ev.pointerId !== e.pointerId || released !== undefined) return;
      // もう離している。離してすぐなら、離したこと（pointerup）が続けて届く（動きながら離すと、最後の動きが先に届くことがある）。
      // 届かなければ、Window の外で離したなどなので、動かさずに終わる
      if (ev.buttons === 0) released = setTimeout(end, RELEASE_MS);
      else follow(ev);
    };
    const up = (ev: PointerEvent) => {
      if (ev.pointerId !== e.pointerId) return;
      // 最後の動きは、離したことにまとめられて pointermove が来ないことがあるので、離した所まで動かす
      if (ev.type === "pointerup") follow(ev);
      end();
    };
    const end = () => {
      clearTimeout(released);
      window.removeEventListener("pointerdown", end, CAPTURE);
      window.removeEventListener("pointermove", move, CAPTURE);
      window.removeEventListener("pointerup", up, CAPTURE);
      window.removeEventListener("pointercancel", up, CAPTURE);
    };
    // 帯ではなく window で受ける。速く引くと、最初の動きでもうポインタが帯の外にあり、帯には届かないため
    window.addEventListener("pointermove", move, CAPTURE);
    // 次に押したら、前のものは終わっている
    window.addEventListener("pointerdown", end, CAPTURE);
    window.addEventListener("pointerup", up, CAPTURE);
    window.addEventListener("pointercancel", up, CAPTURE);
  }
  return {
    move(e) {
      if ((e.target as Element).closest(PRESSABLE)) return;
      track(e, START, (r, x, y) => fitFloat({ ...r, x: r.x + x, y: r.y + y }));
    },
    size(e) {
      e.preventDefault();
      track(e, 0, sizeFloat);
    },
  };
}
