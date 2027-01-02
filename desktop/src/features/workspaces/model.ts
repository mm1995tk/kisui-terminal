// 手元の GUI が持つワークスペース（#231）。DOM も Tauri も Solid も使わない。
//
// 各マシンの kisui serve が持つ「ワークスペース」（ターミナルのペイン・フォルダ・名前を持つもの）は、
// ここでは「ターミナルのタブ」1 つになる。GUI のワークスペースは、マシンをまたいで、ターミナルのタブと内蔵ブラウザのタブと
// DB のタブ（#347）と、まだ Pane の無い空のタブを束ねる。ターミナルのタブでないもの（ブラウザ・DB・空のタブ）を、ここでは「ページのタブ」と呼ぶ：
// 選ぶと、グリッドの場所すべてがそのタブの画面になる。ワークスペースごとにどのページのタブを出しているかは、
// shownPages.ts の Views が、タブの id で持つ（ページのタブの id は、種類をまたいで重ならない。newDbTabId・newEmptyTabId）。
// ターミナルのタブは 1 つも無くてよい（ブラウザのタブだけのワークスペース。#257）。タブが 1 つも無くてもよい（空のワークスペース。#307）。
// 最後のタブを閉じても、ワークスペースは残す（名前・id・並び順を保つ）。並びから外すのは、ワークスペースを閉じる操作（removeGws）だけ。
// 覚えるもの：名前、サイドバーでの並び順（list の順）、中のタブとその並び順。再起動しても残す（置き場は webview の localStorage）。
//
// 名前を付けていないワークスペースは「ws1」「ws2」の番号の名前で出す。番号は作ったときに空いている一番小さい番号で、閉じるまで変えない。
// どのワークスペースにも入っていないターミナルのタブ（記録が消えた・別の PC の GUI から作った・GUI のワークスペースの記録が無かった版から開いていた）は、
// 1 つにつき新しいワークスペースを 1 つ作って入れる（membership.ts の reconcile）。

