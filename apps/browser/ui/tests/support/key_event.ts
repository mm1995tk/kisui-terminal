// 押したキーの見本。
import type { KeyLike } from "#desktop/features/commands/gui_keys.ts";

/**
 * 押したキー。修飾キーは前に `+` でつなぐ（`Ctrl+Shift+Enter`。macOS の Cmd は `Cmd`、Option は `Alt`）。
 * 変換中のキーは、over に isComposing か keyCode（229）を渡す。
 */
export function keyEvent(keys: string, over: Partial<KeyLike> = {}): KeyLike {
  const [, mods, key] = /^((?:(?:Ctrl|Shift|Alt|Cmd)\+)*)(.+)$/.exec(keys)!;
  return {
    key: key!,
    ctrlKey: mods!.includes("Ctrl+"),
    shiftKey: mods!.includes("Shift+"),
    altKey: mods!.includes("Alt+"),
    metaKey: mods!.includes("Cmd+"),
    ...over,
  };
}
