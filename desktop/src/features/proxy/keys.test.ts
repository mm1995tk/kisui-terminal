import { describe, expect, it } from "vitest";

import { proxyEditKey, proxyPanelKey } from "./keys.ts";

const key = (key: string, mods: Partial<KeyboardEventInit> = {}) => ({
  key,
  ctrlKey: false,
  metaKey: false,
  altKey: false,
  shiftKey: false,
  ...mods,
});

describe("プロキシのパネルのキー", () => {
  it("一覧を動かす・中身を切り替える・戻る・閉じる", () => {
    expect(proxyPanelKey(key("j"))).toBe("next");
    expect(proxyPanelKey(key("ArrowUp"))).toBe("prev");
    expect(proxyPanelKey(key("g"))).toBe("first");
    expect(proxyPanelKey(key("G", { shiftKey: true }))).toBe("last");
    expect(proxyPanelKey(key("Tab"))).toBe("side");
    expect(proxyPanelKey(key("Tab", { shiftKey: true }))).toBe("side");
    expect(proxyPanelKey(key("l"))).toBe("side");
    expect(proxyPanelKey(key("Escape"))).toBe("back");
    expect(proxyPanelKey(key("q"))).toBe("close");
    expect(proxyPanelKey(key("e"))).toBe("edit");
    expect(proxyPanelKey(key("i"))).toBe("hold");
    expect(proxyPanelKey(key("f"))).toBe("forward");
    expect(proxyPanelKey(key("d"))).toBe("drop");
  });

  it("修飾キーつき・ほかのキーは受けない（リーダーや Shortcut に残す）", () => {
    expect(proxyPanelKey(key("j", { ctrlKey: true }))).toBeNull();
    expect(proxyPanelKey(key("k", { metaKey: true }))).toBeNull();
    expect(proxyPanelKey(key("x"))).toBeNull();
    expect(proxyPanelKey(key("?", { shiftKey: true }))).toBeNull();
  });
});

describe("要求を書き換える欄のキー（#410）", () => {
  it("Cmd+Enter（macOS）・Ctrl+Enter（ほか）で送り、Esc でやめる", () => {
    expect(proxyEditKey(key("Enter", { metaKey: true }), true)).toBe("send");
    expect(proxyEditKey(key("Enter", { ctrlKey: true }), false)).toBe("send");
    expect(proxyEditKey(key("Escape"), true)).toBe("cancel");
  });

  it("Enter だけ・ほかの修飾キー・字は欄に残す", () => {
    expect(proxyEditKey(key("Enter"), true)).toBeNull();
    expect(proxyEditKey(key("Enter", { ctrlKey: true }), true)).toBeNull();
    expect(proxyEditKey(key("Enter", { metaKey: true }), false)).toBeNull();
    expect(
      proxyEditKey(key("Enter", { metaKey: true, shiftKey: true }), true),
    ).toBeNull();
    expect(proxyEditKey(key("e"), true)).toBeNull();
    expect(proxyEditKey(key("q"), true)).toBeNull();
  });

  it("かな漢字変換の確定は受けない", () => {
    expect(
      proxyEditKey(key("Enter", { metaKey: true, isComposing: true }), true),
    ).toBeNull();
  });
});
