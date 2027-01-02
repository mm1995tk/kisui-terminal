// Detached Window の画面で、Terminal tab に効くキー（#609）。
// そのタブの中で完結する操作のうち、リーダーを通さない Shortcut を持つものを、Main Window と同じキーで受ける
// （ペインを分ける・閉じる・フォーカスしているペインだけを出す・リサイズモード）。キーの割り当ては commands.ts の Shortcut をそのまま使う
// （Main Window と食い違わないように、ここに書き写さない）。リーダーは、Detached Window の画面のキーの処理が受ける（#614）。
// DOM には触らない。
import type { SplitDir } from "../../infrastructure/rpc/protocol.ts";
import { isLeaderKey, shortcutCommand } from "../commands/commands.ts";
import type { KeyLike } from "../commands/guiKeys.ts";
import { isComposingKey } from "#ui-kit/ime.ts";

/** Detached Window の Terminal tab でできる操作。 */
export type DetachedTabOp =
  /** キーを向けているペインを dir に分けて、ターミナルを足す */
  | { kind: "split"; dir: SplitDir }
  /** キーを向けているペインを閉じる */
  | { kind: "close" }
  /** キーを向けているペインだけを出す・全部を戻す */
  | { kind: "zoom" }
  /** リサイズモードに入る・出る（#614） */
  | { kind: "resize" };

const DIRS: readonly string[] = ["right", "down", "left", "up"];

/**
 * キー e で行う操作。
 * - 操作：この Window でできる Shortcut。
 * - "none"：リーダーか、この Window ではできない Shortcut（Main Window の操作）。何もしないが、ターミナルのプログラムにも渡さない
 *   （Main Window でも、プログラムに渡らないキー）。
 * - null：kisui-terminal のキーではない。ターミナルに渡す。かな漢字変換のキーも、ここ。
 */
export function detachedTabKey(
  e: KeyLike,
  mac: boolean,
): DetachedTabOp | "none" | null {
  if (isComposingKey(e)) return null;
  if (isLeaderKey(e, mac)) return "none";
  const c = shortcutCommand(e, mac);
  if (!c) return null;
  switch (c.id) {
    case "pane.split":
      return typeof c.arg === "string" && DIRS.includes(c.arg)
        ? { kind: "split", dir: c.arg as SplitDir }
        : "none";
    case "pane.close":
      return { kind: "close" };
    case "pane.zoom":
      return { kind: "zoom" };
    case "pane.resize":
      return { kind: "resize" };
    default:
      return "none";
  }
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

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
        detachedTabKey(
          key("D", { metaKey: true, shiftKey: true }, "KeyD"),
          true,
        ),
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
        detachedTabKey(
          key("P", { metaKey: true, shiftKey: true }, "KeyP"),
          true,
        ),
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
}
