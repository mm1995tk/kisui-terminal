import { describe, expect, it } from "vitest";

import { splitStatements, statementAt, statementsToRun } from "./statements.ts";

const texts = (sql: string) => splitStatements(sql).map((s) => s.text);

describe("splitStatements", () => {
  it("; で区切り、前後の空白と空の文を除く", () => {
    expect(texts("select 1;\n\n select 2 ;;  select 3")).toStrictEqual([
      "select 1",
      "select 2",
      "select 3",
    ]);
    expect(texts("  \n ")).toStrictEqual([]);
    expect(texts(";;")).toStrictEqual([]);
  });

  it("文字列・引用符の名前の中の ; は区切りにしない（'' と \"\" は打ち消し）", () => {
    expect(
      texts(`select 'a;b''c;d'; select "x;""y"; select \`p;q\``),
    ).toStrictEqual([`select 'a;b''c;d'`, `select "x;""y"`, "select `p;q`"]);
  });

  it("E'...' の中では \\ が次の字を打ち消す。ふつうの文字列では字", () => {
    expect(texts(`select E'a\\';b'; select 2`)).toStrictEqual([
      `select E'a\\';b'`,
      "select 2",
    ]);
    expect(texts(`select 'C:\\'; select 2`)).toStrictEqual([
      `select 'C:\\'`,
      "select 2",
    ]);
  });

  it("コメントの中の ; は区切りにしない（-- と /* */、入れ子も）", () => {
    expect(
      texts("select 1 -- a;b\n; select 2 /* c;d /* e;f */ g;h */"),
    ).toStrictEqual(["select 1 -- a;b", "select 2 /* c;d /* e;f */ g;h */"]);
  });

  it("コメントと空白だけの文は含めない", () => {
    expect(texts("select 1; -- 終わり\n/* x */")).toStrictEqual(["select 1"]);
  });

  it("$$ と $タグ$ で囲んだ中の ; は区切りにしない", () => {
    expect(
      texts(
        "create function f() returns int as $$ begin select 1; return 1; end $$ language plpgsql; select $fn$a;$$b$fn$; select 3",
      ),
    ).toStrictEqual([
      "create function f() returns int as $$ begin select 1; return 1; end $$ language plpgsql",
      "select $fn$a;$$b$fn$",
      "select 3",
    ]);
  });

  it("$1 のような引数と、名前の中の $ は $ で囲む印と見ない", () => {
    expect(texts("select $1; select a$b$c; select 3")).toStrictEqual([
      "select $1",
      "select a$b$c",
      "select 3",
    ]);
  });

  it("閉じていない文字列・コメント・$$ は、最後まで 1 つの文", () => {
    expect(texts("select 'a; select 2")).toStrictEqual(["select 'a; select 2"]);
    expect(texts("select 1 /* a; b")).toStrictEqual(["select 1 /* a; b"]);
    expect(texts("select $$a; b")).toStrictEqual(["select $$a; b"]);
  });

  it("from と to は、入力欄の字の位置", () => {
    const sql = "  select 1 ;\n select 2";
    for (const s of splitStatements(sql))
      expect(sql.slice(s.from, s.to)).toBe(s.text);
  });
});

describe("statementAt", () => {
  const sql = "select 1;\n\nselect 'a;b';\n-- c\nselect 3";
  const at = (n: number) => statementAt(sql, n)?.text;

  it("カーソルのある文", () => {
    expect(at(3)).toBe("select 1");
    expect(at(sql.indexOf("a;b") + 2)).toBe("select 'a;b'");
    expect(at(sql.length)).toBe("-- c\nselect 3".trim());
  });

  it("文の直後（; の次）は、その文。次の行の頭は、次の文", () => {
    expect(at(9)).toBe("select 1");
    expect(at(sql.indexOf("select 'a"))).toBe("select 'a;b'");
  });

  it("文と文の間（空行）は、上の文。先頭より前は、最初の文", () => {
    expect(at(10)).toBe("select 1");
    expect(statementAt("\n\nselect 1", 0)?.text).toBe("select 1");
  });

  it("文が無ければ null", () => {
    expect(statementAt("  ", 1)).toBeNull();
    expect(statementAt("-- x", 2)).toBeNull();
  });
});

