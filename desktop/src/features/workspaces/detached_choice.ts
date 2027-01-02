// Detached Window の画面が、Main Window から並びを受けたあとに、何を出すかの決まり。
//
// Main Window で中身が閉じたあとの決まり（after_close.ts）とは違う：ここでは、出していたページが無くなったら、並びの隣ではなく、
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
  const { key, tab } = await import("../../../tests/support/workspaces.ts");

  const tabs = (list: string) =>
    list
      .split(" ")
      .filter(Boolean)
      .map((s) => tab(s));
  const ALL = "dev:w1 page:a page:b dev:w2";

  describe("Detached Window が並びを受けたあとに出すもの", () => {
    it.each<
      [
        string,
        { had: string; page?: string },
        { got: string; selected?: string },
        { term?: string; page?: string; came?: string },
      ]
    >([
      // 前に並んでいたもの（最後に使ったのは w2）と出していたページ・受けた並びと Main Window で選んでいる中身・出すもの
      [
        "初めて受けたら、選んでいた中身（ターミナル）",
        { had: "" },
        { got: "page:a dev:w1 dev:w2", selected: "dev:w2" },
        { term: "dev:w2", came: "dev:w2" },
      ],
      [
        "初めて受けたら、選んでいた中身（ページ）",
        { had: "" },
        { got: "page:a dev:w1 dev:w3", selected: "page:a" },
        { term: "dev:w1", page: "page:a", came: "page:a" },
      ],
      [
        "選んでいた中身が無ければ、最初のターミナル",
        { had: "" },
        { got: "page:a dev:w1" },
        { term: "dev:w1" },
      ],
      [
        "ターミナルも無ければ、最初のページ",
        { had: "" },
        { got: "page:a page:b" },
        { page: "page:a" },
      ],
      [
        "前からある中身は、Main Window で選び直しても替えない",
        { had: ALL, page: "b" },
        { got: ALL, selected: "page:a" },
        { term: "dev:w2", page: "page:b" },
      ],
      [
        "出していたページが無くなったら、最後に使ったターミナル",
        { had: ALL, page: "a" },
        { got: "dev:w1 page:b dev:w2" },
        { term: "dev:w2" },
      ],
      [
        "出していたページもターミナルも無くなったら、残っている最初のページ",
        { had: ALL, page: "a" },
        { got: "page:b" },
        { page: "page:b" },
      ],
      [
        "最後に使ったターミナルが無くなったら、最初のターミナル",
        { had: ALL },
        { got: "dev:w1 page:a" },
        { term: "dev:w1" },
      ],
    ])("%s", (_, { had, page }, { got, selected }, want) => {
      const c = choiceIn(
        { tabs: tabs(had), term: { target: "dev", ws: "w2" }, page },
        tabs(got),
        selected && key(selected),
      );
      const keys = Object.entries(c).flatMap(([k, r]) =>
        r ? [[k, refKey(r as TabRef)]] : [],
      );
      expect(Object.fromEntries(keys)).toStrictEqual(
        Object.fromEntries(Object.entries(want).map(([k, s]) => [k, key(s)])),
      );
    });
  });
}
