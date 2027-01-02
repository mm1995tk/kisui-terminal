// DB のタブの結果の表の書き出し（#349）：CSV・TSV・JSON の文字を作る。画面にも Tauri にも触らない。
//
// 値の書き方（Issue で「作業役が決めてよい」とされた細部）：
// - 値は DB が書く文字のまま（数も文字。db.query の結果がそうなので、桁を落とさない）。日時も DB の書き方のまま。
// - NULL は、CSV・TSV では空のセル、JSON では null。空の文字列は、CSV・TSV では `""`（NULL と見分けるため。
//   PostgreSQL の COPY の CSV と同じ）、JSON では ""。
// - CSV：区切りは `,`、行の終わりは CRLF（RFC 4180）。`,` `"` 改行を含む値は `"` で囲み、中の `"` は 2 つにする。
// - TSV：区切りは tab、行の終わりは LF。tab・`"`・改行を含む値は、CSV と同じく `"` で囲む（表計算の貼り付けが読める形）。
// - JSON：列の名前をキーにしたオブジェクトの配列（字下げ 2 つ）。数の列は、JSON の数の書き方に合う値だけ数にし
//   （文字のまま書くので、桁を落とさない）、合わないもの（NaN・Infinity）は文字のまま。真偽の列は true・false。
//   列の名前が重なったら、後の列に `_2` `_3` … を付ける（キーが重なって値が消えないように）。
// - 実行した文の結果が上限で切れていても（truncated）、rows にある分だけを書く。
// - 先頭に BOM は付けない（Excel が UTF-8 の CSV を文字化けして開く場合は、表計算の取り込みで UTF-8 を選ぶ）。

import type {
  DbColumn,
  DbQueryResult,
} from "#desktop/infrastructure/rpc/protocol.ts";

/** 書き出しの形。 */
export type ExportFormat = "csv" | "tsv" | "json";

/** 書き出し先。clipboard：OS のクリップボード、file：保存のダイアログで選んだファイル。 */
export type ExportTarget = "clipboard" | "file";

/** 書き出しで選ぶもの 1 つ（形と書き出し先）。 */
export interface ExportChoice {
  format: ExportFormat;
  target: ExportTarget;
}

/** 書き出しの Dialog に並べる選び方（形の順に、クリップボード・ファイル）。 */
export const EXPORT_CHOICES: readonly ExportChoice[] = (
  ["csv", "tsv", "json"] as const
).flatMap((format) =>
  (["clipboard", "file"] as const).map((target) => ({ format, target })),
);

/** ファイルの拡張子（ドットなし）。 */
export function exportExtension(format: ExportFormat): string {
  return format;
}

/** 保存のダイアログの既定のファイル名：`接続の名前-年月日-時分秒.拡張子`（時刻はこの端末のもの）。環境の変種のある接続は、connection に `接続-変種` を渡す。 */
export function exportFileName(
  connection: string,
  format: ExportFormat,
  now: Date = new Date(),
): string {
  const p = (n: number, w = 2) => String(n).padStart(w, "0");
  const stamp =
    `${now.getFullYear()}${p(now.getMonth() + 1)}${p(now.getDate())}` +
    `-${p(now.getHours())}${p(now.getMinutes())}${p(now.getSeconds())}`;
  return `${connection}-${stamp}.${exportExtension(format)}`;
}

/** 書き出せる結果か（行を返す文の結果で、列がある）。行が 0 でも、列の見出しだけは書き出せる。 */
export function isExportable(r: DbQueryResult | undefined): r is DbQueryResult {
  return r !== undefined && r.columns.length > 0;
}

/** 結果 r を、形 format の文字にする。 */
export function exportText(r: DbQueryResult, format: ExportFormat): string {
  switch (format) {
    case "csv":
      return delimited(r, ",", "\r\n");
    case "tsv":
      return delimited(r, "\t", "\n");
    case "json":
      return toJson(r);
  }
}

/** 区切り文字の形（CSV・TSV）。見出しの行のあとに値の行。最後の行にも行の終わりを付ける。 */
function delimited(r: DbQueryResult, sep: string, eol: string): string {
  const line = (cells: readonly (string | null)[]) =>
    cells.map((c) => field(c, sep)).join(sep) + eol;
  return (
    line(r.columns.map((c) => c.name)) + r.rows.map((row) => line(row)).join("")
  );
}

