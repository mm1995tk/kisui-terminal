import { describe, expect, it } from "vitest";

import { isNewTab, moveSelection, newTabKey, NEW_TAB_URL } from "./newTab.ts";

const ev = (key: string, mods = "", isComposing = false) => ({
  key,
  ctrlKey: mods.includes("c"),
  shiftKey: mods.includes("s"),
  altKey: mods.includes("a"),
  metaKey: mods.includes("m"),
  isComposing,
});

describe("新しいタブのページ（#238）", () => {
  it("URL が空のタブが、新しいタブのページ", () => {
    expect(isNewTab({ url: NEW_TAB_URL })).toBe(true);
    expect(isNewTab({ url: "https://example.com/" })).toBe(false);
  });

  it("↓ ↑ と Ctrl+J / Ctrl+K で選び、Enter で開き、Esc でやめる", () => {
    expect(newTabKey(ev("ArrowDown"))).toStrictEqual({ kind: "step", step: 1 });
    expect(newTabKey(ev("ArrowUp"))).toStrictEqual({ kind: "step", step: -1 });
    expect(newTabKey(ev("j", "c"))).toStrictEqual({ kind: "step", step: 1 });
    expect(newTabKey(ev("k", "c"))).toStrictEqual({ kind: "step", step: -1 });
    expect(newTabKey(ev("Enter"))).toStrictEqual({ kind: "enter" });
    expect(newTabKey(ev("Escape"))).toStrictEqual({ kind: "cancel" });
  });

  it("字のキー・修飾つきの Enter・変換中のキーは受けない", () => {
    expect(newTabKey(ev("j"))).toBeNull();
    expect(newTabKey(ev("Enter", "s"))).toBeNull();
    expect(newTabKey(ev("Enter", "", true))).toBeNull();
    expect(newTabKey(ev("Escape", "", true))).toBeNull();
  });

  it("変換を確定する Enter が keyCode 229 で来ても開かない（macOS の WKWebView、#298）", () => {
    expect(newTabKey({ ...ev("Enter"), keyCode: 229 })).toBeNull();
    expect(newTabKey({ ...ev("Enter"), keyCode: 13 })).toStrictEqual({
      kind: "enter",
    });
  });

  it("選ぶ所は検索欄（-1）から始まり、端で回らない", () => {
    expect(moveSelection(-1, 1, 3)).toBe(0);
    expect(moveSelection(0, 1, 3)).toBe(1);
    expect(moveSelection(2, 1, 3)).toBe(2);
    expect(moveSelection(0, -1, 3)).toBe(-1);
    expect(moveSelection(-1, -1, 3)).toBe(-1);
    expect(moveSelection(-1, 1, 0)).toBe(-1);
  });
});
