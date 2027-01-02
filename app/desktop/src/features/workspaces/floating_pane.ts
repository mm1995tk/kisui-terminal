// 浮かせた Pane（Floating Pane）。並びから外して、並びの上に重ねて出す。並びと、ほかの操作は tab_panes.ts、場所の計算は panes/float.ts。
// 画面にも Tauri にも触らない。
import {
  batch,
  createEffect,
  createSignal,
  untrack,
  type Accessor,
} from "solid-js";

import type { WorkspaceId } from "../../infrastructure/rpc/protocol.ts";
import { fitFloat, FLOAT_RECT } from "../../panes/float.ts";
import {
  besidePanes,
  keepPanes,
  layoutPanes,
  type PaneLayout,
  type Rect,
} from "../../panes/tree.ts";
import { leafRef } from "./mixed.ts";
import type { Gws, GwsState } from "./model.ts";
import { refKey, type TabRef } from "./refs.ts";
import type { ShownTab } from "./tab_panes.ts";

/** 浮かせた Pane（Floating Pane）。Window の中で、いつも 1 つまで。 */
export interface FloatingPane {
  leaf: string;
  /** 並びの大きさに対する割合 */
  rect: Rect;
  /** 右端に隠しているか */
  hidden: boolean;
}

/** 浮かせた Pane の持ち物を作る。detached は、Detached Window に出している中身か（その Tab では、Pane を浮かせない）。 */
export function createFloatingPane(detached: (ref: TabRef) => boolean) {
  // 木は書き換えない（戻すと、元の場所に戻る）。覚えておくのは、この Window が開いている間だけ
  const [floating, setFloating] = createSignal<FloatingPane>();
  /** 最後に浮かせていた場所。次に浮かせるとき、ここに出す */
  let lastRect = FLOAT_RECT;
  /** 中身 refs の Tab を、Detached Window に出しているか（一部だけでも、Tab 全体を出していると扱う） */
  const away = (refs: readonly TabRef[]) => refs.some(detached);
  /** 中身 refs の Tab の木 whole から、浮かせた Pane を外す。Detached Window では並びの元の場所に出るので、外さない */
  function lift(
    refs: readonly TabRef[],
    whole: PaneLayout | undefined,
    zoomed: boolean,
  ): Pick<ShownTab, "tree" | "whole" | "float"> {
    const f = zoomed || away(refs) ? undefined : floating();
    const tree =
      f && layoutPanes(whole).includes(f.leaf)
        ? keepPanes(whole, (l) => l !== f.leaf)
        : undefined;
    return tree
      ? { tree, whole, float: f }
      : { tree: whole, whole, float: undefined };
  }

  /** 浮かせた Pane の場所と大きさを変える（並びからはみ出さないように収める）。 */
  function setFloatRect(rect: Rect) {
    lastRect = fitFloat(rect);
    setFloating((f) => f && { ...f, rect: lastRect });
  }

  return {
    pane: floating,
    set: setFloating,
    setRect: setFloatRect,
    nextRect: () => lastRect,
    away,
    lift,
  };
}

/** Pane を浮かせる・隠す操作を作る。浮かせた Pane が閉じた・選ばれたときの後始末もする。Solid の所有者の中で呼ぶ。 */
export function createFloatingActions(deps: {
  floating: ReturnType<typeof createFloatingPane>;
  gws: Accessor<GwsState>;
  /** 今出している Tab */
  shown: Accessor<ShownTab | undefined>;
  /** ワークスペースの、中身 key のある Tab */
  tabOf: (g: Gws, key: string) => ShownTab | undefined;
  /** ターミナルのタブの Pane の並び（つながっていなければ undefined） */
  groupOf: (target: string, ws: WorkspaceId) => object | undefined;
  /** 今出している Tab の Pane を、キーを向けている Pane にする */
  activate: (leaf: string) => boolean;
  /** キーを向けている Pane だけを出す・全部を戻す */
  setZoom: (on: boolean) => void;
  /** キーを向けている Pane にキーを向ける */
  focusTerminal: () => void;
}) {
  const { floating, gws, shown, tabOf, activate, setZoom } = deps;

  /** 浮かせた Pane を隠したら、キーを戻す Pane（最後にキーを向けていた、浮いていないもの） */
  let back: string | undefined;
  createEffect(() => {
    const t = shown();
    if (t?.active !== floating.pane()?.leaf) back = t?.active;
  });
  // 隠した Pane にキーが向いたら（ペインの Dialog で選んだ・ほかの Pane が無くなった）、出す
  createEffect(() => {
    const f = shown()?.float;
    if (f?.hidden && shown()?.active === f.leaf)
      floating.set({ ...f, hidden: false });
  });
  // 浮かせた Pane が閉じた・自分だけの Tab に出たら、忘れる。つながっていない間は、まだ分からないので待つ
  createEffect(() => {
    const f = floating.pane();
    if (!f) return;
    const key = leafRef(f.leaf);
    const g = gws().list.find((x) => x.tabs.some((r) => refKey(r) === key));
    const whole = g && tabOf(g, key)?.whole;
    const ref = g?.tabs.find((r) => refKey(r) === key);
    const waiting = ref?.kind === "term" && !deps.groupOf(ref.target, ref.ws);
    const leaves = layoutPanes(whole);
    if (!g || (!waiting && !(leaves.includes(f.leaf) && leaves.length > 1)))
      floating.set(undefined);
  });

  /**
   * Pane leaf を浮かせてキーを向ける。もう浮いていれば、元の場所に戻す。前に浮かせていた Pane は、元の場所に戻る。
   * Tab に Pane が 1 つしか無いか、Detached Window に出していれば false。
   */
  function floatPane(leaf: string): boolean {
    const t = untrack(shown);
    const leaves = layoutPanes(t?.whole);
    if (!t || floating.away(t.refs)) return false;
    if (!leaves.includes(leaf) || leaves.length < 2) return false;
    batch(() => {
      if (t.float?.leaf === leaf) floating.set(undefined);
      else {
        setZoom(false);
        floating.set({ leaf, rect: floating.nextRect(), hidden: false });
      }
      activate(leaf);
    });
    return true;
  }

  /**
   * 浮かせた Pane を右端に隠し、その前にキーを向けていた Pane に戻す。隠していれば、出してキーを向ける。
   * 今出している Tab に、浮かせた Pane が無ければ false。
   */
  function toggleFloat(): boolean {
    const f = untrack(floating.pane);
    const t = untrack(shown);
    const leaves = layoutPanes(t?.whole);
    if (!f || !t || floating.away(t.refs) || !leaves.includes(f.leaf))
      return false;
    if (t.zoomed || f.hidden) {
      setZoom(false);
      batch(() => {
        floating.set({ ...f, hidden: false });
        activate(f.leaf);
      });
    } else {
      const near = besidePanes(t.whole, f.leaf)?.panes[0];
      const to =
        t.active !== f.leaf
          ? undefined
          : back !== undefined && back !== f.leaf && leaves.includes(back)
            ? back
            : near;
      batch(() => {
        if (to !== undefined) activate(to);
        floating.set({ ...f, hidden: true });
      });
    }
    deps.focusTerminal();
    return true;
  }

  return { floatPane, toggleFloat };
}
