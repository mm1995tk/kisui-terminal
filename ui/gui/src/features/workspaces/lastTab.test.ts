import assert from "node:assert/strict";
import { describe, it } from "node:test";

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

describe("覚えるターミナルのタブ（tabToRemember）", () => {
  const A = term("@local", "a");
  const D = term("dev", "d");
  const g = { tabs: [A, D, PAGE] };
  const last = { target: "@local", ws: "a" };

  it("ターミナルのタブを出していれば、それ", () => {
    assert.deepEqual(tabToRemember(g, D, last), { target: "dev", ws: "d" });
  });

  it("ページのタブなら、最後に使ったターミナルのタブ。ターミナルが無ければ、無い", () => {
    assert.deepEqual(tabToRemember(g, PAGE, last), last);
    assert.equal(tabToRemember({ tabs: [PAGE] }, PAGE, undefined), undefined);
    assert.equal(tabToRemember({ tabs: [] }, undefined, undefined), undefined);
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
    assert.deepEqual(tabToRemember(mixed, PAGE, last), {
      target: "dev",
      ws: "d",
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
      assert.equal(read(v), undefined, String(v));
    assert.equal(loadLastTab(undefined), undefined);
  });

  it("マシンとワークスペースを読む", () => {
    assert.deepEqual(read('{"target":"dev","ws":"d","x":1}'), {
      target: "dev",
      ws: "d",
    });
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
      assert.equal(isOperationKey(key(k), true), false, k);
    for (const k of ["q", "Q", "h", "m"])
      assert.equal(isOperationKey(key(k, true), true), false, k);
  });

  it("字・リーダー・Enter は数える", () => {
    assert.equal(isOperationKey(key("q"), true), true);
    assert.equal(isOperationKey(key("Enter"), true), true);
    assert.equal(isOperationKey(key("k", true), true), true);
  });
});