/** 1 つのセル。NULL は空、空の文字列は `""`、区切り・`"`・改行を含むものは `"` で囲む。 */
export function field(v: string | null, sep: string): string {
  if (v === null) return "";
  if (v === "") return '""';
  return v.includes(sep) || /["\r\n]/.test(v)
    ? `"${v.replace(/"/g, '""')}"`
    : v;
}

/** JSON の数の書き方に合う文字（先頭の 0 の並び・`+`・`.5`・`NaN` は合わない）。 */
const JSON_NUMBER = /^-?(?:0|[1-9]\d*)(?:\.\d+)?(?:[eE][+-]?\d+)?$/;

/** 列の名前を、重ならないキーにする（重なったら後の列に `_2` `_3` … を付ける）。 */
export function uniqueKeys(columns: readonly DbColumn[]): string[] {
  const used = new Set<string>();
  return columns.map((c) => {
    let key = c.name;
    for (let n = 2; used.has(key); n++) key = `${c.name}_${n}`;
    used.add(key);
    return key;
  });
}

function jsonValue(v: string | null, kind: DbColumn["kind"]): string {
  if (v === null) return "null";
  if (kind === "number" && JSON_NUMBER.test(v)) return v;
  if (kind === "boolean" && (v === "true" || v === "false")) return v;
  return JSON.stringify(v);
}

function toJson(r: DbQueryResult): string {
  if (r.rows.length === 0) return "[]\n";
  const keys = uniqueKeys(r.columns).map((k) => JSON.stringify(k));
  const rows = r.rows.map((row) => {
    const members = keys.map(
      (k, i) => `    ${k}: ${jsonValue(row[i] ?? null, r.columns[i]!.kind)}`,
    );
    return `  {\n${members.join(",\n")}\n  }`;
  });
  return `[\n${rows.join(",\n")}\n]\n`;
}

/** 保存のダイアログを出して、選んだ場所に文字を書く（本物は apps/db-client/ui/infrastructure/export.ts）。やめたら null、書けたらそのパス。 */
export type SaveTextFile = (o: {
  defaultName: string;
  extension: string;
  text: string;
}) => Promise<string | null>;

/** 書き出すものが欠けているときの知らせの文のキー（行が上限で切れている・長い値が切られている）。欠けていなければ空。 */
export function exportNoteKeys(o: {
  truncated: boolean;
  truncatedCells: boolean;
}): ("db.export.truncated" | "db.export.truncatedCells")[] {
  return [
    ...(o.truncated ? (["db.export.truncated"] as const) : []),
    ...(o.truncatedCells ? (["db.export.truncatedCells"] as const) : []),
  ];
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const col = (name: string, kind: DbColumn["kind"] = "text"): DbColumn => ({
    name,
    type: "x",
    kind,
  });

  const result = (
    columns: DbColumn[],
    rows: (string | null)[][],
  ): DbQueryResult => ({
    columns,
    rows,
    rowCount: rows.length,
    truncated: false,
    elapsedMs: 1,
  });

  describe("CSV", () => {
    it("見出しの行と値の行を、CRLF で終える", () => {
      const r = result(
        [col("id", "number"), col("name")],
        [
          ["1", "a"],
          ["2", "b"],
        ],
      );
      expect(exportText(r, "csv")).toBe("id,name\r\n1,a\r\n2,b\r\n");
    });

    it('`,` `"` 改行を含む値は囲み、中の `"` は 2 つにする', () => {
      const r = result(
        [col("v")],
        [["a,b"], ['say "hi"'], ["line1\nline2"], ["cr\rx"], ["crlf\r\nx"]],
      );
      expect(exportText(r, "csv")).toBe(
        'v\r\n"a,b"\r\n"say ""hi"""\r\n"line1\nline2"\r\n"cr\rx"\r\n"crlf\r\nx"\r\n',
      );
    });

    it("見出しの名前にも同じ囲みを使う", () => {
      expect(exportText(result([col("a,b"), col('c"d')], []), "csv")).toBe(
        '"a,b","c""d"\r\n',
      );
    });

    it('NULL は空のセル、空の文字列は ""（見分けられる）', () => {
      const r = result([col("a"), col("b"), col("c")], [[null, "", "x"]]);
      expect(exportText(r, "csv")).toBe('a,b,c\r\n,"",x\r\n');
    });

    it("tab や日本語はそのまま、行が 0 でも見出しは出す", () => {
      expect(
        exportText(result([col("名前")], [["a\tb"], ["日本語"]]), "csv"),
      ).toBe("名前\r\na\tb\r\n日本語\r\n");
      expect(exportText(result([col("a")], []), "csv")).toBe("a\r\n");
    });
  });

  describe("TSV", () => {
    it("tab 区切り・LF で終える", () => {
      const r = result(
        [col("id"), col("name")],
        [
          ["1", "a b"],
          ["2", "c,d"],
        ],
      );
      expect(exportText(r, "tsv")).toBe("id\tname\n1\ta b\n2\tc,d\n");
    });

    it('tab・`"`・改行を含む値は囲む。`,` は囲まない', () => {
      const r = result(
        [col("v")],
        [["a\tb"], ['q"q'], ["x\ny"], ["p,q"], [null], [""]],
      );
      expect(exportText(r, "tsv")).toBe(
        'v\n"a\tb"\n"q""q"\n"x\ny"\np,q\n\n""\n',
      );
    });
  });

  describe("field", () => {
    it("区切りによって、囲むかどうかが変わる", () => {
      expect(field("a,b", ",")).toBe('"a,b"');
      expect(field("a,b", "\t")).toBe("a,b");
      expect(field("a\tb", "\t")).toBe('"a\tb"');
      expect(field("a\tb", ",")).toBe("a\tb");
    });
  });

  describe("JSON", () => {
    it("列の名前をキーにしたオブジェクトの配列。数・真偽・NULL は型を付ける", () => {
      const r = result(
        [col("id", "number"), col("ok", "boolean"), col("name"), col("note")],
        [
          ["1", "true", "a", null],
          ["2.50", "false", 'q"\n', ""],
        ],
      );
      const text = exportText(r, "json");
      expect(JSON.parse(text)).toStrictEqual([
        { id: 1, ok: true, name: "a", note: null },
        { id: 2.5, ok: false, name: 'q"\n', note: "" },
      ]);
      expect(text.endsWith("]\n")).toBeTruthy();
    });

    it("桁の多い数は、桁を落とさず数のまま書く", () => {
      const r = result(
        [col("id", "number")],
        [["12345678901234567890"], ["-0.000001"], ["1e+30"]],
      );
      const text = exportText(r, "json");
      expect(text).toMatch(/"id": 12345678901234567890\n/);
      expect(text).toMatch(/"id": -0\.000001\n/);
      expect(text).toMatch(/"id": 1e\+30\n/);
    });

    it("JSON の数の書き方に合わない値は、文字のまま", () => {
      const r = result(
        [col("n", "number")],
        [["NaN"], ["Infinity"], ["007"], ["+1"], [".5"]],
      );
      expect(
        JSON.parse(exportText(r, "json")).map((o: { n: unknown }) => o.n),
      ).toStrictEqual(["NaN", "Infinity", "007", "+1", ".5"]);
    });

    it("真偽の列でも、true・false 以外は文字のまま。binary は文字", () => {
      const r = result(
        [col("b", "boolean"), col("x", "binary")],
        [["t", "0x00ff"]],
      );
      expect(JSON.parse(exportText(r, "json"))).toStrictEqual([
        { b: "t", x: "0x00ff" },
      ]);
    });

    it("行が 0 なら空の配列", () => {
      expect(exportText(result([col("a")], []), "json")).toBe("[]\n");
    });

    it("列の名前が重なったら、後の列に番号を付けて値が消えないようにする", () => {
      const r = result(
        [col("a", "number"), col("a", "number"), col("a_2")],
        [["1", "2", "x"]],
      );
      expect(uniqueKeys(r.columns)).toStrictEqual(["a", "a_2", "a_2_2"]);
      expect(JSON.parse(exportText(r, "json"))).toStrictEqual([
        { a: 1, a_2: 2, a_2_2: "x" },
      ]);
    });

    it("制御文字・日本語・`__proto__` という名前も壊さない", () => {
      const r = result([col("__proto__"), col("名前")], [["\u0001", "日本語"]]);
      const parsed = JSON.parse(exportText(r, "json"));
      expect(Object.keys(parsed[0])).toStrictEqual(["__proto__", "名前"]);
      expect(parsed[0]["名前"]).toBe("日本語");
    });
  });

  describe("書き出しの選び方・ファイル名・書き出せる結果", () => {
    it("形ごとに、クリップボードとファイルの 2 つ（6 通り）", () => {
      expect(
        EXPORT_CHOICES.map((c) => `${c.format}:${c.target}`),
      ).toStrictEqual([
        "csv:clipboard",
        "csv:file",
        "tsv:clipboard",
        "tsv:file",
        "json:clipboard",
        "json:file",
      ]);
    });

    it("ファイル名は、接続の名前・この端末の日時・拡張子", () => {
      expect(exportFileName("shop", "csv", new Date(2026, 0, 2, 3, 4, 5))).toBe(
        "shop-20260102-030405.csv",
      );
      expect(
        exportFileName("shop", "json", new Date(2026, 10, 12, 13, 14, 15)),
      ).toBe("shop-20261112-131415.json");
    });

    it("列が無い結果（UPDATE など）と結果が無いときは書き出せない。行が 0 でも列があれば書き出せる", () => {
      expect(isExportable(undefined)).toBe(false);
      expect(isExportable(result([], []))).toBe(false);
      expect(isExportable(result([col("a")], []))).toBe(true);
    });
  });

  describe("exportNoteKeys", () => {
    it("切れていなければ空、切れていればその知らせ", () => {
      expect(
        exportNoteKeys({ truncated: false, truncatedCells: false }),
      ).toStrictEqual([]);
      expect(
        exportNoteKeys({ truncated: true, truncatedCells: true }),
      ).toStrictEqual(["db.export.truncated", "db.export.truncatedCells"]);
      expect(
        exportNoteKeys({ truncated: false, truncatedCells: true }),
      ).toStrictEqual(["db.export.truncatedCells"]);
    });
  });
}
