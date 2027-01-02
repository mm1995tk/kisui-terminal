// DB のタブの SQL の入力欄の補完（#682）の候補を決める。DOM にもエディタの部品にも触らない純粋な関数。
// - 候補は予約語・テーブル名・列名。カーソルの前に打った字で始まるものだけを出す（途中に含むだけのものは出さない。大文字と小文字は区別しない）。
// - `o.` のように、別名・テーブル名の後ろでは、そのテーブルの列だけを出す。スキーマ名の後ろでは、そのスキーマのテーブルだけを出す。
// - 文字列・引用符で囲んだ名前・コメントの中では出さない。
// 材料は、サイドバーの木が読むスキーマの一覧（db.schema の答え。tree-controller.ts の catalogOf）。読んでいなければ予約語だけを出す。

import type { DbCatalog } from "#desktop/infrastructure/rpc/protocol.ts";
import { splitStatements } from "./statements.ts";
import {
  byName,
  IDENT_PART,
  IDENT_START,
  insideLiteral,
  quoteName,
  sameWritten,
  sqlKeywords,
  tableRefs,
  type SqlDialectKind,
} from "./sql_syntax.ts";

/** 補完の候補の種類。候補の右に、この語を薄い字で出す（操作の名前と同じく、日本語の画面でも英語のまま）。 */
export type SqlCompletionKind = "table" | "column" | "keyword";

/** 補完の候補 1 つ。label は一覧に出す名前。 */
export interface SqlCompletionOption {
  label: string;
  kind: SqlCompletionKind;
  /** 決めたときに入れる字が label と違えば、その字（引用符で囲まないと使えない名前。PostgreSQL は "…"、MySQL は `…`） */
  apply?: string;
}

/** 補完の答え。from からカーソルまでの字（打った部分）を、選んだ候補の label に置き換える。 */
export interface SqlCompletion {
  from: number;
  options: SqlCompletionOption[];
}

/** 補完の材料。 */
export interface SqlCompletionSource {
  dialect: SqlDialectKind;
  /** スキーマの一覧（読んでいなければ undefined。予約語だけを出す） */
  catalog?: DbCatalog | undefined;
  /** スキーマ名を書かないテーブルを探すスキーマ（選んだ既定のスキーマか、DB の既定）。無ければ全部のスキーマから探す */
  defaultSchema?: string | null | undefined;
}

/** テーブル・列の候補。 */
function nameOption(
  name: string,
  kind: "table" | "column",
  mysql: boolean,
): SqlCompletionOption {
  const q = quoteName(name, mysql);
  return q === name ? { label: name, kind } : { label: name, kind, apply: q };
}

/**
 * sql のうち、pos のある文（`;` で区切った 1 つ）の範囲。別名とテーブルの参照は、この中だけで探す
 * （別の文で同じ別名を使っていても取り違えない）。
 */
function statementAt(sql: string, pos: number, mysql: boolean): string {
  let start = 0;
  let end = sql.length;
  for (const s of splitStatements(sql, { mysql })) {
    const closed = sql[s.end - 1] === ";";
    if (closed && s.end <= pos) start = s.end;
    else {
      if (closed) end = s.end - 1;
      break;
    }
  }
  return sql.slice(start, end);
}

type CatalogTable = DbCatalog["schemas"][number]["tables"][number];

/** 一覧から、スキーマ schema（無ければ既定のスキーマ、それも無ければ全部）のテーブル name を探す。 */
function findTable(
  src: SqlCompletionSource,
  name: string,
  schema?: string,
): CatalogTable | undefined {
  const mysql = src.dialect === "mysql";
  const schemas = src.catalog?.schemas ?? [];
  if (schema !== undefined)
    return byName(byName(schemas, schema, mysql)?.tables ?? [], name, mysql);
  if (src.defaultSchema) {
    const mine = schemas.find((s) => s.name === src.defaultSchema);
    const t = byName(mine?.tables ?? [], name, mysql);
    if (t) return t;
  }
  for (const s of schemas) {
    const t = byName(s.tables, name, mysql);
    if (t) return t;
  }
  return undefined;
}

/** スキーマ名を書かずに使えるテーブル（既定のスキーマのもの。既定が無ければ全部のスキーマのもの）。 */
function bareTables(src: SqlCompletionSource): CatalogTable[] {
  const schemas = src.catalog?.schemas ?? [];
  if (src.defaultSchema) {
    const mine = schemas.find((s) => s.name === src.defaultSchema);
    if (mine) return mine.tables;
  }
  return schemas.flatMap((s) => s.tables);
}

/** 打った字 typed で始まる（大文字と小文字は区別しない）。 */
const startsWith = (label: string, typed: string) =>
  label.toLowerCase().startsWith(typed.toLowerCase());

