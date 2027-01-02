import { describe, expect, it } from "vitest";

import type { DbCatalog } from "#desktop/infrastructure/rpc/protocol.ts";
import {
  sqlCompletion,
  tableRefs,
  type SqlCompletionSource,
} from "./sqlCompletion.ts";

const catalog: DbCatalog = {
  schemas: [
    {
      name: "public",
      tables: [
        {
          name: "orders",
          kind: "table",
          columns: [
            { name: "id", type: "int4" },
            { name: "user_id", type: "int4" },
            { name: "ordered_at", type: "timestamptz" },
          ],
        },
        {
          name: "users",
          kind: "table",
          columns: [
            { name: "id", type: "int4" },
            { name: "name", type: "text" },
            { name: "email", type: "text" },
          ],
        },
      ],
    },
    {
      name: "audit",
      tables: [
        {
          name: "operations",
          kind: "table",
          columns: [{ name: "op", type: "text" }],
        },
      ],
    },
  ],
  defaultSchema: "public",
  truncated: false,
};

const pg: SqlCompletionSource = {
  dialect: "postgres",
  catalog,
  defaultSchema: "public",
};

/** `|` の位置で補完したときの候補（label と kind）。 */
function at(text: string, src = pg, explicit = false) {
  const pos = text.indexOf("|");
  const sql = text.slice(0, pos) + text.slice(pos + 1);
  const r = sqlCompletion(sql, pos, src, explicit);
  return (
    r && { from: r.from, options: r.options.map((o) => `${o.label}:${o.kind}`) }
  );
}

describe("sqlCompletion（SQL の入力欄の補完の候補）", () => {
  it("打った字で始まる予約語・テーブル・列だけを出す（途中に含むだけのものは出さない）", () => {
    const r = at("select * from orders where o|");
    expect(r).toStrictEqual({
      from: 27,
      options: [
        "ordered_at:column",
        "orders:table",
        "or:keyword",
        "order:keyword",
        "offset:keyword",
        "outer:keyword",
        "on:keyword",
        "over:keyword",
        "only:keyword",
      ],
    });
    // 途中に「or」を含むだけの users・audit.operations は出ない
    expect(at("select * from users where em|")!.options[0]).toBe(
      "email:column",
    );
  });

  it("予約語は、打った字が小文字なら小文字、大文字を含めば大文字で出す", () => {
    expect(at("SEL|")!.options.includes("SELECT:keyword")).toBeTruthy();
    expect(at("sel|")!.options.includes("select:keyword")).toBeTruthy();
  });

  it("別名の後ろでは、そのテーブルの列だけを出す", () => {
    expect(
      at("select o.| from orders o join users u on u.id = o.user_id")!.options,
    ).toStrictEqual(["id:column", "user_id:column", "ordered_at:column"]);
    expect(
      at("select u.e| from orders o join users as u on true")!.options,
    ).toStrictEqual(["email:column"]);
  });

  it("テーブル名の後ろでは、そのテーブルの列を出す（FROM に無くても）", () => {
    expect(at("select users.n|")!.options).toStrictEqual(["name:column"]);
  });

  it("スキーマ名の後ろでは、そのスキーマのテーブルを出す", () => {
    expect(at("select * from audit.|")!.options).toStrictEqual([
      "operations:table",
    ]);
  });

  it("分からない修飾の後ろでは出さない", () => {
    expect(at("select x.|")).toBeNull();
  });

  it("スキーマ名を書かないテーブルは、既定のスキーマのものだけを出す", () => {
    // audit.operations は既定のスキーマ（public）に無い
    expect(at("select * from op|")).toBeNull();
    // 既定のスキーマが無ければ、全部のスキーマのテーブルを出す
    expect(
      at("select * from op|", { ...pg, defaultSchema: null })!.options,
    ).toStrictEqual(["operations:table"]);
  });

  it("文字列とコメントの中では出さない", () => {
    expect(at("select 'sel|")).toBeNull();
    expect(at("select 1 -- sel|")).toBeNull();
    expect(at("/* sel|")).toBeNull();
    expect(at("select 'a' -- x\nsel|")).toBeTruthy();
  });

  it("何も打っていなければ、頼まれたときだけ出す", () => {
    expect(at("select |")).toBeNull();
    expect(at("select |", pg, true)!.options.length > 0).toBeTruthy();
  });

  it("スキーマを読んでいなければ、予約語だけを出す", () => {
    expect(at("sel|", { dialect: "postgres" })!.options).toStrictEqual([
      "select:keyword",
    ]);
  });

  it("方言ごとの予約語を出す", () => {
    expect(at("ilik|")!.options.includes("ilike:keyword")).toBeTruthy();
    expect(at("ilik|", { dialect: "mysql" })).toBeNull();
    expect(
      at("sho|", { dialect: "mysql" })!.options.includes("show:keyword"),
    ).toBeTruthy();
  });

  it("打ち終えた語そのものは候補に出さない", () => {
    expect(at("select|", { dialect: "postgres" })).toBeNull();
  });
});

