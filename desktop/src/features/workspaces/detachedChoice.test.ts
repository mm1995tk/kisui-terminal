import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { choiceIn, type Before } from "./detachedChoice.ts";
import { browserKey, refKey, termKey, type TabRef } from "./refs.ts";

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
    assert.deepEqual(choose(none, [A, T1, T2], T2), {
      term: termKey("dev", "w2"),
      page: undefined,
      came: termKey("dev", "w2"),
    });
    assert.deepEqual(choose(none, [A, T1, T2], A), {
      term: termKey("dev", "w1"),
      page: browserKey("a"),
      came: browserKey("a"),
    });
    assert.equal(choose(none, [A, T1]).term, termKey("dev", "w1"));
    assert.equal(choose(none, [A, B]).page, browserKey("a"));
  });

  it("前からある中身は、Main Window で選び直しても替えない", () => {
    assert.deepEqual(choose(before({ page: "b" }), [T1, A, B, T2], A), {
      term: termKey("dev", "w2"),
      page: browserKey("b"),
      came: undefined,
    });
  });

  it("出していたページが無くなったら、最後に使ったターミナル。ターミナルが無ければ、残っている最初のページ", () => {
    const b = before({ page: "a" });
    assert.deepEqual(choose(b, [T1, B, T2]), {
      term: termKey("dev", "w2"),
      page: undefined,
      came: undefined,
    });
    assert.equal(choose(b, [B]).page, browserKey("b"));
  });

  it("最後に使ったターミナルが無くなったら、最初のターミナル", () => {
    assert.equal(choose(before(), [T1, A]).term, termKey("dev", "w1"));
    assert.equal(choose(before(), [A]).term, undefined);
  });
});
