// Pane border のつまみをつかんで動かす仕組み（PaneGrid が使う）。
import { createSignal, type Accessor } from "solid-js";

import { draggedRatio } from "./place.ts";
import type { Bar } from "./border.ts";

/** createBorderDrag が返す持ち物。 */
export interface BorderDrag {
  /** つかんでいる Pane border（border.ts の Bar の key）。光らせる */
  dragging: Accessor<string | undefined>;
  /** つまみを押した（pointerdown） */
  grab: (bar: Bar, e: PointerEvent) => void;
}

/** つまみの持ち物を作る。grid は並びの要素、onBorder は割合を動かす操作（無ければ動かせない）。 */
export function createBorderDrag(deps: {
  grid: () => HTMLElement;
  onBorder: () => ((key: string, ratio: number) => void) | undefined;
}): BorderDrag {
  const [dragging, setDragging] = createSignal<string>();
  function grab(bar: Bar, e: PointerEvent) {
    if (e.button !== 0 || !deps.onBorder()) return;
    const h = e.currentTarget as HTMLElement;
    e.preventDefault();
    h.setPointerCapture(e.pointerId);
    const from = { x: e.clientX, y: e.clientY };
    const el = deps.grid();
    const size = { width: el.clientWidth, height: el.clientHeight };
    setDragging(bar.key);
    const move = (ev: PointerEvent) =>
      deps.onBorder()?.(
        bar.key,
        draggedRatio(bar, size, {
          x: ev.clientX - from.x,
          y: ev.clientY - from.y,
        }),
      );
    const end = () => {
      setDragging(undefined);
      h.removeEventListener("pointermove", move);
      h.removeEventListener("pointerup", end);
      h.removeEventListener("pointercancel", end);
    };
    h.addEventListener("pointermove", move);
    h.addEventListener("pointerup", end);
    h.addEventListener("pointercancel", end);
  }
  return { dragging, grab };
}
