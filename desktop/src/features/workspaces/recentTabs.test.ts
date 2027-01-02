import { describe, expect, it } from "vitest";

import { MAX_KEPT_TABS, rememberTab, type RecentTabs } from "./recentTabs.ts";

const tab = (ws: string, target = "vm") => ({ target, ws });
const all = () => true;
const ids = (r: RecentTabs) => r.map((t) => t.ws);

describe("rememberTab", () => {
  it("出したタブを先頭に入れる。もう入っていれば、先頭へ動かす", () => {
    let r: RecentTabs = [];
    for (const ws of ["a", "b", "c", "a"]) r = rememberTab(r, tab(ws), all);
    expect(ids(r)).toStrictEqual(["a", "c", "b"]);
  });

  it("同じ名前でも、マシンが違えば別のタブ", () => {
    const r = rememberTab([tab("a")], tab("a", "local"), all);
    expect(r).toStrictEqual([tab("a", "local"), tab("a")]);
  });

  it("出しているタブのほかに MAX_KEPT_TABS 個まで残し、古いものから外す", () => {
    let r: RecentTabs = [];
    for (let i = 0; i < MAX_KEPT_TABS + 3; i++)
      r = rememberTab(r, tab(String(i)), all);
    expect(r.length).toBe(MAX_KEPT_TABS + 1);
    expect(r[0]!.ws).toBe(String(MAX_KEPT_TABS + 2));
    expect(r.at(-1)!.ws).toBe("2");
  });

  it("閉じた・マシンにつながっていないタブは外す", () => {
    const was = [tab("a"), tab("b"), tab("c")];
    expect(ids(rememberTab(was, tab("a"), (t) => t.ws !== "b"))).toStrictEqual([
      "a",
      "c",
    ]);
  });

  it("ターミナルのタブでないものを出しても、残しておく。変わらなければ、同じものを返す", () => {
    const was = [tab("a"), tab("b")];
    expect(rememberTab(was, undefined, all)).toBe(was);
    expect(rememberTab(was, tab("a"), all)).toBe(was);
  });
});