import { T } from "../../i18n/index.ts";
import type { GwsTab, WorkspaceId } from "../../infrastructure/rpc/protocol.ts";
import type { KeyValueStore } from "../keyValueStore.ts";
import { parseMixed, type MixedTab } from "./mixed.ts";
import {
  browserKey,
  emptyKey,
  isTerm,
  refKey,
  type DbRef,
  type EmptyRef,
  type PageRef,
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

/** localStorage のキー。 */
export const GWS_KEY = "kisui-terminal.guiWorkspaces";

/** 画面に出す名前。付けていなければ「ws1」。 */
export const displayName = (g: Pick<Gws, "name" | "num">): string =>
  g.name || autoName(g.num);

/** 名前を付けていないときの名前。 */
export const autoName = (num: number): string => `ws${num}`;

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

/** 画面に出す名前（displayName）が name（前後の空白は落とす）のワークスペース（並びの順。`kisui pane open --workspace`）。 */
export function gwsByName(s: GwsState, name: string): Gws[] {
  const n = name.trim();
  return n === "" ? [] : s.list.filter((g) => displayName(g) === n);
}

/**
 * `kisui pane open --workspace` の値 ref（前後の空白は落とす）が指すワークスペース（並びの順）。id の形（isGwsIdLike）で、
 * その id のワークスペースがあれば、それ 1 つ。そうでなければ、画面に出す名前が ref のもの（gwsByName）：id の形の名前を
 * 付けられなくする前（#502）に付けた名前のワークスペースも、今までどおり名前で指せる。
 */
export function gwsByRef(s: GwsState, ref: string): Gws[] {
  const r = ref.trim();
  const byId = isGwsIdLike(r) ? s.list.find((g) => g.id === r) : undefined;
  return byId ? [byId] : gwsByName(s, r);
}

/**
 * マシン target のターミナルのタブ ids（そのマシンの kisui serve のワークスペース）それぞれが入っているワークスペースの
 * id と画面に出す名前（gws.set でそのマシンに知らせる中身。ids の順）。どのワークスペースにも入っていないタブは載せない。
 */
export function gwsTabsOf(
  s: GwsState,
  target: string,
  ids: readonly WorkspaceId[],
): GwsTab[] {
  const out: GwsTab[] = [];
  for (const ws of ids) {
    const g = gwsOfTerm(s, target, ws);
    if (g) out.push({ workspaceId: ws, id: g.id, name: displayName(g) });
  }
  return out;
}

/** ブラウザのタブが入っているワークスペース。 */
export function gwsOfBrowser(s: GwsState, id: string): Gws | undefined {
  return s.list.find((g) =>
    g.tabs.some((r) => r.kind === "browser" && r.id === id),
  );
}

/** DB のタブが入っているワークスペース。 */
export function gwsOfDb(s: GwsState, id: string): Gws | undefined {
  return s.list.find((g) => g.tabs.some((r) => r.kind === "db" && r.id === id));
}

/** ワークスペースの、ターミナルのタブ。 */
export function termsOf(g: Gws): TermRef[] {
  return g.tabs.filter(isTerm);
}

/**
 * ワークスペースが今出すターミナルのタブ。focus（GUI のフォーカス）がこのワークスペースのタブならそれ、
 * そうでなければ最後に使っていたもの、無ければ最初のもの。ターミナルのタブが 1 つも無いワークスペースは undefined。
 * up を渡すと、フォーカスのタブでないとき、そのマシンがつながっていなければ（up が false）、つながっているマシンの最初のタブを選び直す
 * （つながっているタブも持つワークスペースに、移れなくなるのを避ける）。つながっているタブが無ければ、そのまま。
 */
export function repTerm(
  g: Gws,
  focus?: { target: string; id: WorkspaceId } | null,
  up?: (target: string) => boolean,
): TermRef | undefined {
  const terms = termsOf(g);
  if (terms.length === 0) return undefined;
  const find = (target: string, ws: WorkspaceId) =>
    terms.find((r) => r.target === target && r.ws === ws);
  const focused = focus ? find(focus.target, focus.id) : undefined;
  if (focused) return focused;
  const last =
    (g.term ? find(g.term.target, g.term.ws) : undefined) ?? terms[0];
  if (!up || up(last.target)) return last;
  return terms.find((r) => up(r.target)) ?? last;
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

/**
 * ワークスペース g が今出している中身。ページのタブを出していればそれ（shownPage）、そうでなければ最後に使ったターミナルのタブ（repTerm）。
 * タブが無ければ undefined。引数は shownPage と同じ。種類の違う Pane を並べた Tab では、キーを向けている Pane の中身。
 */
export const shownContent = (
  g: Gws,
  view: string | undefined,
  hasBrowser: (id: string) => boolean,
): TabRef | undefined => shownPage(g, view, hasBrowser) ?? repTerm(g);

/**
 * サイドバーに出ているタブ（タブの操作のコマンドが数える並び。tab.nth・tab.move）。ブラウザのタブのほかは全部。
 * ブラウザのタブは、タブがまだあるもの（hasBrowser）だけ（内蔵ブラウザを無効にしたあとも記録は残るが、サイドバーには出ない）。
 */
export function visibleTabs(
  g: Gws,
  hasBrowser: (id: string) => boolean,
): TabRef[] {
  return g.tabs.filter((r) => r.kind !== "browser" || hasBrowser(r.id));
}

/**
 * tab.step で移れるタブ。visibleTabs のうち、つながっていないマシンのターミナルのタブ（移れず、止まってしまう）を除く。
 * 今のタブ cur は、つながっていなくても残す（そこから数えるため）。
 */
export function steppableTabs(
  visible: readonly TabRef[],
  up: (target: string) => boolean,
  cur: string,
): TabRef[] {
  return visible.filter(
    (r) => r.kind !== "term" || up(r.target) || refKey(r) === cur,
  );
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
 * ワークスペース g が今出しているページのタブ（ブラウザ・DB・空のタブのどれか）。view は、ワークスペースが出すと覚えているページのタブの id
 * （shownPages.ts の Views）。ターミナルのタブを出していれば undefined。ターミナルのタブが無いワークスペースは、いつもページのタブを出す
 * （view のタブが無ければ、並びで最初のページのタブ）。hasBrowser は、そのブラウザのタブがまだあるか（ほかのページのタブは、記録にあればある）。
 * 画面に出すページ（apps/browser/ui/features/pages.ts・apps/db-client/ui/features/controller.ts）とサイドバーで強調する行（features/workspaces/rows.ts）は、どれもこれで決める。
 */
export function shownPage(
  g: Gws,
  view: string | undefined,
  hasBrowser: (id: string) => boolean,
): PageRef | undefined {
  const pages = g.tabs.filter(
    (r): r is PageRef =>
      r.kind === "db" ||
      r.kind === "empty" ||
      (r.kind === "browser" && hasBrowser(r.id)),
  );
  const v = view === undefined ? undefined : pages.find((r) => r.id === view);
  if (v) return v;
  if (termsOf(g).length > 0) return undefined;
  return pages[0];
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
export function parseGws(v: unknown): GwsState {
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

/** ブラウザのタブに名前を付ける。空にすると、ページの題に戻る。 */
export function renameBrowser(
  s: GwsState,
  tab: string,
  name: string,
): GwsState {
  return renamePage(s, browserKey(tab), name);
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

/** 名前の長さの上限（文字数。kisui serve のペインの名前と同じ）。 */
export const MAX_NAME = 100;

/** 名前を付けられない理由。付けられるなら undefined。 */
export function nameError(name: string): "too_long" | "control" | undefined {
  const n = name.trim();
  if ([...n].length > MAX_NAME) return "too_long";
  // eslint-disable-next-line no-control-regex
  if (/[\u0000-\u001f\u007f]/.test(n)) return "control";
  return undefined;
}

/** nameError の理由を、名前の入力欄に出す文にする。付けられる名前なら undefined。 */
export function nameErrorText(name: string): string | undefined {
  switch (nameError(name)) {
    case "too_long":
      return T("rename.err.tooLongMax", { max: MAX_NAME });
    case "control":
      return T("rename.err.control");
    default:
      return undefined;
  }
}

/**
 * ワークスペースの名前を付けられない理由を、名前の入力欄に出す文にする。付けられる名前なら undefined。
 * タブの名前の決まり（nameErrorText）に加えて、ワークスペースの id の形（isGwsIdLike）を断る：`kisui pane open --workspace` が
 * id として探す形なので、名前に使うと、名前で指せなくなる（kisui serve がペインの名前に id の形を断るのと同じ）。
 */
export function gwsNameErrorText(name: string): string | undefined {
  const n = name.trim();
  return (
    nameErrorText(n) ??
    (isGwsIdLike(n) ? T("rename.err.likeWorkspaceId", { name: n }) : undefined)
  );
}

/**
 * ワークスペース g に足すブラウザのタブの「開いたところ」（タブが覚えるマシンとワークスペース。リモートの localhost の中継に使う）。
 * ターミナルのタブがあれば、最後に使ったそのタブ（今いるワークスペースなら、出しているもの）。
 * 無ければ（ブラウザのタブだけ #257・空 #307）、中のブラウザのタブ（browserTabs のうち g のもの）と同じマシンか fallback のマシンと、空のワークスペース。
 * ほかのワークスペースのタブを元にすることは無い（そうすると、整理がタブをそのワークスペースへ入れてしまう）。
 */
export function browserOriginOf(
  g: Gws,
  browserTabs: readonly { id: string; target: string }[],
  fallback: string,
): { target: string; ws: WorkspaceId } {
  const rep = repTerm(g);
  if (rep) return { target: rep.target, ws: rep.ws };
  const own = browserTabs.find((t) =>
    g.tabs.some((r) => r.kind === "browser" && r.id === t.id),
  );
  return { target: own?.target ?? fallback, ws: "" };
}

/**
 * サイドバーの行に出ないワークスペースか。内蔵ブラウザを使わない（browser が false）ときの、ターミナルのタブも DB のタブも無く、
 * ブラウザのタブの記録を持つもの（記録は残し、有効に戻せばまた出る）。タブが 1 つも無い空のワークスペースは出る（#307）。
 * そこへは移らず、居る間にそうなったら（最後のターミナルのタブを閉じた）隣のワークスペースへ移る。
 */
export function hiddenGws(g: Gws, browser: boolean): boolean {
  return (
    !browser && g.tabs.length > 0 && g.tabs.every((r) => r.kind === "browser")
  );
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { moveIn } = await import("./shownPages.ts");
  const {
    addPage,
    addTerm,
    dropTab,
    moveTabBefore,
    moveTabStep,
    moveTabTo,
    reconcile,
  } = await import("./membership.ts");
  const { dbKey } = await import("./refs.ts");
  const { dbLabel } = await import("./refs.ts");
  const { dbRefLabel } = await import("./refs.ts");
  const { dbRefParams } = await import("./refs.ts");
  const { termKey } = await import("./refs.ts");

  const term = (target: string, ws: string, title = ws) =>
    ({ kind: "term", target, ws, title }) as const;
  const ids = (s: GwsState) => s.list.map((g) => g.id);
  const nums = (s: GwsState) => s.list.map((g) => g.num);
  const list = (...ws: string[]) => ws.map((id) => ({ id, title: id }));

  /** 番号 1・2 の 2 つのワークスペース（g1 は a の w1 と b の w2、g2 は a の w3）。 */
  function two(): GwsState {
    let s = addWorkspace(EMPTY_GWS, "a", "w1", "w1", "g1");
    s = {
      list: [{ ...s.list[0], tabs: [...s.list[0].tabs, term("b", "w2")] }],
    };
    return addWorkspace(s, "a", "w3", "w3", "g2");
  }

  describe("番号の名前", () => {
    it("名前を付けていなければ ws1・ws2…、付ければその名前、空にすれば番号の名前に戻る", () => {
      let s = two();
      expect(s.list.map(displayName)).toStrictEqual(["ws1", "ws2"]);
      s = rename(s, "g1", "  調査 ");
      expect(displayName(s.list[0])).toBe("調査");
      s = rename(s, "g1", "");
      expect(displayName(s.list[0])).toBe("ws1");
      expect(autoName(7)).toBe("ws7");
      expect(rename(s, "g1", "")).toBe(s);
      expect(rename(s, "nope", "x")).toBe(s);
    });

    it("番号は、作ったときに空いている一番小さい番号。閉じるまで変えない", () => {
      let s = two();
      expect(freeNum(s.list)).toBe(3);
      // 1 番のタブが全部閉じても、1 番は空のまま残る（#307）
      s = reconcile(s, {
        lists: { a: list("w3"), b: list() },
      }).state;
      expect(nums(s)).toStrictEqual([1, 2]);
      expect(s.list[0].tabs).toStrictEqual([]);
      // 1 番を閉じたら、次に作るワークスペースが 1 番になる。2 番は変わらない
      s = removeGws(s, "g1");
      expect(nums(s)).toStrictEqual([2]);
      s = addWorkspace(s, "a", "w4");
      expect(nums(s)).toStrictEqual([2, 1]);
      // 名前を付けても、番号は変わらない
      s = rename(s, "g2", "x");
      expect(nums(s)).toStrictEqual([2, 1]);
    });

    it("名前に付けられない理由", () => {
      expect(nameError("a".repeat(100))).toBeUndefined();
      expect(nameError("a".repeat(101))).toBe("too_long");
      expect(nameError("a\nb")).toBe("control");
      expect(nameError("")).toBeUndefined();
    });
  });

  describe("ワークスペースの操作", () => {
    it("ターミナルのタブを、ワークスペースの一番後ろに足して、最後に使ったタブにする", () => {
      const s = addTerm(two(), "g2", "b", "w9", "新");
      expect(s.list[1].tabs).toStrictEqual([
        term("a", "w3"),
        term("b", "w9", "新"),
      ]);
      expect(s.list[1].term).toStrictEqual({ target: "b", ws: "w9" });
      expect(addTerm(s, "g2", "b", "w9")).toBe(s); // もう入っている
      expect(addTerm(s, "nope", "b", "w8")).toBe(s);
    });

    it("activate が false なら、最後に使っていたタブを変えない（ほかにターミナルのタブが無ければ、足したタブ。kisui pane open）", () => {
      const s = addTerm(two(), "g2", "b", "w9", "", false);
      expect(s.list[1].tabs).toStrictEqual([
        term("a", "w3"),
        term("b", "w9", ""),
      ]);
      expect(s.list[1].term).toStrictEqual({ target: "a", ws: "w3" });
      const e = addTerm(
        addEmptyWorkspace(two(), "", "g3"),
        "g3",
        "b",
        "w9",
        "",
        false,
      );
      expect(e.list[2].term).toStrictEqual({ target: "b", ws: "w9" });
    });

    it("画面に出す名前でワークスペースを探す（kisui pane open --workspace）", () => {
      let s = rename(two(), "g1", "review");
      expect(gwsByName(s, " review ").map((g) => g.id)).toStrictEqual(["g1"]);
      expect(gwsByName(s, "ws2").map((g) => g.id)).toStrictEqual(["g2"]);
      expect(gwsByName(s, "ws1")).toStrictEqual([]);
      expect(gwsByName(s, "")).toStrictEqual([]);
      s = rename(s, "g2", "review");
      expect(gwsByName(s, "review").map((g) => g.id)).toStrictEqual([
        "g1",
        "g2",
      ]);
    });

    it("作った直後に別のワークスペースとして入っていたら、そこから移す（空になれば並びから外す）", () => {
      const s = addTerm(
        addWorkspace(two(), "b", "w9", "w9", "g3"),
        "g1",
        "b",
        "w9",
      );
      expect(ids(s)).toStrictEqual(["g1", "g2"]);
      expect(gwsOfTerm(s, "b", "w9")?.id).toBe("g1");
    });

    it("知らせが返事より先に届く順（孤児として入る → 移す → 一覧から消える → 整理）で、閉じたタブの行が残らない", () => {
      // 知らせが先：整理は印なしで走り、新しいタブが別のワークスペースとして入る
      const lists = { b: [...list("w2"), { id: "w9", title: "新" }] };
      let s = reconcile(two(), { lists, keep: new Set() }).state;
      const orphan = gwsOfTerm(s, "b", "w9");
      expect(orphan && !["g1", "g2"].includes(orphan.id)).toBeTruthy();
      // 返事：addTerm が元のワークスペースへ移す。名前は引き継ぐ
      s = addTerm(s, "g1", "b", "w9");
      expect(ids(s)).toStrictEqual(["g1", "g2"]);
      expect(s.list[0].tabs.at(-1)).toStrictEqual(term("b", "w9", "新"));
      // 閉じた知らせ：印を付けていなければ、行は消える
      s = reconcile(s, { lists: { b: list("w2") }, keep: new Set() }).state;
      expect(gwsOfTerm(s, "b", "w9")).toBeUndefined();
      expect(ids(s)).toStrictEqual(["g1", "g2"]);
    });

    it("ターミナルのタブがもうどこかにあれば、足さない", () => {
      const s = two();
      expect(addWorkspace(s, "b", "w2")).toBe(s);
      expect(gwsOfTerm(s, "b", "w2")?.id).toBe("g1");
      expect(gwsOfTerm(s, "b", "nope")).toBeUndefined();
    });

    it("1 つ上・下へ動かす。端では動かさない", () => {
      const s = two();
      expect(ids(move(s, "g1", "down")!)).toStrictEqual(["g2", "g1"]);
      expect(ids(move(s, "g2", "up")!)).toStrictEqual(["g2", "g1"]);
      expect(move(s, "g1", "up")).toBeNull();
      expect(move(s, "g2", "down")).toBeNull();
      expect(move(s, "nope", "up")).toBeNull();
    });

    it("最後に使っていたターミナルのタブを覚え、帯が出すタブはフォーカスのタブ、無ければそれ、無ければ最初", () => {
      let s = two();
      const g = () => s.list[0];
      expect(repTerm(g())?.ws).toBe("w1");
      expect(repTerm(g(), { target: "b", id: "w2" })?.ws).toBe("w2");
      expect(repTerm(g(), { target: "b", id: "other" })?.ws).toBe("w1");
      s = setActiveTerm(s, "b", "w2");
      expect(repTerm(g())?.ws).toBe("w2");
      // 最後に使ったタブのマシンが切れていれば、つながっているマシンのタブにする。どれも切れていればそのまま
      expect(repTerm(g(), null, (t) => t === "a")?.ws).toBe("w1");
      expect(repTerm(g(), null, () => false)?.ws).toBe("w2");
      expect(repTerm(g(), { target: "b", id: "w2" }, () => false)?.ws).toBe(
        "w2",
      );
      expect(setActiveTerm(s, "b", "w2")).toBe(s);
      expect(setActiveTerm(s, "zz", "w2")).toBe(s);
    });

    it("ブラウザのタブを足す・名前を付ける・外す", () => {
      let s = two();
      s = addPage(s, "g1", { kind: "browser", id: "t1" });
      s = addPage(s, "g1", { kind: "browser", id: "t2" });
      expect(addPage(s, "g2", { kind: "browser", id: "t1" })).toBe(s); // どこかにあれば足さない
      expect(s.list[0].tabs.map((r) => r.kind)).toStrictEqual([
        "term",
        "term",
        "browser",
        "browser",
      ]);
      expect(gwsOfBrowser(s, "t2")?.id).toBe("g1");
      s = renameBrowser(s, "t1", " メモ ");
      expect(s.list[0].tabs[2]).toStrictEqual({
        kind: "browser",
        id: "t1",
        name: "メモ",
      });
      s = renameBrowser(s, "t1", "");
      expect(s.list[0].tabs[2]).toStrictEqual({ kind: "browser", id: "t1" });
      s = dropTab(s, browserKey("t1"));
      expect(gwsOfBrowser(s, "t1")).toBeUndefined();
      expect(dropTab(s, browserKey("t1"))).toBe(s);
    });

    it("切れているマシンのタブだけを記録から外す", () => {
      const s = dropTab(two(), termKey("b", "w2"));
      expect(
        s.list[0].tabs.map((r) => r.kind === "term" && r.ws),
      ).toStrictEqual(["w1"]);
      expect(dropTab(s, termKey("b", "w2"))).toBe(s);
    });

    it("最後のタブ（ターミナルのタブ）を外しても、ワークスペースは空のまま残る（#307）", () => {
      const s = setActiveTerm(two(), "a", "w3");
      const r = dropTab(s, termKey("a", "w3"));
      expect(ids(r)).toStrictEqual(["g1", "g2"]);
      expect(r.list[1].tabs).toStrictEqual([]);
      expect(r.list[1].num).toBe(2);
      // 最後に使っていたターミナルのタブの覚えは消す（隣のターミナルのタブが無い）
      expect(r.list[1].term).toBeUndefined();
      expect(repTerm(r.list[1])).toBeUndefined();
    });

    it("removeGws：ワークスペースを並びから外す（空のワークスペースも。#307）。無い id なら、そのまま", () => {
      const s = dropTab(two(), termKey("a", "w3"));
      expect(ids(removeGws(s, "g2"))).toStrictEqual(["g1"]);
      expect(ids(removeGws(s, "g1"))).toStrictEqual(["g2"]);
      expect(removeGws(s, "nope")).toBe(s);
    });

    it("最後に使っていたターミナルのタブを外すと、その隣（後ろ、無ければ前）のターミナルのタブを最後に使ったものにする", () => {
      // g1 は a の w1・b の w2・a の w4（間にブラウザのタブ）
      let s = addPage(two(), "g1", { kind: "browser", id: "t1" });
      s = addTerm(s, "g1", "a", "w4");
      s = setActiveTerm(s, "b", "w2");
      let r = dropTab(s, termKey("b", "w2"));
      expect(r.list[0].term).toStrictEqual({ target: "a", ws: "w4" });
      r = dropTab(r, termKey("a", "w4"));
      expect(r.list[0].term).toStrictEqual({ target: "a", ws: "w1" });
      // 一覧から消えた（reconcile）ときも同じ
      const rc = reconcile(s, {
        lists: { a: list("w1", "w3", "w4"), b: list() },
      }).state;
      expect(rc.list[0].term).toStrictEqual({ target: "a", ws: "w4" });
      // 最後に使っていたのでないタブを外しても、変えない
      expect(dropTab(s, termKey("a", "w1")).list[0].term).toStrictEqual({
        target: "b",
        ws: "w2",
      });
    });

    it("最後のターミナルのタブを外しても、ブラウザのタブがあれば、ワークスペースは残る（#257）", () => {
      const s = addPage(two(), "g2", { kind: "browser", id: "t1" });
      const r = dropTab(s, termKey("a", "w3"));
      expect(ids(r)).toStrictEqual(["g1", "g2"]);
      expect(r.list[1].tabs).toStrictEqual([{ kind: "browser", id: "t1" }]);
      expect(r.list[1].term).toBeUndefined();
      expect(repTerm(r.list[1])).toBeUndefined();
    });

    it("shownPage：ターミナルのタブがあれば出しているブラウザのタブだけ。無ければ、出しているもの、なければ最初のブラウザのタブ（#257）", () => {
      const all = () => true;
      const withTerm = addPage(two(), "g1", { kind: "browser", id: "t1" })
        .list[0];
      expect(shownPage(withTerm, undefined, all)?.id).toBeUndefined();
      expect(shownPage(withTerm, "t1", all)?.id).toBe("t1");
      expect(shownPage(withTerm, "t1", () => false)?.id).toBeUndefined();
      let s = addBrowserWorkspace(two(), "a", "g9");
      s = addPage(s, "g9", { kind: "browser", id: "b" });
      const only = s.list[2];
      expect(shownPage(only, undefined, all)?.id).toBe("a");
      expect(shownPage(only, "b", all)?.id).toBe("b");
      // 出しているタブが無くなっていれば、残っている最初のもの。他のワークスペースのタブは出さない
      expect(shownPage(only, "a", (id) => id === "b")?.id).toBe("b");
      expect(shownPage(only, "t1", all)?.id).toBe("a");
      expect(shownPage(only, undefined, () => false)?.id).toBeUndefined();
    });

    it("ブラウザのタブだけのワークスペースを足せる（#257）。最後のブラウザのタブを外しても、空のまま残る（#307）", () => {
      let s = addBrowserWorkspace(two(), "t1", "g9");
      expect(ids(s)).toStrictEqual(["g1", "g2", "g9"]);
      expect(s.list[2].num).toBe(3);
      expect(gwsOfBrowser(s, "t1")?.id).toBe("g9");
      expect(addBrowserWorkspace(s, "t1")).toBe(s);
      s = addPage(s, "g9", { kind: "browser", id: "t2" });
      s = dropTab(s, browserKey("t1"));
      expect(ids(s)).toStrictEqual(["g1", "g2", "g9"]);
      s = dropTab(s, browserKey("t2"));
      expect(ids(s)).toStrictEqual(["g1", "g2", "g9"]);
      expect(s.list[2].tabs).toStrictEqual([]);
    });

    it("addTerm：作ったばかりのタブのために整理が作ったワークスペースは、タブを移すと外す（空のワークスペースとして残さない）", () => {
      // 一覧の知らせが返事より先に届き、w9 が新しいワークスペース g3 に入ってしまった
      let s = addWorkspace(two(), "a", "w9", "w9", "g3");
      s = addTerm(s, "g1", "a", "w9");
      expect(ids(s)).toStrictEqual(["g1", "g2"]);
      // ユーザーの空のワークスペースは、ほかのワークスペースにタブを足しても残る
      s = dropTab(s, termKey("a", "w3"));
      s = addTerm(s, "g1", "a", "w10");
      expect(ids(s)).toStrictEqual(["g1", "g2"]);
      expect(s.list[1].tabs).toStrictEqual([]);
    });
  });

  describe("ドラッグでの並べ替え", () => {
    const three = (): GwsState => addWorkspace(two(), "b", "w9", "w9", "g3"); // g1, g2, g3

    it("ワークスペースを、落とした先の帯の前へ動かす（null なら一番後ろ）", () => {
      expect(ids(moveBefore(three(), "g3", "g1")!)).toStrictEqual([
        "g3",
        "g1",
        "g2",
      ]);
      expect(ids(moveBefore(three(), "g1", "g3")!)).toStrictEqual([
        "g2",
        "g1",
        "g3",
      ]);
      expect(ids(moveBefore(three(), "g1", null)!)).toStrictEqual([
        "g2",
        "g3",
        "g1",
      ]);
    });

    it("ワークスペースが動かないとき（今の場所・自分の前・id が無い）は null", () => {
      expect(moveBefore(three(), "g1", "g2")).toBeNull();
      expect(moveBefore(three(), "g3", null)).toBeNull();
      expect(moveBefore(three(), "g2", "g2")).toBeNull();
      expect(moveBefore(three(), "nope", "g1")).toBeNull();
    });

    it("タブを、同じワークスペースの中で動かす", () => {
      const s = addTerm(two(), "g1", "b", "w5", "x"); // g1: w1, w2, w5
      const k = (w: string, t = "b") => termKey(t, w);
      const a = moveTabBefore(s, "g1", k("w5"), termKey("a", "w1"))!;
      expect(
        a.list[0].tabs.map((r) => (r.kind === "term" ? r.ws : "")),
      ).toStrictEqual(["w5", "w1", "w2"]);
      const z = moveTabBefore(s, "g1", termKey("a", "w1"), null)!;
      expect(
        z.list[0].tabs.map((r) => (r.kind === "term" ? r.ws : "")),
      ).toStrictEqual(["w2", "w5", "w1"]);
      expect(z.list[1]).toBe(s.list[1]); // 他のワークスペースはそのまま
    });

    it("タブは別のワークスペースへ移さない（落とし先が別のワークスペースのタブなら、一番後ろ）", () => {
      const s = two();
      const z = moveTabBefore(s, "g1", termKey("a", "w1"), termKey("a", "w3"))!;
      expect(
        z.list[0].tabs.map((r) => (r.kind === "term" ? r.ws : "")),
      ).toStrictEqual(["w2", "w1"]);
      expect(z.list[1]).toStrictEqual(s.list[1]);
    });

    it("タブが動かないとき（今の場所・id やキーが無い）は null", () => {
      const s = two();
      expect(
        moveTabBefore(s, "g1", termKey("a", "w1"), termKey("b", "w2")),
      ).toBeNull();
      expect(moveTabBefore(s, "g1", termKey("b", "w2"), null)).toBeNull();
      expect(moveTabBefore(s, "nope", termKey("a", "w1"), null)).toBeNull();
      expect(moveTabBefore(s, "g1", termKey("a", "zz"), null)).toBeNull();
    });
  });

  describe("reconcile", () => {
    it("どこにも入っていないターミナルのタブは、1 つにつき新しいワークスペースを 1 つ作る", () => {
      const { state } = reconcile(EMPTY_GWS, {
        lists: { a: list("w1", "w2"), b: list("w3") },
      });
      expect(state.list.map((g) => g.tabs.length)).toStrictEqual([1, 1, 1]);
      expect(nums(state)).toStrictEqual([1, 2, 3]);
      // もう一度合わせても変わらない
      const again = reconcile(state, {
        lists: { a: list("w1", "w2"), b: list("w3") },
      });
      expect(again.state).toBe(state);
      expect(again.close).toStrictEqual([]);
    });

    it("すでに入っているものは、そのワークスペースのまま（別のワークスペースを作らない）。タブの名前は最新にする", () => {
      const s = two();
      const { state } = reconcile(s, {
        lists: {
          a: [
            { id: "w1", title: "新しい名前" },
            { id: "w3", title: "w3" },
          ],
          b: list("w2"),
        },
      });
      expect(ids(state)).toStrictEqual(["g1", "g2"]);
      expect((state.list[0].tabs[0] as { title: string }).title).toBe(
        "新しい名前",
      );
    });

    it("一覧が分かっているマシンで、一覧に無いタブ（閉じたもの）は外す。つながっていない（一覧が分からない）マシンのタブは残す", () => {
      const s = two();
      const { state } = reconcile(s, { lists: { a: list("w1", "w3") } });
      // b は一覧が分からない。w2 は残る
      expect(state.list[0].tabs.length).toBe(2);
      const closed = reconcile(s, {
        lists: { a: list("w1", "w3"), b: list() },
      });
      expect(closed.state.list[0].tabs.length).toBe(1);
    });

    it("ターミナルのタブが 1 つも無くなったワークスペースは、ブラウザのタブがあれば残し（#257）、タブが 1 つも無くなっても残す（#307）", () => {
      const s = addPage(two(), "g2", { kind: "browser", id: "t1" });
      const r = reconcile(s, {
        lists: { a: list("w1"), b: list("w2") },
        browser: [{ id: "t1", target: "a", workspace: "w3" }],
      });
      expect(ids(r.state)).toStrictEqual(["g1", "g2"]);
      expect(r.state.list[1].tabs).toStrictEqual([
        { kind: "browser", id: "t1" },
      ]);
      expect(r.close).toStrictEqual([]);
      // ブラウザのタブも無くなれば、空のワークスペースになる（並びの場所・名前・番号は変わらない）
      const named = rename(r.state, "g2", "調査");
      const r2 = reconcile(named, {
        lists: { a: list("w1"), b: list("w2") },
        browser: [],
      });
      expect(ids(r2.state)).toStrictEqual(["g1", "g2"]);
      expect(r2.state.list[1].tabs).toStrictEqual([]);
      expect(displayName(r2.state.list[1])).toBe("調査");
      expect(r2.state.list[1].num).toBe(2);
      // 空のワークスペースは、もう一度合わせても変わらない
      const r3 = reconcile(r2.state, {
        lists: { a: list("w1"), b: list("w2") },
        browser: [],
      });
      expect(r3.state).toBe(r2.state);
    });

    it("ターミナルのタブから開いたのではないブラウザのタブ（workspace が空）がどこにも無ければ、新しいワークスペースを作る（#257）", () => {
      const r = reconcile(two(), {
        lists: { a: list("w1", "w3"), b: list("w2") },
        browser: [{ id: "t1", target: "a", workspace: "" }],
      });
      expect(ids(r.state).length).toStrictEqual(3);
      expect(r.state.list[2].tabs).toStrictEqual([
        { kind: "browser", id: "t1" },
      ]);
      expect(r.close).toStrictEqual([]);
      // もう入っていれば、足さない
      const again = reconcile(r.state, {
        lists: { a: list("w1", "w3"), b: list("w2") },
        browser: [{ id: "t1", target: "a", workspace: "" }],
      });
      expect(again.state).toBe(r.state);
    });

    it("どこにも入っていないブラウザのタブは、開いたときのターミナルのタブがあるワークスペースに入れる", () => {
      const s = two();
      const r = reconcile(s, {
        lists: { a: list("w1", "w3"), b: list("w2") },
        browser: [
          { id: "t1", target: "b", workspace: "w2" },
          { id: "t2", target: "a", workspace: "w3" },
        ],
      });
      expect(gwsOfBrowser(r.state, "t1")?.id).toBe("g1");
      expect(gwsOfBrowser(r.state, "t2")?.id).toBe("g2");
      expect(r.close).toStrictEqual([]);
    });

    it("元のターミナルのタブが（一覧が分かっているマシンに）無ければ閉じ、元のマシンの一覧がまだ分からなければ待つ", () => {
      const s = two();
      const r = reconcile(s, {
        lists: { a: list("w1", "w3"), b: list("w2") },
        browser: [
          { id: "gone", target: "a", workspace: "w9" },
          { id: "wait", target: "c", workspace: "w1" },
        ],
      });
      expect(r.close).toStrictEqual(["gone"]);
      expect(gwsOfBrowser(r.state, "wait")).toBeUndefined();
    });

    it("ブラウザのタブをまだ読んでいない（undefined）あいだは、記録のブラウザのタブを捨てず、足しもしない", () => {
      const s = addPage(two(), "g1", { kind: "browser", id: "t1" });
      const r = reconcile(s, { lists: { a: list("w1", "w3"), b: list("w2") } });
      expect(r.state).toBe(s);
      // 読み終えて、タブが無ければ外す
      const r2 = reconcile(s, {
        lists: { a: list("w1", "w3"), b: list("w2") },
        browser: [],
      });
      expect(gwsOfBrowser(r2.state, "t1")).toBeUndefined();
    });

    it("並びの記録（前の版）があれば、新しく作るワークスペースをその順に並べる。記録の無いものは一覧の順のまま後ろ", () => {
      const { state } = reconcile(EMPTY_GWS, {
        lists: { a: list("w1", "w2"), b: list("w3") },
        legacyOrder: [
          { target: "b", id: "w3" },
          { target: "a", id: "w2" },
        ],
      });
      expect(
        state.list.map((g) => (g.tabs[0] as { ws: string }).ws),
      ).toStrictEqual(["w3", "w2", "w1"]);
    });

    it("同じタブが 2 つのワークスペースにあれば、先のものだけ残す", () => {
      const s: GwsState = {
        list: [
          { id: "g1", name: "", num: 1, tabs: [term("a", "w1")] },
          {
            id: "g2",
            name: "",
            num: 2,
            tabs: [term("a", "w1"), term("a", "w2")],
          },
        ],
      };
      const { state } = reconcile(s, { lists: { a: list("w1", "w2") } });
      expect(state.list.map((g) => g.tabs.length)).toStrictEqual([1, 1]);
    });
  });

  describe("記録", () => {
    const mem = (init?: string): KeyValueStore & { v: string | null } => ({
      v: init ?? null,
      getItem() {
        return this.v;
      },
      setItem(_k, value) {
        this.v = value;
      },
    });

    it("書いたものを読める（名前・並び・中のタブ・最後のタブ）。無い・壊れているときは null", () => {
      let s = addPage(two(), "g1", { kind: "browser", id: "t1" });
      s = renameBrowser(rename(s, "g2", "調査"), "t1", "メモ");
      s = setActiveTerm(s, "b", "w2");
      const store = mem();
      saveGws(store, s);
      expect(loadGws(store)).toStrictEqual(s);
      expect(loadGws(mem())).toBeNull();
      expect(loadGws(mem("{"))).toBeNull();
      expect(loadGws(undefined)).toBeNull();
      expect(typeof GWS_KEY).toBe("string");
    });

    it("空のワークスペースも、名前・id・番号・並び順のまま読める（#307）。閉じたものは読んでも戻らない", () => {
      let s = rename(dropTab(two(), termKey("a", "w3")), "g2", "調査");
      s = moveBefore(s, "g2", "g1")!;
      const store = mem();
      saveGws(store, s);
      const loaded = loadGws(store)!;
      expect(loaded).toStrictEqual(s);
      expect(ids(loaded)).toStrictEqual(["g2", "g1"]);
      expect(loaded.list[0].tabs).toStrictEqual([]);
      saveGws(store, removeGws(loaded, "g2"));
      expect(ids(loadGws(store)!)).toStrictEqual(["g1"]);
    });

    it("前の版が書いた folded（タブの並びを畳む印）は読み捨てる（#283）", () => {
      const s = two();
      const store = mem();
      saveGws(store, s);
      const raw = JSON.parse(store.v!);
      raw.list[0].folded = true;
      const loaded = loadGws(mem(JSON.stringify(raw)));
      expect(loaded).toStrictEqual(s);
      expect("folded" in loaded!.list[0]).toBe(false);
    });

    it("保存できなくても例外にしない", () => {
      const bad: KeyValueStore = {
        getItem() {
          throw new Error("x");
        },
        setItem() {
          throw new Error("x");
        },
      };
      saveGws(bad, two());
      expect(loadGws(bad)).toBeNull();
    });

    it("形の違うもの・重なりは捨てる。ブラウザのタブだけのもの・タブが 1 つも無いもの（#307）は残す。番号が壊れていれば振り直す", () => {
      const s = parseGws({
        list: [
          {
            id: "g1",
            name: "a",
            num: 1,
            tabs: [term("a", "w1"), { kind: "x" }],
          },
          { id: "g1", name: "dup", num: 2, tabs: [term("a", "w2")] },
          {
            id: "g2",
            name: "",
            num: 1,
            tabs: [term("a", "w1"), term("a", "w3")],
          },
          { id: "g3", name: "", num: 3, tabs: [{ kind: "browser", id: "t" }] },
          { id: "g5", name: "", num: 6, tabs: [{ kind: "x" }] },
          {
            id: "g4",
            name: 5,
            num: "x",
            tabs: [term("c", "w4")],
            term: { target: "z", ws: "z" },
          },
          "x",
        ],
      });
      expect(ids(s)).toStrictEqual(["g1", "g2", "g3", "g5", "g4"]);
      expect(s.list[1].tabs.length).toStrictEqual(1); // w1 は g1 にある
      expect(s.list[3].tabs).toStrictEqual([]); // 形の違うタブだけを捨てて、空のワークスペースとして残る
      expect(s.list[3].num).toBe(6);
      expect(new Set(nums(s)).size).toBe(5);
      expect(s.list[4].name).toBe("");
      expect(s.list[4].term).toBeUndefined();
      expect(parseGws(null)).toStrictEqual(EMPTY_GWS);
      expect(parseGws({ list: 3 })).toStrictEqual(EMPTY_GWS);
    });
  });

  describe("reconcile の keep", () => {
    it("作ったばかりでまだ一覧に無いタブは、keep に入れておけば外さない", () => {
      const s = addWorkspace(two(), "a", "w9", "", "g3");
      const lists = { a: list("w1", "w3"), b: list("w2") };
      expect(reconcile(s, { lists }).state.list[2].tabs).toStrictEqual([]);
      const kept = reconcile(s, {
        lists,
        keep: new Set([termKey("a", "w9")]),
      });
      expect(kept.state).toBe(s);
    });
  });

  describe("nameErrorText", () => {
    it("付けられる名前なら undefined、付けられなければ理由の文", () => {
      expect(nameErrorText("調査")).toBeUndefined();
      expect(nameErrorText("a".repeat(101))).toBeTruthy();
      expect(nameErrorText("a\nb")).toBeTruthy();
      expect(nameErrorText("a".repeat(101))).not.toBe(nameErrorText("a\nb"));
    });
  });

  describe("ワークスペースの id の形と、kisui serve への知らせ（#502）", () => {
    it("newGwsId の id は id の形。ワークスペースの名前には使えない（タブの名前には使える）", () => {
      const id = newGwsId();
      expect(isGwsIdLike(id)).toBeTruthy();
      expect(
        !isGwsIdLike("ws1") &&
          !isGwsIdLike("g123") &&
          !isGwsIdLike("gABCDEFGHIJ"),
      ).toBeTruthy();
      expect(gwsNameErrorText(` ${id} `) ?? "").toMatch(new RegExp(id));
      expect(nameErrorText(id)).toBeUndefined();
      expect(gwsNameErrorText("review")).toBeUndefined();
      expect(gwsNameErrorText("")).toBeUndefined();
      expect(gwsNameErrorText("a".repeat(101))).toBeTruthy();
    });

    it("gwsByRef は、id の形の値を id として探し、無ければ名前で探す", () => {
      let s = addEmptyWorkspace(EMPTY_GWS, "dup", "gaaaaaaaaaa");
      s = addEmptyWorkspace(s, "dup", "gbbbbbbbbbb");
      expect(gwsByRef(s, "dup").map((g) => g.id)).toStrictEqual([
        "gaaaaaaaaaa",
        "gbbbbbbbbbb",
      ]);
      expect(gwsByRef(s, "gbbbbbbbbbb").map((g) => g.id)).toStrictEqual([
        "gbbbbbbbbbb",
      ]);
      expect(gwsByRef(s, "gcccccccccc")).toStrictEqual([]);
    });

    it("gwsTabsOf は、そのマシンのタブごとに、入っているワークスペースの id と画面に出す名前を返す", () => {
      let s = addWorkspace(EMPTY_GWS, "a", "w1", "w1", "g1");
      s = addWorkspace(s, "b", "w1", "w1", "g2");
      s = addTerm(s, "g1", "a", "w2", "w2");
      s = rename(s, "g1", "review");
      expect(gwsTabsOf(s, "a", ["w2", "w1", "w9"])).toStrictEqual([
        { workspaceId: "w2", id: "g1", name: "review" },
        { workspaceId: "w1", id: "g1", name: "review" },
      ]);
      // 名前を付けていなければ番号の名前
      expect(gwsTabsOf(s, "b", ["w1"])).toStrictEqual([
        { workspaceId: "w1", id: "g2", name: "ws2" },
      ]);
    });
  });

  describe("moveTabTo（タブを別のワークスペースへ移す。#308）", () => {
    const keys = (s: GwsState, id: string) =>
      s.list.find((g) => g.id === id)!.tabs.map(refKey);
    /** g1 は a の w1・b の w2・ブラウザの t1、g2 は a の w3、g3 は空。 */
    function three(): GwsState {
      const s = addPage(two(), "g1", { kind: "browser", id: "t1" });
      return {
        list: [...s.list, { id: "g3", name: "", num: 3, tabs: [] }],
      };
    }

    it("ターミナルのタブを、別のワークスペースの一番後ろへ移す。タブそのもの（マシン・ワークスペース・名前）は変わらない", () => {
      const s = three();
      const ref = s.list[0].tabs[1];
      const z = moveTabTo(s, termKey("b", "w2"), "g2", null)!;
      expect(keys(z, "g1")).toStrictEqual([
        termKey("a", "w1"),
        browserKey("t1"),
      ]);
      expect(keys(z, "g2")).toStrictEqual([
        termKey("a", "w3"),
        termKey("b", "w2"),
      ]);
      expect(z.list[1].tabs[1]).toBe(ref);
      expect(gwsOfTab(z, termKey("b", "w2"))?.id).toBe("g2");
      // どのタブも、どこか 1 つのワークスペースにだけある
      const all = z.list.flatMap((g) => g.tabs.map(refKey));
      expect(new Set(all).size).toBe(all.length);
      expect(all.length).toBe(4);
    });

    it("ブラウザのタブを、落とした位置（before の前）に入れる。つけた名前も付いて行く", () => {
      const s = renameBrowser(three(), "t1", "docs");
      const z = moveTabTo(s, browserKey("t1"), "g2", termKey("a", "w3"))!;
      expect(keys(z, "g2")).toStrictEqual([
        browserKey("t1"),
        termKey("a", "w3"),
      ]);
      expect(z.list[1].tabs[0]).toStrictEqual({
        kind: "browser",
        id: "t1",
        name: "docs",
      });
      // before が移動先のタブでなければ、一番後ろ
      const y = moveTabTo(s, browserKey("t1"), "g2", termKey("a", "w1"))!;
      expect(keys(y, "g2")).toStrictEqual([
        termKey("a", "w3"),
        browserKey("t1"),
      ]);
    });

    it("空のワークスペースへ移せる。移動元の最後のタブを移しても、移動元は空のまま残る", () => {
      const s = three();
      const z = moveTabTo(s, termKey("a", "w3"), "g3", null)!;
      expect(ids(z)).toStrictEqual(["g1", "g2", "g3"]);
      expect(keys(z, "g2")).toStrictEqual([]);
      expect(keys(z, "g3")).toStrictEqual([termKey("a", "w3")]);
      expect(nums(z)).toStrictEqual([1, 2, 3]);
      // 移動元に、最後に使ったターミナルのタブの古い参照を残さない
      expect(z.list[1].term).toBeUndefined();
      expect(repTerm(z.list[2])).toStrictEqual(term("a", "w3"));
    });

    it("移動元が最後に使っていたターミナルのタブを移したら、隣のターミナルのタブを最後に使ったものにする。移動先のものは変えない", () => {
      const s = setActiveTerm(three(), "a", "w1");
      const z = moveTabTo(s, termKey("a", "w1"), "g2", null)!;
      expect(z.list[0].term).toStrictEqual({ target: "b", ws: "w2" });
      expect(z.list[1].term).toStrictEqual({ target: "a", ws: "w3" });
      // 使っていなかったタブを移しても、移動元の最後に使ったタブは変わらない
      const y = moveTabTo(s, termKey("b", "w2"), "g2", null)!;
      expect(y.list[0].term).toStrictEqual({ target: "a", ws: "w1" });
    });

    it("同じワークスペースへは、中での並べ替えになる", () => {
      const s = three();
      const z = moveTabTo(s, browserKey("t1"), "g1", termKey("a", "w1"))!;
      expect(keys(z, "g1")).toStrictEqual([
        browserKey("t1"),
        termKey("a", "w1"),
        termKey("b", "w2"),
      ]);
      expect(moveTabTo(s, browserKey("t1"), "g1", null)).toBeNull();
    });

    it("タブか移動先が無ければ null", () => {
      const s = three();
      expect(moveTabTo(s, termKey("a", "zz"), "g2", null)).toBeNull();
      expect(moveTabTo(s, termKey("a", "w1"), "nope", null)).toBeNull();
    });

    it("移した所属と並びは、記録に書いて読み直しても同じ", () => {
      const z = moveTabTo(three(), termKey("b", "w2"), "g3", null)!;
      expect(parseGws(JSON.parse(JSON.stringify(z)))).toStrictEqual(z);
    });

    it("移したあとの整理（reconcile）は、タブを元のワークスペースへ戻さない（ブラウザのタブの開いたところが移動元のターミナルのタブでも）", () => {
      const z = moveTabTo(three(), browserKey("t1"), "g2", null)!;
      const r = reconcile(z, {
        lists: { a: list("w1", "w3"), b: list("w2") },
        browser: [{ id: "t1", target: "a", workspace: "w1" }],
      });
      expect(r.state).toBe(z);
      expect(r.close).toStrictEqual([]);
    });
  });

  describe("タブを移したあとに、移動先が出すタブ（moveTabTo と shownPages.ts の moveIn）", () => {
    it("出していないブラウザのタブを、ブラウザのタブだけのワークスペースの先頭へ入れても、移動先が出すタブは替わらない", () => {
      // A = [ターミナルのタブ, b0]（ターミナルのタブを出している）、B = [b1]。出すタブは、どちらも覚えていない
      let s = addPage(addWorkspace(EMPTY_GWS, "a", "w1", "w1", "A"), "A", {
        kind: "browser",
        id: "b0",
      });
      s = addBrowserWorkspace(s, "b1", "B");
      const has = () => true;
      const before = shownPage(s.list[1], undefined, has)?.id;
      expect(before).toBe("b1");
      const z = moveTabTo(s, browserKey("b0"), "B", browserKey("b1"))!;
      const v = moveIn(
        {},
        {
          tab: "b0",
          from: "A",
          to: "B",
          show: false,
          destShown: before,
        },
      );
      expect(z.list[1].tabs.map(refKey)).toStrictEqual([
        browserKey("b0"),
        browserKey("b1"),
      ]);
      expect(shownPage(z.list[1], v.B, has)?.id).toBe("b1");
    });
  });

  describe("shownContent", () => {
    it("ブラウザのタブを出していればそれ、そうでなければ最後に使ったターミナルのタブ。タブが無ければ undefined", () => {
      const s = addPage(two(), "g1", { kind: "browser", id: "t1" });
      const has = () => true;
      expect(refKey(shownContent(s.list[0], "t1", has)!)).toBe(
        browserKey("t1"),
      );
      expect(refKey(shownContent(s.list[0], undefined, has)!)).toBe(
        termKey("a", "w1"),
      );
      expect(
        shownContent({ id: "g", name: "", num: 9, tabs: [] }, undefined, has),
      ).toBeUndefined();
    });
  });

  describe("moveTabStep（t J / t K）", () => {
    const mk = (): GwsState => ({
      list: [
        {
          id: "g1",
          num: 1,
          name: "",
          tabs: [
            { kind: "term", target: "m", ws: "a", title: "" },
            { kind: "browser", id: "b1" },
            { kind: "term", target: "m", ws: "c", title: "" },
          ],
        } as never,
      ],
    });
    const keys = (s: GwsState) => s.list[0].tabs.map(refKey);
    it("1 つ下・上へ動かし、端では動かさない", () => {
      const s = mk();
      const [a, b, c] = keys(s);
      expect(keys(moveTabStep(s, "g1", a, "down")!)).toStrictEqual([b, a, c]);
      expect(keys(moveTabStep(s, "g1", b, "down")!)).toStrictEqual([a, c, b]);
      expect(keys(moveTabStep(s, "g1", c, "up")!)).toStrictEqual([a, c, b]);
      expect(moveTabStep(s, "g1", c, "down")).toBeNull();
      expect(moveTabStep(s, "g1", a, "up")).toBeNull();
      expect(moveTabStep(s, "g1", "nope", "up")).toBeNull();
    });
  });

  describe("t の操作が数えるタブ（visibleTabs・steppableTabs・moveTabStep の visible）", () => {
    const g = {
      id: "g1",
      num: 1,
      name: "",
      tabs: [
        { kind: "term", target: "m", ws: "a", title: "" },
        { kind: "browser", id: "gone" },
        { kind: "term", target: "off", ws: "b", title: "" },
        { kind: "browser", id: "b1" },
      ],
    } as unknown as Gws;
    const s: GwsState = { list: [g] };
    const has = (id: string) => id === "b1";
    it("消えたブラウザのタブは出ない。つながっていないマシンのタブは t j で飛ばす（今のタブなら残す）", () => {
      const v = visibleTabs(g, has);
      expect(v.map(refKey)).toStrictEqual([
        termKey("m", "a"),
        termKey("off", "b"),
        browserKey("b1"),
      ]);
      const up = (m: string) => m === "m";
      expect(steppableTabs(v, up, termKey("m", "a")).map(refKey)).toStrictEqual(
        [termKey("m", "a"), browserKey("b1")],
      );
      expect(
        steppableTabs(v, up, termKey("off", "b")).map(refKey),
      ).toStrictEqual([
        termKey("m", "a"),
        termKey("off", "b"),
        browserKey("b1"),
      ]);
    });
    it("t J は、出ていないタブを飛び越えて、出ている隣と入れ替える", () => {
      const v = visibleTabs(g, has);
      const n = moveTabStep(s, "g1", termKey("m", "a"), "down", v)!;
      expect(n.list[0].tabs.map(refKey)).toStrictEqual([
        browserKey("gone"),
        termKey("off", "b"),
        termKey("m", "a"),
        browserKey("b1"),
      ]);
      const u = moveTabStep(s, "g1", browserKey("b1"), "up", v)!;
      expect(u.list[0].tabs.map(refKey)).toStrictEqual([
        termKey("m", "a"),
        browserKey("gone"),
        browserKey("b1"),
        termKey("off", "b"),
      ]);
      expect(moveTabStep(s, "g1", browserKey("b1"), "down", v)).toBeNull();
    });
  });

  describe("browserOriginOf（足すブラウザのタブの開いたところ）", () => {
    it("ターミナルのタブがあれば、最後に使ったそのタブ", () => {
      const s = setActiveTerm(two(), "b", "w2");
      expect(browserOriginOf(s.list[0], [], "local")).toStrictEqual({
        target: "b",
        ws: "w2",
      });
    });

    it("ターミナルのタブが無ければ、中のブラウザのタブのマシンか fallback と、空のワークスペース。ほかのワークスペースのタブは元にしない（#307）", () => {
      const empty = dropTab(two(), termKey("a", "w3")).list[1];
      const tabs = [{ id: "other", target: "far" }];
      expect(browserOriginOf(empty, tabs, "local")).toStrictEqual({
        target: "local",
        ws: "",
      });
      const only = addBrowserWorkspace(EMPTY_GWS, "t1", "g9").list[0];
      expect(
        browserOriginOf(only, [...tabs, { id: "t1", target: "dev" }], "local"),
      ).toStrictEqual({ target: "dev", ws: "" });
    });
  });

  describe("hiddenGws（行に出ないワークスペース）", () => {
    it("内蔵ブラウザを使わないとき、ターミナルのタブが無く、ブラウザのタブの記録を持つものだけ", () => {
      // ターミナルのタブ 1 つとブラウザのタブの記録を持つワークスペースの、最後のターミナルのタブを閉じた
      const s = dropTab(
        addPage(two(), "g2", { kind: "browser", id: "t1" }),
        termKey("a", "w3"),
      );
      const g2 = s.list[1];
      expect(hiddenGws(g2, false)).toBe(true);
      expect(hiddenGws(g2, true)).toBe(false);
      // ターミナルのタブがあれば出る。空のワークスペースは出る
      expect(
        hiddenGws(
          addPage(two(), "g2", { kind: "browser", id: "t1" }).list[1],
          false,
        ),
      ).toBe(false);
      expect(hiddenGws(dropTab(two(), termKey("a", "w3")).list[1], false)).toBe(
        false,
      );
    });
  });

  describe("addEmptyWorkspace（Workspace switcher の n。#330）", () => {
    it("タブの無いワークスペースを、並びの一番下に足す", () => {
      let s = addWorkspace(EMPTY_GWS, "local", "w1", "", "g1");
      s = addEmptyWorkspace(s, "", "g2");
      expect(
        s.list.map((g) => [g.id, g.name, g.num, g.tabs.length]),
      ).toStrictEqual([
        ["g1", "", 1, 1],
        ["g2", "", 2, 0],
      ]);
      expect(displayName(s.list[1])).toBe("ws2");
    });
    it("名前を付けて作れる（前後の空白は除く）。空きの一番小さい番号になる", () => {
      let s = addEmptyWorkspace(EMPTY_GWS, "  docs ", "g1");
      s = addEmptyWorkspace(s, "", "g2");
      s = removeGws(s, "g1");
      s = addEmptyWorkspace(s, "", "g3");
      expect(s.list[0].num).toBe(2);
      expect(s.list[1].num).toBe(1);
      expect(displayName(addEmptyWorkspace(EMPTY_GWS, "  docs ").list[0])).toBe(
        "docs",
      );
    });
  });

  describe("DB のタブ（#347）", () => {
    const db = (id: string, target = "a", connection = "prod") =>
      ({ kind: "db", id, target, connection }) as const;
    const none = () => false;
    /** g1 に a の w1 と DB のタブ db1、g2 に DB のタブ db2 だけ。 */
    function withDb(): GwsState {
      let s = addWorkspace(EMPTY_GWS, "a", "w1", "w1", "g1");
      s = addEmptyWorkspace(s, "", "g2");
      s = addPage(s, "g1", db("db1"));
      return addPage(s, "g2", db("db2", "b", "dev"));
    }

    it("id は db で始まり、ブラウザのタブの id（t で始まる）と重ならない", () => {
      expect(newDbTabId(() => 0.5)).toMatch(/^db[0-9a-z]{12}$/);
      expect(dbKey("x")).not.toBe(browserKey("x"));
    });

    it("足す・外す。同じ id は 2 度足さない。外しても、ワークスペースは空のまま残る", () => {
      let s = withDb();
      expect(gwsOfDb(s, "db1")?.id).toBe("g1");
      expect(addPage(s, "g2", db("db1"))).toBe(s);
      expect(dbTabsOf(s).map((r) => r.id)).toStrictEqual(["db1", "db2"]);
      s = dropTab(s, dbKey("db2"));
      expect(gwsOfDb(s, "db2")).toBeUndefined();
      expect(ids(s)).toStrictEqual(["g1", "g2"]);
      expect(s.list[1].tabs.length).toBe(0);
    });

    it("記録に書いて読み直すと、マシン・接続・名前・並びが戻る。形の違うものは捨てる", () => {
      const s = renamePage(withDb(), dbKey("db1"), " main ");
      const back = parseGws(JSON.parse(JSON.stringify(s)));
      expect(back.list[0].tabs[1]).toStrictEqual({
        kind: "db",
        id: "db1",
        target: "a",
        connection: "prod",
        name: "main",
      });
      expect(
        parseGws({
          list: [
            {
              id: "g",
              num: 1,
              tabs: [
                { kind: "db", id: "x", target: "a" },
                { kind: "db", id: "y", connection: "c" },
              ],
            },
          ],
        }).list[0].tabs,
      ).toStrictEqual([]);
    });

    it("環境の変種は、記録に書いて読み直すと戻る。変種の無い接続には付かない", () => {
      let s = addEmptyWorkspace(EMPTY_GWS, "", "g1");
      s = addPage(s, "g1", { ...db("db1", "a", "shop"), variant: "prod" });
      s = addPage(s, "g1", db("db2", "a", "shop"));
      const back = parseGws({
        ...JSON.parse(JSON.stringify(s)),
      });
      expect(back.list[0].tabs).toStrictEqual([
        {
          kind: "db",
          id: "db1",
          target: "a",
          connection: "shop",
          variant: "prod",
        },
        { kind: "db", id: "db2", target: "a", connection: "shop" },
      ]);
      // 文字でない・空の variant は、変種が無いものとして読む
      const odd = JSON.parse(JSON.stringify(s));
      odd.list[0].tabs[0].variant = 1;
      odd.list[0].tabs[1].variant = "";
      expect(
        parseGws(odd).list[0].tabs.map((r) => "variant" in r),
      ).toStrictEqual([false, false]);
    });

    it("出す名前は、変種があれば「接続 (変種)」。要求の引数は、変種があるときだけ variant を持つ", () => {
      expect(dbLabel("shop", "prod")).toBe("shop (prod)");
      expect(dbLabel("shop")).toBe("shop");
      expect(dbLabel("shop", "")).toBe("shop");
      expect(dbRefLabel({ connection: "shop", variant: "prod" })).toBe(
        "shop (prod)",
      );
      expect(
        dbRefParams({ connection: "shop", variant: "prod" }),
      ).toStrictEqual({
        connection: "shop",
        variant: "prod",
      });
      expect(dbRefParams({ connection: "shop" })).toStrictEqual({
        connection: "shop",
      });
    });

    it("名前を空にすると、接続の名前に戻る（名前を外す）", () => {
      let s = renamePage(withDb(), dbKey("db1"), "main");
      s = renamePage(s, dbKey("db1"), "  ");
      expect("name" in s.list[0].tabs[1]).toBe(false);
    });

    it("出しているタブ：views に DB のタブがあればそれ。ターミナルのタブが無ければ、並びで最初のページのタブ", () => {
      const s = withDb();
      const [g1, g2] = s.list;
      expect(shownPage(g1, "db1", none)).toStrictEqual(db("db1"));
      expect(shownPage(g1, undefined, none)).toBeUndefined();
      expect(shownPage(g2, undefined, none)).toStrictEqual(
        db("db2", "b", "dev"),
      );
      expect(shownContent(g1, "db1", none)).toStrictEqual(db("db1"));
      expect(refKey(shownContent(g1, undefined, none)!)).toBe(
        termKey("a", "w1"),
      );
    });

    it("ブラウザのタブより前にある DB のタブは、ターミナルのタブが無いワークスペースで先に出る", () => {
      let s = addEmptyWorkspace(EMPTY_GWS, "", "g");
      s = addPage(s, "g", db("d"));
      s = addPage(s, "g", { kind: "browser", id: "t1" });
      expect(shownPage(s.list[0], undefined, () => true)?.id).toBe("d");
      expect(shownPage(s.list[0], "t1", () => true)?.id).toBe("t1");
    });

    it("サイドバーに出て、t j / t k で移れる（マシンにつながっていなくても、入力欄は見られる）", () => {
      const g = withDb().list[0];
      expect(visibleTabs(g, none).map(refKey)).toStrictEqual([
        termKey("a", "w1"),
        dbKey("db1"),
      ]);
      expect(
        steppableTabs(visibleTabs(g, none), none, termKey("a", "w1")).map(
          refKey,
        ),
      ).toStrictEqual([termKey("a", "w1"), dbKey("db1")]);
    });

    it("DB のタブがあるワークスペースは、内蔵ブラウザを使わなくても行に出る", () => {
      let s = addEmptyWorkspace(EMPTY_GWS, "", "g");
      s = addPage(s, "g", { kind: "browser", id: "t1" });
      expect(hiddenGws(s.list[0], false)).toBe(true);
      s = addPage(s, "g", db("d"));
      expect(hiddenGws(s.list[0], false)).toBe(false);
    });

    it("reconcile は DB のタブを外さない（ブラウザのタブの一覧に無くても）", () => {
      const s = withDb();
      const r = reconcile(s, { lists: { a: list("w1") }, browser: [] });
      expect(dbTabsOf(r.state).map((x) => x.id)).toStrictEqual(["db1", "db2"]);
      expect(r.close).toStrictEqual([]);
    });

    it("別のワークスペースへ移せる。移す先で出すと、views は DB のタブの id になる", () => {
      const s = withDb();
      const next = moveTabTo(s, dbKey("db1"), "g2", null)!;
      expect(gwsOfDb(next, "db1")?.id).toBe("g2");
      expect(
        moveIn({ g1: "db1" }, { tab: "db1", from: "g1", to: "g2", show: true }),
      ).toStrictEqual({ g2: "db1" });
    });
  });
}
