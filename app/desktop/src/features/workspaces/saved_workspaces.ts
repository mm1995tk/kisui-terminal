// ワークスペースの記録（model.ts の GwsState）の置き場（webview の localStorage）への読み書き。
// 記録は、前の版や新しい版の kisui が書いたものかもしれないので、読むときに形を確かめ、知らないもの・壊れたものは捨てる。
// DOM も Tauri も Solid も使わない。

import type { KeyValueStore } from "../key_value_store.ts";
import { parseMixed } from "./mixed.ts";
import {
  EMPTY_GWS,
  freeNum,
  sameTerm,
  type Gws,
  type GwsState,
} from "./model.ts";
import { refKey, type TabRef } from "./refs.ts";

/** localStorage のキー。 */
const GWS_KEY = "kisui-terminal.guiWorkspaces";

/** 記録を読む。無い・壊れている・読めないときは空。形の違うものと重なりは捨てる。 */
export function loadGws(store: KeyValueStore | undefined): GwsState | null {
  try {
    const raw = store?.getItem(GWS_KEY);
    if (!raw) return null;
    return parseGws(JSON.parse(raw));
  } catch {
    return null;
  }
}

/** 記録を書く。書けなくても、今回の分は変わる。 */
export function saveGws(store: KeyValueStore | undefined, s: GwsState): void {
  try {
    store?.setItem(GWS_KEY, JSON.stringify(s));
  } catch {
    // 保存できなくても、今回は使える
  }
}

