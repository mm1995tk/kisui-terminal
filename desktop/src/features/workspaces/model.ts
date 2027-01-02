// 手元の GUI が持つワークスペース（#231）。DOM も Tauri も Solid も使わない。
//
// 各マシンの kisui serve が持つ「ワークスペース」（ターミナルのペイン・フォルダ・名前を持つもの）は、
// ここでは「ターミナルのタブ」1 つになる。GUI のワークスペースは、マシンをまたいで、ターミナルのタブと内蔵ブラウザのタブと
// DB のタブ（#347）と、まだ Pane の無い空のタブを束ねる。ターミナルのタブでないもの（ブラウザ・DB・空のタブ）を、ここでは「ページのタブ」と呼ぶ：
// 選ぶと、グリッドの場所すべてがそのタブの画面になる。ワークスペースごとにどのページのタブを出しているかは、
// shown_pages.ts の Views が、タブの id で持つ（ページのタブの id は、種類をまたいで重ならない。newDbTabId・newEmptyTabId）。
// ターミナルのタブは 1 つも無くてよい（ブラウザのタブだけのワークスペース。#257）。タブが 1 つも無くてもよい（空のワークスペース。#307）。
// 最後のタブを閉じても、ワークスペースは残す（名前・id・並び順を保つ）。並びから外すのは、ワークスペースを閉じる操作（removeGws）だけ。
// 覚えるもの：名前、サイドバーでの並び順（list の順）、中のタブとその並び順。再起動しても残す（saved_workspaces.ts）。
//
// 名前を付けていないワークスペースは「ws1」「ws2」の番号の名前で出す（names.ts）。番号は作ったときに空いている一番小さい番号で、閉じるまで変えない。
// どのワークスペースにも入っていないターミナルのタブ（記録が消えた・別の PC の GUI から作った・GUI のワークスペースの記録が無かった版から開いていた）は、
// 1 つにつき新しいワークスペースを 1 つ作って入れる（reconcile.ts）。

import type { WorkspaceId } from "../../infrastructure/rpc/protocol.ts";
import { type MixedTab } from "./mixed.ts";
import {
  browserKey,
  emptyKey,
  isTerm,
  refKey,
  type DbRef,
  type EmptyRef,
  type TabRef,
  type TermRef,
} from "./refs.ts";

export * from "./refs.ts";

/** ワークスペース 1 つ。 */
export interface Gws {
  id: string;
  /** ユーザーが付けた名前（無ければ ""。出すときは displayName） */
  name: string;
  /** 名前を付けていないときの番号（「ws1」の 1）。閉じるまで変えない */
  num: number;
  /** 中のタブ（開いた順。種類では分けない） */
  tabs: TabRef[];
  /** tabs のうち 2 つ以上を、1 つの Tab に並べているもの（mixed.ts）。無ければ省く */
  mixed?: MixedTab[];
  /** 最後に使っていたターミナルのタブ（無ければ最初のもの。ターミナルのタブが無いワークスペースには無い） */
  term?: { target: string; ws: WorkspaceId };
}

export interface GwsState {
  /** サイドバーの並び順 */
  list: Gws[];
}

/** ワークスペースが 1 つも無い、初めの状態。 */
export const EMPTY_GWS: GwsState = { list: [] };

/** 新しい DB のタブの id（ブラウザのタブの id（newTabId。"t" で始まる）と重ならないよう、"db" で始める）。 */
export function newDbTabId(random: () => number = Math.random): string {
  let s = "db";
  for (let i = 0; i < 12; i++) s += Math.floor(random() * 36).toString(36);
  return s;
}

/** 新しい空のタブの id（ブラウザのタブ（"t"）・DB のタブ（"db"）の id と重ならないよう、"e" で始める）。 */
export function newEmptyTabId(random: () => number = Math.random): string {
  let s = "e";
  for (let i = 0; i < 12; i++) s += Math.floor(random() * 36).toString(36);
  return s;
}

