import { describe, expect, it } from "vitest";

import type { DbCatalog } from "#desktop/infrastructure/rpc/protocol.ts";
import {
  initialExpanded,
  previewSql,
  quoteIdent,
  schemaId,
  tableId,
  treeStep,
  keepDefaultSchema,
  visibleRows,
} from "./tree.ts";

const catalog: DbCatalog = {
  truncated: false,
  schemas: [
    {
      name: "public",
      tables: [
        {
          name: "users",
          kind: "table",
          columns: [
            { name: "id", type: "integer" },
            { name: "name", type: "text" },
          ],
        },
        { name: "active_users", kind: "view", columns: [] },
      ],
    },
    { name: "empty", tables: [] },
  ],
};

describe("visibleRows（木の見える行）", () => {
  it("閉じていればスキーマだけ", () => {
    const r = visibleRows(catalog, new Set());
    expect(r.map((x) => [x.kind, x.label, x.depth])).toStrictEqual([
      ["schema", "public", 0],
      ["schema", "empty", 0],
    ]);
  });

  it("開けた枝の下にテーブル・ビューが並ぶ。列の行は出ない", () => {
    const r = visibleRows(catalog, new Set([schemaId("public")]));
    expect(r.map((x) => [x.kind, x.label, x.depth])).toStrictEqual([
      ["schema", "public", 0],
      ["table", "users", 1],
      ["view", "active_users", 1],
      ["schema", "empty", 0],
    ]);
    expect(r.every((x) => x.kind !== ("column" as string))).toBeTruthy();
    // 列のあるテーブルも開けられない（列は Structure で見る）
    expect(r.find((x) => x.label === "users")!.expandable).toBe(false);
    expect(r.find((x) => x.label === "users")!.parent).toBe("public");
  });

  it("スキーマが 1 つならそれを開けておく", () => {
    expect(initialExpanded(catalog)).toStrictEqual([]);
    expect(
      initialExpanded({ truncated: false, schemas: [catalog.schemas[0]!] }),
    ).toStrictEqual(["public"]);
  });
});

describe("visibleRows の絞り込み（テーブル名）", () => {
  const two: DbCatalog = {
    truncated: false,
    schemas: [
      ...catalog.schemas,
      {
        name: "audit",
        tables: [{ name: "Log_Users", kind: "table", columns: [] }],
      },
    ],
  };
  const labels = (r: ReturnType<typeof visibleRows>) =>
    r.map((x) => [x.kind, x.label]);

  it("名前の一部が合うテーブルだけが残り、そのスキーマは閉じていても開いて出る", () => {
    // どのスキーマも閉じている
    expect(labels(visibleRows(two, new Set(), "users"))).toStrictEqual([
      ["schema", "public"],
      ["table", "users"],
      ["view", "active_users"],
      ["schema", "audit"],
      ["table", "Log_Users"],
    ]);
    const r = visibleRows(two, new Set(), "users");
    expect(
      r.filter((x) => x.kind === "schema").every((x) => x.expanded),
    ).toBeTruthy();
  });

  it("大文字と小文字は区別しない", () => {
    expect(labels(visibleRows(two, new Set(), "LOG"))).toStrictEqual([
      ["schema", "audit"],
      ["table", "Log_Users"],
    ]);
    expect(labels(visibleRows(two, new Set(), "ACTIVE"))).toStrictEqual([
      ["schema", "public"],
      ["view", "active_users"],
    ]);
  });

  it("合うものが無ければ、行は 1 つも無い（スキーマの名前では絞らない）", () => {
    expect(visibleRows(two, new Set(), "zzz")).toStrictEqual([]);
    expect(visibleRows(two, new Set(), "public")).toStrictEqual([]);
  });

  it("空・空白だけなら絞らず、開けている枝のまま", () => {
    const open = new Set([schemaId("public")]);
    for (const f of ["", "  "])
      expect(visibleRows(two, open, f)).toStrictEqual(visibleRows(two, open));
    expect(labels(visibleRows(two, open, ""))).toStrictEqual([
      ["schema", "public"],
      ["table", "users"],
      ["view", "active_users"],
      ["schema", "empty"],
      ["schema", "audit"],
    ]);
  });

  it("絞り込み中のスキーマは開け閉めできず、h は閉じずに動くだけ（開けている枝を書き換えない）", () => {
    const r = visibleRows(two, new Set(), "users");
    expect(
      r.filter((x) => x.kind === "schema").every((x) => !x.expandable),
    ).toBeTruthy();
    expect(treeStep(r, "public", "collapse")).toStrictEqual({});
    expect(treeStep(r, "audit", "collapse")).toStrictEqual({});
    expect(treeStep(r, "public", "expand")).toStrictEqual({
      cursor: tableId("public", "users"),
    });
    expect(
      treeStep(r, tableId("audit", "Log_Users"), "collapse"),
    ).toStrictEqual({
      cursor: "audit",
    });
  });

  it("前後の空白は無視する", () => {
    expect(visibleRows(two, new Set(), " log ")).toStrictEqual(
      visibleRows(two, new Set(), "log"),
    );
  });
});

