// 並びの中で、キーを向ける先を持つ仕組み（PaneGrid が使う）。
import { createEffect, on, type Accessor } from "solid-js";

import type { PaneContent } from "./app.ts";

/** createPaneFocus が返す持ち物。 */
export interface PaneFocus {
  /** キーを向けている Pane の中身に、キーを向ける */
  focusActive: () => void;
  /** Pane の中身から、キーを受ける関数を受け取る。undefined で外す */
  register: (p: PaneContent, focus: (() => void) | undefined) => void;
  /** 並びの要素に付ける操作 */
  on: {
    mouseDown: (e: MouseEvent) => void;
    focusIn: () => void;
    focusOut: (e: FocusEvent) => void;
  };
}

/** キーの行き先の持ち物を作る。grid は並びの要素、panes は出している Tab の Pane、active はキーを向けている Pane の id。 */
export function createPaneFocus(deps: {
  grid: () => HTMLElement;
  panes: Accessor<readonly PaneContent[]>;
  active: Accessor<string | undefined>;
}): PaneFocus {
  const focusers = new Map<PaneContent, () => void>();
  // この中にキーが向いていたか。Pane が消えるとフォーカスが外れるので、今の Pane に移すため
  let hadFocus = false;
  const focusActive = () => {
    const p = deps.panes().find((x) => x.id === deps.active());
    if (p) focusers.get(p)?.();
  };
  createEffect(
    on(
      () => deps.panes().length,
      (n, prev) => {
        if (prev === undefined || n >= prev || !hadFocus) return;
        if (deps.grid().contains(document.activeElement)) return;
        queueMicrotask(focusActive);
      },
    ),
  );
  return {
    focusActive,
    register: (p, focus) =>
      void (focus ? focusers.set(p, focus) : focusers.delete(p)),
    on: {
      mouseDown(e) {
        // Pane の外（描けるまで隠している Pane と、前の Tab から残している Pane は押せないので、そこも含む）を
        // 押しても、キーの行き先を外さず、今の Pane に向ける
        if (e.target !== deps.grid()) return;
        e.preventDefault();
        focusActive();
      },
      focusIn: () => void (hadFocus = true),
      focusOut(e) {
        const to = e.relatedTarget as Node | null;
        if (to && !deps.grid().contains(to)) hadFocus = false;
      },
    },
  };
}
