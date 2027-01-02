// サイドバーに出す行（GUI のワークスペース 1 つが 1 行。#231）と、その下のタブの行を、ワークスペースの記録とマシンの一覧から組み立てる。
// 画面の仕組み（Solid）には依存しない。描くのは sidebar.tsx。
//
// 見た目は親 #271 のモックを元に、マシンの見出しをやめて Workspace band だけを 1 列に並べる（#201）。中のターミナルのタブが、
// マシンの kisui serve のワークスペース（Workspace）1 つに当たる。その名前・色・つながりは machine_bands.ts、並びの中での位置は
// row_position.ts。

import { T } from "../../i18n/index.ts";
import type {
  Workspace,
  WorkspaceId,
} from "../../infrastructure/rpc/protocol.ts";
import type { PageTab } from "../apps/page_tabs.ts";
import {
  refKey,
  type BrowserRef,
  type DbRef,
  type EmptyRef,
  type Gws,
  type GwsState,
  type TabRef,
  type TermRef,
} from "./model.ts";
import { autoName, displayName } from "./names.ts";
import { repTerm, shownPage } from "./shown_content.ts";
import {
  band,
  unsetTitle,
  type Band,
  type Health,
  type MachineGroup,
} from "./machine_bands.ts";
import { displayTabs } from "./mixed.ts";

/** GUI がフォーカスしているワークスペース（どのマシンの、どれか）。 */
export interface WorkspaceFocus {
  target: string;
  id: WorkspaceId;
}

/** サイドバーの 1 行（GUI のワークスペース 1 つ）。帯に、今出しているターミナルのタブのマシンの名前・色・つながりの状態を添える。 */
export interface Row {
  /** GUI のワークスペースの id（features/workspaces/model.ts） */
  gws: string;
  /**
   * 今出しているターミナルのタブのマシン（band.id がそのワークスペース）。
   * ターミナルのタブが無いワークスペース（ブラウザのタブだけ #257・空 #307）は ""（band.id は GUI のワークスペースの id。ターミナルのタブは無いので、マシンの名前も出さない）
   */
  target: string;
  /** マシンの名前（行の隅に小さく出す） */
  machine: string;
  /** マシンの色（D4）。タブの行のアイコンなどに使う */
  color: string;
  health: Health;
  band: Band;
  /** 帯の下のタブの並び */
  tabs: BandTabs;
}

/** タブの行の種類。empty は、まだ Pane の無い空のタブ */
export type TabItemKind = TabRef["kind"];

/** 帯の下に並べるタブの行（ターミナルのタブもブラウザのタブも DB のタブも、空のタブも）。 */
export interface TabItem {
  /** タブを指すキー（features/workspaces/model.ts の refKey） */
  key: string;
  kind: TabItemKind;
  /** タブの名前 */
  title: string;
  /**
   * 2 行目：ブラウザのタブは URL、DB のタブは名前を付けたときの接続の名前。分からなければ ""。
   * ターミナルのタブはいつも ""（フォルダの行は出さない。#550：フォルダはフォーカスしているペインで替わるので、
   * タブの決まった持ち物ではない。フォルダはツールチップ tip で見られる）
   */
  path: string;
  /** ツールチップ（ブラウザのタブは URL、ターミナルのタブはマシンとフォルダ、DB のタブは接続の名前とマシン） */
  tip: string;
  /** シークレットのタブか */
  incognito: boolean;
  /** プロキシ（#409）に通しているタブか（通していれば true。題の前に札を出す） */
  proxied?: boolean;
  /** ターミナルのタブで、ssh 先のプログラムが Window のマイクで録っているか（#717。録っている間 true。題の前に赤い札を出す） */
  mic?: boolean;
  /** ブラウザのタブのページが、問い（`confirm()` など）の答えを待っている。題の前に札を出す */
  pageAsk?: boolean;
  /** ブラウザのタブのページの favicon（#237。PNG の data: URL）。無ければ地球のアイコン */
  favicon?: string;
  /**
   * ターミナルのタブ・DB のタブのマシン（ブラウザのタブ・空のタブは undefined）。マシンは Pane ごとに決まるので、タブの行には名前を
   * 書かない。アイコンの色と、つながっていないときの丸に使う（tab_mark.ts）。種類の違う Pane を並べた Tab では、中身（members）がそれぞれ持つ
   */
  machine?: { name: string; color: string; health: Health };
  /** ターミナルのタブ・DB のタブのマシンとのつながり（ブラウザのタブは undefined）。"down" の行は薄く出す */
  health?: Health;
  /** ブラウザのタブの id（ターミナルのタブは undefined） */
  tab?: string;
  /** ターミナルのタブのマシンとワークスペース（ブラウザのタブは undefined） */
  term?: { target: string; ws: WorkspaceId };
  /**
   * タブが Detached Window（タブを 1 つ表示する別の Window。#606）にある。タブの行に印を出し、選ぶと Detached Window が前に出る（#614）。
   * 種類の違う Pane を並べた Tab は、中身が 1 つでも Detached Window にあれば true。Main Window にあるタブは省く
   */
  detached?: boolean;
  /** 2 つ以上の Pane を並べた Tab（ターミナルだけを分けた Tab も）。種類のアイコンの代わりに、分割のアイコンを出す（tab_mark.ts）。Pane が 1 つなら省く */
  split?: boolean;
  /** 種類の違う Pane を並べた Tab（mixed.ts）の、中身（並びの順）。1 つだけの Tab では省く */
  members?: TabItem[];
  /** 行の ✕ を出すか（どのタブもいつも。最後のタブを閉じても、ワークスペースは空のまま残る。#307） */
  closable: boolean;
}

