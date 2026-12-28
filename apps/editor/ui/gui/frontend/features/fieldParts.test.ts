import assert from "node:assert/strict";
import { it } from "node:test";

import { fieldParts } from "./fieldParts.ts";

const field = (text: string, cursor = text.length, placeholder = "Search") => ({
  text,
  cursor,
  placeholder,
  rows: 1,
});

it("空の欄では、薄い文言の上にカーソルを出す", () => {
  assert.deepEqual(fieldParts(field(""), false), {
    hint: true,
    before: "",
    here: "S",
    after: "earch",
  });
});

it("変換している間は、打ちかけの字に重なる薄い文言を出さない", () => {
  assert.deepEqual(fieldParts(field(""), true), {
    hint: false,
    before: "",
    here: " ",
    after: "",
  });
  // 打ってある字は残す
  assert.equal(fieldParts(field("ab", 1), true).before, "a");
});

it("カーソルの前・カーソルの文字・後に分ける", () => {
  const parts = (text: string, at: number) => {
    const p = fieldParts(field(text, at), false);
    return [p.before, p.here, p.after];
  };
  assert.deepEqual(parts("a🦐b", 1), ["a", "🦐", "b"]);
  assert.deepEqual(parts("ab", 2), ["ab", " ", ""]);
  assert.deepEqual(parts("a\nb", 1), ["a", " ", "\nb"]);
});
