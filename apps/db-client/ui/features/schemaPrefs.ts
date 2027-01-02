// DB のタブ（#347）のサイドバーの木の、接続ごとに覚えるもの（#398）の、画面にも Solid にも依存しない部分。
// - 覚えるもの：木の上の欄で選んだ既定のスキーマ
// - その記録（KeyValueStore。本物は webview の localStorage）の読み書き
// - 既定のスキーマを選ぶ一覧に並べる選択肢と、木に出すスキーマを決める
// 持つのは treeController.ts。木の行を並べるのは tree.ts の visibleRows。

import type { DbCatalog } from "#desktop/infrastructure/rpc/protocol.ts";
import type { KeyValueStore } from "#desktop/features/keyValueStore.ts";

// ---- 接続ごとに覚えるもの ----

/** 接続 1 つの分。 */
export interface SchemaPref {
  /** 選んだ既定のスキーマ（db.query の schema に付ける）。無ければ DB の既定のまま */
  schema?: string;
}

/** 接続の名前（connectionKey）→ その接続の分。何も覚えていない接続は入れない。 */
export type SchemaPrefs = Readonly<Record<string, SchemaPref>>;

/**
 * 接続を見分ける名前：接続を書いたマシン・接続の名前・環境の変種の 3 つ。変種は別の DB を指すので分ける
 * （同じ名前の接続でも、マシンが違えば別の設定）。タブの id は入れないので、同じ接続のタブは同じものを使う。
 */
export function connectionKey(ref: {
  target: string;
  connection: string;
  variant?: string;
}): string {
  return JSON.stringify([ref.target, ref.connection, ref.variant ?? ""]);
}

/** all の、接続 key の分に change を重ねたもの。覚えるものが無くなった接続は除く。ほかの接続の分は変えない。 */
export function withSchemaPref(
  all: SchemaPrefs,
  key: string,
  change: { schema?: string | null },
): SchemaPrefs {
  const { [key]: cur = {}, ...rest } = all;
  const schema = change.schema === undefined ? cur.schema : change.schema;
  const next: SchemaPref = schema ? { schema } : {};
  return Object.keys(next).length === 0 ? rest : { ...rest, [key]: next };
}

// ---- 記録 ----

/** localStorage のキー。 */
export const DB_SCHEMA_PREFS_KEY = "kisui-terminal.dbSchemaPrefs";

/** 記録の形の版。形を変えたら上げる（読めない版の記録は捨てる）。 */
const FORMAT_VERSION = 1;

/** 記録を読む。無い・壊れている・版が違うときは空。 */
export function loadSchemaPrefs(store: KeyValueStore | undefined): SchemaPrefs {
  try {
    const raw = store?.getItem(DB_SCHEMA_PREFS_KEY);
    return raw ? parseSchemaPrefs(JSON.parse(raw)) : {};
  } catch {
    return {};
  }
}

/** 記録の形を確かめる。形の違うものは捨てる。 */
export function parseSchemaPrefs(v: unknown): SchemaPrefs {
  if (typeof v !== "object" || v === null) return {};
  const o = v as { version?: unknown; connections?: unknown };
  if (o.version !== FORMAT_VERSION) return {};
  if (typeof o.connections !== "object" || o.connections === null) return {};
  let out: SchemaPrefs = {};
  for (const [key, p] of Object.entries(o.connections)) {
    if (typeof p !== "object" || p === null) continue;
    // 前の版が覚えていた「すべてのスキーマを表示」の印（all）は読まない
    const { schema } = p as { schema?: unknown };
    out = withSchemaPref(out, key, {
      schema: typeof schema === "string" ? schema : null,
    });
  }
  return out;
}

/** 記録を書く。書けなくても、今回の分は変わる。 */
export function saveSchemaPrefs(
  store: KeyValueStore | undefined,
  prefs: SchemaPrefs,
): void {
  try {
    store?.setItem(
      DB_SCHEMA_PREFS_KEY,
      JSON.stringify({ version: FORMAT_VERSION, connections: prefs }),
    );
  } catch {
    // 保存できなくても、今回は使える
  }
}

// ---- 既定のスキーマを選ぶ一覧と、木に出すスキーマ ----

/** 既定のスキーマを選ぶ一覧の中身。null は「DB の既定」（スキーマを選ばない）。 */
export interface SchemaChoices {
  /** 上から並べる選択肢 */
  options: readonly (string | null)[];
  /** 今選ばれている選択肢 */
  selected: string | null;
}

/**
 * 既定のスキーマを選ぶ一覧に並べる選択肢と、今選ばれているもの。chosen は、その接続で選んだスキーマ（無ければ undefined）。
 * - 選んでいなければ、DB の既定のスキーマ（catalog.defaultSchema。#396）を示す。
 * - DB の既定のスキーマが一覧に無い（null・一覧に入っていない・それを返さない古い kisui serve）ときだけ、
 *   先頭に「DB の既定」（null）を置く。一覧にあるときは、そのスキーマの行が「DB の既定」を兼ねる（chosenFor）。
 * - 選んだスキーマが一覧に無い（一覧が途中で切れている）ときは、後ろに足す（選んだものを示せるように）。
 */