describe("tableRefs（文の中のテーブルの参照）", () => {
  it("FROM・JOIN・UPDATE・INTO の後ろのテーブルと別名を集める", () => {
    expect(
      tableRefs(
        "select * from public.orders o, users as u join audit.operations where x = 1",
      ),
    ).toStrictEqual([
      { schema: "public", table: "orders", alias: "o" },
      { table: "users", alias: "u" },
      { schema: "audit", table: "operations" },
    ]);
    expect(tableRefs('update "Users" set a = 1')).toStrictEqual([
      { table: '"Users"' },
    ]);
  });
});

describe("sqlCompletion の、引用符と文の区切り", () => {
  const quoted: DbCatalog = {
    schemas: [
      {
        name: "public",
        tables: [
          {
            name: "UserAccounts",
            kind: "table",
            columns: [
              { name: "order", type: "int4" },
              { name: "id", type: "int4" },
            ],
          },
        ],
      },
    ],
    defaultSchema: "public",
    truncated: false,
  };
  const at2 = (text: string, dialect: "postgres" | "mysql" = "postgres") => {
    const pos = text.indexOf("|");
    const sql = text.slice(0, pos) + text.slice(pos + 1);
    return sqlCompletion(sql, pos, {
      dialect,
      catalog: quoted,
      defaultSchema: "public",
    });
  };

  it('引用符で囲まないと使えない名前は、囲んで入れる（PostgreSQL は "…"、MySQL は `…`）', () => {
    expect(at2("select * from UserAcc|")!.options[0]).toStrictEqual({
      label: "UserAccounts",
      kind: "table",
      apply: '"UserAccounts"',
    });
    expect(at2("select * from UserAcc|", "mysql")!.options[0]).toStrictEqual({
      label: "UserAccounts",
      kind: "table",
    });
    expect(
      at2('select u.ord| from "UserAccounts" u')!.options[0],
    ).toStrictEqual({
      label: "order",
      kind: "column",
      apply: '"order"',
    });
    expect(
      at2('select u.ord| from "UserAccounts" u', "mysql")!.options[0],
    ).toStrictEqual({ label: "order", kind: "column", apply: "`order`" });
  });

  it("別名は、カーソルのある文の中だけで探す", () => {
    expect(
      at("select o.id from orders o; select o.| from users o")!.options,
    ).toStrictEqual(["id:column", "name:column", "email:column"]);
    expect(
      at("select o.| from orders o; select o.id from users o")!.options,
    ).toStrictEqual(["id:column", "user_id:column", "ordered_at:column"]);
  });

  it("PostgreSQL の $$ … $$ と E'…' の中では出さない", () => {
    expect(at("select $$some text sel|")).toBeNull();
    expect(at("select $fn$ x sel|")).toBeNull();
    expect(at("select $$a$$, sel|")).toBeTruthy();
    expect(at("select E'it\\'s sel|")).toBeNull();
    // MySQL では $ は囲みではない
    expect(at("select $$ sel|", { dialect: "mysql" })).toBeTruthy();
  });
});

describe("sqlCompletion の、大文字と小文字の違う名前（PostgreSQL）", () => {
  const twin: DbCatalog = {
    schemas: [
      {
        name: "public",
        tables: [
          {
            name: "users",
            kind: "table",
            columns: [{ name: "id", type: "int4" }],
          },
          {
            name: "Users",
            kind: "table",
            columns: [{ name: "Nick", type: "text" }],
          },
        ],
      },
    ],
    defaultSchema: "public",
    truncated: false,
  };
  const src: SqlCompletionSource = {
    dialect: "postgres",
    catalog: twin,
    defaultSchema: "public",
  };
  const cols = (text: string) => {
    const pos = text.indexOf("|");
    const sql = text.slice(0, pos) + text.slice(pos + 1);
    return sqlCompletion(sql, pos, src)?.options.map((o) => o.label);
  };

  it('引用符で囲んだ "Users" は字のとおり、囲まない Users は小文字の users を指す', () => {
    expect(cols('select u.| from "Users" u')).toStrictEqual(["Nick"]);
    expect(cols("select u.| from Users u")).toStrictEqual(["id"]);
    expect(cols('select "Users".|')).toStrictEqual(["Nick"]);
  });

  it("引用符で囲んだ別名は、字のとおりに比べる", () => {
    expect(cols('select "U".| from users u')).toBeUndefined();
  });
});
