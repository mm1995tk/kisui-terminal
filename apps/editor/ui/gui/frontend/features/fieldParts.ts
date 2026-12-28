import type { Field } from "../../schema/wire.ts";

/** かな漢字変換の、打ちかけの字。 */
export interface Typed {
  text: string;
  /** 確定して shj に送ったか。まだなら、打つ所（ui/typing.ts）が、この字の所に重ねて見せている */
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
