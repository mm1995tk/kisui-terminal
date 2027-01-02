// DB のタブの SQL の入力欄の補完（#682）の候補を決める。DOM にもエディタの部品にも触らない純粋な関数。
// - 候補は予約語・テーブル名・列名。カーソルの前に打った字で始まるものだけを出す（途中に含むだけのものは出さない。大文字と小文字は区別しない）。
// - `o.` のように、別名・テーブル名の後ろでは、そのテーブルの列だけを出す。スキーマ名の後ろでは、そのスキーマのテーブルだけを出す。
// - 文字列・引用符で囲んだ名前・コメントの中では出さない。
// 材料は、サイドバーの木が読むスキーマの一覧（db.schema の答え。treeController.ts の catalogOf）。読んでいなければ予約語だけを出す。

import type { DbCatalog } from "#desktop/infrastructure/rpc/protocol.ts";
import { splitStatements } from "./statements.ts";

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

/** SQL の方言。接続の種類（DbConnection の kind）と同じ名前。 */
export type SqlDialectKind = "postgres" | "mysql";

/** 補完の材料。 */
export interface SqlCompletionSource {
  dialect: SqlDialectKind;
  /** スキーマの一覧（読んでいなければ undefined。予約語だけを出す） */
  catalog?: DbCatalog | undefined;
  /** スキーマ名を書かないテーブルを探すスキーマ（選んだ既定のスキーマか、DB の既定）。無ければ全部のスキーマから探す */
  defaultSchema?: string | null | undefined;
}

/** どちらの方言でも出す予約語。 */
const COMMON_KEYWORDS = [
  "SELECT",
  "FROM",
  "WHERE",
  "AND",
  "OR",
  "NOT",
  "NULL",
  "IS",
  "IN",
  "EXISTS",
  "BETWEEN",
  "LIKE",
  "AS",
  "DISTINCT",
  "ORDER",
  "BY",
  "GROUP",
  "HAVING",
  "LIMIT",
  "OFFSET",
  "ASC",
  "DESC",
  "JOIN",
  "INNER",
  "LEFT",
  "RIGHT",
  "FULL",
  "OUTER",
  "CROSS",
  "ON",
  "USING",
  "UNION",
  "ALL",
  "INTERSECT",
  "EXCEPT",
  "INSERT",
  "INTO",
  "VALUES",
  "UPDATE",
  "SET",
  "DELETE",
  "CREATE",
  "ALTER",
  "DROP",
  "TABLE",
  "VIEW",
  "INDEX",
  "TRUNCATE",
  "WITH",
  "RECURSIVE",
  "CASE",
  "WHEN",
  "THEN",
  "ELSE",
  "END",
  "TRUE",
  "FALSE",
  "DEFAULT",
  "PRIMARY",
  "KEY",
  "FOREIGN",
  "REFERENCES",
  "UNIQUE",
  "CHECK",
  "CONSTRAINT",
  "BEGIN",
  "COMMIT",
  "ROLLBACK",
  "EXPLAIN",
  "ANALYZE",
  "COUNT",
  "SUM",
  "AVG",
  "MIN",
  "MAX",
  "COALESCE",
  "CAST",
  "OVER",
  "PARTITION",
  "WINDOW",
];

/** 方言ごとに足す予約語。 */
const DIALECT_KEYWORDS: Record<SqlDialectKind, readonly string[]> = {
  postgres: [
    "ILIKE",
    "RETURNING",
    "CONFLICT",
    "DO",
    "NOTHING",
    "LATERAL",
    "SCHEMA",
    "FETCH",
    "FIRST",
    "NEXT",
    "ROWS",
    "ONLY",
    "VACUUM",
    "MATERIALIZED",
  ],
  mysql: [
    "SHOW",
    "DESCRIBE",
    "DATABASE",
    "DATABASES",
    "TABLES",
    "USE",
    "DUPLICATE",
    "IGNORE",
    "REPLACE",
    "STRAIGHT_JOIN",
    "AUTO_INCREMENT",
  ],
};