export function schemaChoices(
  catalog: DbCatalog,
  chosen: string | undefined,
): SchemaChoices {
  const names = catalog.schemas.map((s) => s.name);
  if (chosen !== undefined && !names.includes(chosen)) names.push(chosen);
  const dbDefault = dbDefaultIn(catalog);
  return dbDefault === undefined
    ? { options: [null, ...names], selected: chosen ?? null }
    : { options: names, selected: chosen ?? dbDefault };
}

/** DB の既定のスキーマ。一覧にあるときだけ（無ければ undefined）。 */
function dbDefaultIn(catalog: DbCatalog): string | undefined {
  const d = catalog.defaultSchema;
  return typeof d === "string" && catalog.schemas.some((s) => s.name === d)
    ? d
    : undefined;
}

/**
 * 既定のスキーマを選ぶ一覧で option を選んだときに、接続に覚えるスキーマ（null は、覚えない＝DB の既定のまま）。
 * DB の既定のスキーマを選んだときは覚えない：db.query に schema を付けないのと同じ結果になり、
 * DB の側で既定が変わったときに、それに付いていける。
 */
export function chosenFor(
  catalog: DbCatalog,
  option: string | null,
): string | null {
  return option === dbDefaultIn(catalog) ? null : option;
}

/**
 * 木に出すスキーマを 1 つに絞るなら、その名前（すべてのスキーマを出すなら undefined）。
 * 木の上の欄が示すスキーマが一覧にあれば、そこに絞る。
 * 示すスキーマが無い（MySQL で DB を指定せずに接続した、DB の既定のスキーマを返さない古い kisui serve）・
 * 一覧に無いときは、木が空にならないように、すべてのスキーマを出す。
 */
