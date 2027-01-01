import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { MAX_KEPT_TABS, rememberTab, type RecentTabs } from "./recentTabs.ts";

const tab = (ws: string, target = "vm") => ({ target, ws });
const all = () => true;
const ids = (r: RecentTabs) => r.map((t) => t.ws);

describe("rememberTab", () => {
  it("出したタブを先頭に入れる。もう入っていれば、先頭へ動かす", () => {
    let r: RecentTabs = [];
    for (const ws of ["a", "b", "c", "a"]) r = rememberTab(r, tab(ws), all);
    assert.deepEqual(ids(r), ["a", "c", "b"]);
  });

  it("同じ名前でも、マシンが違えば別のタブ", () => {
    const r = rememberTab([tab("a")], tab("a", "local"), all);
    assert.deepEqual(r, [tab("a", "local"), tab("a")]);
  });

  it("出しているタブのほかに MAX_KEPT_TABS 個まで残し、古いものから外す", () => {
    let r: RecentTabs = [];
    for (let i = 0; i < MAX_KEPT_TABS + 3; i++)
      r = rememberTab(r, tab(String(i)), all);
    assert.equal(r.length, MAX_KEPT_TABS + 1);
    assert.equal(r[0]!.ws, String(MAX_KEPT_TABS + 2));
    assert.equal(r.at(-1)!.ws, "2");
  });

  it("閉じた・マシンにつながっていないタブは外す", () => {
    const was = [tab("a"), tab("b"), tab("c")];
    assert.deepEqual(ids(rememberTab(was, tab("a"), (t) => t.ws !== "b")), [
      "a",
      "c",
    ]);
  });

  it("ターミナルのタブでないものを出しても、残しておく。変わらなければ、同じものを返す", () => {
    const was = [tab("a"), tab("b")];
    assert.equal(rememberTab(was, undefined, all), was);
    assert.equal(rememberTab(was, tab("a"), all), was);
  });
});
