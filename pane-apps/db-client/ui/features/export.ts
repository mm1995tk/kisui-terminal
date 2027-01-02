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
function uniqueKeys(columns: readonly DbColumn[]): string[] {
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

/** 保存のダイアログを出して、選んだ場所に文字を書く（本物は pane-apps/db-client/ui/infrastructure/export.ts）。やめたら null、書けたらそのパス。 */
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
    rows: (string | null)[][] = [],
  ): DbQueryResult => ({
    columns,
    rows,
    rowCount: rows.length,
    truncated: false,
    elapsedMs: 1,
  });

  describe("CSV・TSV", () => {
    it.each([
      [
        "見出しの行と値の行を、CSV は CRLF、TSV は LF で終える",
        result([col("id"), col("名前")], [["1", "日本語"]]),
        "id,名前\r\n1,日本語\r\n",
        "id\t名前\n1\t日本語\n",
      ],
      [
        "行が 0 でも見出しは出す。見出しの名前にも、値と同じ囲みを使う",
        result([col("a,b"), col('c"d')]),
        '"a,b","c""d"\r\n',
        'a,b\t"c""d"\n',
      ],
      [
        'NULL は空のセル、空の文字列は ""（見分けられる）',
        result([col("a"), col("b"), col("c")], [[null, "", "x"]]),
        'a,b,c\r\n,"",x\r\n',
        'a\tb\tc\n\t""\tx\n',
      ],
    ])("%s", (_, r, csv, tsv) => {
      expect(exportText(r, "csv")).toBe(csv);
      expect(exportText(r, "tsv")).toBe(tsv);
    });

    it.each([
      // [値, CSV のセル, TSV のセル]
      ["a,b", '"a,b"', "a,b"],
      ["a\tb", "a\tb", '"a\tb"'],
      ['say "hi"', '"say ""hi"""', '"say ""hi"""'],
      ["a\nb", '"a\nb"', '"a\nb"'],
      ["a\rb", '"a\rb"', '"a\rb"'],
      ["a\r\nb", '"a\r\nb"', '"a\r\nb"'],
    ])(
      '区切りの字・`"`・改行を含む値は囲み、中の `"` は 2 つにする：%j',
      (value, csv, tsv) => {
        expect(field(value, ",")).toBe(csv);
        expect(field(value, "\t")).toBe(tsv);
      },
    );
  });

  describe("JSON", () => {
    const json = (columns: DbColumn[], rows: (string | null)[][]) =>
      exportText(result(columns, rows), "json");

    it("列の名前をキーにしたオブジェクトの配列。数・真偽・NULL は型を付ける", () => {
      const text = json(
        [col("id", "number"), col("ok", "boolean"), col("name"), col("note")],
        [
          ["1", "true", "a", null],
          ["2.50", "false", 'q"\n\u0001', ""],
        ],
      );
      expect(JSON.parse(text)).toStrictEqual([
        { id: 1, ok: true, name: "a", note: null },
        { id: 2.5, ok: false, name: 'q"\n\u0001', note: "" },
      ]);
      expect(text.endsWith("]\n")).toBe(true);
    });

    it("行が 0 なら空の配列", () => {
      expect(json([col("a")], [])).toBe("[]\n");
    });

    it.each([
      // 桁の多い数は、桁を落とさず数のまま
      ["number", "12345678901234567890", "12345678901234567890"],
      ["number", "-0.000001", "-0.000001"],
      ["number", "1e+30", "1e+30"],
      // JSON の数の書き方に合わない値は、文字のまま
      ["number", "NaN", '"NaN"'],
      ["number", "Infinity", '"Infinity"'],
      ["number", "007", '"007"'],
      ["number", "+1", '"+1"'],
      ["number", ".5", '".5"'],
      // 真偽の列でも、true・false 以外は文字のまま
      ["boolean", "t", '"t"'],
      ["binary", "0x00ff", '"0x00ff"'],
    ] as const)("%s の %s は %s と書く", (kind, value, want) => {
      expect(json([col("v", kind)], [[value]])).toMatch(`"v": ${want}\n`);
    });

    it("列の名前が重なったら、後の列に番号を付けて値が消えないようにする", () => {
      const columns = [col("a"), col("a"), col("a_2")];
      expect(JSON.parse(json(columns, [["1", "2", "x"]]))).toStrictEqual([
        { a: "1", a_2: "2", a_2_2: "x" },
      ]);
    });

    it("`__proto__` という名前も壊さない", () => {
      const [row] = JSON.parse(json([col("__proto__")], [["x"]]));
      expect(Object.entries(row)).toStrictEqual([["__proto__", "x"]]);
    });
  });

  it("形ごとに、クリップボードとファイルの 2 つを選べる（6 通り）", () => {
    expect(EXPORT_CHOICES.map((c) => `${c.format}:${c.target}`)).toStrictEqual([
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
  });

  it("列が無い結果（UPDATE など）と結果が無いときは書き出せない。行が 0 でも列があれば書き出せる", () => {
    expect(isExportable(undefined)).toBe(false);
    expect(isExportable(result([]))).toBe(false);
    expect(isExportable(result([col("a")]))).toBe(true);
  });

  it("切れている結果なら、切れているものごとに知らせを出す", () => {
    const keys = (truncated: boolean, truncatedCells: boolean) =>
      exportNoteKeys({ truncated, truncatedCells });
    expect(keys(false, false)).toStrictEqual([]);
    expect(keys(false, true)).toStrictEqual(["db.export.truncatedCells"]);
    expect(keys(true, true)).toStrictEqual([
      "db.export.truncated",
      "db.export.truncatedCells",
    ]);
  });
}
