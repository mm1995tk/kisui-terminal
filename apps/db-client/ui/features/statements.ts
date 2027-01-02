// SQL の入力欄の文を `;` で区切る（#375）。DOM にも Solid にも触らない純粋な関数。
// 文字列・引用符で囲んだ名前・コメント・PostgreSQL の `$$`（`$タグ$`）で囲んだ中の `;` は、区切りにしない。
// 選んだ部分に文が 2 つ以上あれば、文ごとに上から順に実行する（#380。statementsToRun）。
//
// DB の種類で読み方が違う（opts.mysql）。
// - PostgreSQL（既定）：`\` はふつうの字（`E'...'` の中だけ次の字を打ち消す）・`/* */` は入れ子になる・`$$` で囲める。
// - MySQL：`'...'` と `"..."` の中の `\` が次の字を打ち消す・`/* */` は入れ子にならない・
//   `#` と、後ろに空白が続く `--` が行末までのコメント・`$$` は囲みではない。

/** 区切った文 1 つ。from から to は、前後の空白を除いた文（`;` は含まない。文の前にあるコメントは含む）の字の位置（to は含まない）。 */
export type Statement = {
  from: number;
  to: number;
  /** 文の後の `;` の次の位置（`;` が無い最後の文は sql の長さ）。カーソルの位置から文を選ぶのに使う */
  end: number;
  text: string;
};

const isIdent = (c: string | undefined) =>
  c !== undefined && /[\p{L}\p{N}_$]/u.test(c);

/** i にある `$タグ$` の長さ（タグを開く `$` ではなければ 0）。`$1` のような引数や、`a$$` のような名前の途中は 0。 */
function dollarTagLength(sql: string, i: number): number {
  if (sql[i] !== "$" || isIdent(sql[i - 1])) return 0;
  const m = /^\$(?:[\p{L}_][\p{L}\p{N}_]*)?\$/u.exec(sql.slice(i, i + 200));
  return m ? m[0].length : 0;
}

/** 読み方を決める DB の種類の違い。 */
type SplitOptions = { mysql?: boolean };

/** sql の `;` で区切った文を、上から順に返す。空の文と、コメントと空白だけの文は含めない。 */
export function splitStatements(
  sql: string,
  opts: SplitOptions = {},
): Statement[] {
  const mysql = opts.mysql === true;
  const out: Statement[] = [];
  let start = 0;
  let code = false; // 今の文に、空白とコメント以外の字があるか

  const push = (semi: number, end: number) => {
    if (code) {
      const text = sql.slice(start, semi).trim();
      const from = start + sql.slice(start, semi).indexOf(text);
      out.push({ from, to: from + text.length, end, text });
    }
    start = end;
    code = false;
  };
  const mark = () => {
    code = true;
  };

  let i = 0;
  while (i < sql.length) {
    const c = sql[i]!;
    const next = sql[i + 1];
    if (
      (c === "-" &&
        next === "-" &&
        (!mysql || /^\s?$/.test(sql[i + 2] ?? ""))) ||
      (mysql && c === "#")
    ) {
      const nl = sql.indexOf("\n", i);
      i = nl < 0 ? sql.length : nl + 1;
    } else if (c === "/" && next === "*") {
      let depth = 1;
      i += 2;
      while (i < sql.length && depth > 0) {
        if (!mysql && sql[i] === "/" && sql[i + 1] === "*") (depth++, (i += 2));
        else if (sql[i] === "*" && sql[i + 1] === "/") (depth--, (i += 2));
        else i++;
      }
    } else if (c === "'" || c === '"' || c === "`") {
      mark();
      // バックスラッシュで次の字を打ち消すのは、MySQL の ' と "、PostgreSQL の E'...'
      const escapes = mysql
        ? c !== "`"
        : c === "'" && /[eE]/.test(sql[i - 1] ?? "") && !isIdent(sql[i - 2]);
      i++;
      while (i < sql.length) {
        if (escapes && sql[i] === "\\") i += 2;
        else if (sql[i] === c) {
          if (sql[i + 1] === c) i += 2; // '' は引用符 1 つの字
          else break;
        } else i++;
      }
      i++; // 閉じる引用符（閉じていなければ末尾）
    } else if (!mysql && c === "$" && dollarTagLength(sql, i) > 0) {
      mark();
      const tag = sql.slice(i, i + dollarTagLength(sql, i));
      const close = sql.indexOf(tag, i + tag.length);
      i = close < 0 ? sql.length : close + tag.length;
    } else if (c === ";") {
      push(i, i + 1);
      i++;
    } else {
      if (!/\s/.test(c)) mark();
      i++;
    }
  }
  push(sql.length, sql.length);
  return out;
}

