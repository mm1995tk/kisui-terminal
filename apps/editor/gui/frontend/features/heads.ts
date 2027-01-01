// どの見出しを、Pane の上の端の帯（PaneHead）に、マシンの名前と並べて出すか。帯を何段も重ねず、本文の高さを残すため。

import type { Bar, SplitView, View } from "../../schema/wire.ts";

/** 形 v の見出し。 */
export const headOf = (v: View): Bar | undefined =>
  v.kind === "list" ? undefined : v.head;

/** 2 つに分けている編集の場所。1 つだけなら undefined。 */
export const halvesOf = (v: View): SplitView | undefined =>
  v.kind === "split" && v.border === "panes" ? v : undefined;

/** 見出しの分け方。 */
interface Heads {
  /** 上の端の帯に出すもの */
  top: Bar | undefined;
  /** 帯の下に、画面の幅いっぱいに並べるもの */
  rest: readonly Bar[];
  /** top が、1 つだけの区画の見出しか。そうなら、区画の上には出さない */
  sole: boolean;
}

/**
 * 画面の上の行 bars（差分モードの、比べているものと注意）と、編集の場所 main から、帯に出すものを選ぶ。差分モードなら比べているもの、
 * 区画が 1 つだけなら、その見出し。2 つに分けているときは、どちらのファイル名かが分かるように、それぞれの区画の上に出す。
 */
export function headsOf(bars: readonly Bar[], main: View | null): Heads {
  const [first, ...rest] = bars;
  if (first) return { top: first, rest, sole: false };
  const top = main && !halvesOf(main) ? headOf(main) : undefined;
  return { top, rest: [], sole: top !== undefined };
}
