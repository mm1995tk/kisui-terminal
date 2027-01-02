import { describe, expect, it } from "vitest";

import type { DbCatalog } from "#desktop/infrastructure/rpc/protocol.ts";
import type { KeyValueStore } from "#desktop/features/keyValueStore.ts";
import {
  chosenFor,
  connectionKey,
  DB_SCHEMA_PREFS_KEY,
  loadSchemaPrefs,
  onlySchema,
  parseSchemaPrefs,
  saveSchemaPrefs,
  schemaChoices,
  withSchemaPref,
} from "./schemaPrefs.ts";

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
