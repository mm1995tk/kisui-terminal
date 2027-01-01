// 最近出したターミナルのタブの記録。画面（ContentArea）が、これに入っているタブの Pane を、別の Tab を出している間も描いたまま残し、
// 戻ったときにすぐ見せる（作り直すと、シェルの履歴や App の画面を kisui serve から取り直すので、待つ）。
import type { TermRef } from "./refs.ts";

/**
 * 出している Tab のほかに、描いたまま残す Tab の数の上限。残す Tab は、見えなくても出力を受けて描き続けるので、使うメモリと
 * CPU をここで抑える。
 */
export const MAX_KEPT_TABS = 8;

/** 残すターミナルのタブ。最近出した順。 */
export type RecentTabs = readonly Pick<TermRef, "target" | "ws">[];

const same = (
  a: Pick<TermRef, "target" | "ws">,
  b: Pick<TermRef, "target" | "ws">,
) => a.target === b.target && a.ws === b.ws;

/**
 * タブ shown を出した。先頭に入れ、MAX_KEPT_TABS + 1（出しているタブの分）を超えた古いものを外す。shown が無ければ、
 * ターミナルのタブでないもの（ブラウザのページなど）を出した。keep が偽のもの（閉じた・マシンにつながっていない）も外す：つなぎ直した
 * ときに、見えていないタブの分まで一度に取り直さないように。
 */
export function rememberTab(
  was: RecentTabs,
  shown: RecentTabs[number] | undefined,
  keep: (t: RecentTabs[number]) => boolean,
): RecentTabs {
  const rest = was.filter((t) => keep(t) && !(shown && same(t, shown)));
  const next = (shown ? [shown, ...rest] : rest).slice(0, MAX_KEPT_TABS + 1);
  return next.length === was.length && next.every((t, i) => same(t, was[i]!))
    ? was
    : next;
}