/** 記録の形を確かめる。形の違うもの・重なったものは捨てる。タブが 1 つも無いワークスペースは残す（空のワークスペース。#307）。 */
function parseGws(v: unknown): GwsState {
  if (typeof v !== "object" || v === null) return EMPTY_GWS;
  const raw = (v as { list?: unknown }).list;
  if (!Array.isArray(raw)) return EMPTY_GWS;
  const ids = new Set<string>();
  const nums = new Set<number>();
  const seen = new Set<string>();
  const list: Gws[] = [];
  for (const e of raw) {
    if (typeof e !== "object" || e === null) continue;
    const g = e as Partial<Gws>;
    if (typeof g.id !== "string" || ids.has(g.id)) continue;
    const tabs: TabRef[] = [];
    for (const t of Array.isArray(g.tabs) ? (g.tabs as unknown[]) : []) {
      if (typeof t !== "object" || t === null) continue;
      const r = t as Record<string, unknown>;
      let ref: TabRef | undefined;
      if (
        r.kind === "term" &&
        typeof r.target === "string" &&
        typeof r.ws === "string"
      )
        ref = {
          kind: "term",
          target: r.target,
          ws: r.ws,
          title: typeof r.title === "string" ? r.title : "",
        };
      else if (r.kind === "browser" && typeof r.id === "string")
        ref = {
          kind: "browser",
          id: r.id,
          ...(typeof r.name === "string" && r.name ? { name: r.name } : {}),
        };
      else if (
        r.kind === "db" &&
        typeof r.id === "string" &&
        typeof r.target === "string" &&
        typeof r.connection === "string"
      )
        ref = {
          kind: "db",
          id: r.id,
          target: r.target,
          connection: r.connection,
          ...(typeof r.variant === "string" && r.variant
            ? { variant: r.variant }
            : {}),
          ...(typeof r.name === "string" && r.name ? { name: r.name } : {}),
        };
      else if (r.kind === "empty" && typeof r.id === "string")
        ref = {
          kind: "empty",
          id: r.id,
          ...(typeof r.target === "string" && r.target
            ? { target: r.target }
            : {}),
          ...(typeof r.name === "string" && r.name ? { name: r.name } : {}),
        };
      if (!ref || seen.has(refKey(ref))) continue;
      seen.add(refKey(ref));
      tabs.push(ref);
    }
    // 番号が壊れている・重なっているときは、空いている番号を振り直す
    const num =
      typeof g.num === "number" &&
      Number.isInteger(g.num) &&
      g.num >= 1 &&
      !nums.has(g.num)
        ? g.num
        : freeNum([...nums].map((n) => ({ num: n })));
    ids.add(g.id);
    nums.add(num);
    const out: Gws = {
      id: g.id,
      name: typeof g.name === "string" ? g.name : "",
      num,
      tabs,
    };
    const t = g.term;
    if (
      t &&
      typeof t.target === "string" &&
      typeof t.ws === "string" &&
      tabs.some((r) => sameTerm(r, t.target, t.ws))
    )
      out.term = { target: t.target, ws: t.ws };
    const mixed = parseMixed(g.mixed, tabs);
    if (mixed) out.mixed = mixed;
    list.push(out);
  }
  return { list };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { browserKey, termKey } = await import("./refs.ts");
  const { order, right, tab, workspaces } =
    await import("../../../tests/support/workspaces.ts");

  /** 1 つだけ覚える置き場。raw は、初めに入っている字 */
  const mem = (raw: string | null = null) => {
    const store = {
      raw,
      getItem: () => store.raw,
      setItem: (_: string, v: string) => void (store.raw = v),
    };
    return store;
  };
  const read = (list: unknown) => loadGws(mem(JSON.stringify({ list })));

  describe("ワークスペースの記録の読み書き", () => {
    it("書いたものを、そのまま読める（空のワークスペース #307・番号・並び・組・どの種類のタブも）", () => {
      const s = workspaces(
        {
          g2: [],
          g1: ["a:w1", "page:t1", "b:w2", "db:d1", "empty:e1"],
        },
        {
          g2: { name: "調査", num: 7 },
          g1: {
            tabs: [
              tab("a:w1"),
              { ...tab("page:t1"), name: "メモ" },
              tab("b:w2"),
              { ...tab("db:d1"), variant: "prod", name: "main" },
              { ...tab("empty:e1"), target: "dev", name: "n" },
              { ...tab("empty:e2") },
              { ...tab("db:d2") },
            ],
            term: { target: "b", ws: "w2" },
            mixed: [
              {
                id: "m1",
                tree: right(termKey("a", "w1"), browserKey("t1")),
              },
            ],
          },
        },
      );
      const store = mem();
      saveGws(store, s);
      expect(loadGws(store)).toStrictEqual(s);
    });

    it("無い・壊れている・読めないときは null。書けなくても投げない", () => {
      const bad: KeyValueStore = {
        getItem() {
          throw new Error("x");
        },
        setItem() {
          throw new Error("x");
        },
      };
      saveGws(bad, EMPTY_GWS);
      for (const store of [undefined, mem(), mem("{"), bad])
        expect(loadGws(store)).toBeNull();
      for (const raw of ["null", '{"list":3}'])
        expect(loadGws(mem(raw)), raw).toStrictEqual(EMPTY_GWS);
    });

    it("形の違うワークスペースと、同じ id の 2 つ目は捨てる。中のタブを捨てて空になったものは残す", () => {
      const s = read([
        { id: "g1", num: 1, tabs: [tab("a:w1")] },
        { id: "g1", num: 2, tabs: [tab("a:w2")] },
        { id: "g2", num: 6, tabs: [{ kind: "x" }] },
        { id: "g3", num: 7 },
        { num: 3, tabs: [] },
        "x",
      ])!;
      expect(order(s)).toStrictEqual(["g1 a:w1", "g2", "g3"]);
    });

    it("形の違うタブと、2 つ目の同じタブは捨てる", () => {
      const s = read([
        {
          id: "g1",
          num: 1,
          tabs: [
            tab("a:w1"),
            "x",
            null,
            { kind: "term", target: "a" },
            { kind: "browser" },
            { kind: "db", id: "x", target: "a" },
            { kind: "db", id: "y", connection: "c" },
            { kind: "empty" },
            tab("page:t1"),
          ],
        },
        { id: "g2", num: 2, tabs: [tab("a:w1"), tab("a:w3")] },
      ])!;
      expect(order(s)).toStrictEqual(["g1 a:w1 page:t1", "g2 a:w3"]);
    });

    it("形の違う項目は、無いものとして読む。前の版が書いた項目（folded。#283）は読み捨てる", () => {
      const s = read([
        {
          id: "g1",
          name: 5,
          num: 1,
          folded: true,
          tabs: [
            { kind: "term", target: "a", ws: "w1", title: 1 },
            { ...tab("db:d1"), variant: 1, name: "" },
            { ...tab("db:d2"), variant: "" },
            { ...tab("page:t1"), name: "" },
            { ...tab("empty:e1"), target: "", name: "" },
          ],
          term: { target: "z", ws: "z" },
          mixed: 7,
        },
      ]);
      expect(s).toStrictEqual(
        workspaces(
          { g1: [] },
          {
            g1: {
              tabs: [
                { kind: "term", target: "a", ws: "w1", title: "" },
                tab("db:d1"),
                tab("db:d2"),
                tab("page:t1"),
                tab("empty:e1"),
              ],
            },
          },
        ),
      );
    });

    it("番号が壊れている・重なっていれば、空いている番号を振り直す", () => {
      const s = read([
        { id: "g1", num: 1 },
        { id: "g2", num: 1 },
        { id: "g3", num: 3 },
        { id: "g4", num: "x" },
        { id: "g5", num: 0 },
      ])!;
      expect(s.list.map((g) => g.num)).toStrictEqual([1, 2, 3, 4, 5]);
    });
  });
}
