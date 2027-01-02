import { describe, expect, it } from "vitest";

import type { PaneLayout } from "../../panes/tree.ts";
import { contentAfter, tabAfter, termAfter } from "./afterClose.ts";
import { browserKey, refKey, termKey, type TabRef } from "./refs.ts";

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
