// Detached Window の画面で、Terminal tab に効くキー（#609）。
// そのタブの中で完結する操作のうち、リーダーを通さない Shortcut を持つものを、Main Window と同じキーで受ける
// （ペインを分ける・閉じる・フォーカスしているペインだけを出す・リサイズモード）。キーの割り当ては commands.ts の Shortcut をそのまま使う
// （Main Window と食い違わないように、ここに書き写さない）。リーダーは、Detached Window の画面のキーの処理が受ける（#614）。
// DOM には触らない。
import type { SplitDir } from "../../infrastructure/rpc/protocol.ts";
import { isLeaderKey } from "../commands/commands.ts";
import { shortcutCommand } from "../commands/shortcuts.ts";
import type { KeyLike } from "../commands/gui_keys.ts";
import { isComposingKey } from "#support/ui/ime.ts";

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
  const { expect, it } = import.meta.vitest;

  const META = { metaKey: true };
  const CTRL = { ctrlKey: true };
  const SHIFT = { shiftKey: true };
  const split = (dir: string) => ({ kind: "split", dir });

  it.each([
    // ペインを分ける・閉じる・フォーカスしているペインだけを出すは、Main Window と同じ Shortcut で受ける
    ["Mac", "d", "KeyD", META, split("right")],
    ["Mac", "D", "KeyD", { ...META, ...SHIFT }, split("down")],
    ["Mac", "w", "KeyW", META, { kind: "close" }],
    ["Mac", "Enter", "Enter", { ...META, ...SHIFT }, { kind: "zoom" }],
    ["ほか", "D", "KeyD", { ...CTRL, ...SHIFT }, split("right")],
    ["ほか", "M", "KeyM", { ...CTRL, ...SHIFT }, { kind: "zoom" }],
    // リーダーと、この Window ではできない Shortcut は、何もしないが、ターミナルにも渡さない
    ["Mac", "k", "KeyK", META, "none"],
    ["Mac", "P", "KeyP", { ...META, ...SHIFT }, "none"],
    // ほかのキーは、ターミナルに渡す。macOS でない所の Ctrl+W は、シェルのキー
    ["Mac", "a", "KeyA", {}, null],
    ["Mac", "c", "KeyC", CTRL, null],
    ["ほか", "w", "KeyW", CTRL, null],
    // かな漢字変換のキーは、Shortcut に当たる形でも受けない
    ["Mac", "d", "KeyD", { ...META, isComposing: true }, null],
    ["Mac", "Process", "", { ...META, keyCode: 229 }, null],
  ])("%s の %s（%s %o）", (os, key, code, mods, want) => {
    const e = {
      key,
      code,
      metaKey: false,
      ctrlKey: false,
      shiftKey: false,
      altKey: false,
      ...mods,
    };
    expect(detachedTabKey(e, os === "Mac")).toStrictEqual(want);
  });
}
