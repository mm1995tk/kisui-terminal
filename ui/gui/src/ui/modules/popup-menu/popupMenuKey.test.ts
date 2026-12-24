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
  const keys = ["t", undefined, "b", "B"];

  it("Esc で閉じ、↓ ↑ で選んでいる項目を動かす", () => {
    assert.deepEqual(popupMenuKey(key("Escape"), keys), { kind: "close" });
    assert.deepEqual(popupMenuKey(key("ArrowDown"), keys), {
      kind: "move",
      to: "next",
    });
    assert.deepEqual(popupMenuKey(key("ArrowUp"), keys), {
      kind: "move",
      to: "prev",
    });
  });

  it("項目の字で、その項目に決める（大文字と小文字は別）", () => {
    assert.deepEqual(popupMenuKey(key("t"), keys), { kind: "pick", index: 0 });
    assert.deepEqual(popupMenuKey(key("b"), keys), { kind: "pick", index: 2 });
    assert.deepEqual(popupMenuKey(key("B", { shiftKey: true }), keys), {
      kind: "pick",
      index: 3,
    });
  });

  it("Enter は受けない（選んでいる項目のボタンが受ける）。字の無い項目と、ほかの字も受けない", () => {
    for (const k of ["Enter", "d", "T", "j", "Tab"])
      assert.equal(popupMenuKey(key(k), keys), null, k);
  });

  it("Ctrl・Cmd・Alt を重ねたものと、変換中のキーは受けない", () => {
    assert.equal(popupMenuKey(key("t", { metaKey: true }), keys), null);
    assert.equal(popupMenuKey(key("t", { ctrlKey: true }), keys), null);
    assert.equal(popupMenuKey(key("b", { altKey: true }), keys), null);
    assert.equal(
      popupMenuKey(key("Escape", { isComposing: true }), keys),
      null,
    );
    assert.equal(popupMenuKey(key("t", { keyCode: 229 }), keys), null);
  });
});