export const sameTerm = (r: TabRef, target: string, ws: WorkspaceId) =>
  isTerm(r) && r.target === target && r.ws === ws;

/** 空いている一番小さい番号（1 から）。 */
export function freeNum(list: readonly Pick<Gws, "num">[]): number {
  const used = new Set(list.map((g) => g.num));
  let n = 1;
  while (used.has(n)) n++;
  return n;
}

/** 新しいワークスペースの id。 */
export function newGwsId(random: () => number = Math.random): string {
  let s = "g";
  for (let i = 0; i < 10; i++) s += Math.floor(random() * 36).toString(36);
  return s;
}

/**
 * ワークスペースの id の形（newGwsId が振る、"g" と英数字 10 字）か。`kisui pane open --workspace` は、この形の値を id として
 * 探すので、ワークスペースの名前には使えない（gwsNameErrorText）。
 */
export const isGwsIdLike = (s: string): boolean => /^g[0-9a-z]{10}$/.test(s);

/** ターミナルのタブが入っているワークスペース。 */
export function gwsOfTerm(
  s: GwsState,
  target: string,
  ws: WorkspaceId,
): Gws | undefined {
  return s.list.find((g) => g.tabs.some((r) => sameTerm(r, target, ws)));
}

/** ブラウザのタブが入っているワークスペース。 */
export function gwsOfBrowser(s: GwsState, id: string): Gws | undefined {
  return s.list.find((g) =>
    g.tabs.some((r) => r.kind === "browser" && r.id === id),
  );
}

/** ワークスペースの、ターミナルのタブ。 */
export function termsOf(g: Gws): TermRef[] {
  return g.tabs.filter(isTerm);
}

/**
 * ターミナルのタブ 1 つだけを持つ新しいワークスペースを、並びの一番下に足す。
 * そのタブがもうどこかのワークスペースにあれば、そのまま返す。
 */
export function addWorkspace(
  s: GwsState,
  target: string,
  ws: WorkspaceId,
  title = "",
  id: string = newGwsId(),
): GwsState {
  if (gwsOfTerm(s, target, ws)) return s;
  const g: Gws = {
    id,
    name: "",
    num: freeNum(s.list),
    tabs: [{ kind: "term", target, ws, title }],
    term: { target, ws },
  };
  return { list: [...s.list, g] };
}

/** ワークスペース id だけを f で変えた記録。f が同じものを返せば、同じ記録。 */
export function update(s: GwsState, id: string, f: (g: Gws) => Gws): GwsState {
  const i = s.list.findIndex((g) => g.id === id);
  if (i < 0) return s;
  const next = f(s.list[i]);
  if (next === s.list[i]) return s;
  const list = s.list.slice();
  list[i] = next;
  return { list };
}

/** 名前を付ける。空にすると、番号の名前に戻る。 */
export function rename(s: GwsState, id: string, name: string): GwsState {
  const n = name.trim();
  return update(s, id, (g) => (g.name === n ? g : { ...g, name: n }));
}

/** ワークスペースを 1 つ上・下へ動かす。端では null。 */
export function move(
  s: GwsState,
  id: string,
  dir: "up" | "down",
): GwsState | null {
  const i = s.list.findIndex((g) => g.id === id);
  const j = dir === "up" ? i - 1 : i + 1;
  if (i < 0 || j < 0 || j >= s.list.length) return null;
  const list = s.list.slice();
  [list[i], list[j]] = [list[j], list[i]];
  return { list };
}

/**
 * 並びの中の 1 つを取り出して、beforeAt が指す位置へ入れ直す（無ければ一番後ろ）。
 * 動かさなかったときは同じ配列を返す（呼ぶ側が「変わらなかった」と分かる）。
 */
function placeBefore<T>(
  list: readonly T[],
  from: number,
  beforeAt: (rest: readonly T[]) => number,
): readonly T[] {
  const rest = list.filter((_, i) => i !== from);
  const to = beforeAt(rest);
  const out = rest.slice();
  out.splice(to < 0 ? rest.length : to, 0, list[from]);
  return out.every((x, i) => x === list[i]) ? list : out;
}

