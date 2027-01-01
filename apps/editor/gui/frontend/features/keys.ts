// KeyboardEvent を、shj に送るキー（KeyPress）にする。キーの意味は shj が決めるので、ここは形を直すだけ。

import type { KeyLike } from "#desktop/features/commands/guiKeys.ts";
import type { KeyPress, Mod } from "../../schema/wire.ts";

/** KeyboardEvent のうち、ここで使う項目。 */
export interface KeyEventLike extends KeyLike {
  getModifierState?(key: string): boolean;
}

/** 名前のあるキー。右が shj の名前（internal/core/internal/keys/names.go）。 */
const NAMED: Readonly<Record<string, string>> = {
  Enter: "enter",
  Tab: "tab",
  Backspace: "backspace",
  Escape: "esc",
  ArrowUp: "up",
  ArrowDown: "down",
  ArrowLeft: "left",
  ArrowRight: "right",
  Insert: "insert",
  Delete: "delete",
  PageUp: "pgup",
  PageDown: "pgdown",
  Home: "home",
  End: "end",
  Clear: "begin",
  Pause: "pause",
  PrintScreen: "printscreen",
  ContextMenu: "menu",
};

/** US 配列の、code の位置のキーの文字（そのまま・Shift つき）。 */
const US = new Map<string, readonly [string, string]>([
  ["Minus", ["-", "_"]],
  ["Equal", ["=", "+"]],
  ["BracketLeft", ["[", "{"]],
  ["BracketRight", ["]", "}"]],
  ["Backslash", ["\\", "|"]],
  ["Semicolon", [";", ":"]],
  ["Quote", ["'", '"']],
  ["Backquote", ["`", "~"]],
  ["Comma", [",", "<"]],
  ["Period", [".", ">"]],
  ["Slash", ["/", "?"]],
  ...[..."abcdefghijklmnopqrstuvwxyz"].map(
    (c) => [`Key${c.toUpperCase()}`, [c, c.toUpperCase()]] as const,
  ),
  ...[...")!@#$%^&*("].map((c, i) => [`Digit${i}`, [`${i}`, c]] as const),
]);

/**
 * shj に送る、macOS の Cmd のキー（insert モードの操作。意味は shj の feature/editkeys/insert.go）。右は、Shift と一緒でも送るか。
 * ほかの Cmd のキーは、OS（隠す・終了）と WebView（貼り付け）のもの。
 */
const CMD = new Map([
  ["left", true],
  ["right", true],
  ["up", true],
  ["down", true],
  ["z", true],
  ["a", false],
  ["c", false],
  ["f", false],
  ["l", false],
  ["s", false],
  ["x", false],
  ["/", false],
  ["enter", false],
  ["backspace", false],
  ["delete", false],
]);

/** Cmd と一緒に押した press を、shj に送るか。 */
export function sendsCmd(press: KeyPress): boolean {
  const shift = CMD.get(press.base || press.code);
  return (
    shift !== undefined &&
    press.mods.every((m) => m === "super" || (m === "shift" && shift))
  );
}

/** 1 文字か（サロゲートペアの文字も 1 文字）。 */
const isChar = (key: string) => [...key].length === 1;

/**
 * 押したキー。画面だけで使うキー（修飾キーだけ・デッドキーなど）では undefined。
 * macOS の Option は Alt として扱い、Option で変わった字（å など）ではなく、押したキーの字を渡す（ターミナルと同じ）。
 */
export function toPress(e: KeyEventLike, mac: boolean): KeyPress | undefined {
  // AltGr は字を打つためのキー（Windows では Ctrl+Alt として届く）
  const altGraph = !mac && !!e.getModifierState?.("AltGraph");
  const ctrl = e.ctrlKey && !altGraph;
  const alt = e.altKey && !altGraph;
  const mods: Mod[] = [];
  if (e.shiftKey) mods.push("shift");
  if (alt) mods.push("alt");
  if (ctrl) mods.push("ctrl");
  if (e.metaKey) mods.push("super");
  const rest = { mods, repeat: !!e.repeat };
  const plain = !ctrl && !alt && !e.metaKey;

  const fn = /^F([1-9]|[1-5]\d|6[0-3])$/.exec(e.key);
  const name = fn ? `f${fn[1]}` : NAMED[e.key];
  if (name) return { code: name, shifted: "", base: "", text: "", ...rest };
  // Option+Space で入る字（U+00A0）も、空白のキー
  if (e.key === " " || e.code === "Space")
    return {
      code: "space",
      shifted: "",
      base: "",
      text: plain ? " " : "",
      ...rest,
    };

  const us = US.get(e.code ?? "");
  const typed = mac && alt && us ? us[e.shiftKey ? 1 : 0] : e.key;
  if (!isChar(typed)) return undefined;
  const lower = typed.toLowerCase();
  const letter = lower !== typed.toUpperCase() && isChar(lower);
  const code = letter
    ? lower
    : e.shiftKey && us && us[1] === typed
      ? us[0]
      : typed;
  return {
    code,
    shifted: e.shiftKey ? typed : letter ? typed.toUpperCase() : "",
    base: us?.[0] ?? "",
    text: plain ? typed : "",
    ...rest,
  };
}
