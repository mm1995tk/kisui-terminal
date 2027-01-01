// 並びの中で、キーを向ける先を持つ仕組み（PaneGrid が使う）。
import { createEffect, on, onCleanup, untrack, type Accessor } from "solid-js";

import type { PaneContent } from "./app.ts";

/** createPaneFocus が返す持ち物。 */
export interface PaneFocus {
  /** キーを向けている Pane の中身に、キーを向ける。中身がまだ、キーを受ける関数を渡していなければ、向けずに偽を返す */
  focusActive: () => boolean;
  /** Pane の中身から、キーを受ける関数を受け取る。undefined で外す */
  register: (p: PaneContent, focus: (() => void) | undefined) => void;
  /** 並びの要素に付ける操作 */
  on: {
    mouseDown: (e: MouseEvent) => void;
    focusIn: () => void;
    focusOut: (e: FocusEvent) => void;
  };
}

/** 後から開く Pane が、キーを受けるのを待つ、いちばん長いフレームの数（約 10 秒） */
const REFOCUS_FRAMES = 600;

/** 今出ている並びの、holdKeys の答え方 */
const grids = new Set<(from: Element | null) => () => boolean>();

/** 開いている Dialog の数。ほかの Dialog がまだ出ている間は、Pane にキーを向けない（最後の Dialog が閉じるときに向ける） */
let dialogs = 0;

/**
 * Dialog が開くときに呼ぶ。from は、開く前にキーがあった要素（どこにも無ければ body）。返す関数を、閉じるときに 1 回呼ぶ。
 * 閉じるときに、from へ戻すと枠とキーがずれるなら（開いている間に、キーを向ける Pane が替わった・from が消えた）、並びが今の Pane に
 * キーを向けて、真を返す。そのときは、呼んだ側は from に戻さない。偽なら、呼んだ側が from に戻す。
 * from がサイドバーなど並びの外にあれば、Pane が替わっていても偽を返す。
 */
export function holdKeys(from: Element | null): () => boolean {
  dialogs++;
  const takes = [...grids].map((hold) => hold(from));
  return () => {
    dialogs--;
    return takes.some((take) => take());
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
  /** この中で最後にキーを受けた要素と、そのとき、キーを向けていた Pane の id */
  let last: { at: Element | null; pane: string | undefined } | undefined;
  /** 要素 el が、今の Pane でない Pane の、最後にキーを受けた要素か */
  const inOther = (el: Element | null) =>
    last !== undefined &&
    last.at === el &&
    last.pane !== untrack(() => deps.active());
  /** 閉じた Dialog から受けたキーを、まだどの Pane にも向けていない */
  let owed = false;
  const focusActive = () => {
    const p = deps.panes().find((x) => x.id === deps.active());
    if (!p) return false;
    const focus = focusers.get(p);
    focus?.();
    // 中身がまだキーを受けない（ページを開いている途中など）なら、前の Pane からキーを外す。残すと、打った字が、枠の無い Pane に入る
    const el = document.activeElement;
    if (el instanceof HTMLElement && inOther(el)) el.blur();
    return focus !== undefined;
  };
  const isLost = (el: Element | null) => !el || el === document.body;
  /** refocus を呼んだ回数。後から呼ばれたら、前の呼び出しの待ちをやめる */
  let turn = 0;
  let disposed = false;
  /** 今の Pane が、中身が開くまでキーを受けないもの（ターミナルと App）か */
  const opensLater = () =>
    untrack(deps.panes).find((p) => p.id === untrack(deps.active))
      ?.drawsLater === true;
  /**
   * 今の Pane にキーを向け直す。足したばかりの Pane は、開くまでキーを受けないので、届かなければ 2 フレーム後にもう一度向ける。
   * それでも届かず、今の Pane が後から開くものなら、REFOCUS_FRAMES まで 1 フレームごとに向ける（その間に人がほかへ移っていれば、
   * 取り戻さない）
   */
  const refocus = () => {
    const mine = ++turn;
    queueMicrotask(() => {
      const from = document.activeElement;
      const still = () => {
        const el = document.activeElement;
        return mine === turn && !disposed && (el === from || isLost(el));
      };
      const retry = (left: number) => {
        if (!still()) return;
        focusActive();
        if (left > 0 && isLost(document.activeElement) && opensLater())
          requestAnimationFrame(() => retry(left - 1));
        // ページ（子の webview）は、キーを受けても focusIn が来ない
        else owed = false;
      };
      focusActive();
      if (!still()) return;
      requestAnimationFrame(() =>
        requestAnimationFrame(() => retry(REFOCUS_FRAMES)),
      );
    });
  };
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
        // Pane が 1 つも無くなってから、また出た（マシンを切って、つなぎ直した）。無い間は、キーを向ける先が無かった
        const back = was.panes.length === 0 && now.panes.length > 0;
        if (((gone || back) && lost) || moved) refocus();
      },
    ),
  );
  const hold = (from: Element | null) => {
    const was = untrack(deps.active);
    // ページ（子の webview）にキーがあった・前の Dialog から受けたキーを向ける前に、次の Dialog が開いた（Pane に足す DB を選ぶ、など）
    // ときは、from は body になる。どちらも、並びのキーとして扱う
    const lost = isLost(from);
    const mine = lost || deps.grid().contains(from);
    // 開いたときに、もう from が今の Pane のものでない
    const stale = lost ? owed : inOther(from);
    return () => {
      const now = untrack(deps.active);
      if (disposed || now === undefined) return false;
      // Dialog の間に、from が消えた（ターミナルの場所に出していた App が終わった、下の Dialog が先に閉じた、など）
      const gone =
        !lost && !from!.isConnected && (mine || !!from!.closest("dialog"));
      if (!gone && !(mine && (stale || now !== was))) return false;
      owed = true;
      // Dialog が消えてから向ける
      queueMicrotask(() => {
        if (dialogs > 0) return;
        if (isLost(document.activeElement)) refocus();
        // 閉じた操作がキーをほかへ向けたなら、取り戻さない
        else owed = false;
      });
      return true;
    };
  };
  grids.add(hold);
  onCleanup(() => {
    disposed = true;
    grids.delete(hold);
  });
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
      focusIn() {
        hadFocus = true;
        owed = false;
        // Pane の中身が先に受けて、キーを向ける Pane は、もうその Pane になっている
        last = { at: document.activeElement, pane: untrack(deps.active) };
      },
      focusOut(e) {
        const to = e.relatedTarget as Node | null;
        if (to && !deps.grid().contains(to)) hadFocus = false;
      },
    },
  };
}
