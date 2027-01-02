// KeyboardEvent を、shj に送るキー（KeyPress）にする。キーの意味は shj が決めるので、ここは形を直すだけ。

import type { KeyLike } from "#desktop/features/commands/gui_keys.ts";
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

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;

  /** 押したキー。mods は、S（Shift）・C（Ctrl）・A（Alt）・M（Cmd）の並び */
  const ev = (key: string, code = "", mods = "", more = {}): KeyEventLike => ({
    key,
    code,
    shiftKey: mods.includes("S"),
    ctrlKey: mods.includes("C"),
    altKey: mods.includes("A"),
    metaKey: mods.includes("M"),
    ...more,
  });
  /** code・打つ字・US 配列の字・Shift の字・修飾キーの順に並べる。 */
  const press = (e: KeyEventLike, mac = false) => {
    const p = toPress(e, mac);
    return p && [p.code, p.text, p.base, p.shifted, p.mods.join("+")];
  };

  it.each([
    ["a", "KeyA", "", ["a", "a", "a", "A", ""]],
    ["A", "KeyA", "S", ["a", "A", "a", "A", "shift"]],
    ["%", "Digit5", "S", ["5", "%", "5", "%", "shift"]],
    ["あ", "", "", ["あ", "あ", "", "", ""]],
    // JIS 配列の記号には、US 配列の字を添える
    [":", "Quote", "", [":", ":", "'", "", ""]],
    // 修飾キーと一緒なら、打つ字は空
    ["d", "KeyD", "C", ["d", "", "d", "D", "ctrl"]],
    ["x", "KeyX", "A", ["x", "", "x", "X", "alt"]],
    ["s", "KeyS", "M", ["s", "", "s", "S", "super"]],
  ])("字のキー %s（%s %s）", (key, code, mods, want) => {
    expect(press(ev(key, code, mods))).toStrictEqual(want);
  });

  it.each([
    ["å", "KeyA", "A", ["a", "", "a", "A", "alt"]],
    ["Dead", "KeyN", "A", ["n", "", "n", "N", "alt"]],
    ["Í", "KeyS", "AS", ["s", "", "s", "S", "shift+alt"]],
    ["\u00a0", "Space", "A", ["space", "", "", "", "alt"]],
  ])(
    "macOS の Option で変わった字（%s）は使わず、押したキーの字にする",
    (key, code, mods, want) => {
      expect(press(ev(key, code, mods), true)).toStrictEqual(want);
    },
  );

  it("AltGr で打った字は、打つ字として渡す", () => {
    const getModifierState = (k: string) => k === "AltGraph";
    expect(press(ev("@", "KeyQ", "CA", { getModifierState }))).toStrictEqual([
      "@",
      "@",
      "q",
      "",
      "",
    ]);
  });

  it("名前のあるキーは、shj の名前にする。打つ字があるのは空白だけ", () => {
    const names = ["Escape", "PageDown", "ArrowUp", "F1", "F24", " ", "Enter"];
    expect(
      names.map((key) => press(ev(key))?.slice(0, 2).join(":")),
    ).toStrictEqual([
      "esc:",
      "pgdown:",
      "up:",
      "f1:",
      "f24:",
      "space: ",
      "enter:",
    ]);
  });

  it("修飾キーだけ・デッドキー・分からないキーは送らない", () => {
    for (const key of ["Shift", "Meta", "Dead", "CapsLock", "Unidentified"])
      expect(toPress(ev(key), false), key).toBeUndefined();
  });

  it("押し続けたことを渡す", () => {
    const e = ev("j", "KeyJ", "", { repeat: true });
    expect(toPress(e, false)?.repeat).toBe(true);
  });
}
