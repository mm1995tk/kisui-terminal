import { describe, expect, it } from "vitest";

import type { DbQueryResult } from "#desktop/infrastructure/rpc/protocol.ts";
import {
  ariaSort,
  canStep,
  firstPage,
  MAX_QUEUED_STEPS,
  nextSort,
  pageable,
  pageParams,
  pageTarget,
  queueStep,
  rowRange,
  sendQueued,
  sortable,
  sortedPage,
  steppedPage,
  type PageStep,
} from "./paging.ts";

const result = (extra: Partial<DbQueryResult>): DbQueryResult => ({
  columns: [{ name: "n", type: "integer", kind: "number" }],
  rows: [],
  rowCount: 1000,
  truncated: false,
  elapsedMs: 1,
  ...extra,
});

describe("pageable（ページ送りを出すか）", () => {
  it("包める文で、後ろに行が残っているか、先頭のページでないとき", () => {
    expect(pageable(result({ wrappable: true, truncated: true }))).toBe(true);
    expect(
      pageable(result({ wrappable: true, offset: 1000, rowCount: 5 })),
    ).toBe(true);
  });
  it("1 ページに収まる結果・包めない文・古い kisui serve（wrappable が無い）では出さない", () => {
    expect(pageable(result({ wrappable: true }))).toBe(false);
    expect(pageable(result({ truncated: true }))).toBe(false);
    expect(pageable(result({ wrappable: false, truncated: true }))).toBe(false);
  });
});

describe("pageTarget（次・前のページの offset）", () => {
  const sql = "SELECT * FROM t";
  it("次は、今のページの行数だけ先。今の offset を戻り先に積む", () => {
    const r = result({ wrappable: true, truncated: true });
    expect(pageTarget(r, { sql, back: [] }, "next")).toStrictEqual({
      offset: 1000,
      back: [0],
    });
    // 8 MiB の上限で 1 ページが 1000 行より少ないときも、読んだ行の続きから
    const cut = result({
      wrappable: true,
      truncated: true,
      offset: 1000,
      rowCount: 600,
    });
    expect(pageTarget(cut, { sql, back: [0] }, "next")).toStrictEqual({
      offset: 1600,
      back: [0, 1000],
    });
  });
  it("前は、積んだ戻り先の最後", () => {
    const r = result({ wrappable: true, offset: 1600, rowCount: 3 });
    expect(pageTarget(r, { sql, back: [0, 1000] }, "prev")).toStrictEqual({
      offset: 1000,
      back: [0],
    });
  });
  it("端のページ・ページ送りの無い結果では null", () => {
    const first = result({ wrappable: true, truncated: true });
    expect(pageTarget(first, { sql, back: [] }, "prev")).toBeNull();
    expect(canStep(first, { sql, back: [] }, "prev")).toBe(false);
    const last = result({ wrappable: true, offset: 1000, rowCount: 3 });
    expect(pageTarget(last, { sql, back: [0] }, "next")).toBeNull();
    expect(canStep(last, { sql, back: [0] }, "prev")).toBe(true);
    const notWrappable = result({ truncated: true });
    expect(pageTarget(notWrappable, { sql, back: [] }, "next")).toBeNull();
  });
});

describe("rowRange（何行目から何行目か）", () => {
  it("1 から数える。行が無ければ null", () => {
    expect(rowRange(result({}))).toStrictEqual({ from: 1, to: 1000 });
    expect(rowRange(result({ offset: 1000, rowCount: 5 }))).toStrictEqual({
      from: 1001,
      to: 1005,
    });
    expect(rowRange(result({ rowCount: 0 }))).toBeNull();
  });
});

describe("queueStep（読み込み中に押した向きを覚える）", () => {
  it("押した順に後ろへ足す", () => {
    expect(queueStep(queueStep([], "next"), "prev")).toStrictEqual([
      "next",
      "prev",
    ]);
  });
  it("上限に達したら足さない", () => {
    const full: PageStep[] = Array(MAX_QUEUED_STEPS).fill("next");
    expect(queueStep(full.slice(1), "prev").length).toBe(MAX_QUEUED_STEPS);
    expect(queueStep(full, "prev")).toStrictEqual(full);
  });
});

