import { describe, expect, it } from "vitest";

import type { ConfirmKeyLike } from "../confirm/confirmKey.ts";
import { popupMenuKey } from "./popupMenuKey.ts";

const key = (
  k: string,
  mods: Partial<ConfirmKeyLike> = {},
): ConfirmKeyLike => ({
  key: k,
  ctrlKey: false,
  altKey: false,
  metaKey: false,
  ...mods,
});

describe("メニュー（PopupMenu）が開いている間のキー", () => {
  it("Esc で閉じ、↓ ↑ で選んでいる項目を動かす", () => {
    expect(popupMenuKey(key("Escape"))).toStrictEqual({ kind: "close" });
    expect(popupMenuKey(key("ArrowDown"))).toStrictEqual({
      kind: "move",
      to: "next",
    });
    expect(popupMenuKey(key("ArrowUp"))).toStrictEqual({
      kind: "move",
      to: "prev",
    });
  });

  it("Enter は受けない（選んでいる項目のボタンが受ける）。字も受けない", () => {
    for (const k of ["Enter", "t", "j", "Tab"])
      expect(popupMenuKey(key(k)), k).toBeNull();
  });

  it("Ctrl・Cmd・Alt を重ねたものと、変換中のキーは受けない", () => {
    expect(popupMenuKey(key("ArrowDown", { metaKey: true }))).toBeNull();
    expect(popupMenuKey(key("ArrowDown", { ctrlKey: true }))).toBeNull();
    expect(popupMenuKey(key("Escape", { altKey: true }))).toBeNull();
    expect(popupMenuKey(key("Escape", { isComposing: true }))).toBeNull();
    expect(popupMenuKey(key("Escape", { keyCode: 229 }))).toBeNull();
  });
});
