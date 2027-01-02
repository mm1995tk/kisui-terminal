// タブの中身（ターミナルのタブ・ブラウザ・DB・空のタブ）が閉じたあとに、何を出すかの決まり。
//
// 決めることは 2 つあり、答えが違うことがある（ページを出したまま、最後に使ったターミナルのタブだけが閉じた、など）：
// - 次に出す中身（contentAfter・tabAfter）
// - 最後に使ったターミナルのタブ（termAfter。Gws.term）
//
// どちらも、閉じる前の並び was と、実際に残った中身 left から決める。閉じる途中で断られることも、待つ間にほかの中身が増える・消えることも
// あるので、閉じるつもりだったものからは決めない。閉じること・確かめること・キーを向けることは、呼ぶ側（tabs/closing.ts・tabs/controller.ts・model.ts）がする。
// 状態を持たず、DOM も Tauri も Solid も使わない。

import { displayTabOf } from "./mixed.ts";
import type { Gws } from "./model.ts";
import { isTerm, refKey, type TabRef, type TermRef } from "./refs.ts";
import type { PaneLayout } from "../../panes/tree.ts";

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

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { key, right, tab } =
    await import("../../../tests/support/workspaces.ts");

  /** 並びが tabs のワークスペース。+ でつないだものは、1 つの Tab に並んでいる（`dev:w1+page:a page:b`） */
  const was = (tabs: string) => ({
    tabs: tabs.split(/[ +]/).map((s) => tab(s)),
    mixed: tabs
      .split(" ")
      .filter((t) => t.includes("+"))
      .map((t) => ({
        id: t,
        tree: t
          .split("+")
          .map((s): PaneLayout => ({ pane: key(s) }))
          .reduce((a, b) => right(a, b)),
      })),
  });
  const left = (tabs: string) =>
    tabs
      .split(" ")
      .filter(Boolean)
      .map((s) => tab(s));
  const keyOf = (r: TabRef | undefined) => r && refKey(r);

  describe("出していたページを閉じたあとに出すもの（tabAfter）", () => {
    const LINE = "dev:w1 page:a page:b page:c";

    it.each<[string, string, string, string | undefined]>([
      // 閉じる前の並び・閉じたもの・残ったもの・次に出すもの
      [LINE, "page:a", "dev:w1 page:b page:c", "page:b"],
      [LINE, "page:c", "dev:w1 page:a page:b", "page:b"],
      ["dev:w1 page:a", "page:a", "dev:w1", "dev:w1"],
      [LINE, "page:a", "dev:w1 page:c", "page:c"], // 隣も一緒に無くなった
      [LINE, "page:a", "", undefined],
      // 隣の Tab より、同じ Tab に残っているものが先
      ["dev:w1+page:a page:b", "page:a", "dev:w1 page:b", "dev:w1"],
      ["dev:w1+page:a page:b", "page:a", "page:b", "page:b"],
    ])(
      "%s の %s を閉じて、%s が残れば、%s（次のもの、無ければ前）",
      (tabs, gone, rest, want) => {
        expect(keyOf(tabAfter(was(tabs), left(rest), key(gone)))).toBe(
          want && key(want),
        );
      },
    );

    it("開いた元が残っていれば、それが先（#204）。無い・自分自身なら、ふつうに閉じたときと同じ", () => {
      const back = (id: string) =>
        keyOf(
          tabAfter(was(LINE), left("dev:w1 page:a page:c"), key("page:b"), id),
        );
      expect(back("a")).toBe(key("page:a"));
      expect(back("gone")).toBe(key("page:c"));
      expect(back("b")).toBe(key("page:c"));
    });
  });

  it("contentAfter：同じ Tab に残っている次のもの、無ければ前。1 つだけの Tab なら無い", () => {
    const after = (gone: string, rest: string) =>
      keyOf(
        contentAfter(was("dev:w1+page:a+page:b dev:w2"), left(rest), key(gone)),
      );
    expect(after("page:a", "dev:w1 page:b dev:w2")).toBe(key("page:b"));
    expect(after("page:b", "dev:w1 page:a dev:w2")).toBe(key("page:a"));
    expect(after("dev:w1", "page:b dev:w2")).toBe(key("page:b"));
    expect(after("dev:w1", "dev:w2")).toBeUndefined();
    expect(after("dev:w2", "dev:w1 page:a page:b")).toBeUndefined();
  });

  it.each<[string, string, string, string | undefined]>([
    // ページは飛ばす
    ["dev:w1 page:a dev:w2 dev:w3", "dev:w1", "page:a dev:w2 dev:w3", "dev:w2"],
    ["dev:w1 page:a dev:w2", "dev:w2", "dev:w1 page:a", "dev:w1"],
    ["dev:w1 page:a", "dev:w1", "page:a", undefined],
    // 同じ Tab のものが先
    ["dev:w1+page:a+dev:w3 dev:w2", "dev:w1", "page:a dev:w3 dev:w2", "dev:w3"],
    // 前からあるものが残っていなければ、新しく入ったもの
    ["dev:w1", "dev:w1", "dev:w9", "dev:w9"],
  ])(
    "termAfter：%s の %s が閉じて、%s が残れば、最後に使ったターミナルのタブは %s",
    (tabs, gone, rest, want) => {
      expect(keyOf(termAfter(was(tabs), left(rest), key(gone)))).toBe(
        want && key(want),
      );
    },
  );
}
