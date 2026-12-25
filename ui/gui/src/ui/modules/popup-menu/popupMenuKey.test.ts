import assert from "node:assert/strict";
import { describe, it } from "node:test";

import type { KeyLike } from "../../../features/commands/guiKeys.ts";
import { popupMenuKey } from "./popupMenuKey.ts";

const key = (k: string, mods: Partial<KeyLike> = {}): KeyLike => ({
  key: k,
  ctrlKey: false,
  shiftKey: false,
  altKey: false,
  metaKey: false,
  ...mods,
});

describe("メニュー（PopupMenu）が開いている間のキー", () => {
  it("Esc で閉じ、↓ ↑ で選んでいる項目を動かす", () => {
    assert.deepEqual(popupMenuKey(key("Escape")), { kind: "close" });
    assert.deepEqual(popupMenuKey(key("ArrowDown")), {
      kind: "move",
      to: "next",
    });
    assert.deepEqual(popupMenuKey(key("ArrowUp")), {
      kind: "move",
      to: "prev",
    });
  });

  it("Enter は受けない（選んでいる項目のボタンが受ける）。字も受けない", () => {
    for (const k of ["Enter", "t", "j", "Tab"])
      assert.equal(popupMenuKey(key(k)), null, k);
  });

  it("Ctrl・Cmd・Alt を重ねたものと、変換中のキーは受けない", () => {
    assert.equal(popupMenuKey(key("ArrowDown", { metaKey: true })), null);
    assert.equal(popupMenuKey(key("ArrowDown", { ctrlKey: true })), null);
    assert.equal(popupMenuKey(key("Escape", { altKey: true })), null);
    assert.equal(popupMenuKey(key("Escape", { isComposing: true })), null);
    assert.equal(popupMenuKey(key("Escape", { keyCode: 229 })), null);
  });
});
