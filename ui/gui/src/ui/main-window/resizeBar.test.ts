import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { resizeBarContent, type ResizeBarState } from "./resizeBar.ts";

const keys = (s: ResizeBarState) =>
  resizeBarContent(s).hints.map((h) => h.keys.join(" "));

describe("resizeBarContent（Resize bar の今効くキー。#706）", () => {
  const panes: ResizeBarState = {
    scope: "panes",
    canPick: false,
    picked: false,
    tabsShown: false,
  };

  it("タブのリサイズモード：境目が 1 つなら Tab を、選ぶまでは = を出さない", () => {
    assert.deepEqual(keys(panes), ["h j k l", "Esc"]);
    assert.deepEqual(keys({ ...panes, canPick: true }), [
      "h j k l",
      "Tab",
      "Esc",
    ]);
    assert.deepEqual(keys({ ...panes, canPick: true, picked: true }), [
      "h j k l",
      "Tab",
      "=",
      "Esc",
    ]);
  });

  it("Sidebar resize：3 段に分けていなければ j k を出さない", () => {
    const s: ResizeBarState = { ...panes, scope: "sidebar" };
    assert.deepEqual(keys(s), ["h l", "=", "Esc"]);
    assert.deepEqual(keys({ ...s, tabsShown: true }), [
      "h l",
      "j k",
      "=",
      "Esc",
    ]);
  });

  it("ファイルツリーと CHANGES の境目：j k だけ", () => {
    assert.deepEqual(keys({ ...panes, scope: "tree" }), ["j k", "=", "Esc"]);
  });

  it("見出しは、どの境目を動かしているかで変わる", () => {
    const titles = (["panes", "sidebar", "tree"] as const).map(
      (scope) => resizeBarContent({ ...panes, scope }).title,
    );
    assert.deepEqual(titles, ["Resize mode", "Sidebar resize", "Resize"]);
  });
});
