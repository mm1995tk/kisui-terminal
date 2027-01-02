// DB のタブ（#347）のスキーマの木（#348。サイドバーに出す。#374）の、画面にも Solid にも依存しない部分。
// - 一覧（db.schema の答え）を、開いている枝だけの「見える行」に並べる（テーブル名で絞り込める。列は木に出さない。列は Structure で見る）。
//   スキーマを 1 つに絞れば（#398。絞る先は schemaPrefs.ts の onlySchema が決める）、そのスキーマのテーブルだけを並べ、
//   絞り込み中は、ほかのスキーマの合うテーブルも後ろに並べる
// - 木の中のキー（上下で動く・開け閉め・選ぶ・既定のスキーマを選ぶ一覧を開く）の動き
// - テーブルを選んだときに実行する SQL

import type {
  DbCatalog,
  DbConnection,
} from "#desktop/infrastructure/rpc/protocol.ts";

// ---- 見える行 ----

/** 木の 1 行。schema：スキーマ、table・view：テーブルとビュー。 */
export interface TreeRow {
  /** 行の名前（開けているかを覚えるのと、動いた先を指すのに使う）。スキーマ・テーブルの名前に使えない字（\u0001）でつなぐ */
  id: string;
  kind: "schema" | "table" | "view";
  depth: number;
  label: string;
  /** 枝を開け閉めできる（スキーマだけ） */
  expandable: boolean;
  expanded: boolean;
  /** 1 つ上の行（スキーマと、スキーマを 1 つに絞ったときのテーブルは無い） */
  parent?: string;
  schema: string;
  /** テーブル・ビューの行の、テーブルの名前 */
  table?: string;
  /** スキーマを 1 つに絞った木で、絞り込みに合った、ほかのスキーマのテーブル（label は「スキーマ.テーブル」） */
  other?: true;
}

const SEP = "\u0001";
/** スキーマの行の id（TreeRow.id）。 */
export const schemaId = (schema: string) => schema;
/** テーブル・ビューの行の id（TreeRow.id）。 */
export const tableId = (schema: string, table: string) =>
  `${schema}${SEP}${table}`;

/**
 * 一覧から、開いている枝（expanded の id）の下だけを、上から順に並べる。
 * filter（テーブル名で絞る字。空白だけなら絞らない）があれば、名前にそれを含む（大文字と小文字を区別しない）テーブルだけを残し、
 * 合うテーブルのあるスキーマは開いた状態で出す（合うものが無いスキーマは出さない）。開けている枝（expanded）は変えないので、
 * filter を空に戻せば、絞る前の木に戻る。
 * only（スキーマの名前。#398）があれば、そのスキーマのテーブルだけを、スキーマの行なしで並べる（開け閉めは無い）。
 * そのときの filter は、まず only の中を探し、その後ろに、ほかのスキーマの合うテーブルを「スキーマ.テーブル」の形で並べる
 * （other の印を付ける。どのスキーマにあるか分からないテーブルを、既定のスキーマを変えずに探せるように）。
 */
export function visibleRows(
  catalog: DbCatalog,
  expanded: ReadonlySet<string>,
  filter = "",
  only?: string,
): TreeRow[] {
  const q = filter.trim().toLowerCase();
  const matching = (s: DbCatalog["schemas"][number]) =>
    q === ""
      ? s.tables
      : s.tables.filter((t) => t.name.toLowerCase().includes(q));
  const rows: TreeRow[] = [];
  if (only !== undefined) {
    const mine = catalog.schemas.find((s) => s.name === only);
    if (mine) for (const t of matching(mine)) rows.push(tableRow(only, t));
    if (q === "") return rows;
    for (const s of catalog.schemas) {
      if (s.name === only) continue;
      for (const t of matching(s))
        rows.push({
          ...tableRow(s.name, t),
          label: `${s.name}.${t.name}`,
          other: true,
        });
    }
    return rows;
  }
  for (const s of catalog.schemas) {
    const tables = matching(s);
    if (q !== "" && tables.length === 0) continue;
    const sid = schemaId(s.name);
    const sOpen = q !== "" || expanded.has(sid);
    rows.push({
      id: sid,
      kind: "schema",
      depth: 0,
      label: s.name,
      // 絞り込み中は開けたまま出すので、開け閉めはできない（h で開けている枝を、見えないまま書き換えない）
      expandable: q === "",
      expanded: sOpen,
      schema: s.name,
    });
    if (!sOpen) continue;
    for (const t of tables) rows.push(tableRow(s.name, t, sid));
  }
  return rows;
}

/** テーブル・ビューの行。parent（スキーマの行の id）があればその 1 段下、無ければ（スキーマを 1 つに絞った木）一番上の段。 */
function tableRow(
  schema: string,
  t: { name: string; kind: "table" | "view" },
  parent?: string,
): TreeRow {
  return {
    id: tableId(schema, t.name),
    kind: t.kind,
    depth: parent === undefined ? 0 : 1,
    label: t.name,
    expandable: false,
    expanded: false,
    ...(parent === undefined ? {} : { parent }),
    schema,
    table: t.name,
  };
}

