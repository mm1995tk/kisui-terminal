// kisui serve が動かしている、ペインのプログラム（今はターミナルだけ）の、kisui から見た形。中身（画面に何を描くか・出力をどう書くか）は
// App が持ち、kisui は、並び（group.ts）を合わせるのと、届いた知らせを渡すのに、ここにあるものだけを使う。
// 作り方（NewProgram）は、App の登録表から受け取る。

import type { Requests, TermId } from "../../infrastructure/rpc/protocol.ts";
import type { TermEvent } from "../sessions/session.ts";

/** ターミナルへの頼み（kisui serve への要求）。 */
export type TermMethod =
  | "term.create"
  | "term.list"
  | "term.attach"
  | "term.close"
  | "term.restart"
  | "term.resize"
  | "term.input"
  | "term.cd"
  | "term.putFile"
  | "extra.close"
  | "layout.resize"
  | "layout.swap"
  | "pane.focus";

/** kisui serve とのやりとり（本物は term_port.ts）。 */
export interface TermPort {
  request<M extends TermMethod>(
    method: M,
    params: Requests[M]["params"],
  ): Promise<Requests[M]["result"]>;
  ackTerm(termId: TermId, seq: number): void;
}

/** 大きさが分からないうちの大きさ。 */
export const DEFAULT_SIZE = { cols: 80, rows: 24 };

/** ペインのプログラム 1 つ。並びにある間、同じもの。 */
export interface PaneProgram {
  readonly id: TermId;
  /** 今の大きさ（字の数） */
  readonly size: { cols: number; rows: number };
  /** kisui serve からの知らせ。自分のものでなければ捨てる */
  handle(e: TermEvent): void;
  /** つなぎ直した。続きから取り直す */
  reconnected(): void;
  /** 字を打つ */
  input(data: Uint8Array): void;
  /** フォルダ path へ移ってもらう。断られたら投げる */
  cd(path: string): Promise<void>;
}

/** id のプログラムを受け持つものを作る。onError は、人に伝えるほどでない失敗（console に出す） */
export type NewProgram = (
  port: TermPort,
  id: TermId,
  onError: (message: string) => void,
) => PaneProgram;
