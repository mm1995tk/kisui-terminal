// Detached Window の、リサイズモード（Cmd+R / Ctrl+Shift+R。#614）。Pane border の動かし方は Main Window と同じもの
// （workspaces/tab_panes.ts）を使い、キーの決まりも同じ（resize_keys.ts）。サイドバーなど、Pane のほかの境目は、この Window には無い。
// 画面にも Tauri にも触らない。
import { createSignal } from "solid-js";

import { borderToward, SPLIT_KEY_STEP, type Bar } from "../../panes/border.ts";
import type { Direction, PaneLayout } from "../../panes/tree.ts";
import {
  directionOf,
  nextBorder,
  resizeAction,
  type ResizeAction,
} from "./resize_keys.ts";

/** createDetachedPanes が返す持ち物。 */
export type DetachedPanes = ReturnType<typeof createDetachedPanes>;

/** Tab の Pane のうち、リサイズモードが使う部分（workspaces/tab_panes.ts が満たす）。 */
interface ResizablePanes {
  shown: () =>
    | { tree: PaneLayout | undefined; active: string | undefined }
    | undefined;
  bars: () => Bar[];
  setBorder: (key: string, ratio: number) => boolean;
  resizeToward: (pane: string, dir: Direction, steps: number) => boolean;
}

/** この Window の Tab の、リサイズモードを作る。Solid の所有者の中で呼ぶ。focusActive は、キーを向けている Pane にキーを向ける関数。 */
export function createDetachedPanes(deps: {
  panes: ResizablePanes;
  focusActive: () => void;
}) {
  const { panes } = deps;
  const [resizing, setResizing] = createSignal(false);
  // Tab で境目を選ぶまでの間は、h j k l がフォーカスしているペインの、その向きの境目を動かす（Main Window と同じ）
  const [byFocus, setByFocus] = createSignal(true);
  const [picked, setPicked] = createSignal<string | null>(null);
  const [focusBar, setFocusBar] = createSignal<string | undefined>();

  /** リサイズモードに入る・出る。入るたびに、フォーカスしているペインの境目から始める。 */
  function setResizeMode(on: boolean) {
    setResizing(on);
    setByFocus(true);
    setPicked(null);
    setFocusBar(undefined);
  }

  /** リサイズモードで光らせる Pane border（app/desktop/src/panes/border.ts の key）。無ければ undefined。 */
  const litBorder = (): string | undefined => {
    if (!resizing()) return undefined;
    const k = byFocus() ? focusBar() : (picked() ?? undefined);
    return k !== undefined && panes.bars().some((b) => b.key === k)
      ? k
      : undefined;
  };

  function nudge(a: Extract<ResizeAction, { kind: "nudge" }>) {
    if (byFocus()) {
      const t = panes.shown();
      const dir = directionOf(a.axis, a.sign);
      const b =
        t?.active === undefined
          ? undefined
          : borderToward(t.tree, t.active, dir);
      if (!t || t.active === undefined || !b) return;
      panes.resizeToward(t.active, dir, 1);
      setFocusBar(b.key);
      return;
    }
    const k = litBorder();
    const bar = panes.bars().find((b) => b.key === k);
    // 縦の Pane border（右に分けたペインの間）は左右、横の Pane border は上下だけ動かす
    if (bar && (bar.dir === "right") === (a.axis === "x"))
      panes.setBorder(bar.key, bar.ratio + a.sign * SPLIT_KEY_STEP);
  }

  /** リサイズモードで key（resizeKeyName の名前）を押した。 */
  function resizeKey(key: string) {
    const a = resizeAction(key);
    switch (a.kind) {
      case "nudge":
        nudge(a);
        return;
      case "select": {
        const order = panes.bars().map((b) => b.key);
        if (order.length === 0) return;
        setPicked(nextBorder(order, litBorder() ?? null, a.step, byFocus()));
        setByFocus(false);
        return;
      }
      case "reset": {
        const k = litBorder();
        // Tab で選ぶまでは、どの境目も選んでいないので何もしない
        if (!byFocus() && k !== undefined) panes.setBorder(k, 0.5);
        return;
      }
      case "exit":
        setResizeMode(false);
        deps.focusActive();
        return;
      case "none":
        return;
    }
  }

  return { resizing, setResizeMode, litBorder, resizeKey };
}