/** 一覧を初めて出すときに開けておく枝：スキーマが 1 つ（PostgreSQL では普通）なら、それを開ける。 */
export function initialExpanded(catalog: DbCatalog): string[] {
  return catalog.schemas.length === 1
    ? [schemaId(catalog.schemas[0]!.name)]
    : [];
}

// ---- 木の中のキー ----

/** 木のキーで行うこと。 */
export type DbTreeAction =
  | "next"
  | "prev"
  | "first"
  | "last"
  | "expand"
  | "collapse"
  | "enter"
  | "back"
  | "filter"
  | "schema";

/** 木の中で、キーのあとに何が起きるか。 */
export interface TreeStep {
  /** 選んでいる行を移す先 */
  cursor?: string;
  /** 開ける・閉じる枝 */
  toggle?: { id: string; open: boolean };
  /** テーブルの中身を見る（Enter） */
  preview?: { schema: string; table: string };
  /** キーを SQL の入力欄に戻す（Esc） */
  leave?: boolean;
  /** キーを、テーブル名で絞り込む入力欄に移す（/） */
  focusFilter?: boolean;
  /** 既定のスキーマを選ぶ一覧を開く（s。#398） */
  focusSchema?: boolean;
}

/**
 * 木の中のキー action を、選んでいる行 cursor（無ければ先頭の前）に対して行った結果。
 * - 上下：見える行の中で 1 つ動く（端で止まる）
 * - 右：閉じている枝を開ける。開いていれば、1 つ下の行へ
 * - 左：開いている枝を閉じる。閉じている行は、1 つ上の行へ
 * - /：テーブル名で絞り込む入力欄にキーを移す
 * - s：既定のスキーマを選ぶ一覧を開く（#398）
 * - Enter：スキーマは開け閉めする、テーブル・ビューはその中身を見る SQL を実行する
 *   （既定のスキーマは、木の上の欄で選ぶ。スキーマの行では選ばない）
 */
export function treeStep(
  rows: readonly TreeRow[],
  cursor: string | undefined,
  action: DbTreeAction,
): TreeStep {
  if (action === "back") return { leave: true };
  if (action === "filter") return { focusFilter: true };
  if (action === "schema") return { focusSchema: true };
  if (rows.length === 0) return {};
  const i = rows.findIndex((r) => r.id === cursor);
  const cur = i < 0 ? undefined : rows[i];
  const at = (n: number): TreeStep => ({
    cursor: rows[Math.min(rows.length - 1, Math.max(0, n))]!.id,
  });
  switch (action) {
    case "next":
      return at(i + 1);
    case "prev":
      return at(i < 0 ? 0 : i - 1);
    case "first":
      return at(0);
    case "last":
      return at(rows.length - 1);
    case "expand":
      if (!cur) return at(0);
      if (cur.expandable && !cur.expanded)
        return { toggle: { id: cur.id, open: true } };
      if (cur.expanded) return at(i + 1);
      return {};
    case "collapse":
      if (!cur) return {};
      if (cur.expandable && cur.expanded)
        return { toggle: { id: cur.id, open: false } };
      return cur.parent ? { cursor: cur.parent } : {};
    case "enter":
      if (!cur) return {};
      if (cur.kind === "schema")
        return cur.expandable
          ? { toggle: { id: cur.id, open: !cur.expanded } }
          : {};
      if (cur.kind === "table" || cur.kind === "view")
        return { preview: { schema: cur.schema, table: cur.table! } };
      return {};
  }
}

// ---- 選んだ既定のスキーマ（#378・#398） ----

/**
 * 一覧を読み直したあとも、選んだ既定のスキーマ schema を残すか：一覧にそのスキーマがある、か、一覧が途中で切れていて（truncated）、
 * 無いとは言えない。消えたスキーマを残すと、MySQL では USE が失敗し続ける（接続ごとに覚えるので、アプリを開き直しても続く）。
 */
export function keepDefaultSchema(catalog: DbCatalog, schema: string): boolean {
  return catalog.truncated || catalog.schemas.some((s) => s.name === schema);
}

// ---- テーブルを選んだときの SQL ----

/** 一度に見る行数 */
export const PREVIEW_LIMIT = 100;

/** DB の名前の引用（PostgreSQL は "…"、MySQL は `…`。中の引用符は 2 つにする）。 */
export function quoteIdent(kind: DbConnection["kind"], name: string): string {
  const q = kind === "mysql" ? "`" : '"';
  return q + name.split(q).join(q + q) + q;
}

/** テーブル（ビュー）の中身を見る SQL。スキーマも付けるので、DB の今の探す場所に頼らない。 */
export function previewSql(
  kind: DbConnection["kind"],
  schema: string,
  table: string,
): string {
  return `SELECT * FROM ${quoteIdent(kind, schema)}.${quoteIdent(kind, table)} LIMIT ${PREVIEW_LIMIT}`;
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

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
}