/**
 * 入力欄の sql で、カーソルのある文を返す（無ければ null：文が 1 つも無い）。
 * カーソルが文と文の間（空行・`;` の後の空白）にあるときは、その上の文（無ければ下の文）。
 * 文の直後（`select 1;` の `;` の次）は、その文。
 */
export function statementAt(
  sql: string,
  cursor: number,
  opts: SplitOptions = {},
): Statement | null {
  const all = splitStatements(sql, opts);
  return (
    all.find((s) => s.from <= cursor && cursor <= s.end) ??
    [...all].reverse().find((s) => s.end < cursor) ??
    all[0] ??
    null
  );
}

/**
 * 実行する文（上から順。#380 で、上から 1 つずつ実行する）。入力欄の sql の、選んでいる範囲（selStart から selEnd）か、
 * 選んでいなければカーソル（selStart）のある文。選んだ部分は `;` で区切り、文ごとに 1 つ（`;` と前後の空白を除く。
 * 文の一部だけを選んだときは、選んだ字）。実行するものが無ければ（空白とコメントだけ）空。
 */
export function statementsToRun(
  sql: string,
  selStart: number,
  selEnd: number,
  opts: SplitOptions = {},
): string[] {
  if (selStart !== selEnd) {
    const sel = sql.slice(
      Math.min(selStart, selEnd),
      Math.max(selStart, selEnd),
    );
    return splitStatements(sel, opts).map((s) => s.text);
  }
  const s = statementAt(sql, selStart, opts);
  return s ? [s.text] : [];
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const texts = (sql: string, mysql = false) =>
    splitStatements(sql, { mysql }).map((s) => s.text);

  describe("splitStatements", () => {
    it.each<[string, string, string[]]>([
      [
        "; で区切り、前後の空白と空の文を除く",
        "select 1;\n\n select 2 ;;  select 3",
        ["select 1", "select 2", "select 3"],
      ],
      ["空白と ; だけなら空", "  \n ;;", []],
      [
        "文字列・引用符の名前の中の ; は区切りにしない（'' と \"\" は打ち消し）",
        `select 'a;b''c;d'; select "x;""y"; select \`p;q\``,
        [`select 'a;b''c;d'`, `select "x;""y"`, "select `p;q`"],
      ],
      [
        "コメントの中の ; は区切りにしない（入れ子も）",
        "select 1 -- a;b\n; select 2 /* c;d /* e;f */ g;h */",
        ["select 1 -- a;b", "select 2 /* c;d /* e;f */ g;h */"],
      ],
      [
        "コメントと空白だけの文は含めない",
        "select 1; -- 終わり\n/* x */",
        ["select 1"],
      ],
      [
        "$$ と $タグ$ で囲んだ中の ; は区切りにしない",
        "do $$ begin; end $$ language plpgsql; select $fn$a;$$b$fn$; select 3",
        [
          "do $$ begin; end $$ language plpgsql",
          "select $fn$a;$$b$fn$",
          "select 3",
        ],
      ],
      [
        "$1 のような引数と、名前の中の $ は $ で囲む印と見ない",
        "select $1; select a$b$c; select 3",
        ["select $1", "select a$b$c", "select 3"],
      ],
      [
        "閉じていない文字列は、最後まで 1 つの文",
        "select 'a; select 2",
        ["select 'a; select 2"],
      ],
      [
        "閉じていないコメントは、最後まで 1 つの文",
        "select 1 /* a; b",
        ["select 1 /* a; b"],
      ],
      [
        "閉じていない $$ は、最後まで 1 つの文",
        "select $$a; b",
        ["select $$a; b"],
      ],
    ])("%s", (_, sql, want) => {
      expect(texts(sql)).toStrictEqual(want);
    });

    it.each<[string, string, string[], string[]]>([
      [
        "E'…' の中では、どちらも \\ が次の字を打ち消す",
        `select E'a\\';b'; select 2`,
        [`select E'a\\';b'`, "select 2"],
        [`select E'a\\';b'`, "select 2"],
      ],
      [
        "ふつうの文字列の \\ は、MySQL だけ打ち消し",
        `select 'C:\\'; select 2`,
        [`select 'C:\\'`, "select 2"],
        [`select 'C:\\'; select 2`],
      ],
      [
        '引用符の名前の \\ は、MySQL の " だけ打ち消し',
        `select "a\\"; select \`b\\\`; select 3`,
        [`select "a\\"`, "select `b\\`", "select 3"],
        [`select "a\\"; select \`b\\\`; select 3`],
      ],
      [
        "MySQL の \\\\ は 1 字で、` の名前の中の \\ は字",
        "select 'a\\\\'; select `b\\`; select 3",
        ["select 'a\\\\'", "select `b\\`", "select 3"],
        ["select 'a\\\\'", "select `b\\`", "select 3"],
      ],
      [
        "MySQL の /* */ は入れ子にならない",
        "/* a /* b */ select 1; select 2",
        [], // PostgreSQL では、全部がコメントの中
        ["/* a /* b */ select 1", "select 2"],
      ],
      [
        "# は、MySQL だけコメント",
        "select 1 # a;b\n; select 3",
        ["select 1 # a", "b", "select 3"],
        ["select 1 # a;b", "select 3"],
      ],
      [
        "MySQL の -- は、後ろに空白が続くときだけコメント",
        "select 1--1; select 2 -- c;d\n; select 3",
        ["select 1--1; select 2 -- c;d", "select 3"],
        ["select 1--1", "select 2 -- c;d", "select 3"],
      ],
      [
        "$$ は、MySQL では囲みではない",
        "select $$; select 2; select $$",
        ["select $$; select 2; select $$"],
        ["select $$", "select 2", "select $$"],
      ],
    ])("%s", (_, sql, postgres, mysql) => {
      expect(texts(sql)).toStrictEqual(postgres);
      expect(texts(sql, true)).toStrictEqual(mysql);
    });

    it("from と to は、入力欄の字の位置", () => {
      const sql = "  select 1 ;\n select 2";
      for (const s of splitStatements(sql))
        expect(sql.slice(s.from, s.to)).toBe(s.text);
    });
  });

  describe("statementAt（カーソルのある文）", () => {
    it.each([
      ["文の中", "sel|ect 1;\nselect 2", "select 1"],
      ["文字列の ; の後ろ", "select 'a;|b'; select 2", "select 'a;b'"],
      ["文の直後（; の次）は、その文", "select 1;|\nselect 2", "select 1"],
      ["次の行の頭は、次の文", "select 1;\n|select 2", "select 2"],
      ["文の間の空行は、上の文", "select 1;\n|\nselect 2", "select 1"],
      ["先頭より前は、最初の文", "|\n\nselect 1", "select 1"],
      ["最後", "select 1;\n-- c\nselect 2|", "-- c\nselect 2"],
      ["文が無い", " | ", undefined],
      ["コメントだけ", "--| x", undefined],
    ])("%s", (_, text, want) => {
      const sql = text.replace("|", "");
      expect(statementAt(sql, text.indexOf("|"))?.text).toBe(want);
    });
  });

  describe("statementsToRun（実行する文）", () => {
    const sql = "select 1;\nselect 2;\nselect 3";

    it.each<[string, string, [number, number], string[]]>([
      ["選んでいなければ、カーソルのある文", sql, [12, 12], ["select 2"]],
      [
        "選んでいれば、選んだ部分（; と空白を除く）",
        sql,
        [10, 20],
        ["select 2"],
      ],
      ["選んだ向きは関係ない", sql, [20, 10], ["select 2"]],
      ["文の一部だけでも、選んだ字", sql, [7, 8], ["1"]],
      [
        "2 つ以上あれば、文ごとに上から順に",
        sql,
        [0, 19],
        ["select 1", "select 2"],
      ],
      ["選んだ部分が空白だけなら空", "select 1;   \n", [9, 12], []],
      ["選んだ部分がコメントだけなら空", "-- x\n", [0, 5], []],
      ["文が無ければ空", "  ", [1, 1], []],
    ])("%s", (_, text, [from, to], want) => {
      expect(statementsToRun(text, from, to)).toStrictEqual(want);
    });

    it("MySQL の読み方（opts.mysql）で分ける", () => {
      const my = "select 'it\\'s';\nselect 2";
      expect(
        statementsToRun(my, my.length, my.length, { mysql: true }),
      ).toStrictEqual(["select 2"]);
      expect(statementsToRun(my, 0, my.length, { mysql: true })).toStrictEqual([
        "select 'it\\'s'",
        "select 2",
      ]);
    });
  });
}