describe("sendQueued（結果が来たら 1 つ送る）", () => {
  it("先頭を送り、残りを返す", () => {
    const sent: PageStep[] = [];
    const rest = sendQueued(["next", "next", "prev"], (s) => {
      sent.push(s);
      return true;
    });
    expect(sent).toStrictEqual(["next"]);
    expect(rest).toStrictEqual(["next", "prev"]);
  });
  it("送れなければ（端のページなど）残りも捨てる", () => {
    expect(sendQueued(["next", "next"], () => false)).toStrictEqual([]);
  });
  it("覚えていなければ送らない", () => {
    let called = false;
    expect(
      sendQueued([], () => {
        called = true;
        return true;
      }),
    ).toStrictEqual([]);
    expect(called).toBe(false);
  });
});

describe("nextSort（見出しを押したあとの並べ替え）", () => {
  it("並べ替えていなければ昇順から、同じ列は 昇順 → 降順 → なし", () => {
    expect(nextSort(undefined, 1)).toStrictEqual({ column: 1, desc: false });
    expect(nextSort({ column: 1, desc: false }, 1)).toStrictEqual({
      column: 1,
      desc: true,
    });
    expect(nextSort({ column: 1, desc: true }, 1)).toBeNull();
  });
  it("ほかの列を押すと、その列の昇順になる", () => {
    expect(nextSort({ column: 1, desc: true }, 0)).toStrictEqual({
      column: 0,
      desc: false,
    });
  });
});

describe("sortable・ariaSort", () => {
  it("包める文で列があるときだけ並べ替えられる", () => {
    expect(sortable(result({ wrappable: true }))).toBe(true);
    expect(sortable(result({ wrappable: false }))).toBe(false);
    expect(sortable(result({ wrappable: true, columns: [] }))).toBe(false);
    expect(sortable(result({}))).toBe(false);
  });
  it("aria-sort は、並べている列だけに付く", () => {
    const s = { column: 2, desc: true };
    expect(ariaSort(s, 2)).toBe("descending");
    expect(ariaSort({ column: 2, desc: false }, 2)).toBe("ascending");
    expect(ariaSort(s, 1)).toBeUndefined();
    expect(ariaSort(undefined, 0)).toBeUndefined();
  });
});

describe("送る引数と、ページ・並べ替えの続き（#378 の既定のスキーマ）", () => {
  it("入力欄からの実行は、そのときの既定のスキーマを付けて送る（無ければ付けない）", () => {
    expect(pageParams(firstPage("SELECT 1", "app"), 0, false)).toStrictEqual({
      sql: "SELECT 1",
      schema: "app",
    });
    expect(pageParams(firstPage("SELECT 1"), 0, false)).toStrictEqual({
      sql: "SELECT 1",
    });
    expect(firstPage("SELECT 1", "")).toStrictEqual({
      sql: "SELECT 1",
      back: [],
    });
  });

  it("ページ送りは、最初の実行のスキーマと並べ替えを引き継ぐ", () => {
    const first = firstPage("SELECT * FROM t", "app");
    const r = result({ wrappable: true, truncated: true, rowCount: 1000 });
    const t = pageTarget(r, first, "next")!;
    const next = steppedPage(first, t.back);
    expect(next.schema).toBe("app");
    expect(pageParams(next, t.offset, true)).toStrictEqual({
      sql: "SELECT * FROM t",
      offset: 1000,
      schema: "app",
      rerun: true,
    });
    const sorted = sortedPage(next, { column: 1, desc: true });
    expect(steppedPage(sorted, [0])).toStrictEqual({
      sql: "SELECT * FROM t",
      back: [0],
      sort: { column: 1, desc: true },
      schema: "app",
    });
  });

  it("並べ替えは先頭のページから、スキーマを引き継ぐ。並べ替えをやめると sort が無くなる", () => {
    const page = steppedPage(firstPage("SELECT * FROM t", "app"), [0]);
    const sorted = sortedPage(page, { column: 0, desc: false });
    expect(pageParams(sorted, 0, true)).toStrictEqual({
      sql: "SELECT * FROM t",
      orderBy: 1,
      schema: "app",
      rerun: true,
    });
    expect(sortedPage(sorted, undefined)).toStrictEqual({
      sql: "SELECT * FROM t",
      back: [],
      schema: "app",
    });
  });
});
