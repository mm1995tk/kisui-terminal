import { describe, expect, it } from "vitest";

import { resizeBarContent, type ResizeBarState } from "./resizeBar.ts";

const keys = (s: ResizeBarState) =>
  resizeBarContent(s).hints.map((h) => h.keys.join(" "));

describe("resizeBarContent（Resize bar の今効くキー。#706）", () => {
  const panes: ResizeBarState = {
    scope: "panes",
    canPick: false,
    float: false,
    picked: false,
    tabsShown: false,
  };

  it("タブのリサイズモード：境目が 1 つなら Tab を、選ぶまでは = を出さない", () => {
    expect(keys(panes)).toStrictEqual(["h j k l", "Esc"]);
    expect(keys({ ...panes, canPick: true })).toStrictEqual([
      "h j k l",
      "Tab",
      "Esc",
    ]);
    expect(keys({ ...panes, canPick: true, picked: true })).toStrictEqual([
      "h j k l",
      "Tab",
      "=",
      "Esc",
    ]);
  });

  it("Sidebar resize：段に分けていなければ j k を出さない", () => {
    const s: ResizeBarState = { ...panes, scope: "sidebar" };
    expect(keys(s)).toStrictEqual(["h l", "=", "Esc"]);
    expect(keys({ ...s, tabsShown: true })).toStrictEqual([
      "h l",
      "j k",
      "=",
      "Esc",
    ]);
  });

  it("見出しは、どの境目を動かしているかで変わる", () => {
    const titles = (["panes", "sidebar"] as const).map(
      (scope) => resizeBarContent({ ...panes, scope }).title,
    );
    expect(titles).toStrictEqual(["Resize mode", "Sidebar resize"]);
  });
});
