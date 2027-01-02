// DB のタブの Dialog（リーダーの `a`。#458）に並べる結果のタブの行。Dialog の画面は apps/db-client/ui/views/DbWindow.tsx。
// Dialog は、DB のタブ 1 つの結果のタブ（#404）を左から順に 1 行ずつ並べ、1 つを選んで操作する（出す・閉じる・データと Structure・ページ・書き出す）。
// 画面にも Solid にも依存しない。

import { resultSummary } from "./model.ts";
import { resultTabLabel, type DbRun } from "./results.ts";
import type { DbStructureState } from "./structure.ts";
import type { DbQueryResult } from "#desktop/infrastructure/rpc/protocol.ts";

/** 行の状態。running：その文を実行している、cancelled：取り消した、error：失敗した、done：結果がある、none：まだ結果が無い（パスワードを聞いているなど）。 */
export type DbWindowRowState =
  | { kind: "running" }
  | { kind: "cancelled" }
  | { kind: "error"; sqlState?: string }
  | { kind: "done"; summary: string }
  | { kind: "none" };

/** Dialog の 1 行（結果のタブ 1 つ）。 */
export interface DbWindowRow {
  /** 結果のタブの id */
  id: string;
  /** 見出し（木で選んだテーブルの名前か、実行した文の先頭。結果のタブの列の見出しと同じ） */
  name: string;
  state: DbWindowRowState;
  /** 結果の場所に出しているタブ */
  shown: boolean;
  /** 仮のタブ（木でテーブルを選んで出したもの。#405） */
  preview: boolean;
  /** 木で選んだテーブル（`スキーマ.テーブル`。結び付いていなければ undefined） */
  table?: string;
  /** 結果の場所に Structure を出している（#379） */
  structure: boolean;
}

/** run の結果のタブを、Dialog の行にする（左から順）。structureOf は、結果のタブ id の構造（テーブルに結び付いていなければ undefined）。 */
export function dbWindowRows(
  run: DbRun,
  structureOf: (tab: string) => DbStructureState | undefined,
): DbWindowRow[] {
  return run.tabs.map((t) => {
    const s = structureOf(t.id);
    const state: DbWindowRowState =
      run.running?.tab === t.id
        ? { kind: "running" }
        : t.failure?.kind === "cancelled"
          ? { kind: "cancelled" }
          : t.failure?.kind === "error"
            ? {
                kind: "error",
                ...(t.failure.sqlState ? { sqlState: t.failure.sqlState } : {}),
              }
            : t.result
              ? { kind: "done", summary: resultSummary(t.result) }
              : { kind: "none" };
    return {
      id: t.id,
      name: t.label ?? resultTabLabel(t.sql),
      state,
      shown: run.active === t.id,
      preview: run.preview === t.id,
      ...(s ? { table: `${s.table.schema}.${s.table.table}` } : {}),
      structure: s?.view === "structure",
    };
  });
}

/**
 * 選んでいる行。want（Dialog で選んだ結果のタブ）がまだあればそれ、無くなっていれば（閉じた・上限で閉じた）出しているタブ、
 * それも無ければ先頭。行が無ければ undefined。
 */
export function selectedResult(
  rows: readonly DbWindowRow[],
  want: string | undefined,
): string | undefined {
  if (want !== undefined && rows.some((r) => r.id === want)) return want;
  return (rows.find((r) => r.shown) ?? rows[0])?.id;
}

/** rows の中で、from から step（1 は下、-1 は上）だけ動いた行。端では動かない。 */
export function stepResult(
  rows: readonly DbWindowRow[],
  from: string | undefined,
  step: 1 | -1,
): string | undefined {
  const i = rows.findIndex((r) => r.id === from);
  if (i < 0) return rows[0]?.id;
  return rows[Math.min(rows.length - 1, Math.max(0, i + step))]?.id;
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const result: DbQueryResult = {
    columns: [{ name: "id", type: "int4", kind: "number" }],
    rows: [["1"]],
    rowCount: 1,
    truncated: false,
    elapsedMs: 3,
  };

  const none = () => undefined;

  describe("dbWindowRows", () => {
    it("結果のタブを左から順に並べ、状態と印を付ける", () => {
      const run: DbRun = {
        tabs: [
          { id: "r1", sql: "SELECT 1", result },
          { id: "r2", sql: "SELECT pg_sleep(9)" },
          { id: "r3", sql: "SELECT x", failure: { kind: "cancelled" } },
          {
            id: "r4",
            sql: "SELEC",
            failure: { kind: "error", message: "syntax", sqlState: "42601" },
          },
          { id: "r5", sql: "SELECT 2" },
        ],
        active: "r1",
        running: { queryId: "q", target: "local", tab: "r2" },
      };
      const rows = dbWindowRows(run, none);
      expect(rows.map((r) => [r.id, r.name, r.state, r.shown])).toStrictEqual([
        [
          "r1",
          "SELECT 1",
          { kind: "done", summary: resultSummary(result) },
          true,
        ],
        ["r2", "SELECT pg_sleep(9)", { kind: "running" }, false],
        ["r3", "SELECT x", { kind: "cancelled" }, false],
        ["r4", "SELEC", { kind: "error", sqlState: "42601" }, false],
        ["r5", "SELECT 2", { kind: "none" }, false],
      ]);
    });

    it("木で選んだテーブルの名前と、仮のタブ・Structure の印を付ける", () => {
      const run: DbRun = {
        tabs: [
          {
            id: "r1",
            sql: 'SELECT * FROM "public"."users" LIMIT 100',
            label: "users",
            result,
          },
        ],
        active: "r1",
        preview: "r1",
      };
      const s: DbStructureState = {
        table: { schema: "public", table: "users" },
        view: "structure",
      };
      const [row] = dbWindowRows(run, (tab) => (tab === "r1" ? s : undefined));
      expect(row!.name).toBe("users");
      expect(row!.preview).toBe(true);
      expect(row!.table).toBe("public.users");
      expect(row!.structure).toBe(true);
    });

    it("結果のタブが無ければ空", () => {
      expect(dbWindowRows({ tabs: [] }, none)).toStrictEqual([]);
    });
  });

  const row = (id: string, shown = false): DbWindowRow => ({
    id,
    name: id,
    state: { kind: "none" },
    shown,
    preview: false,
    structure: false,
  });

  describe("selectedResult", () => {
    const rows = [row("a"), row("b", true), row("c")];
    it("選んだ行がまだあれば、それ", () => {
      expect(selectedResult(rows, "c")).toBe("c");
    });
    it("初めと、選んだ行が無くなったときは、出しているタブ", () => {
      expect(selectedResult(rows, undefined)).toBe("b");
      expect(selectedResult(rows, "gone")).toBe("b");
    });
    it("出しているタブも無ければ先頭、行が無ければ undefined", () => {
      expect(selectedResult([row("a"), row("b")], undefined)).toBe("a");
      expect(selectedResult([], "a")).toBeUndefined();
    });
  });

  describe("stepResult", () => {
    const rows = [row("a"), row("b"), row("c")];
    it("上下に 1 つ動き、端では止まる", () => {
      expect(stepResult(rows, "b", 1)).toBe("c");
      expect(stepResult(rows, "c", 1)).toBe("c");
      expect(stepResult(rows, "b", -1)).toBe("a");
      expect(stepResult(rows, "a", -1)).toBe("a");
    });
  });
}