/** 帯の下に並べるタブ。 */
export interface BandTabs {
  items: TabItem[];
  /** 出しているタブのキー（空のワークスペースは ""） */
  shown: string;
  /** 出しているタブの中で、キーを向けている中身のキー（1 つだけのタブなら shown と同じ） */
  active: string;
  /** そのワークスペースにフォーカスしているか（出しているタブを強く光らせる） */
  focused: boolean;
}

/** gwsRows の材料。 */
export interface RowContext {
  /** マシンごとの組（buildSidebar の結果） */
  groups: readonly MachineGroup[];
  /** マシンごとのワークスペース（ターミナルのタブ）の一覧 */
  workspaces: Record<string, Workspace[] | undefined>;
  focus: WorkspaceFocus | null;
  /**
   * GUI が今いるワークスペースの id。ターミナルのタブが無いワークスペース（#257）にいるときは、focus（ターミナルのタブのフォーカス）と食い違うので別に渡す。
   * 省くと、focus のターミナルのタブがあるワークスペース
   */
  current?: string;
  /** ブラウザのタブ（id → タブ）。内蔵ブラウザを使わなければ空 */
  browser: ReadonlyMap<string, PageTab>;
  /** ブラウザのタブに、人が名前を付けていないときの名前 */
  pageNameOf: (tab: PageTab) => string;
  /** ワークスペースの id → 出しているブラウザのタブの id */
  views: Readonly<Record<string, string>>;
  labelOf: (target: string) => string;
  colorOf: (target: string) => string;
  healthOf: (target: string) => Health;
  /** Tab に置いた App（key は refKey）が知らせた名前。無ければ空 */
  appTitleOf: (key: string) => string;
  /** ターミナルのタブ（マシンのワークスペース）を、プロキシ（#409）に通しているか。省くと、通していない */
  proxiedTerm?: (target: string, ws: WorkspaceId) => boolean;
  /** ターミナルのタブで、マイクで録っているか（#717）。省くと、録っていない */
  micTerm?: (target: string, ws: WorkspaceId) => boolean;
  /** タブを、Detached Window に出しているか（#614）。省くと、出していない */
  detached?: (ref: TabRef) => boolean;
}

/**
 * GUI のワークスペースを、サイドバーの行にする（並びは state.list の順）。
 * 行の帯は、そのワークスペースが今出しているターミナルのタブ（repTerm）で作る：マシンの名前・色・つながり、フォルダ・ブランチ。
 * 帯の名前は、ワークスペースの名前（付けていなければ「ws1」）。
 * マシンにつながっていなくて一覧が分からないタブは、最後に分かった名前で薄く出す（health は "down"）。
 */