describe("treeStep（木のキーの動き）", () => {
  const open = new Set([schemaId("public")]);
  const rows = visibleRows(catalog, open);
  const id = (label: string) => rows.find((r) => r.label === label)!.id;

  it("上下は端で止まる。選んでいる行が無ければ先頭から", () => {
    expect(treeStep(rows, undefined, "next")).toStrictEqual({
      cursor: rows[0]!.id,
    });
    expect(treeStep(rows, id("public"), "next")).toStrictEqual({
      cursor: id("users"),
    });
    expect(treeStep(rows, id("public"), "prev")).toStrictEqual({
      cursor: id("public"),
    });
    expect(treeStep(rows, id("empty"), "next")).toStrictEqual({
      cursor: id("empty"),
    });
    expect(treeStep(rows, id("users"), "last")).toStrictEqual({
      cursor: id("empty"),
    });
    expect(treeStep(rows, id("users"), "first")).toStrictEqual({
      cursor: id("public"),
    });
  });

  it("右：閉じていれば開け、開いていれば中へ。テーブルは何もしない", () => {
    const closed = visibleRows(catalog, new Set());
    expect(treeStep(closed, closed[0]!.id, "expand")).toStrictEqual({
      toggle: { id: "public", open: true },
    });
    expect(treeStep(rows, id("public"), "expand")).toStrictEqual({
      cursor: id("users"),
    });
    expect(treeStep(rows, id("users"), "expand")).toStrictEqual({});
  });

  it("左：開いていれば閉じ、閉じていれば上へ", () => {
    expect(treeStep(rows, id("public"), "collapse")).toStrictEqual({
      toggle: { id: "public", open: false },
    });
    expect(treeStep(rows, id("users"), "collapse")).toStrictEqual({
      cursor: id("public"),
    });
    expect(treeStep(rows, id("active_users"), "collapse")).toStrictEqual({
      cursor: id("public"),
    });
    expect(treeStep(rows, id("empty"), "collapse")).toStrictEqual({});
  });

  it("Enter：スキーマは開け閉めする（既定のスキーマにはしない。#398）、テーブル・ビューは中身を見る", () => {
    expect(treeStep(rows, id("public"), "enter")).toStrictEqual({
      toggle: { id: "public", open: false },
    });
    expect(treeStep(rows, id("empty"), "enter")).toStrictEqual({
      toggle: { id: "empty", open: true },
    });
    // 絞り込み中のスキーマは開け閉めできない
    const filtered = visibleRows(catalog, new Set(), "users");
    expect(treeStep(filtered, id("public"), "enter")).toStrictEqual({});
    expect(treeStep(rows, id("users"), "enter")).toStrictEqual({
      preview: { schema: "public", table: "users" },
    });
    expect(treeStep(rows, id("active_users"), "enter")).toStrictEqual({
      preview: { schema: "public", table: "active_users" },
    });
  });

  it("/ は絞り込みの入力欄に移る。行が無くても移れる", () => {
    expect(treeStep(rows, id("users"), "filter")).toStrictEqual({
      focusFilter: true,
    });
    expect(treeStep([], undefined, "filter")).toStrictEqual({
      focusFilter: true,
    });
  });

  it("s は既定のスキーマを選ぶ一覧を開く。行が無くてもできる（#398）", () => {
    expect(treeStep(rows, id("users"), "schema")).toStrictEqual({
      focusSchema: true,
    });
    expect(treeStep([], undefined, "schema")).toStrictEqual({
      focusSchema: true,
    });
  });

  it("スキーマを 1 つに絞った木（#398）：テーブルの行だけを上下に動き、Enter で中身を見る。上の行は無い", () => {
    const flat = visibleRows(catalog, new Set(), "", "public");
    expect(treeStep(flat, undefined, "next")).toStrictEqual({
      cursor: id("users"),
    });
    expect(treeStep(flat, id("users"), "next")).toStrictEqual({
      cursor: id("active_users"),
    });
    expect(treeStep(flat, id("users"), "collapse")).toStrictEqual({});
    expect(treeStep(flat, id("users"), "expand")).toStrictEqual({});
    expect(treeStep(flat, id("users"), "enter")).toStrictEqual({
      preview: { schema: "public", table: "users" },
    });
  });

  it("Esc は入力欄に戻る。行が無くても戻れる", () => {
    expect(treeStep([], undefined, "back")).toStrictEqual({ leave: true });
    expect(treeStep([], undefined, "next")).toStrictEqual({});
  });
});

