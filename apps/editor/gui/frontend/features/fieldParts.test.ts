import { expect, it } from "vitest";

import { fieldParts } from "./fieldParts.ts";

const field = (text: string, cursor = text.length, placeholder = "Search") => ({
  text,
  cursor,
  placeholder,
  rows: 1,
});

it("空の欄では、薄い文言の上にカーソルを出す", () => {
  expect(fieldParts(field(""), false)).toStrictEqual({
    hint: true,
    before: "",
    here: "S",
    after: "earch",
  });
});

it("変換している間は、打ちかけの字に重なる薄い文言を出さない", () => {
  expect(fieldParts(field(""), true)).toStrictEqual({
    hint: false,
    before: "",
    here: " ",
    after: "",
  });
  // 打ってある字は残す
  expect(fieldParts(field("ab", 1), true).before).toBe("a");
});

it("カーソルの前・カーソルの文字・後に分ける", () => {
  const parts = (text: string, at: number) => {
    const p = fieldParts(field(text, at), false);
    return [p.before, p.here, p.after];
  };
  expect(parts("a🦐b", 1)).toStrictEqual(["a", "🦐", "b"]);
  expect(parts("ab", 2)).toStrictEqual(["ab", " ", ""]);
  expect(parts("a\nb", 1)).toStrictEqual(["a", " ", "\nb"]);
});
