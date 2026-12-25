// Workspace switcher で、サイドバーの中身（.sidebar-tabs）を右へずらす・元の所へ戻す動きの段階。見た目と速さは switcher.css。
// - tab：その場のまま。
// - ws：右隣（グリッドの上）へずれて、空いた所にワークスペースの一覧が出ている。
// - leaving：選び終えて、元の所へ戻る間。
// 開く動きは閉じる動きの逆回し：どちらも、同じ要素の同じ transition で動く。
import {
  createEffect,
  createRenderEffect,
  createSignal,
  on,
  onCleanup,
  untrack,
} from "solid-js";

import type { Switcher } from "./createSwitcher.ts";

/** サイドバーの、ずらす動きの状態を作る。 */
export function createSwitcherSlide(deps: {
  switcher: () => Switcher | undefined;
  /** ずらす要素（.sidebar-tabs） */
  tabs: () => HTMLElement;
}) {
  /** 右へずらしたか。ワークスペースの一覧を描き終えた次のフレームで true にする（描く処理と重なると、動きの初めのコマが飛ぶ） */
  const [slid, setSlid] = createSignal(false);
  const [leaving, setLeaving] = createSignal<Switcher>();
  let frame = 0;
  onCleanup(() => cancelAnimationFrame(frame));

  createRenderEffect(
    on(deps.switcher, (p, prev) => {
      setLeaving(!p && untrack(slid) ? (prev ?? undefined) : undefined);
      return p;
    }),
  );
  createEffect(
    on(
      () => deps.switcher()?.wsShown() === true,
      (shown) => {
        cancelAnimationFrame(frame);
        if (!shown) {
          setSlid(false);
          return;
        }
        frame = requestAnimationFrame(() => {
          // 閉じているサイドバー（display: none）から始めるときも動くよう、ずらす前の形を一度決めさせる
          // （zoom-outside: 測った値は使わない）
          deps.tabs().getBoundingClientRect();
          setSlid(true);
        });
      },
    ),
  );
  // 戻り終わるのを待つ。動いていなければ（動きを減らす設定・ずれる前にやめた）、すぐ終わる
  createEffect(() => {
    const p = leaving();
    if (!p) return;
    const running = deps
      .tabs()
      .getAnimations()
      .map((a) => a.finished);
    void Promise.allSettled(running).then(() =>
      setLeaving((now) => (now === p ? undefined : now)),
    );
  });

  return {
    /** 今の段階（.sidebar-column の data-switching）。選んでいなければ undefined */
    phase: (): "tab" | "ws" | "leaving" | undefined => {
      if (deps.switcher()) return slid() ? "ws" : "tab";
      return leaving() && "leaving";
    },
    /** ワークスペースの一覧と Key footer を出すための持ち物（戻る間は、選び終えたもの） */
    shown: () => deps.switcher() ?? leaving(),
  };
}
