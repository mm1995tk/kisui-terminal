// ワークスペースごとに、どのページのタブ（ターミナルのタブでないもの。model.ts）を出しているか。ページの中身は知らず、id だけを持つ。
// 記録（KeyValueStore）に覚え、次の起動でも、それぞれのワークスペースで同じページのタブを出す。前の起動の分を出し始めるのは restore で、
// いつ呼ぶかは lastTab.ts が決める。DOM も Tauri も使わない。
import { batch, createSignal, untrack } from "solid-js";

import type { KeyValueStore } from "../keyValueStore.ts";
import {
  refKey,
  setActiveTerm,
  shownContent,
  shownPage,
  type Gws,
  type GwsState,
  type PageRef,
  type TabRef,
  type TermRef,
} from "./model.ts";

/** ワークスペースの id → 出しているページのタブの id。無ければターミナルのタブを出している。 */
export type Views = Readonly<Record<string, string>>;

/** localStorage のキー。値は Views の JSON。 */
export const SHOWN_PAGES_KEY = "kisui-terminal.shownPages";

/** 記録を読む。無い・壊れている・読めないときは、空。形の違うものは捨てる。 */
export function loadViews(store: KeyValueStore | undefined): Views {
  try {
    const v: unknown = JSON.parse(store?.getItem(SHOWN_PAGES_KEY) || "{}");
    if (typeof v !== "object" || v === null || Array.isArray(v)) return {};
    return Object.fromEntries(
      Object.entries(v).filter(
        (e): e is [string, string] => typeof e[1] === "string",
      ),
    );
  } catch {
    return {};
  }
}

function saveViews(store: KeyValueStore | undefined, v: Views): void {
  try {
    store?.setItem(SHOWN_PAGES_KEY, JSON.stringify(v));
  } catch {
    // 保存できなくても、今回は使える
  }
}

/** ワークスペース gid で出すものを、ページのタブ id に替える（null はターミナルのタブ）。 */
export function showIn(v: Views, gid: string, id: string | null): Views {
  if (id !== null) return v[gid] === id ? v : { ...v, [gid]: id };
  if (!(gid in v)) return v;
  const { [gid]: _, ...rest } = v;
  return rest;
}

/** ページのタブ id を出しているワークスペースを、ターミナルのタブに戻す（そのタブを閉じたとき）。 */
export const dropIn = (v: Views, id: string): Views =>
  Object.values(v).includes(id)
    ? Object.fromEntries(Object.entries(v).filter(([, x]) => x !== id))
    : v;

/** タブを、ワークスペース from から to へ移したときのこと（所属と並びは membership.ts の moveTabTo）。 */
export interface Moved {
  /** 移したページのタブの id。ターミナルのタブを移したときは null */
  tab: string | null;
  from: string;
  to: string;
  /** to で、移したタブを出すか（ターミナルのタブなら、to が覚えているページのタブを外す） */
  show: boolean;
  /** 移す前に to が出していたページのタブの id（覚えずに出していたものも。ターミナルのタブを出していれば undefined） */
  destShown?: string;
}

/**
 * タブを移したときの書き換え（#308）。
 * - from がそのタブを出していたなら、出すのをやめる（from は、ターミナルのタブを出す。無ければ、残りの最初のページのタブ）。
 * - show でなければ、to が出しているもの（destShown）を覚えさせて、変えない。覚えさせないと、ページのタブだけのワークスペースは
 *   「最初のページのタブ」か、入ってきたターミナルのタブを出すので、先頭に入れたタブ・移したターミナルのタブに替わってしまう。
 */
export function moveIn(v: Views, p: Moved): Views {
  const left =
    p.tab !== null && v[p.from] === p.tab ? showIn(v, p.from, null) : v;
  if (p.show) return showIn(left, p.to, p.tab);
  return p.destShown === undefined ? left : showIn(left, p.to, p.destShown);
}

/** createShownPages が返す持ち物。 */
export type ShownPagesOwner = ReturnType<typeof createShownPages>;
/** 出しているページのタブ。出すものを替えるのは、showChosen か showByRule（controller.ts）で、show は直に使わない。 */
export type ShownPages = Omit<ShownPagesOwner, "show">;

/** 出すものを指すのに要る分だけの、タブの中身。 */
export type Showable =
  | Pick<PageRef, "kind" | "id">
  | Pick<TermRef, "kind" | "target" | "ws">;

