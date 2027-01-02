import { describe, expect, it } from "vitest";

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
    expect(
      detachedTabKey(key("d", { metaKey: true }, "KeyD"), true),
    ).toStrictEqual({
      kind: "split",
      dir: "right",
    });
    expect(
      detachedTabKey(key("D", { metaKey: true, shiftKey: true }, "KeyD"), true),
    ).toStrictEqual({ kind: "split", dir: "down" });
    expect(
      detachedTabKey(key("w", { metaKey: true }, "KeyW"), true),
    ).toStrictEqual({
      kind: "close",
    });
    expect(
      detachedTabKey(
        key("Enter", { metaKey: true, shiftKey: true }, "Enter"),
        true,
      ),
    ).toStrictEqual({ kind: "zoom" });
    expect(
      detachedTabKey(
        key("D", { ctrlKey: true, shiftKey: true }, "KeyD"),
        false,
      ),
    ).toStrictEqual({ kind: "split", dir: "right" });
    expect(
      detachedTabKey(
        key("M", { ctrlKey: true, shiftKey: true }, "KeyM"),
        false,
      ),
    ).toStrictEqual({ kind: "zoom" });
  });

  it("リーダーと、この Window ではできない Shortcut は、何もしないが、ターミナルにも渡さない", () => {
    expect(detachedTabKey(key("k", { metaKey: true }, "KeyK"), true)).toBe(
      "none",
    );
    expect(
      detachedTabKey(key("P", { metaKey: true, shiftKey: true }, "KeyP"), true),
    ).toBe("none");
  });

  it("ほかのキーは、ターミナルに渡す", () => {
    expect(detachedTabKey(key("a", {}, "KeyA"), true)).toBeNull();
    expect(
      detachedTabKey(key("c", { ctrlKey: true }, "KeyC"), true),
    ).toBeNull();
    // macOS でない所の Ctrl+W は、シェルのキー（Shortcut ではない）
    expect(
      detachedTabKey(key("w", { ctrlKey: true }, "KeyW"), false),
    ).toBeNull();
  });

  it("かな漢字変換のキーは、Shortcut に当たる形でも受けない", () => {
    expect(
      detachedTabKey(
        { ...key("d", { metaKey: true }, "KeyD"), isComposing: true },
        true,
      ),
    ).toBeNull();
    expect(
      detachedTabKey(
        { ...key("Process", { metaKey: true }), keyCode: 229 },
        true,
      ),
    ).toBeNull();
  });
});
