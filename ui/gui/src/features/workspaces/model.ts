// 手元の GUI が持つワークスペース（#231）。DOM も Tauri も Solid も使わない（node --test で確かめられる）。
//
// 各マシンの kisui serve が持つ「ワークスペース」（ターミナルのペイン・フォルダ・名前を持つもの）は、
// ここでは「ターミナルのタブ」1 つになる。GUI のワークスペースは、マシンをまたいで、ターミナルのタブと内蔵ブラウザのタブと
// DB のタブ（#347）と、まだ Pane の無い空のタブを束ねる。ターミナルのタブでないもの（ブラウザ・DB・空のタブ）を、ここでは「ページのタブ」と呼ぶ：
// 選ぶと、グリッドの場所すべてがそのタブの画面になる。ワークスペースごとにどのページのタブを出しているかは、
// apps/browser/features/tabs.ts の views が、タブの id で持つ（ページのタブの id は、種類をまたいで重ならない。newDbTabId・newEmptyTabId）。
// ターミナルのタブは 1 つも無くてよい（ブラウザのタブだけのワークスペース。#257）。タブが 1 つも無くてもよい（空のワークスペース。#307）。
// 最後のタブを閉じても、ワークスペースは残す（名前・id・並び順を保つ）。並びから外すのは、ワークスペースを閉じる操作（removeGws）だけ。
// 覚えるもの：名前、サイドバーでの並び順（list の順）、中のタブとその並び順。再起動しても残す（置き場は webview の localStorage）。
//
// 名前を付けていないワークスペースは「ws1」「ws2」の番号の名前で出す。番号は作ったときに空いている一番小さい番号で、閉じるまで変えない。
// どのワークスペースにも入っていないターミナルのタブ（記録が消えた・別の PC の GUI から作った・GUI のワークスペースの記録が無かった版から開いていた）は、
// 1 つにつき新しいワークスペースを 1 つ作って入れる（reconcile）。

