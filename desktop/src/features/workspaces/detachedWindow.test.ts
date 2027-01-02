import { describe, expect, it } from "vitest";

import { isDetachedWindowLabel } from "./detachedWindow.ts";

describe("Detached Window のラベルの見分け", () => {
  it("native 側が作るラベル（detached-<番号>）だけを Detached Window とみなす", () => {
    expect(isDetachedWindowLabel("detached-1")).toBe(true);
    expect(isDetachedWindowLabel("detached-27")).toBe(true);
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
      expect(isDetachedWindowLabel(label), String(label)).toBe(false);
  });
});
