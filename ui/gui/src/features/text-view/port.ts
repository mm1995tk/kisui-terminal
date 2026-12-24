// 文字のペイン（試作）が、行をもらう口。中身は、そのマシンの shj が作る（kisui serve の core/server/textview.go がつなぐ）。

import type { Requests } from "../../infrastructure/rpc/protocol.ts";

export type TextOpened = Requests["text.open"]["result"];
export type TextLines = Requests["text.lines"]["result"];
export type TextLine = TextLines["lines"][number];

export interface TextPort {
  open(): Promise<TextOpened>;
  /** 行 [from, to)。shj は一度に渡す行の数を切ることがある（足りない分は、もう一度頼む）。 */
  lines(from: number, to: number): Promise<TextLines>;
  /** 渡した行が古くなった（色が付いた）。外す関数を返す。 */
  onChanged(handler: () => void): () => void;
}
