// Detached Window の画面が、Main Window から並びを受けたあとに、何を出すかの決まり。
//
// Main Window で中身が閉じたあとの決まり（afterClose.ts）とは違う：ここでは、出していたページが無くなったら、並びの隣ではなく、
// ターミナルに戻る。Window が持つのは 1 つの Tab だけなので、隣の Tab は無い。
// 状態を持たず、DOM も Tauri も Solid も使わない。

import type { Gws } from "./model.ts";
import {
  isTerm,
  refKey,
  type PageRef,
  type TabRef,
  type TermRef,
} from "./refs.ts";

/** 受ける前に、この画面で選んでいたもの。 */
export interface Before {
  /** 並んでいた中身（まだ受けていなければ空） */
  tabs: readonly TabRef[];
  /** 最後に使ったターミナルのタブ */
  term?: Gws["term"];
  /** 出していたページのタブの id。ターミナルのタブを出していれば無し */
  page?: string;
}

/** 受けたあとに出すもの。 */
export interface Choice {
  /** Main Window で選んでいた中身が、この並びで移ってきたなら、それ */
  came?: TabRef;
  /** 最後に使ったターミナルのタブにするもの */
  term?: TermRef;
  /** 出すページのタブ。無ければターミナルのタブを出す */
  page?: PageRef;
}

const isPage = (r: TabRef): r is PageRef => r.kind !== "term";

/**
 * 受けた並び tabs で出すもの。selected は、Main Window で選んでいる中身（refKey）。
 * - selected が、この並びで移ってきたなら、それを出す。
 * - そうでなければ、出していたものを出し続ける。出していたページが無くなったら、ターミナル。ターミナルが無ければ、最初のページ。
 */
export function choiceIn(
  before: Before,
  tabs: readonly TabRef[],
  selected: string | undefined,
): Choice {
  const came = before.tabs.some((r) => refKey(r) === selected)
    ? undefined
    : tabs.find((r) => refKey(r) === selected);
  const terms = tabs.filter(isTerm);
  const pages = tabs.filter(isPage);
  const last = terms.find(
    (r) => r.target === before.term?.target && r.ws === before.term.ws,
  );
  const page = pages.find((r) => r.id === before.page);
  return {
    came,
    term: came && isTerm(came) ? came : (last ?? terms[0]),
    page: came
      ? pages.find((r) => r === came)
      : (page ?? (terms.length === 0 ? pages[0] : undefined)),
  };
}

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
  const [T1, T2, A, B] = [term("w1"), term("w2"), page("a"), page("b")];

  /** 選ばれたものの key（最後に使ったターミナルのタブ、出すページ、移ってきたもの）。 */
  function choose(before: Before, tabs: TabRef[], selected?: TabRef) {
    const c = choiceIn(before, tabs, selected && refKey(selected));
    const key = (r?: TabRef) => r && refKey(r);
    return { term: key(c.term), page: key(c.page), came: key(c.came) };
  }

  describe("choiceIn：Detached Window が並びを受けたあとに出すもの", () => {
    const before = (over: Partial<Before> = {}): Before => ({
      tabs: [T1, A, B, T2],
      term: { target: "dev", ws: "w2" },
      ...over,
    });

    it("初めて受けたら、選んでいた中身。無ければ、最初のターミナル", () => {
      const none: Before = { tabs: [] };
      expect(choose(none, [A, T1, T2], T2)).toStrictEqual({
        term: termKey("dev", "w2"),
        page: undefined,
        came: termKey("dev", "w2"),
      });
      expect(choose(none, [A, T1, T2], A)).toStrictEqual({
        term: termKey("dev", "w1"),
        page: browserKey("a"),
        came: browserKey("a"),
      });
      expect(choose(none, [A, T1]).term).toBe(termKey("dev", "w1"));
      expect(choose(none, [A, B]).page).toBe(browserKey("a"));
    });

    it("前からある中身は、Main Window で選び直しても替えない", () => {
      expect(choose(before({ page: "b" }), [T1, A, B, T2], A)).toStrictEqual({
        term: termKey("dev", "w2"),
        page: browserKey("b"),
        came: undefined,
      });
    });

    it("出していたページが無くなったら、最後に使ったターミナル。ターミナルが無ければ、残っている最初のページ", () => {
      const b = before({ page: "a" });
      expect(choose(b, [T1, B, T2])).toStrictEqual({
        term: termKey("dev", "w2"),
        page: undefined,
        came: undefined,
      });
      expect(choose(b, [B]).page).toBe(browserKey("b"));
    });

    it("最後に使ったターミナルが無くなったら、最初のターミナル", () => {
      expect(choose(before(), [T1, A]).term).toBe(termKey("dev", "w1"));
      expect(choose(before(), [A]).term).toBeUndefined();
    });
  });
}