/**
 * ワークスペース gid で出すものを、中身 ref に替える関数を作る。ターミナルのタブなら、それを最後に使ったものにして、ページのタブを隠す。
 * 居る所も、キーの向きも変えない。
 */
export function contentShower(
  setGws: (f: (g: GwsState) => GwsState) => void,
  pages: Pick<ShownPagesOwner, "show">,
) {
  return (gid: string, ref: Showable): void =>
    batch(() => {
      if (ref.kind === "term")
        setGws((x) => setActiveTerm(x, ref.target, ref.ws));
      pages.show(gid, ref.kind === "term" ? null : ref);
    });
}

/** 出しているページのタブの持ち物を作る。 */
export function createShownPages(deps: {
  /** 記録の置き場。無ければ、覚えない（Detached Window） */
  store?: KeyValueStore;
  /** 内蔵ブラウザのタブ id があるか（記録だけが残っていて出せないものは、出さない） */
  hasBrowser: (id: string) => boolean;
}) {
  const [views, setViews] = createSignal<Views>({});
  const { hasBrowser, store } = deps;
  /** 前の起動で覚えた分のうち、まだ出していないもの（restore で views に入れる） */
  let held = loadViews(store);
  /** 出しているものを書き換えて、覚える。まだ出していない分も同じに書き換える（閉じたタブ・選び直したワークスペースの分を、あとで出さない） */
  function change(f: (v: Views) => Views): void {
    const was = untrack(views);
    const next = f(was);
    const rest = f(held);
    if (next === was && rest === held) return;
    held = rest;
    setViews(next);
    saveViews(store, { ...held, ...next });
  }
  const contentOf = (g: Gws): TabRef | undefined =>
    shownContent(g, views()[g.id], hasBrowser);
  return {
    views,
    hasBrowser,
    /** ワークスペース g が今出しているページのタブ。ターミナルのタブを出していれば undefined */
    pageOf: (g: Gws): PageRef | undefined =>
      shownPage(g, views()[g.id], hasBrowser),
    /** ワークスペース g が今出している中身（model.ts の shownContent）。今いるワークスペースのものは、controller.ts の shownContent で読む */
    contentOf,
    /** contentOf の key（refKey） */
    keyOf: (g: Gws): string | undefined => {
      const r = contentOf(g);
      return r && refKey(r);
    },
    /** ワークスペース gid で、ページのタブ ref を出す（null はターミナルのタブ）。出せないものなら、替えない */
    show(gid: string, ref: Pick<PageRef, "kind" | "id"> | null): void {
      if (ref?.kind === "browser" && !hasBrowser(ref.id)) return;
      change((v) => showIn(v, gid, ref && ref.id));
    },
    drop: (id: string): void => change((v) => dropIn(v, id)),
    move: (p: Moved): void => change((v) => moveIn(v, p)),
    /**
     * 前の起動で出していたページのタブを、それぞれのワークスペースで出す。2 回目からは何もしない。except は、今出しているもののままにする
     * ワークスペースの id（前の起動で出していたページは忘れる）
     */
    restore(except?: string): void {
      const was = except === undefined ? held : showIn(held, except, null);
      held = {};
      const next = { ...was, ...untrack(views) };
      setViews(next);
      saveViews(store, next);
    },
  };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  // node では solid-js が SSR 用の版に解決され、effect が動かないので、ブラウザ用の版に向ける

  describe("ワークスペースごとに出しているページのタブ", () => {
    it("出すものを替える。ターミナルのタブ（null）に戻せる。ほかのワークスペースは変えない", () => {
      const v = showIn({ g2: "d" }, "g1", "b");
      expect(v).toStrictEqual({ g1: "b", g2: "d" });
      expect(showIn(v, "g1", "b")).toBe(v);
      const back = showIn(v, "g1", null);
      expect(back).toStrictEqual({ g2: "d" });
      expect(showIn(back, "g1", null)).toBe(back);
    });

    it("閉じたタブを出していたワークスペースは、ターミナルのタブに戻る。出していなければそのまま", () => {
      const v = dropIn({ g1: "db1", g2: "d" }, "db1");
      expect(v).toStrictEqual({ g2: "d" });
      expect(dropIn(v, "db1")).toBe(v);
    });

    it("タブを別のワークスペースへ移したら、移動元は出すのをやめ、show のときだけ移動先で出す（#308）", () => {
      const v = { g1: "b" };
      const to = { from: "g1", to: "g2" };
      expect(moveIn(v, { ...to, tab: "b", show: true })).toStrictEqual({
        g2: "b",
      });
      expect(moveIn(v, { ...to, tab: "b", show: false })).toStrictEqual({});
      // 移動元が出していないタブを移しても、移動元の表示は変えない
      expect(moveIn(v, { ...to, tab: "a", show: false })).toBe(v);
    });

    it("出さずに移すときは、移動先が出していたページのタブを覚えさせる（覚えずに最初のタブを出していたワークスペースの先頭に入れても、出すタブが替わらない）", () => {
      const to = { from: "g1", to: "g2", show: false };
      for (const tab of ["a", null])
        expect(moveIn({}, { ...to, tab, destShown: "d" })).toStrictEqual({
          g2: "d",
        });
      // 移動先がターミナルのタブを出していた（destShown が無い）なら、何も覚えさせない
      const none = {};
      expect(moveIn(none, { ...to, tab: null })).toBe(none);
    });

    it("ターミナルのタブを移して出すときは、移動先が覚えているページのタブを外す。移動元の表示は変えない", () => {
      expect(
        moveIn(
          { g1: "b", g2: "d" },
          { tab: null, from: "g1", to: "g2", show: true },
        ),
      ).toStrictEqual({ g1: "b" });
    });

    it("記録だけが残っているブラウザのタブは出さない。ほかの種類は、あるかを確かめない", () => {
      const p = createShownPages({ hasBrowser: (id) => id === "b" });
      const g: Gws = {
        id: "g1",
        name: "",
        num: 1,
        tabs: [
          { kind: "term", target: "pc", ws: "w1", title: "" },
          { kind: "browser", id: "b" },
          { kind: "browser", id: "gone" },
          { kind: "empty", id: "e1" },
        ],
        term: { target: "pc", ws: "w1" },
      };
      p.show("g1", { kind: "browser", id: "gone" });
      expect(p.pageOf(g)).toBeUndefined();
      p.show("g1", { kind: "browser", id: "b" });
      expect(p.pageOf(g)?.id).toBe("b");
      p.show("g1", { kind: "empty", id: "e1" });
      expect(p.pageOf(g)?.id).toBe("e1");
      p.show("g1", null);
      expect(p.pageOf(g)).toBeUndefined();
    });
  });

  describe("出しているページのタブを、次の起動まで覚える", () => {
    const db = (id: string) => ({ kind: "db" as const, id });
    /** 記録 saved（JSON の文字）から始める。now は、今の記録 */
    const open = (saved: string | null) => {
      let raw = saved;
      const store = {
        getItem: (k: string) => (k === SHOWN_PAGES_KEY ? raw : null),
        setItem: (_: string, v: string) => void (raw = v),
      };
      const pages = createShownPages({ store, hasBrowser: () => true });
      return { pages, now: () => loadViews(store) };
    };

    it("無い・壊れている・形の違う記録は捨てる", () => {
      for (const v of [null, "", "{", "null", "[]", "1"])
        expect(open(v).now(), String(v)).toStrictEqual({});
      expect(open('{"g1":"a","g2":1}').now()).toStrictEqual({ g1: "a" });
    });

    it("restore するまでは出さないが、記録は残す。restore すると出す", () => {
      const { pages, now } = open('{"g1":"a","g2":"b"}');
      expect(pages.views()).toStrictEqual({});
      pages.show("g3", db("c"));
      expect(pages.views()).toStrictEqual({ g3: "c" });
      expect(now()).toStrictEqual({ g1: "a", g2: "b", g3: "c" });
      pages.restore();
      expect(pages.views()).toStrictEqual({ g1: "a", g2: "b", g3: "c" });
    });

    it("restore の前に選び直した・閉じたものと、except のワークスペースは、戻さない", () => {
      const { pages, now } = open('{"g1":"a","g2":"b","g3":"c","g4":"d"}');
      pages.show("g1", null);
      pages.drop("b");
      pages.restore("g3");
      expect(pages.views()).toStrictEqual({ g4: "d" });
      expect(now()).toStrictEqual({ g4: "d" });
      // 2 回目は何もしない
      pages.show("g4", null);
      pages.restore();
      expect(pages.views()).toStrictEqual({});
    });
  });
}
