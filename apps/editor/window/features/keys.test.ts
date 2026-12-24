import assert from "node:assert/strict";
import { describe, it } from "node:test";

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
    assert.deepEqual(press(ev("a", "KeyA")), ["a", "a", "a", "A", ""]);
    assert.deepEqual(press(ev("A", "KeyA", "S")), [
      "a",
      "A",
      "a",
      "A",
      "shift",
    ]);
    assert.deepEqual(press(ev("%", "Digit5", "S")), [
      "5",
      "%",
      "5",
      "%",
      "shift",
    ]);
    assert.deepEqual(press(ev("あ", "")), ["あ", "あ", "", "", ""]);
  });

  it("JIS 配列の記号は、打つ字をそのまま渡し、US 配列の字を添える", () => {
    assert.deepEqual(press(ev(":", "Quote")), [":", ":", "'", "", ""]);
  });

  it("Ctrl・Alt・Cmd と一緒のときは、打つ字は空", () => {
    assert.deepEqual(press(ev("d", "KeyD", "C")), ["d", "", "d", "D", "ctrl"]);
    assert.deepEqual(press(ev("x", "KeyX", "A")), ["x", "", "x", "X", "alt"]);
    assert.deepEqual(press(ev("s", "KeyS", "M")), ["s", "", "s", "S", "super"]);
  });

  it("macOS の Option で変わった字は使わず、押したキーの字にする", () => {
    assert.deepEqual(press(ev("å", "KeyA", "A"), true), [
      "a",
      "",
      "a",
      "A",
      "alt",
    ]);
    assert.deepEqual(press(ev("Dead", "KeyN", "A"), true), [
      "n",
      "",
      "n",
      "N",
      "alt",
    ]);
    assert.deepEqual(press(ev("Í", "KeyS", "AS"), true), [
      "s",
      "",
      "s",
      "S",
      "shift+alt",
    ]);
    assert.deepEqual(press(ev("\u00a0", "Space", "A"), true), [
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
    assert.deepEqual(press(e), ["@", "@", "q", "", ""]);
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
      assert.equal(toPress(ev(key!, ""), false)?.code, name);
    assert.equal(toPress(ev(" ", "Space"), false)?.text, " ");
    assert.equal(toPress(ev("Enter", "NumpadEnter"), false)?.text, "");
  });

  it("修飾キーだけ・デッドキー・分からないキーは送らない", () => {
    for (const key of ["Shift", "Meta", "Dead", "CapsLock", "Unidentified"])
      assert.equal(toPress(ev(key, ""), false), undefined);
  });

  it("押し続けたことを渡す", () => {
    assert.equal(
      toPress(ev("j", "KeyJ", "", { repeat: true }), false)?.repeat,
      true,
    );
  });
});
