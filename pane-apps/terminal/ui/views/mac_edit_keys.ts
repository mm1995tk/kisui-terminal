// macOS の Edit メニューのキー（Cmd+A・C・X・Z・Shift+Z）を、ターミナルが自分で受けたときの動き。
//
// ターミナルの字は WebView の選択ではないので、メニューに任せると、Cmd+A は見えない入力欄を選ぶだけになり、何も選んでいない
// Cmd+C は警告音が鳴る。

import { isComposingKey } from "#support/ui/ime.ts";
import type { KeyLike } from "#desktop/features/commands/gui_keys.ts";

/** all：全部選ぶ。copy：選んである字をコピーする。nothing：ターミナルでは何もしない（音も鳴らさない） */
export type MacEditKey = "all" | "copy" | "nothing";

/**
 * キー e の動き。Edit メニューのキーでなければ undefined。
 * programTakesMouse は、中のプログラムがマウスを受けているか。その間は、クリックで選択を消せないので、全部選ばない。
 */
export function macEditKey(
  e: KeyLike,
  programTakesMouse: boolean,
): MacEditKey | undefined {
  if (isComposingKey(e) || !e.metaKey || e.ctrlKey || e.altKey)
    return undefined;
  const key = e.key.toLowerCase();
  if (key === "z") return "nothing";
  if (e.shiftKey) return undefined;
  switch (key) {
    case "a":
      return programTakesMouse ? "nothing" : "all";
    case "c":
      return "copy";
    case "x":
      return "nothing";
  }
  return undefined;
}

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;

  const key = (name: string, more: object = {}) => ({
    key: name,
    code: `Key${name.toUpperCase()}`,
    ctrlKey: false,
    shiftKey: false,
    altKey: false,
    metaKey: true,
    ...more,
  });

  it("Cmd+A は全部選び、Cmd+C はコピーし、Cmd+X・Z・Shift+Z は何もしない", () => {
    expect(macEditKey(key("a"), false)).toBe("all");
    expect(macEditKey(key("c"), false)).toBe("copy");
    for (const e of [key("x"), key("z"), key("Z", { shiftKey: true })])
      expect(macEditKey(e, false)).toBe("nothing");
  });

  it("ほかのキーと、変換中のキーは受けない", () => {
    for (const e of [
      key("v"),
      key("c", { metaKey: false, ctrlKey: true }),
      key("c", { shiftKey: true }),
      key("a", { altKey: true }),
      key("a", { isComposing: true }),
    ])
      expect(macEditKey(e, false)).toBeUndefined();
  });

  it("プログラムがマウスを受けている間の Cmd+A は、消せない選択を作らない", () => {
    expect(macEditKey(key("a"), true)).toBe("nothing");
    expect(macEditKey(key("c"), true)).toBe("copy");
  });
}
