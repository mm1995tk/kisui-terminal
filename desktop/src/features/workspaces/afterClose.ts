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
  const { browserKey, termKey } = await import("./refs.ts");

  const term = (ws: string): TabRef => ({
    kind: "term",
    target: "dev",
    ws,
    title: ws,
  });
  const page = (id: string): TabRef => ({ kind: "browser", id });
  const T = (ws: string) => termKey("dev", ws);
  const B = browserKey;

  /** 並びが tabs で、together の中身を 1 つの Tab に並べたワークスペース。 */
  const was = (tabs: TabRef[], ...together: TabRef[]) => ({
    tabs,
    mixed: together.length
      ? [
          {
            id: "m1",
            tree: together
              .map((r): PaneLayout => ({ pane: refKey(r) }))
              .reduce((a, b) => ({ dir: "right", ratio: 0.5, a, b })),
          },
        ]
      : undefined,
  });
  const without = (tabs: readonly TabRef[], ...keys: string[]) =>
    tabs.filter((r) => !keys.includes(refKey(r)));
  const key = (r: TabRef | undefined) => r && refKey(r);

  describe("tabAfter：出していたページを閉じたあとに出すもの", () => {
    const tabs = [term("w1"), page("a"), page("b"), page("c")];
    const g = was(tabs);

    it("並びの次のもの。無ければ前。種類は問わない", () => {
      expect(key(tabAfter(g, without(tabs, B("a")), B("a")))).toBe(B("b"));
      expect(key(tabAfter(g, without(tabs, B("c")), B("c")))).toBe(B("b"));
      const two = [term("w1"), page("a")];
      expect(key(tabAfter(was(two), [two[0]], B("a")))).toBe(T("w1"));
    });

    it("一緒に無くなったものは飛ばす。何も残っていなければ無い", () => {
      const left = without(tabs, B("a"), B("b"));
      expect(key(tabAfter(g, left, B("a")))).toBe(B("c"));
      expect(tabAfter(g, [], B("a"))).toBeUndefined();
    });

    it("開いた元が残っていればそれ。無い・自分自身なら、ふつうに閉じたときと同じ", () => {
      const left = without(tabs, B("b"));
      expect(key(tabAfter(g, left, B("b"), "a"))).toBe(B("a"));
      expect(key(tabAfter(g, left, B("b"), "gone"))).toBe(B("c"));
      expect(key(tabAfter(g, left, B("b"), "b"))).toBe(B("c"));
    });

    it("隣の Tab より、同じ Tab に残っているものが先", () => {
      const m = was(tabs, term("w1"), page("a"));
      expect(key(tabAfter(m, without(tabs, B("a")), B("a")))).toBe(T("w1"));
      // 同じ Tab のものも一緒に閉じたら、隣の Tab
      const left = without(tabs, B("a"), T("w1"));
      expect(key(tabAfter(m, left, B("a")))).toBe(B("b"));
    });
  });

  describe("contentAfter：同じ Tab で出し続けるもの", () => {
    const tabs = [term("w1"), page("a"), page("b"), term("w2")];

    it("同じ Tab に残っている次のもの。無ければ前", () => {
      const g = was(tabs, term("w1"), page("a"), page("b"));
      const after = (k: string, ...gone: string[]) =>
        key(contentAfter(g, without(tabs, k, ...gone), k));
      expect(after(B("a"))).toBe(B("b"));
      expect(after(B("b"))).toBe(B("a"));
      expect(after(T("w1"), B("a"))).toBe(B("b"));
      expect(after(T("w1"), B("a"), B("b"))).toBeUndefined();
    });

    it("1 つだけの Tab なら無い", () => {
      const k = T("w2");
      expect(contentAfter(was(tabs), without(tabs, k), k)).toBeUndefined();
    });
  });

  describe("termAfter：最後に使ったターミナルのタブの代わり", () => {
    const tabs = [term("w1"), page("a"), term("w2"), term("w3")];

    it("ページを飛ばして、次のターミナルのタブ。無ければ前", () => {
      const g = was(tabs);
      expect(key(termAfter(g, without(tabs, T("w1")), T("w1")))).toBe(T("w2"));
      expect(key(termAfter(g, without(tabs, T("w3")), T("w3")))).toBe(T("w2"));
      expect(termAfter(g, [page("a")], T("w1"))).toBeUndefined();
    });

    it("同じ Tab に並んでいるターミナルのタブが先", () => {
      const g = was(tabs, term("w1"), page("a"), term("w3"));
      const left = without(tabs, T("w1"));
      expect(key(termAfter(g, left, T("w1")))).toBe(T("w3"));
      // 出すもの（同じ Tab のページ）とは、答えが違ってよい
      expect(key(contentAfter(g, left, T("w1")))).toBe(B("a"));
    });

    it("前からあるものが残っていなければ、新しく入ったもの", () => {
      const g = was([term("w1")]);
      expect(key(termAfter(g, [term("w9")], T("w1")))).toBe(T("w9"));
    });
  });
}
