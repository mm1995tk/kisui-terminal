import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { isComposingKey } from "./ime.ts";

describe("isComposingKey", () => {
  it("変換中のキー（isComposing）は変換のキー", () => {
    assert.equal(isComposingKey({ key: "Enter", isComposing: true }), true);
    assert.equal(isComposingKey({ key: "Escape", isComposing: true }), true);
    assert.equal(isComposingKey({ key: "a", isComposing: true }), true);
  });

  it("compositionend の後に keyCode 229 で来る、変換を確定する Enter も変換のキー（macOS の WKWebView）", () => {
    assert.equal(
      isComposingKey({ key: "Enter", isComposing: false, keyCode: 229 }),
      true,
    );
    assert.equal(isComposingKey({ key: "Enter", keyCode: 229 }), true);
  });

  it("key が Process のキーも変換のキー", () => {
    assert.equal(isComposingKey({ key: "Process", keyCode: 13 }), true);
    assert.equal(isComposingKey({ key: "Process" }), true);
  });

  it("変換をしていない Enter・Esc・字は変換のキーではない", () => {
    assert.equal(isComposingKey({ key: "Enter" }), false);
    assert.equal(isComposingKey({ key: "Enter", keyCode: 13 }), false);
    assert.equal(
      isComposingKey({ key: "Escape", isComposing: false, keyCode: 27 }),
      false,
    );
    assert.equal(isComposingKey({ key: "a", keyCode: 65 }), false);
  });
});
