import { describe, expect, it } from "vitest";

import { toPress } from "./keys.ts";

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
    expect(toPress(ev("j", "KeyJ", "", { repeat: true }), false)?.repeat).toBe(
      true,
    );
  });
});
