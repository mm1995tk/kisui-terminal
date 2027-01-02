// SQL の結果の値・件数・かかった時間・タブの見出しを、画面に出す文字にする。画面にも Solid にも Tauri にも依存しない。
import { T } from "../i18n/index.ts";
import type { DbQueryResult } from "#desktop/infrastructure/rpc/protocol.ts";
import { pageable, rowRange } from "./paging.ts";

/** 1 つのセルに出す字の上限（それより長い値は切って「…」を付ける。全部はセルのツールチップに出す）。 */
const CELL_MAX = 200;

/** セルに出す字。NULL は null（画面は NULL の印を出す）。改行とタブは見える字にし、長い値は切る。 */
export function cellText(v: string | null, max = CELL_MAX): string | null {
  if (v === null) return null;
  const flat = v.replace(/\r\n|\r|\n/g, "↵").replace(/\t/g, "⇥");
  return [...flat].length > max ? `${[...flat].slice(0, max).join("")}…` : flat;
}

/** かかった時間（1 秒より短ければミリ秒、長ければ秒）。 */
function elapsedText(ms: number): string {
  if (ms < 1000)
    return T("db.elapsed.ms", { n: ms < 10 ? ms.toFixed(1) : Math.round(ms) });
  return T("db.elapsed.s", { n: (ms / 1000).toFixed(2) });
}

/** 結果の表の下に出す、件数とかかった時間（行を返す文は行数、返さない文は変えた行数）。 */
export function resultSummary(r: DbQueryResult): string {
  const parts: string[] = [];
  const range = rowRange(r);
  if (r.columns.length > 0 && pageable(r) && range) {
    // ページ送りのある結果（#373）：文の何行目から何行目か
    parts.push(T("db.summary.range", range));
    if (r.truncated) parts.push(T("db.summary.more"));
  } else if (r.columns.length > 0) {
    parts.push(T("db.summary.rows", { n: r.rowCount }));
    if (r.truncated) parts.push(T("db.summary.truncated"));
  } else if (r.rowsAffected !== undefined)
    parts.push(T("db.summary.affected", { n: r.rowsAffected }));
  else parts.push(T("db.summary.done"));
  if (r.truncatedCells) parts.push(T("db.summary.truncatedCells"));
  parts.push(elapsedText(r.elapsedMs));
  return parts.join(" · ");
}

/** 結果のタブの見出しの字数の上限（これより長い文は切って「…」）。 */
const RESULT_LABEL_MAX = 24;

/**
 * 結果のタブの見出し：文の先頭の字。前にあるコメント（`--` `#` の行と `/* *\/`）を除き、改行と続く空白を 1 つの空白にして、
 * max 字より長ければ切って「…」を付ける。文がコメントだけなら、詰めた文そのもの。
 */
export function resultTabLabel(sql: string, max = RESULT_LABEL_MAX): string {
  let s = sql.trim();
  for (;;) {
    const m = /^(?:(?:--|#)[^\n]*(?:\n|$)|\/\*[\s\S]*?\*\/)\s*/.exec(s);
    if (!m || m[0].length === s.length) break;
    s = s.slice(m[0].length);
  }
  const one = s.replace(/\s+/g, " ").trim();
  const chars = [...one];
  return chars.length > max ? `${chars.slice(0, max).join("")}…` : one;
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  describe("cellText", () => {
    it("NULL は null、改行・タブは見える字、長い値は切る", () => {
      expect(cellText(null)).toBeNull();
      expect(cellText("")).toBe("");
      expect(cellText("a\nb\r\nc\td")).toBe("a↵b↵c⇥d");
      expect(cellText("あいうえお", 3)).toBe("あいう…");
      expect(cellText("abc", 3)).toBe("abc");
    });
  });

  describe("elapsedText", () => {
    it("1 秒より短ければミリ秒、長ければ秒", () => {
      expect(elapsedText(3.456)).toBe("3.5 ms");
      expect(elapsedText(123.4)).toBe("123 ms");
      expect(elapsedText(2345)).toBe("2.35 s");
    });
  });

  describe("resultSummary（件数とかかった時間）", () => {
    const columns: DbQueryResult["columns"] = [
      { name: "a", type: "integer", kind: "number" },
    ];

    it.each<[string, Partial<DbQueryResult>, string]>([
      ["行を返す文は行数", { columns, rowCount: 2 }, "2 rows"],
      [
        "切ったらそう書く",
        { columns, rowCount: 1000, truncated: true },
        "1000 rows · the rows after these were not read",
      ],
      [
        "ページ送りのある結果（#373）は、何行目から何行目か",
        { columns, rowCount: 1000, truncated: true, wrappable: true },
        "rows 1–1000 · more rows on the next page",
      ],
      [
        "最後のページ",
        { columns, rowCount: 5, wrappable: true, offset: 1000 },
        "rows 1001–1005",
      ],
      ["行を返さない文は変えた行数", { rowsAffected: 3 }, "3 rows changed"],
      ["どちらでもない文", {}, "done"],
    ])("%s", (_, r, want) => {
      expect(
        resultSummary({
          columns: [],
          rows: [],
          rowCount: 0,
          truncated: false,
          elapsedMs: 1.5,
          ...r,
        }),
      ).toBe(`${want} · 1.5 ms`);
    });
  });

  describe("resultTabLabel", () => {
    it.each([
      ["改行と空白を詰めて 1 行に", "select\n  1", "select 1"],
      ["長ければ切る", "select * from users", "select *…"],
      ["字数はコードポイントで数える", "𠮷".repeat(9), `${"𠮷".repeat(8)}…`],
      ["前にある -- のコメントを除く", "-- users\nselect 1", "select 1"],
      ["前にある /* */ を除く", "/* a */ /* b */\nselect 2", "select 2"],
      ["前にある # のコメントを除く", "# my\nselect 3", "select 3"],
      ["コメントだけなら、そのまま", "-- only", "-- only"],
    ])("%s", (_, sql, want) => {
      expect(resultTabLabel(sql, 8)).toBe(want);
    });
  });
}