export function onlySchema(
  catalog: DbCatalog,
  chosen: string | undefined,
): string | undefined {
  const { selected } = schemaChoices(catalog, chosen);
  return selected !== null && catalog.schemas.some((s) => s.name === selected)
    ? selected
    : undefined;
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  function memStore(): KeyValueStore & { data: Map<string, string> } {
    const data = new Map<string, string>();
    return {
      data,
      getItem: (k) => data.get(k) ?? null,
      setItem: (k, v) => void data.set(k, v),
    };
  }

  /** スキーマ names（テーブルは無い）の一覧。defaultSchema を渡さなければ、フィールドが無い（古い kisui serve）。 */
  function catalogOf(
    names: readonly string[],
    extra: Partial<DbCatalog> = {},
  ): DbCatalog {
    return {
      truncated: false,
      schemas: names.map((name) => ({ name, tables: [] })),
      ...extra,
    };
  }

  describe("connectionKey（接続を見分ける名前）", () => {
    it("マシン・接続の名前・変種のどれかが違えば、別の接続", () => {
      const base = { target: "@local", connection: "shop" };
      const keys = [
        connectionKey(base),
        connectionKey({ ...base, target: "dev" }),
        connectionKey({ ...base, connection: "blog" }),
        connectionKey({ ...base, variant: "prod" }),
      ];
      expect(new Set(keys).size).toBe(keys.length);
    });

    it("タブが違っても、同じ接続なら同じ。変種が無いのと空は同じ", () => {
      expect(connectionKey({ target: "@local", connection: "shop" })).toBe(
        connectionKey({ target: "@local", connection: "shop", variant: "" }),
      );
    });

    it("名前の中の区切りの字で、別の接続と重ならない", () => {
      expect(connectionKey({ target: 'a","b', connection: "c" })).not.toBe(
        connectionKey({ target: "a", connection: 'b","c' }),
      );
    });
  });

  describe("withSchemaPref（接続 1 つの分を変える）", () => {
    it("渡したものだけを変え、ほかの接続の分は残す", () => {
      const all = { a: { schema: "app" }, b: { schema: "x" } };
      expect(withSchemaPref(all, "b", { schema: "audit" })).toStrictEqual({
        a: { schema: "app" },
        b: { schema: "audit" },
      });
      expect(all).toStrictEqual({ a: { schema: "app" }, b: { schema: "x" } });
    });

    it("schema の null は、その接続を除く", () => {
      expect(
        withSchemaPref({ a: { schema: "app" } }, "a", { schema: null }),
      ).toStrictEqual({});
      expect(withSchemaPref({}, "a", { schema: null })).toStrictEqual({});
    });
  });

  describe("loadSchemaPrefs・saveSchemaPrefs（接続ごとの記録）", () => {
    it("書いたものを読める（アプリを開き直しても残る）", () => {
      const store = memStore();
      const key = connectionKey({ target: "@local", connection: "shop" });
      const prefs = withSchemaPref({}, key, { schema: "audit" });
      saveSchemaPrefs(store, prefs);
      expect(loadSchemaPrefs(store)).toStrictEqual({
        [key]: { schema: "audit" },
      });
      expect(JSON.parse(store.data.get(DB_SCHEMA_PREFS_KEY)!)).toStrictEqual({
        version: 1,
        connections: { [key]: { schema: "audit" } },
      });
    });

    it("無い・壊れている・版が違う・形が違うときは空", () => {
      const store = memStore();
      expect(loadSchemaPrefs(store)).toStrictEqual({});
      expect(loadSchemaPrefs(undefined)).toStrictEqual({});
      store.setItem(DB_SCHEMA_PREFS_KEY, "{");
      expect(loadSchemaPrefs(store)).toStrictEqual({});
      expect(
        parseSchemaPrefs({ version: 2, connections: { a: { schema: "x" } } }),
      ).toStrictEqual({});
      expect(parseSchemaPrefs({ version: 1, connections: null })).toStrictEqual(
        {},
      );
      expect(parseSchemaPrefs(null)).toStrictEqual({});
    });

    it("形の違う分だけを捨てる", () => {
      expect(
        parseSchemaPrefs({
          version: 1,
          connections: {
            a: { schema: 1, all: "yes" },
            b: { schema: "x", all: false },
            c: "x",
            d: { schema: "", all: true },
          },
        }),
      ).toStrictEqual({ b: { schema: "x" } });
    });

    it("書けなくても投げない", () => {
      const store: KeyValueStore = {
        getItem: () => null,
        setItem: () => {
          throw new Error("full");
        },
      };
      saveSchemaPrefs(store, { a: { schema: "x" } });
      saveSchemaPrefs(undefined, { a: { schema: "x" } });
    });
  });

  describe("schemaChoices（ドロップダウンの中身）", () => {
    it("選んでいなければ、DB の既定のスキーマを示す", () => {
      const c = catalogOf(["audit", "public"], { defaultSchema: "public" });
      expect(schemaChoices(c, undefined)).toStrictEqual({
        options: ["audit", "public"],
        selected: "public",
      });
    });

    it("選んでいれば、それを示す", () => {
      const c = catalogOf(["audit", "public"], { defaultSchema: "public" });
      expect(schemaChoices(c, "audit")).toStrictEqual({
        options: ["audit", "public"],
        selected: "audit",
      });
    });

    it("DB の既定のスキーマが一覧に無い（null・一覧の外・返さない古い kisui serve）ときは、先頭に「DB の既定」を置く", () => {
      for (const extra of [
        { defaultSchema: null },
        { defaultSchema: "gone" },
        {},
      ] as const) {
        const c = catalogOf(["audit", "public"], extra);
        expect(schemaChoices(c, undefined)).toStrictEqual({
          options: [null, "audit", "public"],
          selected: null,
        });
        expect(schemaChoices(c, "audit")).toStrictEqual({
          options: [null, "audit", "public"],
          selected: "audit",
        });
      }
    });

    it("選んだスキーマが一覧に無ければ（一覧が途中で切れている）、後ろに足して示す", () => {
      const c = catalogOf(["audit", "public"], {
        defaultSchema: "public",
        truncated: true,
      });
      expect(schemaChoices(c, "zzz")).toStrictEqual({
        options: ["audit", "public", "zzz"],
        selected: "zzz",
      });
    });
  });

  describe("chosenFor（ドロップダウンで選んだときに覚えるスキーマ）", () => {
    it("DB の既定のスキーマと「DB の既定」は覚えない。ほかは覚える", () => {
      const c = catalogOf(["audit", "public"], { defaultSchema: "public" });
      expect(chosenFor(c, "public")).toBeNull();
      expect(chosenFor(c, "audit")).toBe("audit");
      const old = catalogOf(["audit", "public"]);
      expect(chosenFor(old, null)).toBeNull();
      expect(chosenFor(old, "public")).toBe("public");
    });
  });

  describe("onlySchema（木に出すスキーマ）", () => {
    const c = catalogOf(["audit", "public"], { defaultSchema: "public" });

    it("木の上の欄が示すスキーマだけ（選んでいなければ DB の既定）", () => {
      expect(onlySchema(c, undefined)).toBe("public");
      expect(onlySchema(c, "audit")).toBe("audit");
    });

    it("示すスキーマが無い・一覧に無いときは、すべてのスキーマ（木を空にしない）", () => {
      // DB の既定のスキーマを返さない古い kisui serve
      expect(onlySchema(catalogOf(["a", "b"]), undefined)).toBeUndefined();
      // MySQL で DB を指定せずに接続した
      expect(
        onlySchema(catalogOf(["a"], { defaultSchema: null }), undefined),
      ).toBeUndefined();
      // 選んだスキーマが、途中で切れた一覧に無い
      expect(onlySchema({ ...c, truncated: true }, "zzz")).toBeUndefined();
      // 古い kisui serve でも、選んだスキーマが一覧にあれば絞る
      expect(onlySchema(catalogOf(["a", "b"]), "b")).toBe("b");
    });
  });
}