/** 同じ label の候補を 1 つにまとめる（前のものを残す）。 */
function uniq(options: SqlCompletionOption[]): SqlCompletionOption[] {
  const seen = new Set<string>();
  return options.filter((o) => {
    const k = `${o.kind}\u0001${o.label}`;
    if (seen.has(k)) return false;
    seen.add(k);
    return true;
  });
}

/**
 * sql のカーソルの位置 pos での補完の候補（出さないときは null）。
 * explicit は、利用者が補完を頼んだか（打った字が無くても、予約語・テーブル・列の全部を出す）。
 * 打った字があれば、その字で始まる候補を、列 → テーブル → 予約語の順に並べる（どれも一覧の順）。
 * 予約語は、打った字が小文字だけなら小文字で入れる。
 */
export function sqlCompletion(
  sql: string,
  pos: number,
  src: SqlCompletionSource,
  explicit = false,
): SqlCompletion | null {
  const mysql = src.dialect === "mysql";
  let from = pos;
  while (from > 0 && IDENT_PART.test(sql[from - 1]!)) from--;
  // 数字で始まる語（1e5 など）は名前ではない
  if (from < pos && !IDENT_START.test(sql[from]!)) return null;
  const typed = sql.slice(from, pos);
  if (insideLiteral(sql, from, mysql)) return null;

  // `修飾.` の後ろ：その別名・テーブルの列か、そのスキーマのテーブル
  const dot =
    /(?:("(?:[^"]|"")+"|`[^`]+`|[\p{L}_][\p{L}\p{N}_$]*)\s*)\.\s*$/u.exec(
      sql.slice(0, from),
    );
  if (dot) {
    const qual = dot[1]!;
    const refs = tableRefs(statementAt(sql, from, mysql));
    const ref =
      refs.find((r) => r.alias !== undefined && sameWritten(r.alias, qual)) ??
      refs.find((r) => r.alias === undefined && sameWritten(r.table, qual));
    const table = ref
      ? findTable(src, ref.table, ref.schema)
      : findTable(src, qual);
    const options: SqlCompletionOption[] = [];
    if (table)
      for (const c of table.columns)
        if (startsWith(c.name, typed))
          options.push(nameOption(c.name, "column", mysql));
    if (!table) {
      // 修飾がテーブルでなければ、スキーマの名前として見る（FROM audit. と打ちかけのときも）
      const schema = byName(src.catalog?.schemas ?? [], qual, mysql);
      for (const t of schema?.tables ?? [])
        if (startsWith(t.name, typed))
          options.push(nameOption(t.name, "table", mysql));
    }
    const out = uniq(options);
    return out.length > 0 ? { from, options: out } : null;
  }

  if (typed === "" && !explicit) return null;
  const options: SqlCompletionOption[] = [];
  // 文が参照しているテーブルの列
  for (const r of tableRefs(statementAt(sql, from, mysql))) {
    const t = findTable(src, r.table, r.schema);
    for (const c of t?.columns ?? [])
      if (startsWith(c.name, typed))
        options.push(nameOption(c.name, "column", mysql));
  }
  for (const t of bareTables(src))
    if (startsWith(t.name, typed))
      options.push(nameOption(t.name, "table", mysql));
  const lower = typed !== "" && typed === typed.toLowerCase();
  for (const k of sqlKeywords(src.dialect))
    if (startsWith(k, typed))
      options.push({ label: lower ? k.toLowerCase() : k, kind: "keyword" });
  // 打った字そのものだけの候補（打ち終えた語）は出さない
  const out = uniq(options).filter((o) => !(typed !== "" && o.label === typed));
  return out.length > 0 ? { from, options: out } : null;
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  /** `{ テーブル: [列…] }` のスキーマ。 */
  const schema = (name: string, tables: Record<string, string[]>) => ({
    name,
    tables: Object.entries(tables).map(([table, columns]) => ({
      name: table,
      kind: "table" as const,
      columns: columns.map((c) => ({ name: c, type: "text" })),
    })),
  });
  const postgres = (...schemas: DbCatalog["schemas"]): SqlCompletionSource => ({
    dialect: "postgres",
    catalog: { schemas, defaultSchema: "public", truncated: false },
    defaultSchema: "public",
  });
  const shop = postgres(
    schema("public", {
      orders: ["id", "user_id", "ordered_at"],
      users: ["id", "name", "email"],
    }),
    schema("audit", { operations: ["op"] }),
  );
  /** スキーマをまだ読んでいない接続 */
  const unread = (dialect: SqlDialectKind): SqlCompletionSource => ({
    dialect,
  });

  /** `|` の位置で補完したときの答え。 */
  function complete(text: string, src = shop, explicit = false) {
    const pos = text.indexOf("|");
    return sqlCompletion(text.replace("|", ""), pos, src, explicit);
  }
  /** その候補（label と kind。出さなければ undefined）。 */
  const options = (text: string, src = shop, explicit = false) =>
    complete(text, src, explicit)?.options.map((o) => `${o.label}:${o.kind}`);

  it("打った字で始まる予約語・テーブル・列だけを出す（途中に含むだけのものは出さない）", () => {
    const text = "select * from orders where o|";
    expect(complete(text)?.from).toBe(27);
    // 途中に「or」を含むだけの users・audit.operations は出ない
    expect(options(text)).toStrictEqual([
      "ordered_at:column",
      "orders:table",
      "or:keyword",
      "order:keyword",
      "offset:keyword",
      "outer:keyword",
      "on:keyword",
      "over:keyword",
      "only:keyword",
    ]);
  });

  it.each<[string, string, string[] | undefined]>([
    [
      "別名の後ろ",
      "select o.| from orders o join users u on u.id = o.user_id",
      ["id:column", "user_id:column", "ordered_at:column"],
    ],
    [
      "as で付けた別名の後ろ",
      "select u.e| from orders o join users as u on true",
      ["email:column"],
    ],
    ["テーブル名の後ろ（FROM に無くても）", "select users.n|", ["name:column"]],
    ["スキーマ名の後ろ", "select * from audit.|", ["operations:table"]],
    ["分からない修飾の後ろでは出さない", "select x.|", undefined],
    [
      "別名は、カーソルのある文の中だけで探す（後ろの文）",
      "select o.id from orders o; select o.| from users o",
      ["id:column", "name:column", "email:column"],
    ],
    [
      "別名は、カーソルのある文の中だけで探す（前の文）",
      "select o.| from orders o; select o.id from users o",
      ["id:column", "user_id:column", "ordered_at:column"],
    ],
  ])("修飾の後ろでは、それが指すものの中だけを出す：%s", (_, text, want) => {
    expect(options(text)).toStrictEqual(want);
  });

  it("MySQL では、引用符の無い名前も字のとおりのものを先に探す", () => {
    const src: SqlCompletionSource = {
      ...postgres(schema("public", { users: ["id"], Users: ["Nick"] })),
      dialect: "mysql",
    };
    expect(options("select u.| from Users u", src)).toStrictEqual([
      "Nick:column",
    ]);
  });

  it("スキーマ名を書かないテーブルは、既定のスキーマのものだけを出す。既定が無ければ、全部のスキーマのもの", () => {
    expect(options("select * from op|")).toBeUndefined();
    expect(
      options("select * from op|", { ...shop, defaultSchema: null }),
    ).toStrictEqual(["operations:table"]);
  });

  it("文字列とコメントの中では出さない", () => {
    expect(options("select 'sel|")).toBeUndefined();
    expect(options("select 'a' -- x\nsel|")).toBeDefined();
  });

  it("何も打っていなければ、頼まれたときだけ出す", () => {
    expect(options("select |")).toBeUndefined();
    expect(options("select |", shop, true)).toBeDefined();
  });

  it("予約語は、スキーマを読んでいなくても、方言ごとのものを出す。打った字が小文字なら小文字、大文字を含めば大文字で", () => {
    expect(options("sel|", unread("postgres"))).toStrictEqual([
      "select:keyword",
    ]);
    expect(options("SEL|", unread("postgres"))).toStrictEqual([
      "SELECT:keyword",
    ]);
    expect(options("ilik|", unread("postgres"))).toStrictEqual([
      "ilike:keyword",
    ]);
    expect(options("ilik|", unread("mysql"))).toBeUndefined();
    expect(options("sho|", unread("mysql"))).toStrictEqual(["show:keyword"]);
  });

  it("打ち終えた語そのものは候補に出さない", () => {
    expect(options("select|", unread("postgres"))).toBeUndefined();
  });

  it("引用符で囲まないと使えない名前は、囲んで入れる", () => {
    const src = postgres(schema("public", { UserAccounts: ["order", "id"] }));
    expect(complete("select * from UserAcc|", src)?.options[0]).toStrictEqual({
      label: "UserAccounts",
      kind: "table",
      apply: '"UserAccounts"',
    });
    expect(
      complete('select u.ord| from "UserAccounts" u', {
        ...src,
        dialect: "mysql",
      })?.options[0],
    ).toStrictEqual({ label: "order", kind: "column", apply: "`order`" });
  });

  it.each([
    ['select u.| from "Users" u', ["Nick:column"]],
    ['select "Users".|', ["Nick:column"]],
    ["select u.| from Users u", ["id:column"]],
    // 囲んだ別名も、字のとおりに比べる
    ['select "U".| from users u', undefined],
  ])(
    "PostgreSQL では、引用符で囲んだ名前は字のとおり、囲まない名前は小文字のものを指す：%s",
    (text, want) => {
      const src = postgres(
        schema("public", { users: ["id"], Users: ["Nick"] }),
      );
      expect(options(text, src)).toStrictEqual(want);
    },
  );
}