/**
 * ワークスペースを、before のワークスペースのすぐ前へ動かす（ドラッグの落とし先。before が null なら一番後ろ）。
 * マシンに関係なく 1 列の中で動かせる。動かさなかったとき（もう、そこにいる・id が無い）は null。
 */
export function moveBefore(
  s: GwsState,
  id: string,
  before: string | null,
): GwsState | null {
  const i = s.list.findIndex((g) => g.id === id);
  if (i < 0 || id === before) return null;
  const list = placeBefore(s.list, i, (rest) =>
    rest.findIndex((g) => g.id === before),
  );
  return list === s.list ? null : { list: list.slice() };
}

/** タブ key（refKey）が入っているワークスペース。 */
export function gwsOfTab(s: GwsState, key: string): Gws | undefined {
  return s.list.find((g) => g.tabs.some((r) => refKey(r) === key));
}

/** 最後に使っていたターミナルのタブを覚える。 */
export function setActiveTerm(
  s: GwsState,
  target: string,
  ws: WorkspaceId,
): GwsState {
  const g = gwsOfTerm(s, target, ws);
  if (!g) return s;
  if (g.term?.target === target && g.term.ws === ws) return s;
  return update(s, g.id, (x) => ({ ...x, term: { target, ws } }));
}

/**
 * ブラウザのタブ 1 つだけを持つ新しいワークスペースを、並びの一番下に足す（ターミナルのタブは無い。#257）。
 * そのタブがもうどこかのワークスペースにあれば、そのまま返す。
 */
export function addBrowserWorkspace(
  s: GwsState,
  tab: string,
  id: string = newGwsId(),
): GwsState {
  if (gwsOfBrowser(s, tab)) return s;
  const g: Gws = {
    id,
    name: "",
    num: freeNum(s.list),
    tabs: [{ kind: "browser", id: tab }],
  };
  return { list: [...s.list, g] };
}

/**
 * タブの無い空のワークスペースを、並びの一番下に足す（Workspace switcher の `n`。#330）。name は付ける名前（空なら番号の名前）。
 * 名前の決まりの検査は呼んだ側（nameErrorText）。
 */
export function addEmptyWorkspace(
  s: GwsState,
  name = "",
  id: string = newGwsId(),
): GwsState {
  const g: Gws = { id, name: name.trim(), num: freeNum(s.list), tabs: [] };
  return { list: [...s.list, g] };
}

/** 空のタブ id の記録。無ければ undefined。 */
export function emptyTabOf(s: GwsState, id: string): EmptyRef | undefined {
  for (const g of s.list)
    for (const r of g.tabs) if (r.kind === "empty" && r.id === id) return r;
  return undefined;
}

/** 空のタブ id の Pane を作るマシンを target にする。 */
export function setEmptyTarget(
  s: GwsState,
  id: string,
  target: string,
): GwsState {
  const g = gwsOfTab(s, emptyKey(id));
  if (!g || emptyTabOf(s, id)?.target === target) return s;
  return update(s, g.id, (x) => ({
    ...x,
    tabs: x.tabs.map((r) =>
      r.kind === "empty" && r.id === id ? { ...r, target } : r,
    ),
  }));
}

/** 記録にある DB のタブ全部（ワークスペースの並び・タブの並びの順）。 */
export function dbTabsOf(s: GwsState): DbRef[] {
  return s.list.flatMap((g) =>
    g.tabs.filter((r): r is DbRef => r.kind === "db"),
  );
}

/**
 * ワークスペースを並びから外す（ワークスペースを閉じる操作。中のタブを閉じるのは呼ぶ側）。
 * 空のワークスペースも、これでだけ外れる（#307）。id が無ければ、そのまま返す。
 */
export function removeGws(s: GwsState, id: string): GwsState {
  const list = s.list.filter((g) => g.id !== id);
  return list.length === s.list.length ? s : { list };
}

