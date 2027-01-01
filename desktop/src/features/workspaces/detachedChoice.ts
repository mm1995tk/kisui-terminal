// Detached Window の画面が、Main Window から並びを受けたあとに、何を出すかの決まり。
//
// Main Window で中身が閉じたあとの決まり（afterClose.ts）とは違う：ここでは、出していたページが無くなったら、並びの隣ではなく、
// ターミナルに戻る。Window が持つのは 1 つの Tab だけなので、隣の Tab は無い。
// 状態を持たず、DOM も Tauri も Solid も使わない（node --test で確かめられる）。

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