/** 方言 d で出す予約語（並びは上の表の順）。 */
export function sqlKeywords(d: SqlDialectKind): readonly string[] {
  return [...COMMON_KEYWORDS, ...DIALECT_KEYWORDS[d]];
}

/** 別名の後ろに来ても別名ではない語（FROM t WHERE … の WHERE を、t の別名と取らないため）。 */
/** 列・テーブルの名前に使うと引用符で囲む語（予約語。関数の名前は除く）。 */
const RESERVED = new Set(
  COMMON_KEYWORDS.filter(
    (k) => !["COUNT", "SUM", "AVG", "MIN", "MAX", "COALESCE"].includes(k),
  ).map((k) => k.toLowerCase()),
);

const NOT_ALIAS = new Set(
  [
    ...COMMON_KEYWORDS,
    ...DIALECT_KEYWORDS.postgres,
    ...DIALECT_KEYWORDS.mysql,
    "NATURAL",
    "STRAIGHT_JOIN",
  ].map((k) => k.toLowerCase()),
);

const IDENT_START = /[\p{L}_]/u;
const IDENT_PART = /[\p{L}\p{N}_$]/u;

/**
 * sql の pos が、文字列・引用符で囲んだ名前・コメントの中か。先頭から pos まで読む。
 * mysql では `#` も行末までのコメントで、`\` が文字列の中の次の字を打ち消す。
 */
function insideLiteral(sql: string, pos: number, mysql: boolean): boolean {
  let i = 0;
  while (i < pos) {
    const c = sql[i]!;
    const next = sql[i + 1];
    if ((c === "-" && next === "-") || (mysql && c === "#")) {
      const end = sql.indexOf("\n", i);
      if (end === -1 || end >= pos) return true;
      i = end + 1;
      continue;
    }
    if (c === "/" && next === "*") {
      const end = sql.indexOf("*/", i + 2);
      if (end === -1 || end + 2 > pos) return true;
      i = end + 2;
      continue;
    }
    // PostgreSQL の $ … $・$タグ$ … $タグ$
    const tag =
      !mysql && c === "$" && !IDENT_PART.test(sql[i - 1] ?? "")
        ? /^\$(?:[\p{L}_][\p{L}\p{N}_]*)?\$/u.exec(sql.slice(i, i + 200))?.[0]
        : undefined;
    if (tag !== undefined) {
      const end = sql.indexOf(tag, i + tag.length);
      if (end === -1 || end + tag.length > pos) return true;
      i = end + tag.length;
      continue;
    }
    if (c === "'" || c === '"' || c === "`") {
      // PostgreSQL の E'…' の中では、\ が次の字を打ち消す
      const escaped =
        mysql ||
        (c === "'" &&
          /[eE]/.test(sql[i - 1] ?? "") &&
          !IDENT_PART.test(sql[i - 2] ?? ""));
      let j = i + 1;
      for (;;) {
        if (j >= sql.length) return true;
        const d = sql[j]!;
        if (escaped && d === "\\" && c !== "`") {
          j += 2;
          continue;
        }
        if (d === c) {
          if (sql[j + 1] === c) {
            j += 2;
            continue;
          }
          break;
        }
        j++;
      }
      if (j >= pos) return true;
      i = j + 1;
      continue;
    }
    i++;
  }
  return false;
}

/** 名前の引用符（`"name"`・`` `name` ``）を外す。 */
function unquote(name: string): string {
  const q = name[0];
  if ((q === '"' || q === "`") && name.endsWith(q) && name.length >= 2)
    return name
      .slice(1, -1)
      .split(q + q)
      .join(q);
  return name;
}

/** 名前どうしが同じか（大文字と小文字を区別しない）。 */
const sameName = (a: string, b: string) => a.toLowerCase() === b.toLowerCase();