import { T } from "../../i18n/index.ts";
import type { GwsTab, WorkspaceId } from "../../infrastructure/rpc/protocol.ts";
import type { KeyValueStore } from "../keyValueStore.ts";
import {
  displayTabOf,
  displayTabs,
  moveDisplayTab,
  parseMixed,
  sameTabAfter,
  type MixedTab,
} from "./mixed.ts";
import {
  browserKey,
  dbKey,
  emptyKey,
  refKey,
  termKey,
  termOfKey,
  type BrowserRef,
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

const isTerm = (r: TabRef): r is TermRef => r.kind === "term";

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

const sameTerm = (r: TabRef, target: string, ws: WorkspaceId) =>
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

function update(s: GwsState, id: string, f: (g: Gws) => Gws): GwsState {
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

/**
 * ワークスペースの中のタブ（key は refKey）を、before のタブのすぐ前へ動かす（before が null なら一番後ろ）。
 * 動かせるのは同じワークスペースの中だけ。before がそのワークスペースのタブでなければ、一番後ろへ動かす（別のワークスペースへは移さない）。
 * 動かさなかったときは null。
 */
export function moveTabBefore(
  s: GwsState,
  id: string,
  key: string,
  before: string | null,
): GwsState | null {
  return s.list.some(
    (g) => g.id === id && g.tabs.some((r) => refKey(r) === key),
  )
    ? moveDisplayTab(s, key, id, before)
    : null;
}

/** タブ key（refKey）が入っているワークスペース。 */
export function gwsOfTab(s: GwsState, key: string): Gws | undefined {
  return s.list.find((g) => g.tabs.some((r) => refKey(r) === key));
}

/**
 * タブ key（refKey）を、ワークスペース to の、before のタブのすぐ前へ移す（before が null か、to のタブでなければ一番後ろ）。#308。
 * 今のワークスペースと to が違えば、今のワークスペースから外して to に入れる（1 回の書き換え。どちらにも無い・両方にある状態を作らない）。
 * 同じなら、中での並べ替え（moveTabBefore）。動かすのは記録の所属と並びだけで、タブそのもの（TermRef・BrowserRef）は同じものを使う
 * （ターミナルのタブのマシンとワークスペース、ブラウザのタブの id と名前は変わらない）。
 * 移動元は、最後のタブを移しても空のまま残る（外すのは removeGws だけ）。移動元が最後に使っていたターミナルのタブを移したら、
 * 元の並びで隣のターミナルのタブを最後に使ったものにする（passActiveTerm。閉じたときと同じ）。
 * 移動先が最後に使っていたターミナルのタブは変えない（移したタブを移動先で出すかは、呼ぶ側が setActiveTerm と表示の記録で決める）。
 * 動かさなかったとき（タブか to が無い・もうそこにある）は null。
 */
export function moveTabTo(
  s: GwsState,
  key: string,
  to: string,
  before: string | null,
): GwsState | null {
  const from = gwsOfTab(s, key);
  if (!from || !s.list.some((g) => g.id === to)) return null;
  const next = moveDisplayTab(s, key, to, before);
  return next && from.id !== to ? passActiveTerm(s, next) : next;
}

/**
 * ワークスペース g が今出しているタブの key（refKey）。ページのタブを出していればそれ（shownPage）、
 * そうでなければ最後に使ったターミナルのタブ（repTerm）。タブが無ければ undefined。引数は shownPage と同じ。
 */
export function shownTabKey(
  g: Gws,
  view: string | undefined,
  hasBrowser: (id: string) => boolean,
): string | undefined {
  const p = shownPage(g, view, hasBrowser);
  if (p) return refKey(p);
  const t = repTerm(g);
  return t ? termKey(t.target, t.ws) : undefined;
}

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

/**
 * ワークスペースの中のタブ（key は refKey）を、サイドバーに出ている並び visible の 1 つ下（dir が "down"）・上（"up"）の隣と入れ替える
 * （コマンド tab.move）。出ていないタブは飛び越える。端では回らず、動かさない（動かさなかったときは null）。
 */
export function moveTabStep(
  s: GwsState,
  id: string,
  key: string,
  dir: "up" | "down",
  visible?: readonly TabRef[],
): GwsState | null {
  const g = s.list.find((x) => x.id === id);
  if (!g) return null;
  const list = displayTabs(g, visible);
  const i = list.findIndex((d) => d.refs.some((r) => refKey(r) === key));
  if (i < 0) return null;
  const nb = list[dir === "down" ? i + 1 : i - 1];
  if (!nb) return null;
  if (dir === "up") return moveTabBefore(s, id, key, nb.key);
  // 下へは、隣の Tab のすぐ後ろ（記録の並びで、隣の次の Tab の前）へ
  const all = displayTabs(g);
  const k = all.findIndex((d) => d.refs.some((r) => refKey(r) === nb.key));
  return moveTabBefore(s, id, key, all[k + 1]?.key ?? null);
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
 * （apps/browser/features/tabs.ts の views）。ターミナルのタブを出していれば undefined。ターミナルのタブが無いワークスペースは、いつもページのタブを出す
 * （view のタブが無ければ、並びで最初のページのタブ）。hasBrowser は、そのブラウザのタブがまだあるか（ほかのページのタブは、記録にあればある）。
 * 画面に出すページ（apps/browser/features/pages.ts・apps/db/features/controller.ts）とサイドバーで強調する行（features/workspaces/rows.ts）は、どれもこれで決める。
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

/** ワークスペース g が今出しているブラウザのタブの id（shownPage がブラウザのタブのとき）。引数は shownPage と同じ。 */
export function shownBrowserId(
  g: Gws,
  view: string | undefined,
  hasBrowser: (id: string) => boolean,
): string | undefined {
  const p = shownPage(g, view, hasBrowser);
  return p?.kind === "browser" ? p.id : undefined;
}

/** ワークスペース g が今出している空のタブ（shownPage が空のタブのとき）。引数は shownPage と同じ。 */
export function shownEmpty(
  g: Gws,
  view: string | undefined,
  hasBrowser: (id: string) => boolean,
): EmptyRef | undefined {
  const p = shownPage(g, view, hasBrowser);
  return p?.kind === "empty" ? p : undefined;
}

/** ワークスペース g が今出している DB のタブ（shownPage が DB のタブのとき）。引数は shownPage と同じ。 */
export function shownDb(
  g: Gws,
  view: string | undefined,
  hasBrowser: (id: string) => boolean,
): DbRef | undefined {
  const p = shownPage(g, view, hasBrowser);
  return p?.kind === "db" ? p : undefined;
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

/** ブラウザのタブを、ワークスペースの一番後ろに足す（すでにどこかにあれば何もしない）。 */
export function addBrowser(s: GwsState, id: string, tab: string): GwsState {
  if (gwsOfBrowser(s, tab)) return s;
  return update(s, id, (g) => ({
    ...g,
    tabs: [...g.tabs, { kind: "browser", id: tab }],
  }));
}

/**
 * ターミナルのタブを、ワークスペース id の一番後ろに足す。足したタブを最後に使っていたタブにする
 * （activate が false なら、最後に使っていたタブは変えない。ほかにターミナルのタブが無ければ、足したタブになる。`kisui pane open`）。
 * そのタブがもう同じワークスペースにあれば何もしない。作った直後にマシンの一覧の知らせが先に届いて、別のワークスペースとして入ってしまっていたら、
 * そこから外してこちらに入れる（そのワークスペースが空になれば、並びから外す）。
 */
export function addTerm(
  s: GwsState,
  id: string,
  target: string,
  ws: WorkspaceId,
  title = "",
  activate = true,
): GwsState {
  const home = s.list.find((g) => g.id === id);
  if (!home || sameGws(gwsOfTerm(s, target, ws), home)) return s;
  // 別のワークスペースに先に入っていたなら、その名前を引き継ぐ（名前が空のまま「(no folder yet)」と出ないように）
  const moved = gwsOfTerm(s, target, ws)?.tabs.find((r) =>
    sameTerm(r, target, ws),
  );
  const name = title || (moved && isTerm(moved) ? moved.title : "");
  const list = s.list.flatMap((g): Gws[] => {
    if (g.id === id)
      return [
        {
          ...g,
          tabs: [...g.tabs, { kind: "term", target, ws, title: name }],
          term: activate ? { target, ws } : (g.term ?? { target, ws }),
        },
      ];
    if (!g.tabs.some((r) => sameTerm(r, target, ws))) return [g];
    const tabs = g.tabs.filter((r) => !sameTerm(r, target, ws));
    // 空になるのは、整理（adoptOrphanTerms）がこのタブのために作ったワークスペースだけ（作ったばかりのタブは、ほかのワークスペースに入りようがない）。
    // ユーザーが作ったものではないので、空のワークスペースとして残さずに外す
    return tabs.length === 0 ? [] : [{ ...g, tabs }];
  });
  return { list };
}

const sameGws = (a: Gws | undefined, b: Gws): boolean => a?.id === b.id;

/** DB のタブを、ワークスペース id の一番後ろに足す（その id のタブがすでにどこかにあれば何もしない）。 */
export function addDb(s: GwsState, id: string, tab: DbRef): GwsState {
  if (gwsOfDb(s, tab.id)) return s;
  return update(s, id, (g) => ({ ...g, tabs: [...g.tabs, tab] }));
}

/** DB のタブを外す。ワークスペースの最後のタブだったら、ワークスペースは空のまま残る（#307）。 */
export function removeDb(s: GwsState, tab: string): GwsState {
  const g = gwsOfDb(s, tab);
  if (!g) return s;
  return update(s, g.id, (x) => ({
    ...x,
    tabs: x.tabs.filter((r) => !(r.kind === "db" && r.id === tab)),
  }));
}

/** 空のタブ tab を、ワークスペース id の一番後ろに足す（その id のタブがすでにどこかにあれば何もしない）。 */
export function addEmptyTab(s: GwsState, id: string, tab: EmptyRef): GwsState {
  if (gwsOfTab(s, refKey(tab))) return s;
  return update(s, id, (g) => ({ ...g, tabs: [...g.tabs, tab] }));
}

/** 空のタブ id の記録。無ければ undefined。 */
export function emptyTabOf(s: GwsState, id: string): EmptyRef | undefined {
  for (const g of s.list)
    for (const r of g.tabs) if (r.kind === "empty" && r.id === id) return r;
  return undefined;
}

/** 空のタブを外す。ワークスペースの最後のタブだったら、ワークスペースは空のまま残る（#307）。 */
export function removeEmptyTab(s: GwsState, id: string): GwsState {
  const g = gwsOfTab(s, emptyKey(id));
  if (!g) return s;
  return update(s, g.id, (x) => ({
    ...x,
    tabs: x.tabs.filter((r) => !(r.kind === "empty" && r.id === id)),
  }));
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

/**
 * 空のタブ id を、足したばかりのタブ key（refKey）に替える：key を空のタブの場所へ動かし、空のタブを外す。空のタブに付けた名前は、
 * ページのタブなら引き継ぐ（ターミナルのタブの名前はマシンが持つので、作るときに渡す）。
 * 作るのを待つ間に、空のタブが閉じられていたら、key は足した場所のまま。別のワークスペースへ動かされていたら、そこへ入れる。
 */
export function fillEmpty(s: GwsState, id: string, key: string): GwsState {
  const home = gwsOfTab(s, emptyKey(id));
  const empty = emptyTabOf(s, id);
  if (!home || !empty || !gwsOfTab(s, key)) return s;
  let next = moveTabTo(s, key, home.id, emptyKey(id)) ?? s;
  next = removeEmptyTab(next, id);
  if (empty.name) next = renamePage(next, key, empty.name);
  const t = termOfKey(key);
  return t ? setActiveTerm(next, t.target, t.ws) : next;
}

/** 記録にある DB のタブ全部（ワークスペースの並び・タブの並びの順）。 */
export function dbTabsOf(s: GwsState): DbRef[] {
  return s.list.flatMap((g) =>
    g.tabs.filter((r): r is DbRef => r.kind === "db"),
  );
}

/** ブラウザのタブを外す。ワークスペースの最後のタブだったら、ワークスペースは空のまま残る（#307）。 */
export function removeBrowser(s: GwsState, tab: string): GwsState {
  const g = gwsOfBrowser(s, tab);
  if (!g) return s;
  return update(s, g.id, (x) => ({
    ...x,
    tabs: x.tabs.filter((r) => !(r.kind === "browser" && r.id === tab)),
  }));
}

/**
 * ワークスペースを並びから外す（ワークスペースを閉じる操作。中のタブを閉じるのは呼ぶ側）。
 * 空のワークスペースも、これでだけ外れる（#307）。id が無ければ、そのまま返す。
 */
export function removeGws(s: GwsState, id: string): GwsState {
  const list = s.list.filter((g) => g.id !== id);
  return list.length === s.list.length ? s : { list };
}

/**
 * タブ key を閉じたあとに出すタブ。同じ Tab に並んでいるもの（mixed.ts）があればそれ、無ければ、同じワークスペースの次のタブ（無ければ前）。
 * back（同じワークスペースのブラウザのタブ）を渡すと、次のタブの代わりにそれ（ページが自分を閉じたとき、開いた元へ戻る）。
 * 閉じるのがワークスペースの最後のタブなら undefined（ワークスペースは空になって残る）。
 */
export function after(g: Gws, key: string, back?: string): TabRef | undefined {
  const keys = g.tabs.map(refKey);
  const i = keys.indexOf(key);
  if (back !== undefined) {
    const r = g.tabs.find((t) => t.kind === "browser" && t.id === back);
    if (r && refKey(r) !== key) return r;
  }
  return sameTabAfter(g, key) ?? g.tabs[i + 1] ?? g.tabs[i - 1];
}

/** reconcile に渡す、マシンのワークスペースの一覧（つながって一覧が分かっているマシンだけ）。 */
export type Lists = Record<
  string,
  readonly { id: WorkspaceId; title: string }[] | undefined
>;

export interface ReconcileInput {
  lists: Lists;
  /**
   * 内蔵ブラウザのタブ全部。まだ読んでいない・内蔵ブラウザを使わないときは undefined
   * （そのときは、ブラウザのタブの記録を捨てず、足しもしない）。
   */
  browser?: readonly { id: string; target: string; workspace: WorkspaceId }[];
  /**
   * GUI のワークスペースの記録より前の、並び順だけの記録（features/workspaces/order.ts）。新しく作るワークスペースを、この順に並べる。
   * GUI のワークスペースの記録を持たない GUI が初めて一覧を見たときの、並びの移し方
   */
  legacyOrder?: readonly { target: string; id: WorkspaceId }[];
  /**
   * 一覧に無くても外さないターミナルのタブ（termKey）。作ったばかりで、マシンの一覧の知らせがまだ届いていないもの
   */
  keep?: ReadonlySet<string>;
}

export interface Reconciled {
  state: GwsState;
  /** 内蔵ブラウザで閉じるタブ（持ち主のワークスペースが無くなったもの） */
  close: string[];
}

/**
 * マシンの一覧と内蔵ブラウザのタブに、ワークスペースの記録を合わせる。
 * - つながって一覧が分かっているマシンで、一覧に無いタブ（閉じられたもの）は外す。つながっていないマシンのタブは残す。
 * - どこにも入っていないターミナルのタブは、1 つにつき新しいワークスペースを作る。
 * - どこにも入っていないブラウザのタブは、開いたときのターミナルのタブがあるワークスペースに入れる。その元も無ければ（元のマシンの一覧が分かっていて）閉じる。
 *   ターミナルのタブから開いたのではないタブ（workspace が空。ブラウザのタブだけのワークスペースのもの。#257）は、新しいワークスペースを作って入れる。
 * - タブが 1 つも無くなったワークスペースも残す（#307）。最後に使っていたターミナルのタブが閉じられたら、その隣のターミナルのタブにする（passActiveTerm）。
 * 変わらなければ同じ state を返す。
 */
export function reconcile(s: GwsState, input: ReconcileInput): Reconciled {
  const pruned = pruneTabs(s, input);
  let state = adoptOrphanTerms(pruned.state, pruned.seen, input);
  const adopted = adoptOrphanBrowsers(state, input);
  return { state: passActiveTerm(s, adopted.state), close: adopted.close };
}

/**
 * 一覧に無いタブ（閉じられたもの）と、ブラウザのタブが無くなった記録を外し、ターミナルのタブの名前を最新にする。
 * 重なったタブは先のものだけ残す。seen は、残ったタブのキー。
 */
function pruneTabs(
  s: GwsState,
  input: ReconcileInput,
): { state: GwsState; seen: Set<string> } {
  const { lists, browser } = input;
  const browserIds = browser ? new Set(browser.map((b) => b.id)) : undefined;
  const seen = new Set<string>();
  const list = s.list.map((g): Gws => {
    const tabs: TabRef[] = [];
    for (const r of g.tabs) {
      const k = refKey(r);
      if (seen.has(k)) continue;
      if (r.kind === "term") {
        const l = lists[r.target];
        if (l) {
          const w = l.find((x) => x.id === r.ws);
          if (!w) {
            if (!input.keep?.has(k)) continue;
            seen.add(k);
            tabs.push(r);
            continue;
          }
          seen.add(k);
          tabs.push(w.title === r.title ? r : { ...r, title: w.title });
          continue;
        }
      } else if (r.kind === "browser" && browserIds && !browserIds.has(r.id))
        continue;
      seen.add(k);
      tabs.push(r);
    }
    return sameTabs(tabs, g.tabs) ? g : { ...g, tabs };
  });
  return { state: sameList(list, s.list) ? s : { list }, seen };
}

/** どこにも入っていない（seen に無い）ターミナルのタブで、新しいワークスペースを作る。前の並び順の記録があれば、その順に並べる。 */
function adoptOrphanTerms(
  s: GwsState,
  seen: ReadonlySet<string>,
  input: ReconcileInput,
): GwsState {
  const orphans: { target: string; ws: WorkspaceId; title: string }[] = [];
  for (const [target, l] of Object.entries(input.lists)) {
    if (!l) continue;
    for (const w of l)
      if (!seen.has(termKey(target, w.id)))
        orphans.push({ target, ws: w.id, title: w.title });
  }
  const legacy = input.legacyOrder ?? [];
  const at = (o: { target: string; ws: WorkspaceId }) => {
    const i = legacy.findIndex((l) => l.target === o.target && l.id === o.ws);
    return i < 0 ? Infinity : i;
  };
  orphans.sort((a, b) => {
    const x = at(a);
    const y = at(b);
    return x === y ? 0 : x < y ? -1 : 1; // 安定な並べ替え。記録に無いものは一覧の順のまま
  });
  let state = s;
  for (const o of orphans) state = addWorkspace(state, o.target, o.ws, o.title);
  return state;
}

/**
 * どこにも入っていないブラウザのタブを、開いたときのターミナルのタブがあるワークスペースに入れる。
 * その元も無ければ（元のマシンの一覧が分かっていれば）close に返す。元のマシンの一覧がまだ分からなければ、分かるまで待つ。
 */
function adoptOrphanBrowsers(s: GwsState, input: ReconcileInput): Reconciled {
  const close: string[] = [];
  if (!input.browser) return { state: s, close };
  const claimed = new Set(
    s.list.flatMap((g) =>
      g.tabs.flatMap((r) => (r.kind === "browser" ? [r.id] : [])),
    ),
  );
  let state = s;
  for (const b of input.browser) {
    if (claimed.has(b.id)) continue;
    if (b.workspace === "") {
      state = addBrowserWorkspace(state, b.id);
      continue;
    }
    const g = gwsOfTerm(state, b.target, b.workspace);
    if (g) state = addBrowser(state, g.id, b.id);
    else if (input.lists[b.target]) close.push(b.id);
  }
  return { state, close };
}

/**
 * 最後に使っていたターミナルのタブ（term）が閉じられたワークスペースの term を、閉じたタブの隣のターミナルのタブへ移す
 * （元の並びで後ろの、まだあるもの。無ければ前の。ふつうのブラウザで今のタブを閉じたときと同じ）。ターミナルのタブがもう無ければ term を消す。
 * 今いるワークスペースで出すターミナルのタブは term から決まる（features/workspaces/controller.ts の focus）ので、閉じたタブの隣が出る。
 * タブが無くなったワークスペースは外さない（#307）。before は、タブを外す前の記録。
 */
function passActiveTerm(before: GwsState, s: GwsState): GwsState {
  const list = s.list.map((g): Gws => {
    const t = g.term;
    if (!t || g.tabs.some((r) => sameTerm(r, t.target, t.ws))) return g;
    const old = before.list.find((x) => x.id === g.id);
    // 同じ Tab に並んでいるターミナルのタブ（mixed.ts）があれば、それが先
    const tab = old && displayTabOf(old, termKey(t.target, t.ws));
    const next =
      neighborTerm(
        tab?.refs ?? [],
        g.tabs.filter((r) => tab?.refs.some((x) => refKey(x) === refKey(r))),
        t,
      ) ?? neighborTerm(old?.tabs ?? [], g.tabs, t);
    const { term: _, ...rest } = g;
    return next
      ? { ...rest, term: { target: next.target, ws: next.ws } }
      : rest;
  });
  return sameList(list, s.list) ? s : { list };
}

/** 外したターミナルのタブ t の隣で、now にまだあるターミナルのタブ（old は外す前の並び）。 */
function neighborTerm(
  old: readonly TabRef[],
  now: readonly TabRef[],
  t: { target: string; ws: WorkspaceId },
): TermRef | undefined {
  const terms = old.filter(isTerm);
  const i = terms.findIndex((r) => r.target === t.target && r.ws === t.ws);
  const alive = (r: TermRef) => now.some((x) => sameTerm(x, r.target, r.ws));
  if (i >= 0) {
    const after = terms.slice(i + 1).find(alive);
    if (after) return after;
    const before = terms.slice(0, i).reverse().find(alive);
    if (before) return before;
  }
  return now.find(isTerm);
}

function sameTabs(a: readonly TabRef[], b: readonly TabRef[]): boolean {
  return a.length === b.length && a.every((r, i) => r === b[i]);
}

function sameList(a: readonly Gws[], b: readonly Gws[]): boolean {
  return a.length === b.length && a.every((g, i) => g === b[i]);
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
 * ターミナルのタブを記録から外す（閉じたとき・マシンにつながっていなくて閉じられないとき）。
 * 最後のタブを外したワークスペースは、空のまま残る（#307）。
 */
export function dropTerm(
  s: GwsState,
  target: string,
  ws: WorkspaceId,
): GwsState {
  const g = gwsOfTerm(s, target, ws);
  if (!g) return s;
  return passActiveTerm(
    s,
    update(s, g.id, (x) => ({
      ...x,
      tabs: x.tabs.filter((r) => !sameTerm(r, target, ws)),
    })),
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