describe("previewSql（テーブルを選んだときの SQL）", () => {
  it("PostgreSQL は二重引用符、MySQL はバッククォートで、スキーマも付ける", () => {
    expect(previewSql("postgres", "public", "users")).toBe(
      'SELECT * FROM "public"."users" LIMIT 100',
    );
    expect(previewSql("mysql", "shop", "users")).toBe(
      "SELECT * FROM `shop`.`users` LIMIT 100",
    );
  });

  it("名前の中の引用符は 2 つにする", () => {
    expect(quoteIdent("postgres", 'a"b')).toBe('"a""b"');
    expect(quoteIdent("mysql", "a`b")).toBe("`a``b`");
    expect(quoteIdent("mysql", 'a"b')).toBe('`a"b`');
  });
});

describe("visibleRows（スキーマを 1 つに絞る。#398）", () => {
  it("そのスキーマのテーブル・ビューだけを、スキーマの行なしで並べる（開けている枝は見ない）", () => {
    const r = visibleRows(catalog, new Set(), "", "public");
    expect(
      r.map((x) => [x.kind, x.label, x.depth, x.parent, x.schema]),
    ).toStrictEqual([
      ["table", "users", 0, undefined, "public"],
      ["view", "active_users", 0, undefined, "public"],
    ]);
    expect(r.every((x) => !x.expandable)).toBeTruthy();
    expect(r[0]!.id).toBe(tableId("public", "users"));
  });

  it("テーブル名の絞り込みは、そのスキーマを先に、ほかのスキーマの合うテーブルを「スキーマ.テーブル」で後ろに並べる", () => {
    const two: DbCatalog = {
      truncated: false,
      schemas: [
        ...catalog.schemas,
        {
          name: "audit",
          tables: [{ name: "users_log", kind: "table", columns: [] }],
        },
      ],
    };
    const r = visibleRows(two, new Set(), "USERS", "public");
    expect(r.map((x) => [x.label, x.schema, x.other])).toStrictEqual([
      ["users", "public", undefined],
      ["active_users", "public", undefined],
      ["audit.users_log", "audit", true],
    ]);
    expect(r[2]!.id).toBe(tableId("audit", "users_log"));
    // 今のスキーマに合うものが無くても、ほかのスキーマの分は出る
    expect(
      visibleRows(two, new Set(), "log", "public").map((x) => x.label),
    ).toStrictEqual(["audit.users_log"]);
    // 絞り込みが空なら、ほかのスキーマは出さない
    expect(
      visibleRows(two, new Set(), "", "public").every((x) => !x.other),
    ).toBeTruthy();
    // 絞らなければ、すべてのスキーマから探す
    expect(
      visibleRows(two, new Set(), "log").map((x) => x.label),
    ).toStrictEqual(["audit", "users_log"]);
  });

  it("テーブルの無いスキーマ・一覧に無いスキーマは、何も並ばない", () => {
    expect(visibleRows(catalog, new Set(), "", "empty")).toStrictEqual([]);
    expect(visibleRows(catalog, new Set(), "", "gone")).toStrictEqual([]);
  });
});

describe("keepDefaultSchema（読み直したあとも既定のスキーマを残すか。#378）", () => {
  it("一覧にあれば残し、無ければ捨てる", () => {
    expect(keepDefaultSchema(catalog, "empty")).toBe(true);
    expect(keepDefaultSchema(catalog, "gone")).toBe(false);
  });

  it("一覧が途中で切れていれば、無くても残す（無いとは言えない）", () => {
    expect(keepDefaultSchema({ ...catalog, truncated: true }, "gone")).toBe(
      true,
    );
  });
});
