// Detached Window の Terminal tab（#614）の、ペインの操作。Main Window のターミナルの持ち物（controller.ts の Terminals）の
// うち、ターミナルのタブの Dialog（Actions for this tab）が使う口と、リサイズモード（Cmd+R / Ctrl+Shift+R）を、この Window の
// TermGroup から作る。Main Window と同じ決まり（paneMap.ts・grid.ts・resizeKeys.ts）を使い、食い違わないようにする。
// 画面にも Tauri にも触らない。
import { createSignal } from "solid-js";

import type { RotateDir, SplitDir } from "../../infrastructure/rpc/protocol.ts";
import { borderToward, SPLIT_KEY_STEP, type Direction } from "./grid.ts";
import type { TermGroup } from "./group.ts";
import { paneCells } from "./paneMap.ts";
import {
  directionOf,
  nextBorder,
  resizeAction,
  type ResizeAction,
} from "./resizeKeys.ts";

/** createDetachedPanes が返す持ち物。 */
export type DetachedPanes = ReturnType<typeof createDetachedPanes>;

/**
 * この Window のタブのペインの操作を作る。Solid の所有者の中で呼ぶ。
 * group は今のタブのペイン（無ければ undefined。signal として読める）、focusActive はキーを向けているペインにキーを向ける関数。
 */
export function createDetachedPanes(deps: {
  group: () => TermGroup | undefined;
  focusActive: () => void;
}) {
  const { group } = deps;

  // ---- フォーカスしているペインだけを出す（この画面だけで持つ。Main Window の同じ状態とは別） ----
  const [zoomOn, setZoomOn] = createSignal(false);
  const count = () => {
    const g = group();
    return g ? g.list.length + g.extras.length : 0;
  };
  const canZoom = () => count() > 1;
  const zoomed = () => zoomOn() && canZoom();
  /** 出す・戻す（on を省くと切り替える）。ペインが 1 つなら何もしない。 */
  function setZoom(on: boolean | "toggle" = "toggle"): boolean {
    if (!canZoom()) return false;
    const want = on === "toggle" ? !zoomOn() : on;
    setZoomOn(want);
    deps.focusActive();
    return want;
  }

  // ---- ターミナルのタブの Dialog が使う口（controller.ts の Terminals と同じ形） ----
  const panes = () => paneCells(group(), zoomed());
  const paneNeighbor = (id: string, dir: Direction): string | undefined =>
    group()?.neighborOf(dir, id)?.to;
  const swapPane = (id: string, dir: Direction): boolean =>
    group()?.swap(dir, id) ?? false;
  const rotatePanes = (dir: RotateDir): boolean =>
    group()?.rotate(dir) ?? false;
  const canRotate = (): boolean => group()?.canRotate ?? false;
  const closePane = (id: string): boolean => group()?.closePane(id) ?? false;
  async function splitPane(
    dir: SplitDir,
    target?: string,
  ): Promise<string | undefined> {
    // 隠しているペインがあれば先に戻す（足したペインが見えないままになるため）
    setZoomOn(false);
    const g = group();
    if (!g || !(await g.add(dir, target))) return undefined;
    deps.focusActive();
    return g.activeId;
  }
  /** ペイン id にキーを向ける。隠しているペインなら、先に戻す。ペインが無ければ false。 */
  function focusPane(id: string): boolean {
    const g = group();
    if (!g) return false;
    if (g.activeId !== id) setZoomOn(false);
    if (!g.activatePane(id)) return false;
    deps.focusActive();
    return true;
  }

  // ---- リサイズモード（ペインどうしの Pane border だけ。サイドバーなどは、この Window には無い） ----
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

  /** リサイズモードで光らせる Pane border（grid.ts の key）。無ければ undefined。 */
  const litBorder = (): string | undefined => {
    if (!resizing()) return undefined;
    const k = byFocus() ? focusBar() : (picked() ?? undefined);
    return k !== undefined && group()?.bars.some((b) => b.key === k)
      ? k
      : undefined;
  };

  function nudge(a: Extract<ResizeAction, { kind: "nudge" }>) {
    const g = group();
    if (!g) return;
    if (byFocus()) {
      const id = g.activeId;
      if (id === undefined) return;
      const dir = directionOf(a.axis, a.sign);
      const b = borderToward(g.layout, id, dir);
      if (!b) return;
      g.resizeToward(id, dir, 1);
      setFocusBar(b.key);
      return;
    }
    const k = litBorder();
    const bar = k === undefined ? undefined : g.bars.find((b) => b.key === k);
    // 縦の Pane border（右に分けたペインの間）は左右、横の Pane border は上下だけ動かす
    if (bar && (bar.dir === "right") === (a.axis === "x"))
      g.setBorder(bar.key, bar.ratio + a.sign * SPLIT_KEY_STEP);
  }

  /** リサイズモードで key（resizeKeyName の名前）を押した。 */
  function resizeKey(key: string) {
    const a = resizeAction(key);
    const g = group();
    switch (a.kind) {
      case "nudge":
        nudge(a);
        return;
      case "select": {
        const order = (g?.bars ?? []).map((b) => b.key);
        if (order.length === 0) return;
        setPicked(nextBorder(order, litBorder() ?? null, a.step, byFocus()));
        setByFocus(false);
        return;
      }
      case "reset": {
        const k = litBorder();
        // Tab で選ぶまでは、どの境目も選んでいないので何もしない
        if (!byFocus() && k !== undefined) g?.setBorder(k, 0.5);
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

  return {
    zoomed,
    canZoom,
    setZoom,
    panes,
    paneNeighbor,
    swapPane,
    rotatePanes,
    canRotate,
    closePane,
    splitPane,
    focusPane,
    resizing,
    setResizeMode,
    litBorder,
    resizeKey,
  };
}
