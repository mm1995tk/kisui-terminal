// キーの書き方（"Cmd+Shift+D" のような文字列）と、KeyboardEvent がそれに当たるかの判定。
// コマンドの表（commands.ts）が、Shortcut を文字列で持ち、案内の表示と実際の判定の両方にこれを使う。
// DOM には触らない。

import { isComposingKey } from "#support/ui/ime.ts";
import { T } from "../../i18n/index.ts";
import type { KeyLike } from "./gui_keys.ts";

/** Shortcut 1 つを分けたもの。key は小文字の字か、Enter・Tab・Space・Escape・Backspace・=・-・数字。 */
export interface KeySpec {
  ctrl: boolean;
  shift: boolean;
  alt: boolean;
  meta: boolean;
  key: string;
}

/** "Cmd+Shift+D" を分ける。修飾キーは Cmd・Ctrl・Shift・Alt（Option）。最後の 1 つがキー（"Ctrl+=" の = も）。 */
export function parseSpec(s: string): KeySpec {
  const parts = s.split("+");
  // 最後が空なら、キーが + 自身（"Ctrl++"）
  const key = parts[parts.length - 1] === "" ? "+" : parts[parts.length - 1];
  const mods = new Set(
    parts.slice(0, parts[parts.length - 1] === "" ? -2 : -1),
  );
  for (const m of mods)
    if (!["Cmd", "Ctrl", "Shift", "Alt"].includes(m))
      throw new Error(T("keyspec.err", { key: s }));
  return {
    ctrl: mods.has("Ctrl"),
    shift: mods.has("Shift"),
    alt: mods.has("Alt"),
    meta: mods.has("Cmd"),
    key: key.length === 1 ? key.toLowerCase() : key,
  };
}

/** 修飾キーを押さずに、字のキー k を打ったか。code か key のどちらかで見る（配列や入力方式によって key が違うため）。 */
export function isKey(e: KeyLike, k: string): boolean {
  const c = e.code ?? "";
  switch (k) {
    case "+":
    case "=":
      return (
        e.key === "+" || e.key === "=" || c === "Equal" || c === "NumpadAdd"
      );
    case "-":
      return e.key === "-" || c === "Minus" || c === "NumpadSubtract";
    case "Enter":
      return e.key === "Enter";
    case "Tab":
    case "Escape":
    case "Backspace":
      return e.key === k;
    case "Space":
      return e.key === " " || c === "Space";
  }
  if (/^[0-9]$/.test(k))
    return e.key === k || c === `Digit${k}` || c === `Numpad${k}`;
  if (k.length === 1 && /[a-z]/.test(k))
    return e.key.toLowerCase() === k || c === `Key${k.toUpperCase()}`;
  return e.key === k;
}

/**
 * e が spec に当たるか。修飾キーは spec のとおり（多くても少なくても外れる）。
 * 例外：キーが + か = の Shortcut は、Shift を押していても押していなくても当たる（US 配列の + は Shift を伴うため）。
 * かな漢字変換中は当たらない。
 */
export function matchSpec(e: KeyLike, spec: KeySpec): boolean {
  if (isComposingKey(e)) return false;
  if (!!e.ctrlKey !== spec.ctrl || !!e.altKey !== spec.alt) return false;
  if (!!e.metaKey !== spec.meta) return false;
  const plus = spec.key === "+" || spec.key === "=";
  if (!plus && !!e.shiftKey !== spec.shift) return false;
  return isKey(e, spec.key);
}

/** 修飾キーだけのキーか（押している途中。リーダーの中で、これを押しただけでは出ない）。 */
export function isModifierOnly(e: { key: string }): boolean {
  return [
    "Shift",
    "Control",
    "Alt",
    "Meta",
    "AltGraph",
    "CapsLock",
    "OS",
  ].includes(e.key);
}

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;
  const { composing, press } = await import("../../../tests/support/keys.ts");

  it.each<[string, string, boolean]>([
    ["Cmd+Shift+D", "Cmd+Shift+D", true],
    // 修飾キーが多くても少なくても当たらない
    ["Cmd+Shift+D", "Cmd+d", false],
    ["Cmd+Shift+D", "Cmd+Alt+Shift+D", false],
    ["Cmd+Shift+D", "Ctrl+Cmd+Shift+D", false],
    ["Cmd+-", "Cmd+Shift+_", false],
    // + と = は、Shift の有る無しを見ない（US 配列の + は Shift を伴う）
    ["Ctrl+=", "Ctrl+=", true],
    ["Ctrl+=", "Ctrl+Shift++", true],
    ["Ctrl++", "Ctrl+=", true],
    ["Ctrl+Space", "Ctrl+Space", true],
    ["Ctrl+Alt+ArrowLeft", "Ctrl+Alt+ArrowLeft", true],
  ])("%s に、%s を押すと当たるか：%s", (spec, keys, want) => {
    expect(matchSpec(press(keys), parseSpec(spec))).toBe(want);
  });

  it("字が変わる配列・入力方式では、物理キーでも当たる。かな漢字変換の間は当たらない", () => {
    for (const [spec, code] of [
      ["Alt+N", "KeyN"],
      ["Alt+1", "Numpad1"],
      ["Alt+-", "Minus"],
    ])
      expect(matchSpec(press("Alt+˜", { code }), parseSpec(spec)), spec).toBe(
        true,
      );
    for (const e of composing("Cmd+d"))
      expect(matchSpec(e, parseSpec("Cmd+D"))).toBe(false);
  });

  it("知らない修飾キーは投げる", () => {
    expect(() => parseSpec("Super+K")).toThrow();
  });
}