export function gwsRows(state: GwsState, ctx: RowContext): Row[] {
  return state.list.flatMap((g): Row[] => {
    const rep = repTerm(g, ctx.focus, (t) => ctx.healthOf(t) === "up");
    const focused =
      ctx.current !== undefined
        ? g.id === ctx.current
        : g.tabs.some(
            (r) =>
              r.kind === "term" &&
              r.target === ctx.focus?.target &&
              r.ws === ctx.focus.id,
          );
    const made = new Map<string, TabItem>();
    for (const r of g.tabs) {
      const item = itemOf(r, ctx);
      if (item)
        made.set(
          item.key,
          ctx.detached?.(r) ? { ...item, detached: true } : item,
        );
    }
    const display = displayTabs(
      g,
      g.tabs.filter((r) => made.has(refKey(r))),
    );
    const items = display.map((d) => {
      const [first, ...rest] = d.refs.map((r) => made.get(refKey(r))!);
      return rest.length > 0
        ? mixedItem([first, ...rest], d.mixed?.name)
        : first;
    });
    const tabs = (active: string): BandTabs => ({
      items,
      shown:
        display.find((d) => d.refs.some((r) => refKey(r) === active))?.key ??
        active,
      active,
      focused,
    });
    const page = shownPage(g, ctx.views[g.id], (id) => ctx.browser.has(id));
    if (!rep) {
      // ターミナルのタブが無いワークスペース。ブラウザのタブはあるのに 1 つも出せなければ（内蔵ブラウザを無効にしている）、行を出さない
      // （記録は残すので、有効に戻せばまた出る）。タブが 1 つも無い空のワークスペース（#307）は出す
      if (items.length === 0 && g.tabs.length > 0) return [];
      return [
        {
          gws: g.id,
          target: "",
          machine: "",
          color: ctx.colorOf(""),
          health: "up",
          band: bandOfTermless(g, focused),
          tabs: tabs(page ? refKey(page) : ""),
        },
      ];
    }
    return [
      {
        gws: g.id,
        target: rep.target,
        machine: ctx.labelOf(rep.target),
        color: ctx.colorOf(rep.target),
        health: ctx.healthOf(rep.target),
        band: bandOf(g, rep, focused, ctx),
        tabs: tabs(refKey(page ?? rep)),
      },
    ];
  });
}

/** ターミナルのタブが無い Workspace band（ワークスペースの名前だけ。フォルダ・ブランチは無い）。id は GUI のワークスペースの id。 */
function bandOfTermless(g: Gws, focused: boolean): Band {
  return {
    id: g.id,
    title: displayName(g),
    label: g.name,
    autoTitle: autoName(g.num),
    path: false,
    unset: false,
    detail: "",
    dir: "",
    branch: "",
    sha: "",
    note: "",
    num: "",
    root: "",
    focused,
  };
}

/** 行が、ターミナルのタブが無いワークスペース（ブラウザのタブだけ #257・空 #307）のものか。そのときの target は ""（Row.target） */
export const isTermless = (r: Pick<Row, "target">): boolean => r.target === "";

/**
 * Workspace band。rep（今出しているターミナルのタブ）の一覧があればフォルダ・ブランチを出し、
 * 無ければ（つながっていない）最後に分かった名前を 2 行目に出す。帯の名前はワークスペースの名前。
 */
function bandOf(g: Gws, rep: TermRef, focused: boolean, ctx: RowContext): Band {
  const w = ctx.workspaces[rep.target]?.find((x) => x.id === rep.ws);
  const name = displayName(g);
  if (w)
    return {
      ...band({ ...w, label: name }, focused),
      label: g.name,
      autoTitle: autoName(g.num),
    };
  return {
    id: rep.ws,
    title: name,
    label: g.name,
    autoTitle: autoName(g.num),
    path: false,
    unset: false,
    detail: rep.title,
    dir: rep.title,
    branch: "",
    sha: "",
    note: "",
    num: "",
    root: "",
    focused,
  };
}

