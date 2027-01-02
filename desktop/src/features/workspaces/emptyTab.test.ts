// 空のタブ（まだ Pane の無いタブ）の記録の規則（model.ts）と、サイドバーの行（rows.ts）。
import { describe, expect, it } from "vitest";

import { addPage, fillEmpty, dropTab } from "./membership.ts";
import {
  browserKey,
  emptyKey,
  emptyTabOf,
  newDbTabId,
  newEmptyTabId,
  parseGws,
  refKey,
  renamePage,
  setEmptyTarget,
  termKey,
  type EmptyRef,
  type Gws,
  type GwsState,
  type TabRef,
  shownPage,
} from "./model.ts";

const term = (id: string): TabRef => ({
  kind: "term",
  target: "a",
  ws: id,
  title: id,
});
const empty = (id: string, extra: Partial<EmptyRef> = {}): EmptyRef => ({
  kind: "empty",
  id,
  ...extra,
});
const gws = (id: string, tabs: TabRef[]): Gws => ({
  id,
  name: "",
  num: 1,
  tabs,
});
const keys = (s: GwsState, i = 0) => s.list[i]!.tabs.map(refKey);

describe("空のタブの記録", () => {
  it("id は、ブラウザ（t）・DB（db）のタブの id と重ならない", () => {
    expect(newEmptyTabId()).toMatch(/^e[0-9a-z]{12}$/);
    expect(newEmptyTabId()[0]).not.toBe(newDbTabId()[0]);
  });

  it("ワークスペースの一番後ろに足し、外すと、ワークスペースは空でも残る", () => {
    const s = addPage({ list: [gws("g1", [])] }, "g1", empty("e1"));
    expect(keys(s)).toStrictEqual([emptyKey("e1")]);
    expect(addPage(s, "g1", empty("e1"))).toBe(s);
    expect(dropTab(s, emptyKey("e1")).list[0]!.tabs).toStrictEqual([]);
    expect(dropTab(s, emptyKey("e9"))).toBe(s);
  });

  it("Pane を作ると、空のタブと同じ場所で、作ったタブに替わる", () => {
    const s: GwsState = {
      list: [gws("g1", [term("1"), empty("e1"), term("2"), term("new")])],
    };
    const n = fillEmpty(s, "e1", termKey("a", "new"));
    expect(keys(n)).toStrictEqual([
      termKey("a", "1"),
      termKey("a", "new"),
      termKey("a", "2"),
    ]);
  });

  it("空のタブに付けた名前は、ページのタブに引き継ぐ", () => {
    let s: GwsState = {
      list: [gws("g1", [empty("e1"), { kind: "browser", id: "t1" }])],
    };
    s = renamePage(s, emptyKey("e1"), "調べもの");
    expect(emptyTabOf(s, "e1")?.name).toBe("調べもの");
    const n = fillEmpty(s, "e1", browserKey("t1"));
    expect(n.list[0]!.tabs).toStrictEqual([
      { kind: "browser", id: "t1", name: "調べもの" },
    ]);
  });

  it("作るのを待つ間に、別のワークスペースへ動かしていれば、そこへ入れる。閉じていれば、足した場所のまま", () => {
    const moved: GwsState = {
      list: [gws("g1", [term("new")]), gws("g2", [empty("e1"), term("2")])],
    };
    const n = fillEmpty(moved, "e1", termKey("a", "new"));
    expect(keys(n, 0)).toStrictEqual([]);
    expect(keys(n, 1)).toStrictEqual([termKey("a", "new"), termKey("a", "2")]);
    const closed: GwsState = { list: [gws("g1", [term("new")])] };
    expect(fillEmpty(closed, "e1", termKey("a", "new"))).toBe(closed);
  });

  it("選んだマシンと名前は、記録から戻る。ほかの項目と、id の無いものは捨てる", () => {
    let s = addPage({ list: [gws("g1", [])] }, "g1", empty("e1"));
    s = setEmptyTarget(s, "e1", "dev");
    expect(setEmptyTarget(s, "e1", "dev")).toBe(s);
    s = renamePage(s, emptyKey("e1"), "n");
    expect(parseGws(JSON.parse(JSON.stringify(s))).list[0]!.tabs).toStrictEqual(
      [{ kind: "empty", id: "e1", target: "dev", name: "n" }],
    );
    const odd = {
      list: [
        { id: "g1", name: "", num: 1, tabs: [{ kind: "empty" }, empty("e2")] },
      ],
    };
    expect(parseGws(odd).list[0]!.tabs).toStrictEqual([empty("e2")]);
  });

  it("出すと覚えている空のタブを出す。ターミナルのタブがあって、覚えていなければ出さない", () => {
    const g = gws("g1", [term("1"), empty("e1")]);
    const none = () => false;
    expect(shownPage(g, "e1", none)?.id).toBe("e1");
    expect(shownPage(g, undefined, none)).toBeUndefined();
    expect(shownPage(gws("g2", [empty("e2")]), undefined, none)?.id).toBe("e2");
  });
});
