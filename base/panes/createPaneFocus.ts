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
  const has = (ps: readonly PaneContent[], id: string | undefined) =>
    ps.some((p) => p.id === id);
  // この中にキーが向いていたか。Pane が消えるとフォーカスが外れるので、今の Pane に移すため
  let hadFocus = false;
  const focusActive = () => {
    const p = deps.panes().find((x) => x.id === deps.active());
    if (p) focusers.get(p)?.();
  };
  const isLost = (el: Element | null) => !el || el === document.body;
  /**
   * 今の Pane にキーを向け直す。足したばかりの Pane は、開くまでキーを受けないので、届かなければ 2 フレーム後にもう一度向ける
   * （その間に人がほかへ移っていれば、取り戻さない）
   */
  const refocus = () =>
    queueMicrotask(() => {
      const from = document.activeElement;
      const still = () => {
        const el = document.activeElement;
        return el === from || isLost(el);
      };
      focusActive();
      if (!still()) return;
      requestAnimationFrame(() =>
        requestAnimationFrame(() => still() && focusActive()),
      );
    });
  createEffect(
    on(
      () => ({ panes: deps.panes(), active: deps.active() }),
      (now, was) => {
        if (!was || !hadFocus) return;
        const el = document.activeElement;
        const lost = isLost(el);
        if (!lost && !deps.grid().contains(el)) return;
        // 数でなく中身を比べる（消えると同時に、代わりの Pane が入ることがある）
        const gone = was.panes.some((p) => !now.panes.includes(p));
        // 同じ Tab のまま、キーを向ける Pane が、消えて別の Pane になった（消えた Pane は、新しい Pane が描けるまで残っていて、キーも
        // まだそこにあることがある）か、足した・戻した Pane になった
        const moved =
          now.panes.some((p) => was.panes.includes(p)) &&
          now.active !== was.active &&
          (!has(now.panes, was.active) || !has(was.panes, now.active));
        if ((gone && lost) || moved) refocus();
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