/** タブ 1 つの行。出せないタブ（もう無いブラウザのタブ）は undefined。 */
function itemOf(r: TabRef, ctx: RowContext): TabItem | undefined {
  switch (r.kind) {
    case "term":
      return termItem(r, ctx);
    case "db":
      return dbItem(r, ctx);
    case "browser":
      return browserItem(r, ctx);
    case "empty":
      return emptyItem(r);
  }
}

/** ターミナルのタブに並んでいる Pane の数。ターミナルの場所に出すもの（ExtraPane.over）は、自分の場所を持たないので数えない。 */
const paneCount = (w: Workspace): number =>
  w.terms.length + (w.extras ?? []).filter((x) => x.over === undefined).length;

/** ターミナルのタブの行。名前はマシンの一覧にあればその名前、無ければ最後に分かった名前。 */
function termItem(r: TermRef, ctx: RowContext): TabItem {
  const tw = ctx.workspaces[r.target]?.find((x) => x.id === r.ws);
  const health = ctx.healthOf(r.target);
  const machine = ctx.labelOf(r.target);
  return {
    key: refKey(r),
    kind: "term",
    title: tw ? band(tw, false).title : r.title || unsetTitle(),
    path: "",
    tip: tw?.folder
      ? T("termTab.tip", { machine, folder: tw.folder })
      : machine,
    incognito: false,
    ...(ctx.proxiedTerm?.(r.target, r.ws) ? { proxied: true } : {}),
    ...(ctx.micTerm?.(r.target, r.ws) ? { mic: true } : {}),
    ...(tw && paneCount(tw) > 1 ? { split: true } : {}),
    machine: { name: machine, color: ctx.colorOf(r.target), health },
    health,
    term: { target: r.target, ws: r.ws },
    closable: true,
  };
}

/** 種類の違う Pane を並べた Tab の行。名前は、付けた名前、無ければ先頭の中身の名前（全部の名前はツールチップに出す）。マシンは中身がそれぞれ持つ。薄く出すのは、どの中身もつながっていないときだけ。 */
function mixedItem(members: [TabItem, ...TabItem[]], name?: string): TabItem {
  const [first] = members;
  return {
    key: first.key,
    kind: first.kind,
    title: name ?? first.title,
    path: "",
    tip: members
      .map((m) => (m.tip ? `${m.title}: ${m.tip}` : m.title))
      .join("\n"),
    incognito: members.some((m) => m.incognito),
    ...(members.some((m) => m.proxied) ? { proxied: true } : {}),
    ...(members.some((m) => m.mic) ? { mic: true } : {}),
    ...(members.some((m) => m.pageAsk) ? { pageAsk: true } : {}),
    // 一部だけが Detached Window に残っていることもある。そのときも、Tab 全体を「出している」と扱う（detach.ts の isDetached と同じ）
    ...(members.some((m) => m.detached) ? { detached: true } : {}),
    ...(members.every((m) => m.health === "down")
      ? { health: "down" as const }
      : {}),
    split: true,
    members,
    closable: true,
  };
}

/** ブラウザのタブの行。タブがもう無ければ undefined（行を出さない）。 */
function browserItem(r: BrowserRef, ctx: RowContext): TabItem | undefined {
  const t = ctx.browser.get(r.id);
  if (!t) return undefined;
  const title = r.name || ctx.pageNameOf(t);
  return {
    key: refKey(r),
    kind: "browser",
    tab: r.id,
    title,
    path: t.url,
    tip: t.url,
    incognito: !!t.incognito,
    ...(t.proxy ? { proxied: true } : {}),
    ...(t.ask ? { pageAsk: true } : {}),
    ...(t.favicon ? { favicon: t.favicon } : {}),
    closable: true,
  };
}

/** 空のタブの行。名前は、付けた名前、無ければ「空のタブ」。 */
const emptyItem = (r: EmptyRef): TabItem => ({
  key: refKey(r),
  kind: "empty",
  tab: r.id,
  title: r.name || T("emptyTab.name"),
  path: "",
  tip: "",
  incognito: false,
  closable: true,
});

/**
 * DB のタブの行（#347）。名前は、付けた名前、無ければ App が知らせた名前（接続の名前）。マシンは、接続を書いたマシン（そのマシンの kisui serve が DB につなぐ）。
 * 名前を付けたときは、2 行目に接続の名前を出す。
 */
