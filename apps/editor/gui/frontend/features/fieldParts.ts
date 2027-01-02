import type { Field } from "../../schema/wire.ts";

/** かな漢字変換の、打ちかけの字。 */
export interface Typed {
  text: string;
  /** 確定して shj に送ったか。まだなら、打つ所（views/typing.ts）が、この字の所に重ねて見せている */
  sent: boolean;
}

/**
 * 入力欄 f の文章を、カーソルの前・カーソルの文字・後に分ける。空なら、薄い文言（hint）の上にカーソルを出す。
 * composing は、かな漢字変換の打ちかけの字がこの欄にあるか。その間は、薄い文言を出さない。
 */
export function fieldParts(
  f: Field,
  composing: boolean,
): { hint: boolean; before: string; here: string; after: string } {
  const hint = f.text === "" && !!f.placeholder && !composing;
  const chars = [...(hint ? f.placeholder! : f.text)];
  const at = hint ? 0 : f.cursor;
  const here = chars[at];
  // 改行の上では、行の終わりに空白のカーソルを出す
  const line = here === "\n";
  return {
    hint,
    before: chars.slice(0, at).join(""),
    here: here === undefined || line ? " " : here,
    after: (line ? "\n" : "") + chars.slice(at + 1).join(""),
  };
}

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;

  /** 字 text の、at にカーソルがある欄（薄い文言は Search）を分けたもの。 */
  const parts = (text: string, at: number, composing = false) => {
    const f = { text, cursor: at, placeholder: "Search", rows: 1 };
    const p = fieldParts(f, composing);
    return [p.before, p.here, p.after, p.hint];
  };

  it("空の欄では、薄い文言の上にカーソルを出す。変換している間は、打ちかけの字に重なるので出さない", () => {
    expect(parts("", 0)).toStrictEqual(["", "S", "earch", true]);
    expect(parts("", 0, true)).toStrictEqual(["", " ", "", false]);
    // 打ってある字は残す
    expect(parts("ab", 1, true)).toStrictEqual(["a", "b", "", false]);
  });

  it("カーソルの前・カーソルの文字・後に分ける", () => {
    expect(parts("a🦐b", 1)).toStrictEqual(["a", "🦐", "b", false]);
    expect(parts("ab", 2)).toStrictEqual(["ab", " ", "", false]);
    expect(parts("a\nb", 1)).toStrictEqual(["a", " ", "\nb", false]);
  });
}
