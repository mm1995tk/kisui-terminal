import { describe, expect, it } from "vitest";

import {
  isOperationKey,
  LAST_TAB_KEY,
  loadLastTab,
  tabToRemember,
} from "./lastTab.ts";
import { browserKey, termKey, type TabRef } from "./model.ts";

const term = (target: string, ws: string): TabRef => ({
  kind: "term",
  target,
  ws,
  title: "",
});
const PAGE: TabRef = { kind: "browser", id: "t1" };

describe("覚えるタブ（tabToRemember）", () => {
  const A = term("@local", "a");
  const D = term("dev", "d");
  const g = { tabs: [A, D, PAGE] };
  const last = { target: "@local", ws: "a" };

  it("ターミナルのタブを出していれば、それ", () => {
    expect(tabToRemember(g, D, last)).toStrictEqual({
      term: { target: "dev", ws: "d" },
    });
  });

  it("ページのタブなら、そのページと、最後に使ったターミナルのタブ。ターミナルが無ければ、ページだけ", () => {
    const page = browserKey("t1");
    expect(tabToRemember(g, PAGE, last)).toStrictEqual({ term: last, page });
    expect(tabToRemember({ tabs: [PAGE] }, PAGE, undefined)).toStrictEqual({
      page,
    });
    expect(tabToRemember({ tabs: [] }, undefined, undefined)).toStrictEqual({});
  });

  it("ターミナルと並べたページなら、最後に使ったものが別の Tab にあっても、並んでいるターミナル", () => {
    const mixed = {
      ...g,
      mixed: [
        {
          id: "m1",
          tree: {
            dir: "right" as const,
            ratio: 0.5,
            a: { pane: termKey("dev", "d") },
            b: { pane: browserKey("t1") },
          },
        },
      ],
    };
    expect(tabToRemember(mixed, PAGE, last)).toStrictEqual({
      term: { target: "dev", ws: "d" },
      page: browserKey("t1"),
    });
  });
});

describe("記録を読む（loadLastTab）", () => {
  const read = (v: string | null) =>
    loadLastTab({
      getItem: (k) => (k === LAST_TAB_KEY ? v : null),
      setItem: () => {},
    });

  it("無い・空・壊れている・形が違うなら、無い", () => {
    for (const v of [null, "", "{", "null", "[]", '{"target":"dev"}'])
      expect(read(v), String(v)).toStrictEqual({});
    expect(loadLastTab(undefined)).toStrictEqual({});
  });

  it("マシンとワークスペースと、ページを読む。前の版の、ページの無い記録も読める", () => {
    const term = { target: "dev", ws: "d" };
    expect(read('{"target":"dev","ws":"d","x":1}')).toStrictEqual({ term });
    expect(read('{"target":"dev","ws":"d","page":"p"}')).toStrictEqual({
      term,
      page: "p",
    });
    expect(read('{"page":"p"}')).toStrictEqual({ page: "p" });
  });
});

describe("操作に数えるキー（isOperationKey）", () => {
  const key = (k: string, metaKey = false) => ({
    key: k,
    metaKey,
    ctrlKey: false,
    altKey: false,
    shiftKey: false,
  });

  it("修飾キーだけのキーと、Mac の Cmd+Q・Cmd+H・Cmd+M は数えない", () => {
    for (const k of ["Meta", "Shift", "Control", "Alt"])
      expect(isOperationKey(key(k), true), k).toBe(false);
    for (const k of ["q", "Q", "h", "m"])
      expect(isOperationKey(key(k, true), true), k).toBe(false);
  });

  it("字・リーダー・Enter は数える", () => {
    expect(isOperationKey(key("q"), true)).toBe(true);
    expect(isOperationKey(key("Enter"), true)).toBe(true);
    expect(isOperationKey(key("k", true), true)).toBe(true);
  });
});