/** ページのタブ（ブラウザ・DB・空のタブ。key は refKey）に名前を付ける。空にすると、自動の名前（ページの題・接続の名前など）に戻る。 */
export function renamePage(s: GwsState, key: string, name: string): GwsState {
  const g = gwsOfTab(s, key);
  if (!g) return s;
  const n = name.trim();
  return update(s, g.id, (x) => ({
    ...x,
    tabs: x.tabs.map((r) => {
      if (r.kind === "term" || refKey(r) !== key || (r.name ?? "") === n)
        return r;
      const { name: _, ...rest } = r;
      return n ? { ...rest, name: n } : rest;
    }),
  }));
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { dbKey } = await import("./refs.ts");
  const { gwsOf, key, order, tab, workspaces } =
    await import("../../../tests/support/workspaces.ts");

  /** g1 は a の w1 と b の w2、g2 は a の w3。 */
  const two = () => workspaces({ g1: ["a:w1", "b:w2"], g2: ["a:w3"] });
  const nums = (s: GwsState) => s.list.map((g) => g.num);

  describe("ワークスペースを作る・外す", () => {
    it("並びの一番下に足す。中のタブがもうどこかにあれば、足さない", () => {
      const a = addWorkspace(two(), "b", "w9", "新", "g3");
      expect(order(a)).toStrictEqual(["g1 a:w1 b:w2", "g2 a:w3", "g3 b:w9"]);
      expect(gwsOf(a, "g3")).toMatchObject({
        tabs: [{ title: "新" }],
        term: { target: "b", ws: "w9" },
      });
      expect(addWorkspace(a, "b", "w2")).toBe(a);

      const b = addBrowserWorkspace(two(), "t1", "g3");
      expect(order(b)[2]).toBe("g3 page:t1");
      expect(addBrowserWorkspace(b, "t1")).toBe(b);

      const c = addEmptyWorkspace(two(), "  docs ", "g3");
      expect(order(c)[2]).toBe("g3");
      expect(gwsOf(c, "g3").name).toBe("docs");
    });

    it("番号は、作ったときに空いている一番小さい番号。閉じるまで変えない", () => {
      const s = removeGws(addEmptyWorkspace(two(), "", "g3"), "g1");
      expect(nums(s)).toStrictEqual([2, 3]);
      expect(nums(addEmptyWorkspace(s))).toStrictEqual([2, 3, 1]);
      expect(nums(addWorkspace(s, "a", "w4"))).toStrictEqual([2, 3, 1]);
      expect(nums(rename(s, "g2", "x"))).toStrictEqual([2, 3]);
    });

    it("外すのは、その id のワークスペースだけ。無い id なら、そのまま", () => {
      const s = workspaces({ g1: ["a:w1"], g2: [] });
      expect(order(removeGws(s, "g2"))).toStrictEqual(["g1 a:w1"]);
      expect(order(removeGws(s, "g1"))).toStrictEqual(["g2"]);
      expect(removeGws(s, "nope")).toBe(s);
    });

    it("タブの id は、種類をまたいで重ならない（始まりの字が違う。ブラウザのタブは t）", () => {
      expect(newDbTabId(() => 0.5)).toMatch(/^db[0-9a-z]{12}$/);
      expect(newEmptyTabId(() => 0.5)).toMatch(/^e[0-9a-z]{12}$/);
      expect(dbKey("x")).not.toBe(browserKey("x"));
    });

    it("isGwsIdLike は、newGwsId の id の形だけ", () => {
      expect(isGwsIdLike(newGwsId())).toBe(true);
      for (const s of ["ws1", "g123", "gABCDEFGHIJ"])
        expect(isGwsIdLike(s), s).toBe(false);
    });
  });

  describe("並びと名前", () => {
    const three = () => workspaces({ g1: [], g2: [], g3: [] });

    it("1 つ上・下へ動かす。端と、無い id では null", () => {
      expect(order(move(three(), "g1", "down")!)).toStrictEqual([
        "g2",
        "g1",
        "g3",
      ]);
      expect(order(move(three(), "g3", "up")!)).toStrictEqual([
        "g1",
        "g3",
        "g2",
      ]);
      expect(move(three(), "g1", "up")).toBeNull();
      expect(move(three(), "g3", "down")).toBeNull();
      expect(move(three(), "nope", "up")).toBeNull();
    });

    it.each([
      ["g3", "g1", "g3 g1 g2"],
      ["g1", "g3", "g2 g1 g3"],
      ["g1", null, "g2 g3 g1"],
      // 今の場所・自分の前・無い id
      ["g1", "g2", undefined],
      ["g3", null, undefined],
      ["g2", "g2", undefined],
      ["nope", "g1", undefined],
    ])(
      "%s を %s の前へ落とす（null は一番後ろ）：%s（動かなければ null）",
      (id, before, want) => {
        const s = moveBefore(three(), id, before);
        expect(s ? order(s).join(" ") : undefined).toBe(want);
      },
    );

    it("ワークスペースの名前は、前後の空白を落として付ける。変わらなければ同じ記録", () => {
      const s = rename(two(), "g1", "  調査 ");
      expect(gwsOf(s, "g1").name).toBe("調査");
      expect(rename(s, "g1", "調査")).toBe(s);
      expect(rename(s, "nope", "x")).toBe(s);
      expect(gwsOf(rename(s, "g1", " "), "g1").name).toBe("");
    });

    it("ページのタブは、どの種類にも名前を付けられる。空にすると、名前を外す", () => {
      const shorts = ["page:t1", "db:d1", "empty:e1"];
      for (const short of shorts) {
        const s = renamePage(workspaces({ g1: shorts }), key(short), " メモ ");
        expect(gwsOf(s, "g1").tabs).toStrictEqual(
          shorts.map((x) =>
            x === short ? { ...tab(x), name: "メモ" } : tab(x),
          ),
        );
        expect(renamePage(s, key(short), "  ")).toStrictEqual(
          workspaces({ g1: shorts }),
        );
      }
      const s = two();
      expect(renamePage(s, key("page:none"), "x")).toBe(s);
    });
  });

  describe("中のタブを探す・覚える", () => {
    it("タブの入っているワークスペースを探す", () => {
      const s = workspaces({ g1: ["a:w1", "db:d1"], g2: ["page:t1", "db:d2"] });
      expect(gwsOfTerm(s, "a", "w1")?.id).toBe("g1");
      expect(gwsOfTerm(s, "b", "w1")).toBeUndefined();
      expect(gwsOfBrowser(s, "t1")?.id).toBe("g2");
      expect(gwsOfBrowser(s, "d1")).toBeUndefined();
      expect(gwsOfTab(s, key("db:d1"))?.id).toBe("g1");
      expect(dbTabsOf(s).map((r) => r.id)).toStrictEqual(["d1", "d2"]);
    });

    it("最後に使っていたターミナルのタブを覚える。変わらない・無いタブなら、同じ記録", () => {
      const s = setActiveTerm(two(), "b", "w2");
      expect(gwsOf(s, "g1").term).toStrictEqual({ target: "b", ws: "w2" });
      expect(setActiveTerm(s, "b", "w2")).toBe(s);
      expect(setActiveTerm(s, "zz", "w2")).toBe(s);
    });

    it("空のタブに、Pane を作るマシンを覚える", () => {
      const s = setEmptyTarget(
        workspaces({ g1: ["empty:e1", "empty:e2"] }),
        "e1",
        "dev",
      );
      expect(emptyTabOf(s, "e1")?.target).toBe("dev");
      expect(emptyTabOf(s, "e2")).toStrictEqual(tab("empty:e2"));
      expect(emptyTabOf(s, "e9")).toBeUndefined();
      expect(setEmptyTarget(s, "e1", "dev")).toBe(s);
      expect(setEmptyTarget(s, "e9", "dev")).toBe(s);
    });
  });
}
