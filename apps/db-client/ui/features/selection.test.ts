import { describe, expect, it } from "vitest";

import type { DbQueryResult } from "#desktop/infrastructure/rpc/protocol.ts";
import { clampRange, inRange, rangeText } from "./selection.ts";

const result: DbQueryResult = {
  columns: [
    { name: "id", type: "int4", kind: "number" },
    { name: "name", type: "text", kind: "text" },
    { name: "note", type: "text", kind: "text" },
  ],
  rows: [
    ["1", "alice", null],
    ["2", "", "a\tb"],
    ["3", 'say "hi"', "line1\nline2"],
  ],
} as DbQueryResult;

const at = (row: number, col: number) => ({ row, col });

describe("rangeText", () => {
  it("1 つのセルは、値そのまま", () => {
    expect(rangeText(result, { anchor: at(0, 1), focus: at(0, 1) })).toBe(
      "alice",
    );
    expect(rangeText(result, { anchor: at(1, 2), focus: at(1, 2) })).toBe(
      "a\tb",
    );
  });
  it("1 つの NULL と空の文字列は、空", () => {
    expect(rangeText(result, { anchor: at(0, 2), focus: at(0, 2) })).toBe("");
    expect(rangeText(result, { anchor: at(1, 1), focus: at(1, 1) })).toBe("");
  });
  it("範囲は、列を tab で、行を LF で区切る", () => {
    expect(rangeText(result, { anchor: at(0, 0), focus: at(1, 1) })).toBe(
      '1\talice\n2\t""',
    );
  });
  it("向きが逆でも同じ", () => {
    expect(rangeText(result, { anchor: at(1, 1), focus: at(0, 0) })).toBe(
      '1\talice\n2\t""',
    );
  });
  it("2 つ以上のとき、NULL は空、tab・引用符・改行は囲む", () => {
    expect(rangeText(result, { anchor: at(0, 2), focus: at(2, 2) })).toBe(
      '\n"a\tb"\n"line1\nline2"',
    );
    expect(rangeText(result, { anchor: at(2, 0), focus: at(2, 1) })).toBe(
      '3\t"say ""hi"""',
    );
  });
});

describe("inRange", () => {
  it("範囲の中だけ true", () => {
    const r = { anchor: at(2, 1), focus: at(0, 0) };
    expect(inRange(r, at(1, 1))).toBe(true);
    expect(inRange(r, at(1, 2))).toBe(false);
    expect(inRange(null, at(0, 0))).toBe(false);
  });
});

describe("clampRange", () => {
  it("表からはみ出したら収める", () => {
    expect(
      clampRange({ anchor: at(0, 0), focus: at(9, 9) }, result),
    ).toStrictEqual({
      anchor: at(0, 0),
      focus: at(2, 2),
    });
  });
  it("行が無ければ null", () => {
    expect(
      clampRange(
        { anchor: at(0, 0), focus: at(0, 0) },
        { ...result, rows: [] },
      ),
    ).toBeNull();
  });
});
