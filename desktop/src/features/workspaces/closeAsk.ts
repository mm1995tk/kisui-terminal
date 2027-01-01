// ワークスペース・タブを閉じる前に、人に確かめること。何を・なぜ・どこで聞くかを決める。聞く文と見た目は画面の側
// （views/main-window/dialogs/workspaces/closeAskText.ts）、答えるキーは ui-kit/components/confirm/confirmKey.ts。
// いつ聞くかの決まりは docs/design/ui-ux-review.md の 4.5。
import { untrack } from "solid-js";

import type { AppStates, Held } from "../apps/states.ts";
import type { CloseRefusal } from "../sessions/closing.ts";
import { refKey, type TabRef } from "./refs.ts";

/**
 * 聞く所。閉じる操作をした行の中で聞く：sidebar（サイドバーの帯・タブの行）、switcher（Workspace switcher の行）。
 * 行の無い操作（コマンド・Detached Window）は dialog
 */
export type AskPlace = "sidebar" | "switcher" | "dialog";

/** 閉じると一緒に失うもの。running・unsaved は kisui serve の答え（CloseRefusal）、Held は、Tab に置いた App が知らせたもの */
export type CloseLoss = CloseRefusal | Held;

/** 閉じてよいかを聞いているもの。key があればタブ（TabItem.key）、無ければワークスペース。gws はそのワークスペースの id */
export interface CloseAsk {
  place: AskPlace;
  gws: string;
  key?: string;
  name: string;
  /** 失うもの。見せるものは全部入れる：よいと答えたら、ここにあるものを失う（分からない・無ければ空） */
  losses: readonly CloseLoss[];
}

/** 行の中で聞いている問い ask が、ワークスペース gws（key があれば、そのタブ key）の行のものか。 */
export const askedIn = (
  ask: CloseAsk | null | undefined,
  gws: string,
  key?: string,
): CloseAsk | undefined =>
  ask && ask.gws === gws && ask.key === key ? ask : undefined;

/** タブの中身 refs の App が知らせた、閉じると失うもの（無ければ undefined）。いくつもあれば、最初のもの。 */
export function heldIn(
  refs: readonly TabRef[],
  apps: Pick<AppStates, "lossOf">,
): Held | undefined {
  for (const r of refs) {
    const held = untrack(() => apps.lossOf(refKey(r)));
    if (held) return held;
  }
  return undefined;
}

/** タブの中身 refs の App が知らせた、閉じると失うものの全部。同じ文になるもの（what が同じ）は 1 つにまとめる。 */
export function allHeldIn(
  refs: readonly TabRef[],
  apps: Pick<AppStates, "lossOf">,
): Held[] {
  const all = refs.flatMap((r) => untrack(() => apps.lossOf(refKey(r))) ?? []);
  return [...new Map(all.map((held) => [held.what, held])).values()];
}

/** 閉じる前に、失うものを聞く時間の上限（ミリ秒）。過ぎたら、失うものを言わずに聞く（y のあとで断られたら、もう一度聞く） */
export const CLOSE_CHECK_MS = 400;

/** 中のターミナルごとの答えにある種類を、見せる順（保存していないもの → 動いているプログラム）に 1 つずつ。 */
export const refusalKinds = (
  got: readonly CloseRefusal[],
): readonly CloseRefusal[] =>
  (["unsaved", "running"] as const).filter((kind) => got.includes(kind));

/** 閉じてよいかの問い（ワークスペースと、タブの 2 つの持ち主）を、画面の 1 つの場所からまとめて扱う。 */
export function closeAsks(
  ws: {
    confirmClose: () => CloseAsk | null;
    answerClose: (yes: boolean) => void;
    cancelClose: () => void;
  },
  tabs: {
    confirmCloseTab: () => CloseAsk | null;
    answerCloseTab: (yes: boolean) => void;
    cancelCloseTab: () => void;
  },
) {
  const at = (place: AskPlace): CloseAsk | undefined =>
    [ws.confirmClose(), tabs.confirmCloseTab()].find(
      (a) => a?.place === place,
    ) ?? undefined;
  return {
    /** place で聞いているもの（signal として読める） */
    at,
    /** 保存していないものを捨てて閉じてよいかを、聞いている間か（signal として読める） */
    discarding: () =>
      [ws.confirmClose(), tabs.confirmCloseTab()].some((a) =>
        a?.losses.includes("unsaved"),
      ),
    /** place の問いに答えた */
    answer(place: AskPlace, yes: boolean) {
      const a = at(place);
      if (!a) return;
      if (a.key === undefined) ws.answerClose(yes);
      else tabs.answerCloseTab(yes);
    },
    /** 行の中の問いをやめる（失うものを調べている途中のものも）。Dialog は、Dialog の中で答えるまで残す */
    cancel() {
      if (ws.confirmClose()?.place !== "dialog") ws.cancelClose();
      if (tabs.confirmCloseTab()?.place !== "dialog") tabs.cancelCloseTab();
    },
  };
}
export type CloseAsks = ReturnType<typeof closeAsks>;
