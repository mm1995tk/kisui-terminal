// 浮かせた Pane をつかんで動かす・大きさを変える仕組み（PaneGrid が使う）。
import { fitFloat, sizeFloat } from "./float.ts";
import type { Rect } from "./tree.ts";

/** 押してからこれだけ動いたら、動かし始める（px）。帯を押しただけでは動かさない */
const START = 3;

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
    const move = (ev: PointerEvent) => {
      const [x, y] = [ev.clientX - e.clientX, ev.clientY - e.clientY];
      if (!started) {
        if (Math.hypot(x, y) < slack) return;
        started = true;
        el.setPointerCapture(e.pointerId);
      }
      deps.onRect(next(from, x / w, y / h));
    };
    const end = () => {
      el.removeEventListener("pointermove", move);
      el.removeEventListener("pointerup", end);
      el.removeEventListener("pointercancel", end);
      el.removeEventListener("pointerleave", leave);
    };
    // 動かし始める前にポインタが外へ出たら、離したことが届かないので、やめる
    const leave = () => {
      if (!started) end();
    };
    el.addEventListener("pointermove", move);
    el.addEventListener("pointerup", end);
    el.addEventListener("pointercancel", end);
    el.addEventListener("pointerleave", leave);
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
