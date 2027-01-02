// DB のタブ（#347）のスキーマの木（#348。サイドバーに出す。#374）の、画面にも Solid にも依存しない部分。
// - 一覧（db.schema の答え）を、開いている枝だけの「見える行」に並べる（テーブル名で絞り込める。列は木に出さない。列は Structure で見る）。
//   スキーマを 1 つに絞れば（#398。絞る先は schema_prefs.ts の onlySchema が決める）、そのスキーマのテーブルだけを並べ、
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
const schemaId = (schema: string) => schema;
/** テーブル・ビューの行の id（TreeRow.id）。 */
const tableId = (schema: string, table: string) => `${schema}${SEP}${table}`;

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
const PREVIEW_LIMIT = 100;

/** DB の名前の引用（PostgreSQL は "…"、MySQL は `…`。中の引用符は 2 つにする）。 */
function quoteIdent(kind: DbConnection["kind"], name: string): string {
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

  const table = (name: string, kind: "table" | "view" = "table") => ({
    name,
    kind,
    columns: [{ name: "id", type: "integer" }],
  });
  const catalog: DbCatalog = {
    truncated: false,
    schemas: [
      {
        name: "public",
        tables: [table("users"), table("active_users", "view")],
      },
      { name: "empty", tables: [] },
      { name: "audit", tables: [table("Log_Users")] },
    ],
  };
  const closed = new Set<string>();
  const open = new Set([schemaId("public")]);

  /** 行を、字下げした名前の並びにする（ビューは斜線で始める。テーブル・ビューは開け閉めできない）。 */
  const look = (rows: readonly TreeRow[]) =>
    rows.map(
      (r) => `${"  ".repeat(r.depth)}${r.kind === "view" ? "/" : ""}${r.label}`,
    );

  describe("visibleRows（木の見える行）", () => {
    it("閉じていればスキーマだけ。開けた枝の下にテーブル・ビューが並ぶ。列の行は出ない", () => {
      expect(look(visibleRows(catalog, closed))).toStrictEqual([
        "public",
        "empty",
        "audit",
      ]);
      const rows = visibleRows(catalog, open);
      expect(look(rows)).toStrictEqual([
        "public",
        "  users",
        "  /active_users",
        "empty",
        "audit",
      ]);
      expect(rows[1]).toStrictEqual({
        id: tableId("public", "users"),
        kind: "table",
        depth: 1,
        label: "users",
        expandable: false, // 列は Structure で見る
        expanded: false,
        parent: "public",
        schema: "public",
        table: "users",
      });
    });

    it("スキーマが 1 つならそれを開けておく", () => {
      expect(initialExpanded(catalog)).toStrictEqual([]);
      expect(
        initialExpanded({ ...catalog, schemas: catalog.schemas.slice(0, 1) }),
      ).toStrictEqual(["public"]);
    });
  });

  describe("visibleRows の絞り込み（テーブル名）", () => {
    it.each([
      [
        "名前の一部が合うテーブルだけが残り、そのスキーマは閉じていても開いて出る",
        "users",
        ["public", "  users", "  /active_users", "audit", "  Log_Users"],
      ],
      ["大文字と小文字は区別しない", "LOG", ["audit", "  Log_Users"]],
      ["前後の空白は無視する", " log ", ["audit", "  Log_Users"]],
      ["合うものが無ければ、行は 1 つも無い", "zzz", []],
      ["スキーマの名前では絞らない", "public", []],
    ])("%s", (_, filter, want) => {
      expect(look(visibleRows(catalog, closed, filter))).toStrictEqual(want);
    });

    it("空・空白だけなら絞らず、開けている枝のまま", () => {
      for (const filter of ["", "  "])
        expect(visibleRows(catalog, open, filter)).toStrictEqual(
          visibleRows(catalog, open),
        );
    });
  });

  describe("visibleRows（スキーマを 1 つに絞る。#398）", () => {
    const only = (schema: string, filter = "") =>
      visibleRows(catalog, closed, filter, schema);

    it("そのスキーマのテーブル・ビューだけを、スキーマの行なしで並べる（開けている枝は見ない）", () => {
      const rows = only("public");
      expect(look(rows)).toStrictEqual(["users", "/active_users"]);
      expect(rows[0]).toStrictEqual({
        id: tableId("public", "users"),
        kind: "table",
        depth: 0,
        label: "users",
        expandable: false,
        expanded: false,
        schema: "public",
        table: "users",
      });
    });

    it("テーブル名で絞り込むと、そのスキーマを先に、ほかのスキーマの合うテーブルを「スキーマ.テーブル」で後ろに並べる", () => {
      const rows = only("public", "USERS");
      expect(look(rows)).toStrictEqual([
        "users",
        "/active_users",
        "audit.Log_Users",
      ]);
      expect(rows[2]).toMatchObject({
        id: tableId("audit", "Log_Users"),
        schema: "audit",
        other: true,
      });
      // 今のスキーマに合うものが無くても、ほかのスキーマの分は出る
      expect(look(only("public", "log"))).toStrictEqual(["audit.Log_Users"]);
    });

    it("テーブルの無いスキーマ・一覧に無いスキーマは、何も並ばない", () => {
      expect(only("empty")).toStrictEqual([]);
      expect(only("gone")).toStrictEqual([]);
    });
  });

  describe("treeStep（木のキーの動き）", () => {
    const users = tableId("public", "users");
    const active = tableId("public", "active_users");
    const log = tableId("audit", "Log_Users");
    const trees = {
      開いた木: visibleRows(catalog, open),
      閉じた木: visibleRows(catalog, closed),
      絞り込んだ木: visibleRows(catalog, closed, "users"),
      // スキーマを 1 つに絞った木（#398）：テーブルの行だけで、上の行は無い
      平らな木: visibleRows(catalog, closed, "", "public"),
      空の木: [],
    };

    it.each<[keyof typeof trees, string | undefined, DbTreeAction, TreeStep]>([
      // 上下は端で止まる。選んでいる行が無ければ先頭から
      ["開いた木", undefined, "next", { cursor: "public" }],
      ["開いた木", "public", "next", { cursor: users }],
      ["開いた木", "public", "prev", { cursor: "public" }],
      ["開いた木", "audit", "next", { cursor: "audit" }],
      ["開いた木", users, "last", { cursor: "audit" }],
      ["開いた木", users, "first", { cursor: "public" }],
      ["平らな木", users, "next", { cursor: active }],
      ["空の木", undefined, "next", {}],
      // 右：閉じていれば開け、開いていれば中へ。テーブルは何もしない
      [
        "閉じた木",
        "public",
        "expand",
        { toggle: { id: "public", open: true } },
      ],
      ["開いた木", "public", "expand", { cursor: users }],
      ["開いた木", users, "expand", {}],
      // 左：開いていれば閉じ、閉じていれば上へ
      [
        "開いた木",
        "public",
        "collapse",
        { toggle: { id: "public", open: false } },
      ],
      ["開いた木", users, "collapse", { cursor: "public" }],
      ["開いた木", "empty", "collapse", {}],
      ["平らな木", users, "collapse", {}],
      // Enter：スキーマは開け閉めする（既定のスキーマにはしない。#398）、テーブル・ビューは中身を見る
      [
        "開いた木",
        "public",
        "enter",
        { toggle: { id: "public", open: false } },
      ],
      ["開いた木", "empty", "enter", { toggle: { id: "empty", open: true } }],
      [
        "開いた木",
        users,
        "enter",
        { preview: { schema: "public", table: "users" } },
      ],
      [
        "開いた木",
        active,
        "enter",
        { preview: { schema: "public", table: "active_users" } },
      ],
      // 絞り込み中のスキーマは開け閉めできず、動くだけ（見えないまま、開けている枝を書き換えない）
      ["絞り込んだ木", "public", "enter", {}],
      ["絞り込んだ木", "public", "collapse", {}],
      ["絞り込んだ木", "public", "expand", { cursor: users }],
      ["絞り込んだ木", log, "collapse", { cursor: "audit" }],
      // 木から出るキー。行が無くても効く
      ["空の木", undefined, "filter", { focusFilter: true }],
      ["空の木", undefined, "schema", { focusSchema: true }],
      ["空の木", undefined, "back", { leave: true }],
    ])("%s の %j で %s", (tree, cursor, action, want) => {
      expect(treeStep(trees[tree], cursor, action)).toStrictEqual(want);
    });
  });

  describe("previewSql（テーブルを選んだときの SQL）", () => {
    it("スキーマも付ける。名前は引用符（PostgreSQL は二重引用符、MySQL はバッククォート）で囲み、中の引用符は 2 つにする", () => {
      expect(previewSql("postgres", "public", 'a"b`')).toBe(
        'SELECT * FROM "public"."a""b`" LIMIT 100',
      );
      expect(previewSql("mysql", "shop", 'a"b`')).toBe(
        'SELECT * FROM `shop`.`a"b``` LIMIT 100',
      );
    });
  });

  describe("keepDefaultSchema（読み直したあとも既定のスキーマを残すか。#378）", () => {
    it("一覧にあれば残し、無ければ捨てる。一覧が途中で切れていれば、無くても残す（無いとは言えない）", () => {
      expect(keepDefaultSchema(catalog, "empty")).toBe(true);
      expect(keepDefaultSchema(catalog, "gone")).toBe(false);
      expect(keepDefaultSchema({ ...catalog, truncated: true }, "gone")).toBe(
        true,
      );
    });
  });
}
