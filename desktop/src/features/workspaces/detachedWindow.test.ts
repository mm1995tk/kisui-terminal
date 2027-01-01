import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { isDetachedWindowLabel } from "./detachedWindow.ts";

describe("Detached Window のラベルの見分け", () => {
  it("native 側が作るラベル（detached-<番号>）だけを Detached Window とみなす", () => {
    assert.equal(isDetachedWindowLabel("detached-1"), true);
    assert.equal(isDetachedWindowLabel("detached-27"), true);
  });

  it("Main Window・履歴の Window・内蔵ブラウザのタブ・Tauri の外は Detached Window ではない", () => {
    for (const label of [
      "main",
      "clipboard-history",
      "browser-detached-1",
      "detached-",
      "detached-0",
      "detached-1x",
      "",
      undefined,
    ])
      assert.equal(isDetachedWindowLabel(label), false, String(label));
  });
});