describe("statementsToRun", () => {
  const sql = "select 1;\nselect 2;\nselect 3";

  it("選んでいなければ、カーソルのある文", () => {
    expect(statementsToRun(sql, 12, 12)).toStrictEqual(["select 2"]);
  });

  it("選んでいれば、選んだ部分（1 つの文なら ; と空白を除く）", () => {
    expect(statementsToRun(sql, 10, 20)).toStrictEqual(["select 2"]);
    expect(statementsToRun(sql, 7, 8)).toStrictEqual(["1"]); // 文の一部だけでも、選んだ字
    expect(statementsToRun(sql, 20, 10)).toStrictEqual(["select 2"]); // 向きは関係ない
  });

  it("選んだ部分に文が 2 つ以上あれば、文ごとに上から順に", () => {
    expect(statementsToRun(sql, 0, 19)).toStrictEqual(["select 1", "select 2"]);
    expect(statementsToRun(sql, 0, sql.length)).toStrictEqual([
      "select 1",
      "select 2",
      "select 3",
    ]);
  });

  it("選んだ部分の文字列・コメント・$$ の中の ; では分けない", () => {
    const s = "select ';';\n-- a; b\nselect 2;\ndo $$ begin; end $$";
    expect(statementsToRun(s, 0, s.length)).toStrictEqual([
      "select ';'",
      "-- a; b\nselect 2",
      "do $$ begin; end $$",
    ]);
  });

  it("選んだ部分が空白・コメントだけなら空", () => {
    expect(statementsToRun("select 1;   \n", 9, 12)).toStrictEqual([]);
    expect(statementsToRun("-- x\n", 0, 5)).toStrictEqual([]);
    expect(statementsToRun("  ", 1, 1)).toStrictEqual([]);
  });
});

describe("MySQL の読み方（opts.mysql）", () => {
  const my = { mysql: true };
  const mtexts = (sql: string) => splitStatements(sql, my).map((s) => s.text);

  it("文字列の中の \\' は打ち消し（後ろの文を巻き込まない）", () => {
    const sql = "select 'it\\'s';\nselect 2;\nselect 3";
    expect(mtexts(sql)).toStrictEqual([
      "select 'it\\'s'",
      "select 2",
      "select 3",
    ]);
    expect(statementsToRun(sql, sql.length, sql.length, my)).toStrictEqual([
      "select 3",
    ]);
    expect(mtexts(`select "a\\"b;c"; select 2`)).toStrictEqual([
      `select "a\\"b;c"`,
      "select 2",
    ]);
    expect(mtexts("select 'a\\\\'; select 2")).toStrictEqual([
      "select 'a\\\\'",
      "select 2",
    ]);
  });

  it("バッククォートの名前の中の \\ は字", () => {
    expect(mtexts("select `a\\`; select 2")).toStrictEqual([
      "select `a\\`",
      "select 2",
    ]);
  });

  it("/* */ は入れ子にならない", () => {
    expect(mtexts("/* a /* b */ select 1;\nselect 2")).toStrictEqual([
      "/* a /* b */ select 1",
      "select 2",
    ]);
  });

  it("# と、後ろに空白が続く -- はコメント。-- の直後に字が続くのは違う", () => {
    expect(
      mtexts("select 1 # a;b\n; select 2 -- c;d\n; select 3"),
    ).toStrictEqual(["select 1 # a;b", "select 2 -- c;d", "select 3"]);
    expect(mtexts("select 1--1; select 2")).toStrictEqual([
      "select 1--1",
      "select 2",
    ]);
  });

  it("$$ は囲みではない", () => {
    expect(mtexts("select '$$'; select $$; select 3")).toStrictEqual([
      "select '$$'",
      "select $$",
      "select 3",
    ]);
  });

  it("PostgreSQL では、同じ字が別の意味になる", () => {
    expect(texts("select 'a\\'; select 2")).toStrictEqual([
      "select 'a\\'",
      "select 2",
    ]);
    expect(texts("select 1 # 2; select 3")).toStrictEqual([
      "select 1 # 2",
      "select 3",
    ]);
  });
});
