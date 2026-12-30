// タブの中身（ターミナルのタブ・ブラウザ・DB・空のタブ）が閉じたあとに、何を出すかの決まり。
//
// 決めることは 2 つあり、答えが違うことがある（ページを出したまま、最後に使ったターミナルのタブだけが閉じた、など）：
// - 次に出す中身（contentAfter・tabAfter）
// - 最後に使ったターミナルのタブ（termAfter。Gws.term）
//
// どちらも、閉じる前の並び was と、実際に残った中身 left から決める。閉じる途中で断られることも、待つ間にほかの中身が増える・消えることも
// あるので、閉じるつもりだったものからは決めない。閉じること・確かめること・キーを向けることは、呼ぶ側（tabs/closing.ts・tabs/controller.ts・model.ts）がする。
// 状態を持たず、DOM も Tauri も Solid も使わない（node --test で確かめられる）。

import { displayTabOf } from "./mixed.ts";
import type { Gws } from "./model.ts";
import { isTerm, refKey, type TabRef, type TermRef } from "./refs.ts";

/** 閉じる前の並び。 */
type Was = Pick<Gws, "tabs" | "mixed">;

/** 並び list で、中身 key より後ろの、left に残っている一番近いもの。無ければ前の一番近いもの。key が list に無ければ undefined。 */
function nearest<T extends TabRef>(
  list: readonly T[],
  key: string,
  left: readonly TabRef[],
): T | undefined {
  const i = list.findIndex((r) => refKey(r) === key);
  if (i < 0) return undefined;
  const alive = new Set(left.map(refKey));
  const stays = (r: T) => alive.has(refKey(r));
  return (
    list.slice(i + 1).find(stays) ?? list.slice(0, i).reverse().find(stays)
  );
}

/** 中身 key と同じ Tab に並んでいた中身（key も含む。並びの順）。 */
const together = (was: Was, key: string): readonly TabRef[] =>
  displayTabOf(was, key)?.refs ?? [];

/** 出していた中身 key が閉じたあとに、同じ Tab で出す中身。1 つだけの Tab だった・全部閉じたなら undefined。 */
export const contentAfter = (
  was: Was,
  left: readonly TabRef[],
  key: string,
): TabRef | undefined => nearest(together(was, key), key, left);

/**
 * 出していたページ key を閉じたあとに出す中身。同じ Tab に残っているものがあればそれ、無ければ、同じワークスペースの次のもの（無ければ前）。
 * back（ブラウザのタブの id）が残っていれば、それが先（ページが自分を閉じたとき、開いた元へ戻る。#204）。
 * 何も残っていなければ undefined（ワークスペースは空になって残る。#307）。
 */
export const tabAfter = (
  was: Was,
  left: readonly TabRef[],
  key: string,
  back?: string,
): TabRef | undefined =>
  left.find((r) => r.kind === "browser" && r.id === back) ??
  contentAfter(was, left, key) ??
  nearest(was.tabs, key, left);

/**
 * 最後に使ったターミナルのタブ key が閉じたあとに、代わりにするターミナルのタブ。同じ Tab に残っているものがあればそれ、無ければ、
 * 同じワークスペースの次のもの（無ければ前）。was のものが 1 つも残っていなければ、left の最初のもの。ターミナルのタブがもう無ければ undefined。
 */
export const termAfter = (
  was: Was,
  left: readonly TabRef[],
  key: string,
): TermRef | undefined =>
  nearest(together(was, key).filter(isTerm), key, left) ??
  nearest(was.tabs.filter(isTerm), key, left) ??
  left.find(isTerm);
