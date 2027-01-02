// 書きかけの SQL を読む（補完の候補を決める材料。sql_completion.ts）：予約語・文字列やコメントの中か・名前の引用符・文が参照しているテーブル。
// DOM にもエディタの部品にも触らない純粋な関数。

/** SQL の方言。接続の種類（DbConnection の kind）と同じ名前。 */
export type SqlDialectKind = "postgres" | "mysql";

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

/** 列・テーブルの名前に使うと引用符で囲む語（予約語。関数の名前は除く）。 */
const RESERVED = new Set(
  COMMON_KEYWORDS.filter(
    (k) => !["COUNT", "SUM", "AVG", "MIN", "MAX", "COALESCE"].includes(k),
  ).map((k) => k.toLowerCase()),
);

/** 別名の後ろに来ても別名ではない語（FROM t WHERE … の WHERE を、t の別名と取らないため）。 */
const NOT_ALIAS = new Set(
  [
    ...COMMON_KEYWORDS,
    ...DIALECT_KEYWORDS.postgres,
    ...DIALECT_KEYWORDS.mysql,
    "NATURAL",
    "STRAIGHT_JOIN",
  ].map((k) => k.toLowerCase()),
);

export const IDENT_START = /[\p{L}_]/u;
export const IDENT_PART = /[\p{L}\p{N}_$]/u;

/**
 * sql の pos が、文字列・引用符で囲んだ名前・コメントの中か。先頭から pos まで読む。
 * mysql では `#` も行末までのコメントで、`\` が文字列の中の次の字を打ち消す。
 */
export function insideLiteral(
  sql: string,
  pos: number,
  mysql: boolean,
): boolean {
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
export function byName<T extends { name: string }>(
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
export function sameWritten(a: string, b: string): boolean {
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

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  describe("insideLiteral（文字列・引用符で囲んだ名前・コメントの中か）", () => {
    it.each([
      // [`|` の位置で見る SQL, PostgreSQL で, MySQL で]
      ["select 'a|", true, true],
      ["select 'a''|", true, true],
      ["select 'a' |", false, false],
      ['select "a|', true, true],
      ["select 1 -- a|", true, true],
      ["select 'a' -- x\n|", false, false],
      ["/* a|", true, true],
      ["/* a */ |", false, false],
      // PostgreSQL の $$ … $$ と $タグ$ … $タグ$。MySQL では囲みではない
      ["select $$some text |", true, false],
      ["select $fn$ x |", true, false],
      ["select $$a$$, |", false, false],
      // \ が次の字を打ち消すのは、PostgreSQL では E'…' の中だけ
      ["select E'it\\'s |", true, true],
      ["select 'it\\' |", false, true],
      ["select 1 # a|", false, true],
    ])("%j：PostgreSQL は %s、MySQL は %s", (text, postgres, mysql) => {
      const pos = text.indexOf("|");
      const sql = text.replace("|", "");
      expect(insideLiteral(sql, pos, false)).toBe(postgres);
      expect(insideLiteral(sql, pos, true)).toBe(mysql);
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

  describe("quoteName（要るときだけ引用符で囲む）", () => {
    it.each([
      ["orders", "orders", "orders"],
      ["UserAccounts", '"UserAccounts"', "UserAccounts"], // PostgreSQL は小文字にする
      ["order", '"order"', "`order`"],
      ["a b", '"a b"', "`a b`"],
    ])("%s：PostgreSQL は %s、MySQL は %s", (name, postgres, mysql) => {
      expect(quoteName(name, false)).toBe(postgres);
      expect(quoteName(name, true)).toBe(mysql);
    });
  });
}