/** 書いた名前 written（引用符があれば付けたまま）が、引用符で囲んだものか。 */
const isQuoted = (written: string) => /^["`]/.test(written);

/**
 * 一覧 items から、書いた名前 written（引用符があれば付けたまま）が指すものを探す。
 * - 引用符で囲んだ名前は、字のとおり（大文字と小文字を区別する）
 * - 囲まない名前は、PostgreSQL では小文字にしたもの、MySQL では字のとおりを先に探し、無ければ大文字と小文字を区別せずに探す
 */
function byName<T extends { name: string }>(
  items: readonly T[],
  written: string,
  mysql: boolean,
): T | undefined {
  const name = unquote(written);
  if (isQuoted(written)) return items.find((x) => x.name === name);
  const exact = mysql ? name : name.toLowerCase();
  return (
    items.find((x) => x.name === exact) ??
    items.find((x) => sameName(x.name, name))
  );
}

/** 書いた名前どうし（別名と修飾）が同じものを指すか。どちらかが引用符で囲んであれば、字のとおりに比べる。 */
function sameWritten(a: string, b: string): boolean {
  return isQuoted(a) || isQuoted(b)
    ? unquote(a) === unquote(b)
    : sameName(a, b);
}

/**
 * 文の中のテーブルの参照（FROM・JOIN・UPDATE・INTO の後ろ）。alias は、別名を付けていれば、その名前。
 * 名前は書いたとおり（引用符で囲んであれば、引用符も付けたまま。PostgreSQL では、囲んだかで探し方が変わる）。
 */
interface TableRef {
  schema?: string;
  table: string;
  alias?: string;
}

const NAME = String.raw`(?:"(?:[^"]|"")+"|\x60[^\x60]+\x60|[\p{L}_][\p{L}\p{N}_$]*)`;
/** `[スキーマ.]テーブル [[AS] 別名]` 1 つ */
const REF = new RegExp(
  String.raw`^\s*(${NAME})(?:\s*\.\s*(${NAME}))?(?:\s+(?:as\s+)?(${NAME}))?`,
  "iu",
);
const REF_HEAD = /\b(?:from|join|update|into)\b/giu;

/** sql の中のテーブルの参照を、上から順に集める（`FROM a x, b y` のように `,` で並べたものも）。 */
export function tableRefs(sql: string): TableRef[] {
  const out: TableRef[] = [];
  for (const head of sql.matchAll(REF_HEAD)) {
    let rest = sql.slice(head.index + head[0].length);
    for (;;) {
      const m = REF.exec(rest);
      if (!m) break;
      const [all, first, second, third] = m;
      if (NOT_ALIAS.has(first!.toLowerCase()) && !first!.startsWith('"')) break;
      const ref: TableRef =
        second !== undefined
          ? { schema: first!, table: second }
          : { table: first! };
      let used = all!;
      if (third !== undefined) {
        if (NOT_ALIAS.has(third.toLowerCase()) && !/^["`]/.test(third)) {
          // 別名ではない語（WHERE など）。そこから先は、この参照に含めない
          used = all!
            .slice(0, all!.length - third.length)
            .replace(/\s+as\s*$/i, "");
        } else ref.alias = third;
      }
      out.push(ref);
      rest = rest.slice(used.length);
      const comma = /^\s*,/.exec(rest);
      if (!comma) break;
      rest = rest.slice(comma[0].length);
    }
  }
  return out;
}

/** 引用符で囲まなくても、そのまま書ける名前か（PostgreSQL は小文字にされるので、大文字を含む名前は囲む）。予約語も囲む。 */
function bareName(name: string, mysql: boolean): boolean {
  const plain = mysql
    ? /^[\p{L}_$][\p{L}\p{N}_$]*$/u
    : /^[\p{Ll}_][\p{Ll}\p{N}_$]*$/u;
  return plain.test(name) && !RESERVED.has(name.toLowerCase());
}

/** 名前 name を、SQL に書ける形にする（要るときだけ引用符で囲む）。 */
export function quoteName(name: string, mysql: boolean): string {
  if (bareName(name, mysql)) return name;
  const q = mysql ? "`" : '"';
  return q + name.split(q).join(q + q) + q;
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
      r && {
        from: r.from,
        options: r.options.map((o) => `${o.label}:${o.kind}`),
      }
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
        at("select o.| from orders o join users u on u.id = o.user_id")!
          .options,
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
}
