import { describe, expect, it } from "vitest";

import { isComposingKey } from "./ime.ts";

describe("isComposingKey", () => {
  it("変換中のキー（isComposing）は変換のキー", () => {
    expect(isComposingKey({ key: "Enter", isComposing: true })).toBe(true);
    expect(isComposingKey({ key: "Escape", isComposing: true })).toBe(true);
    expect(isComposingKey({ key: "a", isComposing: true })).toBe(true);
  });

  it("compositionend の後に keyCode 229 で来る、変換を確定する Enter も変換のキー（macOS の WKWebView）", () => {
    expect(
      isComposingKey({ key: "Enter", isComposing: false, keyCode: 229 }),
    ).toBe(true);
    expect(isComposingKey({ key: "Enter", keyCode: 229 })).toBe(true);
  });

  it("key が Process のキーも変換のキー", () => {
    expect(isComposingKey({ key: "Process", keyCode: 13 })).toBe(true);
    expect(isComposingKey({ key: "Process" })).toBe(true);
  });

  it("変換をしていない Enter・Esc・字は変換のキーではない", () => {
    expect(isComposingKey({ key: "Enter" })).toBe(false);
    expect(isComposingKey({ key: "Enter", keyCode: 13 })).toBe(false);
    expect(
      isComposingKey({ key: "Escape", isComposing: false, keyCode: 27 }),
    ).toBe(false);
    expect(isComposingKey({ key: "a", keyCode: 65 })).toBe(false);
  });
});
