import { describe, expect, it } from "vitest";

import type {
  DbStructure,
  DbStructureForeignKey,
} from "#desktop/infrastructure/rpc/protocol.ts";
import {
  forgetStructure,
  indexKindText,
  keyColumnsText,
  needsStructure,
  otherView,
  referenceText,
  selectTable,
  type DbStructureState,
} from "./structure.ts";

const structure: DbStructure = {
  columns: [{ name: "id", type: "integer", nullable: false, default: null }],
  indexes: [],
  foreignKeys: [],
  truncated: false,
};
const users = { schema: "public", table: "users" };
const posts = { schema: "public", table: "posts" };

describe("selectTable（木でテーブルを選ぶ。#379）", () => {
  it("初めて選んだら、データの側を出す", () => {
    expect(selectTable(undefined, users)).toStrictEqual({
      table: users,
      view: "data",
    });
  });

  it("違うテーブルを選んだら、出している側は残し、前の構造は捨てる", () => {
    const cur: DbStructureState = {
      table: users,
      view: "structure",
      structure,
    };
    expect(selectTable(cur, posts)).toStrictEqual({
      table: posts,
      view: "structure",
    });
  });

  it("同じテーブルを選び直したら、聞いた構造を残す", () => {
    const cur: DbStructureState = {
      table: users,
      view: "structure",
      structure,
    };
    expect(selectTable(cur, { ...users })).toBe(cur);
  });
});

describe("needsStructure（構造を聞きに行くか）", () => {
  it("Structure を出していて、まだ聞いていなければ聞く", () => {
    expect(needsStructure({ table: users, view: "structure" })).toBe(true);
  });

  it("データの側・聞いた後・聞いている最中・失敗の後・テーブルを選んでいないときは聞かない", () => {
    expect(needsStructure(undefined)).toBe(false);
    expect(needsStructure({ table: users, view: "data" })).toBe(false);
    expect(needsStructure({ table: users, view: "structure", structure })).toBe(
      false,
    );
    expect(
      needsStructure({
        table: users,
        view: "structure",
        loading: { queryId: "q", target: "local" },
      }),
    ).toBe(false);
    expect(
      needsStructure({ table: users, view: "structure", error: "no" }),
    ).toBe(false);
  });

  it("聞き直す（forgetStructure）と、また聞く", () => {
    const s = forgetStructure({
      table: users,
      view: "structure",
      error: "no",
    });
    expect(needsStructure(s)).toBe(true);
    expect(
      needsStructure(
        forgetStructure({ table: users, view: "structure", structure }),
      ),
    ).toBe(true);
  });
});

describe("otherView", () => {
  it("データと Structure を行き来する", () => {
    expect(otherView("data")).toBe("structure");
    expect(otherView("structure")).toBe("data");
  });
});

describe("表のセルの文字", () => {
  it("キーの列はカンマで並べ、名前の無い式のキーは (…) にする", () => {
    expect(keyColumnsText(["a", "b"])).toBe("a, b");
    expect(keyColumnsText(["a", ""])).toBe("a, (…)");
  });

  it("インデックスの種類は、主キー・一意・どちらでもない", () => {
    const words = { primary: "PK", unique: "U" };
    const ix = { name: "i", columns: ["a"], method: "btree" };
    expect(indexKindText({ ...ix, primary: true, unique: true }, words)).toBe(
      "PK",
    );
    expect(indexKindText({ ...ix, primary: false, unique: true }, words)).toBe(
      "U",
    );
    expect(indexKindText({ ...ix, primary: false, unique: false }, words)).toBe(
      "",
    );
  });

  it("外部キーの参照先は、同じスキーマならスキーマを省く", () => {
    const fk: DbStructureForeignKey = {
      name: "fk",
      columns: ["user_id"],
      refSchema: "public",
      refTable: "users",
      refColumns: ["id"],
      onUpdate: "NO ACTION",
      onDelete: "CASCADE",
    };
    expect(referenceText(fk, "public")).toBe("users (id)");
    expect(referenceText(fk, "other")).toBe("public.users (id)");
  });
});
