// Workspace switcher で、サイドバーの中身（.sidebar-tabs）を右へずらす・元の所へ戻す動きの段階。見た目と速さは switcher.css。
// - tab：その場のまま（ワークスペースの一覧だけを閉じて、元の所へ戻る間も）。
// - ws：右隣（グリッドの上）へずれて、空いた所にワークスペースの一覧が出ている。
// - leaving：選び終えて、元の所へ戻る間。
// 開く動きは閉じる動きの逆回し：どちらも、同じ要素の同じ transition で動く。
import {
  createEffect,
  createMemo,
  createSignal,
  on,
  onCleanup,
  untrack,
} from "solid-js";

import type { Switcher } from "./createSwitcher.ts";

/** 内蔵ブラウザのページが画面の後ろに回るのを待つ、フレームの数の上限（過ぎたら、待たずに動かす） */
const MAX_WAIT_FRAMES = 10;

/** 内蔵ブラウザのページ（子の webview）が、画面より前にあるか（apps/browser/ui/pageViews.ts が付ける印） */
const pagesInFront = () =>
  document.documentElement.dataset.pagesFront !== undefined;

/** 今出しているもの。 */
interface Held {
  p: Switcher;
  /** 選び終えて、元の所へ戻る途中か */
  leaving: boolean;
  /** ワークスペースの一覧：open は出している、folding は一覧だけを閉じて（l）元の所へ戻る途中。undefined は出していない */
  ws: "open" | "folding" | undefined;
}

/** サイドバーの、ずらす動きの状態を作る。 */
export function createSwitcherSlide(deps: {
  switcher: () => Switcher | undefined;
  /** ずらす要素（.sidebar-tabs） */
  tabs: () => HTMLElement;
}) {
  /** 右へずらしたか。ワークスペースの一覧を描き終えた次のフレームで true にする（描く処理と重なると、動きの初めのコマが飛ぶ） */
  const [slid, setSlid] = createSignal(false);
  /** 元の所へ戻り終わったもの（戻る途中の held の値そのもの） */
  const [returned, setReturned] = createSignal<Held>();
  /**
   * 今出しているもの。選び終えても、一覧だけを閉じても、戻り終わるまでは、出していたものを出したままにする
   * （1 つの値にまとめて、間に「何も出していない」時を作らない。作ると、一覧が作り直されて、薄くなる動きをせずに消える）
   */
  const held = createMemo<Held | undefined>((prev) => {
    const p = deps.switcher();
    const done = prev !== undefined && prev === returned();
    if (!p) {
      if (!prev || (prev.leaving && done)) return undefined;
      if (prev.leaving) return prev;
      return untrack(slid) || prev.ws === "folding"
        ? { ...prev, leaving: true }
        : undefined;
    }
    if (p.wsShown()) return { p, leaving: false, ws: "open" };
    if (prev?.p === p && !prev.leaving) {
      if (prev.ws === "folding" && !done) return prev;
      if (prev.ws === "open" && untrack(slid))
        return { ...prev, ws: "folding" };
    }
    return { p, leaving: false, ws: undefined };
  });
  let frame = 0;
  onCleanup(() => cancelAnimationFrame(frame));

  createEffect(
    on(
      () => deps.switcher()?.wsShown() === true,
      (shown) => {
        cancelAnimationFrame(frame);
        if (!shown) {
          setSlid(false);
          return;
        }
        let waited = 0;
        const start = () => {
          // ページが前にある間に動かすと、ずれてくるサイドバーがページの後ろに隠れる
          if (pagesInFront() && waited++ < MAX_WAIT_FRAMES) {
            frame = requestAnimationFrame(start);
            return;
          }
          // 閉じているサイドバー（display: none）から始めるときも動くよう、ずらす前の形を一度決めさせる
          // （zoom-outside: 測った値は使わない）
          deps.tabs().getBoundingClientRect();
          setSlid(true);
        };
        frame = requestAnimationFrame(start);
      },
    ),
  );
  // 戻り終わるのを待つ。動いていなければ（動きを減らす設定・ずれる前にやめた）、すぐ終わる
  createEffect(() => {
    const h = held();
    if (!h || (!h.leaving && h.ws !== "folding")) return;
    const running = deps
      .tabs()
      .getAnimations()
      .map((a) => a.finished);
    void Promise.allSettled(running).then(() => setReturned(h));
  });

  return {
    /** 今の段階（.sidebar-column の data-switching）。選んでいなければ undefined */
    phase: (): "tab" | "ws" | "leaving" | undefined => {
      const h = held();
      if (!h) return undefined;
      if (h.leaving) return "leaving";
      return h.ws === "open" && slid() ? "ws" : "tab";
    },
    /** ワークスペースの一覧と Key footer を出すための持ち物（戻る間は、選び終えたもの） */
    shown: () => held()?.p,
    /** ワークスペースの一覧を描いておくか（閉じたあとも、戻り終わるまでは、薄くして消すために描いておく） */
    wsDrawn: () => held()?.ws !== undefined,
    /** グリッドの上に重なるか（ずれ始める前から、戻り終わるまで） */
    covers: () => {
      const h = held();
      return h !== undefined && (h.leaving || h.ws !== undefined);
    },
  };
}
