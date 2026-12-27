import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { detachedTabKey } from "./detachedKeys.ts";

const key = (
  key: string,
  mods: Partial<
    Record<"metaKey" | "ctrlKey" | "shiftKey" | "altKey", boolean>
  > = {},
  code = "",
) => ({
  key,
  code,
  metaKey: false,
  ctrlKey: false,
  shiftKey: false,
  altKey: false,
  ...mods,
});

describe("detachedTabKey（Detached Window の Terminal tab に効くキー）", () => {
  it("ペインを分ける・閉じる・フォーカスしているペインだけを出すは、Main Window と同じ Shortcut で受ける", () => {
    assert.deepEqual(
      detachedTabKey(key("d", { metaKey: true }, "KeyD"), true),
      {
        kind: "split",
        dir: "right",
      },
    );
    assert.deepEqual(
      detachedTabKey(key("D", { metaKey: true, shiftKey: true }, "KeyD"), true),
      { kind: "split", dir: "down" },
    );
    assert.deepEqual(
      detachedTabKey(key("w", { metaKey: true }, "KeyW"), true),
      {
        kind: "close",
      },
    );
    assert.deepEqual(
      detachedTabKey(
        key("Enter", { metaKey: true, shiftKey: true }, "Enter"),
        true,
      ),
      { kind: "zoom" },
    );
    assert.deepEqual(
      detachedTabKey(
        key("D", { ctrlKey: true, shiftKey: true }, "KeyD"),
        false,
      ),
      { kind: "split", dir: "right" },
    );
    assert.deepEqual(
      detachedTabKey(
        key("M", { ctrlKey: true, shiftKey: true }, "KeyM"),
        false,
      ),
      { kind: "zoom" },
    );
  });

  it("リーダーと、この Window ではできない Shortcut は、何もしないが、ターミナルにも渡さない", () => {
    assert.equal(
      detachedTabKey(key("k", { metaKey: true }, "KeyK"), true),
      "none",
    );
    assert.equal(
      detachedTabKey(key("P", { metaKey: true, shiftKey: true }, "KeyP"), true),
      "none",
    );
  });

  it("ほかのキーは、ターミナルに渡す", () => {
    assert.equal(detachedTabKey(key("a", {}, "KeyA"), true), null);
    assert.equal(
      detachedTabKey(key("c", { ctrlKey: true }, "KeyC"), true),
      null,
    );
    // macOS でない所の Ctrl+W は、シェルのキー（Shortcut ではない）
    assert.equal(
      detachedTabKey(key("w", { ctrlKey: true }, "KeyW"), false),
      null,
    );
  });

  it("かな漢字変換のキーは、Shortcut に当たる形でも受けない", () => {
    assert.equal(
      detachedTabKey(
        { ...key("d", { metaKey: true }, "KeyD"), isComposing: true },
        true,
      ),
      null,
    );
    assert.equal(
      detachedTabKey(
        { ...key("Process", { metaKey: true }), keyCode: 229 },
        true,
      ),
      null,
    );
  });
});
