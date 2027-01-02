// DB のタブの書きかけの SQL の記録（KeyValueStore。置き場とその理由は controller.ts の頭）。画面にも Solid にも Tauri にも依存しない。
import type { KeyValueStore } from "#desktop/features/key_value_store.ts";

/** localStorage のキー。 */
const DB_TABS_KEY = "kisui-terminal.dbTabs";

/** 記録の形の版。形を変えたら上げる（読めない版の記録は捨てる）。 */
const FORMAT_VERSION = 1;

/** 記録するもの：DB のタブの id → 入力欄の書きかけの SQL。空の SQL は書かない。 */
export type Drafts = Readonly<Record<string, string>>;

/** 記録を読む。無い・壊れている・版が違うときは空。 */
export function loadDrafts(store: KeyValueStore | undefined): Drafts {
  try {
    const raw = store?.getItem(DB_TABS_KEY);
    return raw ? parseDrafts(JSON.parse(raw)) : {};
  } catch {
    return {};
  }
}

/** 記録の形を確かめる。形の違うものは捨てる。 */
function parseDrafts(v: unknown): Drafts {
  if (typeof v !== "object" || v === null) return {};
  const o = v as { version?: unknown; sql?: unknown };
  if (o.version !== FORMAT_VERSION) return {};
  if (typeof o.sql !== "object" || o.sql === null) return {};
  const out: Record<string, string> = {};
  for (const [id, sql] of Object.entries(o.sql))
    if (typeof sql === "string" && sql !== "") out[id] = sql;
  return out;
}

/** 記録を書く（ids にあるタブの分だけ。閉じたタブの書きかけは捨てる）。書けなくても、今回の分は変わる。 */
export function saveDrafts(
  store: KeyValueStore | undefined,
  drafts: Drafts,
  ids: ReadonlySet<string>,
): void {
  const sql: Record<string, string> = {};
  for (const [id, s] of Object.entries(drafts))
    if (ids.has(id) && s !== "") sql[id] = s;
  try {
    store?.setItem(
      DB_TABS_KEY,
      JSON.stringify({ version: FORMAT_VERSION, sql }),
    );
  } catch {
    // 保存できなくても、今回は使える
  }
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { fullStore, memStore } =
    await import("../tests/support/key_value_store.ts");

  describe("書きかけの SQL の記録", () => {
    it("書いて読むと戻る。開いているタブ（ids）の分だけ書き、空の SQL は書かない", () => {
      const store = memStore();
      saveDrafts(
        store,
        { db1: "select 1", db2: "", gone: "select 2" },
        new Set(["db1", "db2"]),
      );
      expect(loadDrafts(store)).toStrictEqual({ db1: "select 1" });
      expect(JSON.parse(store.data.get(DB_TABS_KEY)!)).toStrictEqual({
        version: 1,
        sql: { db1: "select 1" },
      });
    });

    it.each([
      ["無い", undefined, {}],
      ["壊れている", "{", {}],
      ["版が違う", '{"version":2,"sql":{"a":"x"}}', {}],
      [
        "字でない項目は捨てる",
        '{"version":1,"sql":{"a":1,"b":"y"}}',
        { b: "y" },
      ],
    ])("読めない記録は空：%s", (_, raw, want) => {
      const store = memStore();
      if (raw !== undefined) store.setItem(DB_TABS_KEY, raw);
      expect(loadDrafts(store)).toStrictEqual(want);
    });

    it("置き場が無くても・書けなくても投げない", () => {
      expect(loadDrafts(undefined)).toStrictEqual({});
      saveDrafts(fullStore, { a: "x" }, new Set(["a"]));
    });
  });
}
