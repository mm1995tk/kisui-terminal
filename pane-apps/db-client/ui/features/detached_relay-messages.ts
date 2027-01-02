// Detached Window（タブを 1 つ表示する別の Window。docs/glossary.md）に置いた Database tab の中継（#611）。
// 設計は docs/design/ の、Detached Window の文書の「Database tab を移す」。
//
// kisui serve への接続も、Database tab の状態（書きかけの SQL・結果のタブ・実行中の印）も、Main Window の画面が持ったまま
// （kisui serve が受け付ける GUI は 1 つだけ。書きかけの SQL を webview の記録に書くのも Main Window の画面だけ）。
// Detached Window の画面は、Main Window の画面が渡す状態を描き、そこでした操作を、native 側（pane-apps/db-client/native/src/detached_db.rs）を通して
// Main Window の画面に渡す。Main Window の画面は、それを Main Window の Database tab の画面でした操作と同じに行う。
// 画面どうしは直に知らせを送り合わない。
//
//   Detached Window の画面（DetachedDbClient）──操作──▶ native 側（確かめ、タブの id を付ける）──▶ Main Window の画面（DbRelay）──▶ kisui serve
//   Detached Window の画面（DetachedDbClient）◀──状態── native 側（宛先とタブを確かめる）◀── Main Window の画面（DbRelay）
//
// - 渡せる操作は、Database tab の画面でできることだけ（native 側の OPS と同じ）。kisui serve への要求そのものは渡さない。どの接続に
//   何を送るかは、Main Window の画面が、そのタブの記録から決める。
// - 人に聞く Dialog（パスワード・kisui db propose の上書き・権限を強める）は、Main Window に出す。
// - 書きかけの SQL：Detached Window の画面は、入力欄の字を自分で持ち、変わるたびに順番（seq）を付けて送る。Main Window の
//   画面は、受けた最後の seq を付けて SQL を返す。Detached Window の画面は、まだ届いていない自分の書いた分があれば
//   （返ってきた seq が、最後に送った seq より前なら）、返ってきた SQL を入力欄に入れない（打っている字が、古い字で戻らない）。
// - 画面が読み込み直されたあとに、前の画面宛ての状態を取り違えない：画面は hello で、自分（読み込み 1 回分）を見分ける文字
//   client を名乗り、Main Window の画面は、渡すものに、その client を付ける。Detached Window の画面は、自分の client でない
//   ものを捨てる。Main Window の画面は、今の client でない操作を捨てる。
//
// ここは、2 つの画面が渡し合うものの形。Detached Window の画面の側は detached_relay-client.ts、Main Window の画面の側は
// detached_relay-main_window.ts。どれも DOM・Tauri・Solid を使わない。native 側とのやりとりは受け口（DetachedDbOs・DbRelayOs）で
// 受け取り、本物は pane-apps/db-client/ui/infrastructure/detached_db.ts にある。

import type { AppEnd } from "#desktop/features/apps/port.ts";
import type { PageStep } from "./paging.ts";
import type { DbRun, RunInto } from "./results.ts";
import type { DbResultView, DbStructureState } from "./structure.ts";

/** Detached Window の画面でした、Database tab の操作（native 側の detached_db.rs の OPS と同じ）。 */
export type DbOp =
  /** 入力欄の SQL が変わった。seq は、その画面が書いた順（1 から） */
  | { kind: "sql"; seq: number; sql: string }
  /** 入力欄の字 text のうち、from〜to（選んだ範囲。選んでいなければカーソルの位置）を実行する。結果は into の先 */
  | {
      kind: "run";
      text: string;
      from: number;
      to: number;
      into: Exclude<RunInto, "preview">;
    }
  | { kind: "page"; step: PageStep }
  | { kind: "sort"; column: number }
  | { kind: "cancel" }
  /** 結果のタブ（tab はその名前）の操作 */
  | { kind: "result"; tab: string }
  | { kind: "stepResult"; step: 1 | -1 }
  | { kind: "closeResult"; tab: string }
  | { kind: "keepResult"; tab: string }
  | { kind: "view"; view: DbResultView }
  /**
   * SQL の入力欄のエディタ（手元のマシンの kisui serve が動かす）を始める・終える・エディタに送る。field は、画面が付けた名前
   * （始めるたびに替わる）
   */
  | { kind: "fieldOpen"; field: string }
  | { kind: "fieldClose"; field: string }
  | { kind: "fieldSend"; field: string; messages: readonly unknown[] };

/** Detached Window の画面から、Main Window の画面へ。client は、その画面（読み込み 1 回分）を見分ける文字。 */
export type FromDetachedDb = ({ kind: "hello" } | DbOp) & { client: string };

/** Database tab の見出し。 */
export interface DbHead {
  /** 接続の名前（環境の変種があれば `接続 (変種)`） */
  connection: string;
  /** この接続で今強めている権限の字（#383） */
  elevated: readonly string[];
  /** 接続の種類（SQL の入力欄の色付けと補完の予約語に使う。#682）。サイドバーの木がまだスキーマを読んでいなければ無い */
  dialect?: "postgres" | "mysql" | undefined;
}

/** Main Window の画面から、Detached Window の画面へ。client は、宛先の画面の client（hello で名乗ったもの）。 */
export type ToDetachedDb =
  /** 入力欄の SQL。seq は、Main Window の画面が受けた、その画面の最後の sql の seq（まだ受けていなければ 0） */
  | { kind: "sql"; client: string; seq: number; sql: string }
  | ({ kind: "head"; client: string } & DbHead)
  /**
   * 結果のタブと実行中の印・出している結果のタブのテーブルの構造（無ければ null）。結果の中身（行）は、出している結果のタブの
   * ものだけ（runForDetached）
   */
  | {
      kind: "run";
      client: string;
      run: DbRun;
      structure: DbStructureState | null;
    }
  /** SQL の入力欄のエディタ field とのやりとり（AppHandlers の 4 つ） */
  | ({ kind: "field"; client: string; field: string } & FieldEvent);

export type FieldEvent =
  | { event: "up" }
  | { event: "down" }
  | { event: "messages"; messages: readonly unknown[] }
  | { event: "exit"; end: AppEnd };

/** native 側が断ったもの（native 側の Refused）。index は渡した並びの中の位置。 */
export interface Refused {
  index: number;
  reason: string;
}