function dbItem(r: DbRef, ctx: RowContext): TabItem {
  const health = ctx.healthOf(r.target);
  const machine = ctx.labelOf(r.target);
  const key = refKey(r);
  const auto = ctx.appTitleOf(key);
  return {
    key,
    kind: "db",
    tab: r.id,
    title: r.name || auto,
    path: r.name ? auto : "",
    tip: T("dbTab.tip", { connection: auto, machine }),
    incognito: false,
    machine: { name: machine, color: ctx.colorOf(r.target), health },
    health,
    closable: true,
  };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { paneKey } = await import("./mixed.ts");
  const { key, right, tab, workspaces } =
    await import("../../../tests/support/workspaces.ts");

  /** マシンの一覧にある、ターミナルのタブ */
  const ws = (id: string, over: Partial<Workspace> = {}): Workspace => ({
    id,
    folder: `/src/${id}`,
    kind: "git",
    name: id,
    terms: ["p1"],
    ...over,
  });
  const page = (id: string, over: Partial<PageTab> = {}): [string, PageTab] => [
    id,
    {
      id,
      target: "a",
      workspace: "",
      url: `https://${id}.example/`,
      title: `題 ${id}`,
      ...over,
    },
  ];
  const PROXY = { scope: "s", port: 1, machine: "a" };
  /** マシン a（一覧に w1 と w2）はつながっていて、off は切れている。ブラウザのタブは t1 と t2。 */
  const rowsOf = (state: GwsState, over: Partial<RowContext> = {}): Row[] =>
    gwsRows(state, {
      groups: [],
      workspaces: { a: [ws("w1"), ws("w2")] },
      focus: null,
      browser: new Map([page("t1"), page("t2")]),
      pageNameOf: (t) => t.title,
      views: {},
      labelOf: (t) => `M-${t}`,
      colorOf: (t) => `#${t}`,
      healthOf: (t) => (t === "off" ? "down" : "up"),
      appTitleOf: () => "prod",
      ...over,
    });
  /** タブ 1 つだけのワークスペースの、そのタブの行 */
  const itemOf1 = (ref: TabRef, over?: Partial<RowContext>): TabItem =>
    rowsOf(workspaces({ g: [] }, { g: { tabs: [ref] } }), over)[0].tabs
      .items[0];

  describe("ワークスペースの行", () => {
    it("並びの順に 1 列に出し、今出しているターミナルのタブのマシンの名前・色・つながりを添える", () => {
      const rows = rowsOf(
        workspaces(
          { g1: ["a:w1"], g2: ["off:w9", "a:w2"], g3: ["off:w9"] },
          { g2: { name: "調査" } },
        ),
      );
      expect(
        rows.map((r) => [r.gws, r.target, r.machine, r.color, r.health]),
      ).toStrictEqual([
        ["g1", "a", "M-a", "#a", "up"],
        // 最後に使ったタブのマシンが切れていれば、つながっているマシンのタブ
        ["g2", "a", "M-a", "#a", "up"],
        ["g3", "off", "M-off", "#off", "down"],
      ]);
      expect(
        rows.map(({ band: b }) => [b.id, b.title, b.label, b.autoTitle, b.dir]),
      ).toStrictEqual([
        ["w1", "ws1", "", "ws1", "w1"],
        ["w2", "調査", "調査", "ws2", "w2"],
        // つながっていなければ、最後に分かった名前
        ["w9", "ws3", "", "ws3", "w9"],
      ]);
    });

    it("ターミナルのタブが無いワークスペースは、マシンの名前を出さない（#257）。空のもの（#307）は出し、出せるタブが 1 つも無いもの（内蔵ブラウザを使わない）は出さない", () => {
      const rows = rowsOf(
        workspaces({ g1: ["page:t1"], g2: [], g3: ["page:gone"] }),
      );
      expect(
        rows.map((r) => [
          r.gws,
          r.target,
          r.machine,
          r.band.id,
          r.band.title,
          r.tabs.shown,
        ]),
      ).toStrictEqual([
        ["g1", "", "", "g1", "ws1", key("page:t1")],
        ["g2", "", "", "g2", "ws2", ""],
      ]);
      expect(rows.every(isTermless)).toBe(true);
    });

    it("今いるワークスペースは、current。渡さなければ、フォーカスのターミナルのタブがあるもの", () => {
      const focused = (over: Partial<RowContext>) =>
        rowsOf(workspaces({ g1: ["a:w1"], g2: [] }), over).map((r) => [
          r.band.focused,
          r.tabs.focused,
        ]);
      const focus = { target: "a", id: "w1" };
      expect(focused({ focus })).toStrictEqual([
        [true, true],
        [false, false],
      ]);
      expect(focused({ focus, current: "g2" })).toStrictEqual([
        [false, false],
        [true, true],
      ]);
    });

    it("出しているタブは、views のページ（ブラウザ・DB）、無ければ最後に使ったターミナルのタブ", () => {
      const s = workspaces({ g1: ["a:w1", "page:t1", "db:d1"] });
      const shown = (view?: string) =>
        rowsOf(s, { views: view ? { g1: view } : {} })[0].tabs.shown;
      expect(shown()).toBe(key("a:w1"));
      expect(shown("t1")).toBe(key("page:t1"));
      expect(shown("d1")).toBe(key("db:d1"));
    });
  });

  describe("タブの行", () => {
    it("ターミナル：フォルダの行は出さず（#550）、マシンとフォルダはツールチップで見られる", () => {
      expect(itemOf1(tab("a:w1"))).toStrictEqual({
        key: key("a:w1"),
        kind: "term",
        title: "w1",
        path: "",
        tip: T("termTab.tip", { machine: "M-a", folder: "/src/w1" }),
        incognito: false,
        machine: { name: "M-a", color: "#a", health: "up" },
        health: "up",
        term: { target: "a", ws: "w1" },
        closable: true,
      });
      expect(
        itemOf1(tab("a:w1"), { proxiedTerm: () => true, micTerm: () => true }),
      ).toMatchObject({ proxied: true, mic: true });
    });

    it("つながっていないマシンのターミナルは、最後に分かった名前で出す。名前が無ければ、フォルダ未定の名前", () => {
      const off = tab("off:w9");
      expect(itemOf1({ ...off, title: "前の名前" })).toMatchObject({
        title: "前の名前",
        tip: "M-off",
        health: "down",
      });
      expect(itemOf1({ ...off, title: "" }).title).toBe(unsetTitle());
    });

    it("Pane を 2 つ以上並べたターミナルには、split が付く。ターミナルの場所に出す App は数えない", () => {
      const extra = (over?: string) => ({
        id: "x1",
        kind: "app" as const,
        path: "",
        mime: "",
        size: 0,
        ...(over ? { over } : {}),
      });
      const splitOf = (w: Partial<Workspace>) =>
        itemOf1(tab("a:w1"), { workspaces: { a: [ws("w1", w)] } }).split;
      expect(splitOf({})).toBeUndefined();
      expect(splitOf({ extras: [extra("p1")] })).toBeUndefined();
      expect(splitOf({ extras: [extra()] })).toBe(true);
      expect(splitOf({ terms: ["p1", "p2"] })).toBe(true);
    });

    it("ブラウザ：付けた名前、無ければページの名前。2 行目とツールチップは URL", () => {
      const plain: TabItem = {
        key: key("page:t1"),
        kind: "browser",
        tab: "t1",
        title: "題 t1",
        path: "https://t1.example/",
        tip: "https://t1.example/",
        incognito: false,
        closable: true,
      };
      expect(itemOf1(tab("page:t1"))).toStrictEqual(plain);
      const marks = { incognito: true, proxy: PROXY, favicon: "data:x" };
      expect(
        itemOf1(
          { ...tab("page:t1"), name: "メモ" },
          { browser: new Map([page("t1", { ...marks, ask: {} as never })]) },
        ),
      ).toStrictEqual({
        ...plain,
        title: "メモ",
        incognito: true,
        proxied: true,
        pageAsk: true,
        favicon: "data:x",
      });
    });

    it("DB（#347）：App が知らせた名前。名前を付ければそれで、2 行目に App の名前。マシンは、接続を書いたマシン", () => {
      const plain: TabItem = {
        key: key("db:d1"),
        kind: "db",
        tab: "d1",
        title: "prod",
        path: "",
        tip: T("dbTab.tip", { connection: "prod", machine: "M-dev" }),
        incognito: false,
        machine: { name: "M-dev", color: "#dev", health: "up" },
        health: "up",
        closable: true,
      };
      expect(itemOf1(tab("db:d1"))).toStrictEqual(plain);
      expect(itemOf1({ ...tab("db:d1"), name: "main" })).toStrictEqual({
        ...plain,
        title: "main",
        path: "prod",
      });
    });

    it("空のタブ：付けた名前、無ければ「空のタブ」", () => {
      expect(itemOf1(tab("empty:e1")).title).toBe(T("emptyTab.name"));
      expect(itemOf1({ ...tab("empty:e1"), name: "n" }).title).toBe("n");
    });

    it("種類で分けず、開いた順に出す。もう無いブラウザのタブは出さず、Detached Window にあるタブには印を付ける（#614）", () => {
      const s = workspaces({ g1: ["page:t1", "a:w1", "page:gone", "db:d1"] });
      const [r] = rowsOf(s, { detached: (ref) => ref.kind === "term" });
      expect(r.tabs.items.map((i) => [i.key, i.detached])).toStrictEqual([
        [key("page:t1"), undefined],
        [key("a:w1"), true],
        [key("db:d1"), undefined],
      ]);
    });
  });

  describe("種類の違う Pane を並べた Tab の行（#753）", () => {
    const at = (
      over: Partial<RowContext> = {},
      name?: string,
      term = "a:w1" as const,
    ) =>
      rowsOf(
        workspaces(
          { g1: [term, "page:t1"] },
          {
            g1: {
              mixed: [
                {
                  id: "m1",
                  tree: right(paneKey("a", "w1", "p1"), key("page:t1")),
                  ...(name ? { name } : {}),
                },
              ],
            },
          },
        ),
        over,
      )[0].tabs;

    it("1 行にまとめ、どの中身を出していても、その行が出しているタブになる", () => {
      const t = at({ views: { g1: "t1" } });
      expect(t.items.length).toBe(1);
      expect(t.items[0]).toMatchObject({
        key: key("a:w1"),
        kind: "term",
        title: "w1",
        split: true,
        closable: true,
      });
      expect(t.items[0].members?.map((m) => m.key)).toStrictEqual([
        key("a:w1"),
        key("page:t1"),
      ]);
      expect([t.shown, t.active]).toStrictEqual([key("a:w1"), key("page:t1")]);
      expect(at().active).toBe(key("a:w1"));
      expect(at({}, "作業").items[0].title).toBe("作業");
    });

    it("行に出さない中身の名前も、ツールチップで見られる", () => {
      const tip = T("termTab.tip", { machine: "M-a", folder: "/src/w1" });
      expect(at().items[0].tip).toBe(`w1: ${tip}\n題 t1: https://t1.example/`);
    });

    it("中身のどれか 1 つに印があれば、行にも付く。薄く出すのは、どの中身もつながっていないときだけ", () => {
      const marked = at({
        micTerm: () => true,
        detached: (ref) => ref.kind === "browser",
        healthOf: () => "down",
        browser: new Map([
          page("t1", { incognito: true, proxy: PROXY, ask: {} as never }),
        ]),
      }).items[0];
      expect(marked).toMatchObject({
        incognito: true,
        proxied: true,
        mic: true,
        pageAsk: true,
        detached: true,
      });
      expect(marked.health).toBeUndefined();
      const both = workspaces(
        { g1: ["a:w1", "db:d1"] },
        {
          g1: {
            mixed: [
              {
                id: "m1",
                tree: right(paneKey("a", "w1", "p1"), key("db:d1")),
              },
            ],
          },
        },
      );
      expect(
        rowsOf(both, { healthOf: () => "down" })[0].tabs.items[0].health,
      ).toBe("down");
    });
  });
}
