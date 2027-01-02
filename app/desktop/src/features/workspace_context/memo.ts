// Workspace context の Markdown のメモ（#612）。項目は id（`m` と 16 進の 16 字）で指し、パスを持たない。ファイルは native 側が
// Window のある PC のデータのフォルダに置き、開くときに確かめる（workspace_context.rs）。

import type { ContextItem } from "./items.ts";

/** メモの id の形（workspace_context.rs の valid_memo_id と同じ）。 */
const MEMO_ID = /^m[0-9a-f]{16}$/;

/** メモの id の形か。 */
export const isMemoId = (v: string): boolean => MEMO_ID.test(v);

/** 新しいメモの id（`m` と、推し量れない 8 バイトの 16 進）。random はテストで差し替える。 */
function newMemoId(
  random: (b: Uint8Array<ArrayBuffer>) => Uint8Array = (b) =>
    crypto.getRandomValues(b),
): string {
  const b = random(new Uint8Array(8));
  return `m${[...b].map((x) => x.toString(16).padStart(2, "0")).join("")}`;
}

/**
 * メモを足す入力欄に打った題から、メモの項目を作る（id は新しく振る）。題は打ったままで、正しい形に直すのは native 側（saved.ts の fix）。
 */
export function memoFromEntry(
  title: string,
  id: string = newMemoId(),
): { item: ContextItem } {
  return { item: { kind: "memo", id, title } };
}

/**
 * メモを開くのに native 側が答えたもの（workspace_context.rs の MemoOpen）。run は、手元のマシンの新しい Terminal tab で動かす argv
 * （最初の語は絶対パス）と、終わればタブを閉じて元のタブへ戻るか（closeOnExit。エディタ：`$EDITOR` と `shj --preview`。
 * `[gui.context] preview` のコマンドは、出力を読めるように残すので false）。text は、一覧の中に出す中身。形の違うものは undefined。
 */
export type MemoOpen =
  | { kind: "run"; argv: string[]; closeOnExit: boolean }
  | { kind: "text"; text: string };

/** native 側の答えを MemoOpen として読む。 */
export function memoOpenFrom(v: unknown): MemoOpen | undefined {
  if (typeof v !== "object" || v === null) return undefined;
  const { kind, argv, text, closeOnExit } = v as Record<string, unknown>;
  if (kind === "text" && typeof text === "string") return { kind, text };
  if (
    kind === "run" &&
    Array.isArray(argv) &&
    argv.length > 0 &&
    argv.every((x) => typeof x === "string") &&
    (argv[0] as string).startsWith("/") &&
    typeof closeOnExit === "boolean"
  )
    return { kind, argv: argv as string[], closeOnExit };
  return undefined;
}

/** 一覧の中に出すメモの中身の長さの上限（字）。超えた分は出さない。 */
export const MAX_MEMO_SHOWN = 20000;

/**
 * メモの中身を、一覧の中に Markdown として描かずに出す形に整える（#612）。改行とタブのほかの制御文字（端末の色の指定など）と、
 * 文字の向きを変える字（U+202A〜U+202E・U+2066〜U+2069。見えている文と中身を食い違わせられる）を落とし、改行を \n にそろえ、
 * MAX_MEMO_SHOWN 字で切る（truncated は切ったか）。画面は、これを文字として出す（HTML として読ませない）。
 */
export function memoShownText(raw: string): {
  text: string;
  truncated: boolean;
} {
  const clean = raw
    .replace(/\r\n?/g, "\n")
    .replace(/[\p{Cc}\u202a-\u202e\u2066-\u2069]/gu, (c) =>
      c === "\n" || c === "\t" ? c : "",
    );
  const chars = [...clean];
  return chars.length > MAX_MEMO_SHOWN
    ? { text: chars.slice(0, MAX_MEMO_SHOWN).join(""), truncated: true }
    : { text: clean, truncated: false };
}

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;

  it("id は m と 16 進の 16 字で、作るたびに違う", () => {
    expect(newMemoId((b) => b.map((_, i) => i * 17))).toBe("m0011223344556677");
    expect(isMemoId(newMemoId())).toBe(true);
    expect(newMemoId()).not.toBe(newMemoId());
    for (const id of ["../../etc/passwd", "M0123456789ABCDEF", ""])
      expect(isMemoId(id), id).toBe(false);
  });

  it("一覧に出す中身は、改行とタブのほかの制御文字と、文字の向きを変える字を落とし、長さを切る", () => {
    expect(
      memoShownText("a\r\nb\rc\td\u0000e\u001b[1mf\u202eg\u2066h"),
    ).toStrictEqual({ text: "a\nb\nc\tde[1mfgh", truncated: false });
    expect(memoShownText("あ".repeat(MAX_MEMO_SHOWN + 5))).toStrictEqual({
      text: "あ".repeat(MAX_MEMO_SHOWN),
      truncated: true,
    });
  });

  it("native 側の答えは、run（最初の語が絶対パスで、closeOnExit がある）か text だけを受ける", () => {
    for (const good of [
      { kind: "text", text: "x" },
      { kind: "run", argv: ["/bin/sh", "-c"], closeOnExit: true },
      { kind: "run", argv: ["/bin/sh"], closeOnExit: false },
    ])
      expect(memoOpenFrom(good)).toStrictEqual(good);
    for (const bad of [
      { kind: "run", argv: ["/bin/sh"] },
      { kind: "run", argv: ["/bin/sh"], closeOnExit: "yes" },
      { kind: "run", argv: ["/bin/sh", 1], closeOnExit: true },
      { kind: "run", argv: ["sh"], closeOnExit: true },
      { kind: "run", argv: [], closeOnExit: true },
      { kind: "run", argv: "/bin/sh", closeOnExit: true },
      { kind: "text" },
      { kind: "other" },
      "x",
      null,
    ])
      expect(memoOpenFrom(bad), JSON.stringify(bad)).toBeUndefined();
  });
}
