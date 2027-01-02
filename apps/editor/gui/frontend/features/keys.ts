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

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const ev = (key: string, code: string, mods = "", more = {}) => ({
    key,
    code,
    shiftKey: mods.includes("S"),
    ctrlKey: mods.includes("C"),
    altKey: mods.includes("A"),
    metaKey: mods.includes("M"),
    ...more,
  });
  /** 主な項目だけを並べる。 */
  const press = (e: ReturnType<typeof ev>, mac = false) => {
    const p = toPress(e, mac);
    return p && [p.code, p.text, p.base, p.shifted, p.mods.join("+")];
  };

  describe("toPress", () => {
    it("字のキーは、Shift を除いた字と、打つ字を渡す", () => {
      expect(press(ev("a", "KeyA"))).toStrictEqual(["a", "a", "a", "A", ""]);
      expect(press(ev("A", "KeyA", "S"))).toStrictEqual([
        "a",
        "A",
        "a",
        "A",
        "shift",
      ]);
      expect(press(ev("%", "Digit5", "S"))).toStrictEqual([
        "5",
        "%",
        "5",
        "%",
        "shift",
      ]);
      expect(press(ev("あ", ""))).toStrictEqual(["あ", "あ", "", "", ""]);
    });

    it("JIS 配列の記号は、打つ字をそのまま渡し、US 配列の字を添える", () => {
      expect(press(ev(":", "Quote"))).toStrictEqual([":", ":", "'", "", ""]);
    });

    it("Ctrl・Alt・Cmd と一緒のときは、打つ字は空", () => {
      expect(press(ev("d", "KeyD", "C"))).toStrictEqual([
        "d",
        "",
        "d",
        "D",
        "ctrl",
      ]);
      expect(press(ev("x", "KeyX", "A"))).toStrictEqual([
        "x",
        "",
        "x",
        "X",
        "alt",
      ]);
      expect(press(ev("s", "KeyS", "M"))).toStrictEqual([
        "s",
        "",
        "s",
        "S",
        "super",
      ]);
    });

    it("macOS の Option で変わった字は使わず、押したキーの字にする", () => {
      expect(press(ev("å", "KeyA", "A"), true)).toStrictEqual([
        "a",
        "",
        "a",
        "A",
        "alt",
      ]);
      expect(press(ev("Dead", "KeyN", "A"), true)).toStrictEqual([
        "n",
        "",
        "n",
        "N",
        "alt",
      ]);
      expect(press(ev("Í", "KeyS", "AS"), true)).toStrictEqual([
        "s",
        "",
        "s",
        "S",
        "shift+alt",
      ]);
      expect(press(ev("\u00a0", "Space", "A"), true)).toStrictEqual([
        "space",
        "",
        "",
        "",
        "alt",
      ]);
    });

    it("AltGr で打った字は、打つ字として渡す", () => {
      const e = ev("@", "KeyQ", "CA", {
        getModifierState: (k: string) => k === "AltGraph",
      });
      expect(press(e)).toStrictEqual(["@", "@", "q", "", ""]);
    });

    it("名前のあるキーは、shj の名前にする", () => {
      const named = [
        ["Escape", "esc"],
        ["PageDown", "pgdown"],
        ["ArrowUp", "up"],
        ["F1", "f1"],
        ["F24", "f24"],
        [" ", "space"],
      ];
      for (const [key, name] of named)
        expect(toPress(ev(key!, ""), false)?.code).toBe(name);
      expect(toPress(ev(" ", "Space"), false)?.text).toBe(" ");
      expect(toPress(ev("Enter", "NumpadEnter"), false)?.text).toBe("");
    });

    it("修飾キーだけ・デッドキー・分からないキーは送らない", () => {
      for (const key of ["Shift", "Meta", "Dead", "CapsLock", "Unidentified"])
        expect(toPress(ev(key, ""), false)).toBeUndefined();
    });

    it("押し続けたことを渡す", () => {
      expect(
        toPress(ev("j", "KeyJ", "", { repeat: true }), false)?.repeat,
      ).toBe(true);
    });
  });
}
