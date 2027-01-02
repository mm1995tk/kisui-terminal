// DB のタブの、接続ごとのクエリの履歴（#349）の、画面に依存しない部分。
// 履歴を持つのは、接続を書いたマシンの kisui serve（db.history。#346）。ここは一覧の見せ方を決める。

import { T } from "../i18n/index.ts";
import type { DbHistoryEntry } from "#desktop/infrastructure/rpc/protocol.ts";

/** 履歴の 1 行に出す SQL の字数の上限。 */
export const HISTORY_PREVIEW_MAX = 160;

/** 1 行の見出し：空白と改行を 1 つの空白にたたみ、長ければ切って … を付ける。 */
export function sqlPreview(sql: string, max = HISTORY_PREVIEW_MAX): string {
  const one = sql.replace(/\s+/g, " ").trim();
  const chars = [...one];
  return chars.length <= max ? one : `${chars.slice(0, max).join("")}…`;
}

/** 打った文字で絞り込む（大文字小文字を区別せず、空白で区切った語がすべて含まれる SQL）。順は変えない。 */
export function filterHistory(
  entries: readonly DbHistoryEntry[],
  query: string,
): DbHistoryEntry[] {
  const words = query.toLowerCase().split(/\s+/).filter(Boolean);
  if (words.length === 0) return [...entries];
  return entries.filter((e) => {
    const s = e.sql.toLowerCase();
    return words.every((w) => s.includes(w));
  });
}

/** 送った時刻（UTC の RFC 3339）を、この端末の時刻の `年-月-日 時:分` にする。読めなければそのまま。 */
export function atText(at: string): string {
  const d = new Date(at);
  if (Number.isNaN(d.getTime())) return at;
  const p = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}`;
}

/** 履歴の一覧が空のときに出す文（聞けなかった理由・読み込み中・まだ無い・絞り込みに当たらない）。 */
export function historyEmptyText(ask: {
  entries?: readonly DbHistoryEntry[];
  error?: string;
}): string {
  if (ask.error !== undefined) return ask.error;
  if (ask.entries === undefined) return T("db.history.empty.loading");
  return ask.entries.length === 0
    ? T("db.history.empty.none")
    : T("db.history.empty.noMatch");
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const e = (sql: string, ok = true) => ({
    sql,
    ok,
    at: "2026-01-02T03:04:05.678Z",
  });

  describe("sqlPreview", () => {
    it("空白と改行を 1 つの空白にたたむ", () => {
      expect(sqlPreview("SELECT *\n  FROM  t\n")).toBe("SELECT * FROM t");
    });

    it("長ければ切って … を付ける（字数で数える）", () => {
      expect(sqlPreview("あいうえお", 3)).toBe("あいう…");
      expect(sqlPreview("あいう", 3)).toBe("あいう");
    });
  });

  describe("filterHistory", () => {
    const all = [
      e("SELECT * FROM users"),
      e("delete from Orders"),
      e("SELECT 1"),
    ];

    it("空なら全部、順は変えない", () => {
      expect(filterHistory(all, "  ")).toStrictEqual(all);
    });

    it("大文字小文字を区別せず、空白で区切った語がすべて含まれるものだけ", () => {
      expect(filterHistory(all, "select")).toStrictEqual([all[0], all[2]]);
      expect(filterHistory(all, "ORDERS delete")).toStrictEqual([all[1]]);
      expect(filterHistory(all, "select orders")).toStrictEqual([]);
    });
  });

  describe("atText", () => {
    it("この端末の時刻の 年-月-日 時:分", () => {
      const d = new Date(2026, 0, 2, 3, 4, 5);
      expect(atText(d.toISOString())).toBe("2026-01-02 03:04");
    });

    it("読めない時刻はそのまま", () => {
      expect(atText("not a time")).toBe("not a time");
    });
  });

  describe("historyEmptyText", () => {
    it("聞けなかった理由があればそれ。無ければ、読み込み中・まだ無い・当たらない を分ける", () => {
      const x = e("select 1");
      expect(historyEmptyText({ error: "boom", entries: [x] })).toBe("boom");
      expect(historyEmptyText({})).toBe(T("db.history.empty.loading"));
      expect(historyEmptyText({ entries: [] })).toBe(
        T("db.history.empty.none"),
      );
      expect(historyEmptyText({ entries: [x] })).toBe(
        T("db.history.empty.noMatch"),
      );
    });
  });
}
