// 左の一覧（D1）に出すものを、接続の状態とワークスペースの一覧から組み立てる。
// 画面の仕組み（Solid）には依存しない。描くのは Sidebar.tsx。
//
// 見た目は親 #271 のモックを元に、マシンの見出しをやめて Workspace band だけを 1 列に並べる（#201）。
// 帯は GUI のワークスペース（features/workspaces/model.ts。#231）1 つが 1 つ。中のターミナルのタブがマシンの kisui serve のワークスペース（Workspace）1 つに当たる。
// 各帯の隅にマシンの名前と状態を出す。上への固定（D3）は Sidebar.tsx、
// マシンごとの色（D4）の決め方と保存は colors.ts。

import { T } from "../../i18n/index.ts";
import type {
  Workspace,
  WorkspaceId,
} from "../../infrastructure/rpc/protocol.ts";
import { LOCAL } from "../sessions/native.ts";
import { localLabel } from "../sessions/machines.ts";
import type { SessionState } from "../sessions/session.ts";
import { MACHINE_COLORS } from "../sessions/colors.ts";
import type { PageTab } from "../apps/pageTabs.ts";
import {
  autoName,
  displayName,
  refKey,
  repTerm,
  shownPage,
  gwsOfTerm,
  type BrowserRef,
  type DbRef,
  type EmptyRef,
  type Gws,
  type GwsState,
  type TabRef,
  type TermRef,
} from "./model.ts";
import { displayTabs } from "./mixed.ts";

/** GUI がフォーカスしているワークスペース（どのマシンの、どれか）。 */
export interface WorkspaceFocus {
  target: string;
  id: WorkspaceId;
}

/** 見出しの横の丸。つながっている・つなぎ直している・それ以外。 */
export type Health = "up" | "pending" | "down";

/** フォルダが決まっていない Workspace band の名前。 */
export const unsetTitle = (): string => T("sidebar.noFolder");

/** ワークスペース 1 つ分の帯に出すもの。 */
export interface Band {
  id: WorkspaceId;
  /** 帯の名前。目印（.git / .shijimi-editor/）が無いワークスペースはフォルダのパス。フォルダ未定なら unsetTitle() */
  title: string;
  /** ユーザーがつけた名前（無ければ ""。title は、あればこれになる） */
  label: string;
  /** 名前をつけていないときの title（名前のその場の入力欄の「空なら」に出す） */
  autoTitle: string;
  /** title がパスなら true（等幅で出す） */
  path: boolean;
  /** フォルダ未定か */
  unset: boolean;
  /** 2 行目の全文（ディレクトリ名 · ブランチ (sha)、「git なし」、同じフォルダの 2 つ目からの番号をつなげたもの）。画面は下の dir / branch / sha / note / num を別々に描くので、これはテストでの確かめ用 */
  detail: string;
  /** 2 行目の先頭に出すディレクトリ名。名前を変えた帯だけ（名前を変えていない帯は、1 行目がディレクトリ名）。無ければ "" */
  dir: string;
  /** ブランチ名。detached HEAD・git なしなら "" */
  branch: string;
  /** HEAD の short sha。読めなければ "" */
  sha: string;
  /** 「git なし」（git の無いフォルダ）。それ以外は "" */
  note: string;
  /** 同じフォルダの 2 つ目からの番号（「#2」）。無ければ "" */
  num: string;
  /** ツールチップに出すフォルダのパス（未定なら ""） */
  root: string;
  focused: boolean;
}

/** マシン 1 台分（見出しと、その下の帯）に出すもの。 */
export interface MachineGroup {
  target: string;
  /** 見出しの文字（ローカル / 付けた名前 / ssh の行き先） */
  label: string;
  /** 名前を変えたり外したり切ったりできるか（「ローカル」はできない） */
  removable: boolean;
  /** config.toml にだけ書いたマシンか（Dialog は config.toml に書かない）。外せず、名前も変えられない */
  fixed: boolean;
  /** マシンの色（D4）。見出しと帯の左端の線などに使う */
  color: string;
  health: Health;
  bands: Band[];
}

/** つなぎ先の表示名（名前を付けていないとき）。 */
export const machineLabel = (t: string): string =>
  t === LOCAL ? localLabel() : t;

/** 見出しの丸の色分け。 */
export function health(s: SessionState | undefined): Health {
  switch (s?.kind) {
    case "connected":
      return "up";
    case "connecting":
    case "reconnecting":
    case "installing":
      return "pending";
    default:
      return "down";
  }
}

/**
 * ワークスペース 1 つを帯にする。nth は、同じマシンで同じフォルダを指す何番目のワークスペースか（1 から）。
 * 同じフォルダのワークスペースは名前が同じになるので、2 つ目からは番号を付けて見分ける。
 * ユーザーがつけた名前（w.label）があれば、帯の名前はそれになる（番号は付けない。ブランチなどはそのまま出す）。
 */
export function band(w: Workspace, focused: boolean, nth = 1): Band {
  const label = w.label ?? "";
  const auto = autoBand(w, focused, label ? 1 : nth);
  if (!label) return auto;
  // 名前を変えた帯は、1 行目がディレクトリ名でなくなるので、2 行目の先頭にディレクトリ名を足す
  const dir = w.folder === null ? "" : w.name || w.folder;
  return {
    ...auto,
    title: label,
    label,
    path: false,
    unset: false,
    dir,
    detail: detailText(dir, auto.branch, auto.sha, auto.note, auto.num),
  };
}

/** ブランチと short sha を「main (9e11274)」の形にする。ブランチが無ければ「(9e11274)」、sha が無ければブランチだけ。 */
export function branchText(branch: string, sha: string): string {
  if (!sha) return branch;
  return branch ? `${branch} ${shaText(sha)}` : shaText(sha);
}

/** 名前を変えた帯の 2 行目で、ディレクトリ名とその後ろを分ける字。 */
export const DIR_SEP = "·";

/** short sha を「(9e11274)」の形にする。 */
export const shaText = (sha: string): string => `(${sha})`;

/** 2 行目の全文。ディレクトリ名は「 · 」で区切り、残りは空白でつなぐ。 */
function detailText(
  dir: string,
  branch: string,
  sha: string,
  note: string,
  num: string,
): string {
  const rest = [branchText(branch, sha), note, num].filter(Boolean).join(" ");
  return dir && rest ? `${dir} ${DIR_SEP} ${rest}` : dir || rest;
}

function autoBand(w: Workspace, focused: boolean, nth: number): Band {
  const num = nth > 1 ? `#${nth}` : "";
  if (w.folder === null) {
    return {
      id: w.id,
      title: unsetTitle(),
      label: "",
      autoTitle: unsetTitle(),
      path: false,
      unset: true,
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
  const shown = w.display || w.folder;
  const title = w.kind === "cwd" ? shown : w.name || shown;
  const branch = w.kind === "cwd" ? "" : (w.branch ?? "");
  const sha = w.kind === "cwd" ? "" : (w.sha ?? "");
  const note = w.kind === "cwd" ? T("sidebar.noGit") : "";
  return {
    id: w.id,
    title,
    label: "",
    autoTitle: title,
    path: w.kind === "cwd" || !w.name,
    unset: false,
    detail: detailText("", branch, sha, note, num),
    dir: "",
    branch,
    sha,
    note,
    num,
    root: w.folder,
    focused,
  };
}

/**
 * 一覧を組み立てる。targets はつないだ（つなごうとしている）つなぎ先で、この順に並べる。
 * 帯は kisui serve の workspace.list と同じく作った順。
 * colors はつなぎ先 → 色（colors.ts の machineColors）。無いつなぎ先は候補の最初の色にする。
 * labelOf は見出しの文字（省くと machineLabel）。
 * fixedOf は config.toml にだけ書いたマシンか（省くと全部 false）。
 */
export function buildSidebar(
  targets: string[],
  states: Record<string, SessionState | undefined>,
  workspaces: Record<string, Workspace[] | undefined>,
  focus: WorkspaceFocus | null,
  colors: Record<string, string> = {},
  labelOf: (target: string) => string = machineLabel,
  fixedOf: (target: string) => boolean = () => false,
): MachineGroup[] {
  return targets.map((target) => {
    const ws = workspaces[target] ?? [];
    const seen = new Map<string, number>();
    const nth = ws.map((w) => {
      if (w.folder === null || w.label) return 1; // 名前をつけたものは、番号を数えない（帯にも付けない）
      const n = (seen.get(w.folder) ?? 0) + 1;
      seen.set(w.folder, n);
      return n;
    });
    return {
      target,
      label: labelOf(target),
      removable: target !== LOCAL,
      fixed: fixedOf(target),
      color: colors[target] ?? MACHINE_COLORS[0],
      health: health(states[target]),
      bands: ws.map((w, i) =>
        band(w, focus?.target === target && focus.id === w.id, nth[i]),
      ),
    };
  });
}

/**
 * 今いるワークスペースが無いとき（起動した直後・今のワークスペースを閉じて移り先も無いとき）に入る GUI のワークスペースと、そこで出すターミナルのタブ。
 * マシンの kisui serve のフォーカス（serveFocus の順）のターミナルのタブを持つワークスペースのうち、最初のもの。無ければ undefined。
 * 今いるワークスペースがあるときは、kisui serve のフォーカスが変わっても移らない（GUI のワークスペースを決めるのは GUI。#307）。
 */
export function gwsOfServeFocus(
  state: GwsState,
  serveFocus: Record<string, WorkspaceId | null | undefined>,
): { gws: Gws; term: { target: string; ws: WorkspaceId } } | undefined {
  for (const [target, ws] of Object.entries(serveFocus)) {
    if (ws == null) continue;
    const g = gwsOfTerm(state, target, ws);
    if (g) return { gws: g, term: { target, ws } };
  }
  return undefined;
}

/**
 * どのマシンの kisui serve もフォーカスを持っていないとき（kisui serve が workspaces.json から戻して起動した）に、入る GUI のワークスペースと、そこで出すターミナルのタブ。
 * つながる途中のマシンと、つながったがフォーカスを尋ね終えていないマシンがあるうちは "wait"（そのマシンが覚えているフォーカスに入れるように、待つ）。
 * 失敗・切断したマシンは待たない。待たなくてよくなったら、並びで最初の、つながっている行。無ければ undefined。
 * 行が選んだターミナルのタブ（つながっているマシンのもの）を添える。ターミナルのタブが無い行は term を付けない。
 */
export function gwsWithoutServeFocus(
  rows: Row[],
  machines: { health: Health; focusKnown: boolean }[],
  /** マシン以外に待つものが済んだか（マシンへのつなぎを始め終えた・内蔵ブラウザのタブを読み終えた）。false なら "wait" */
  ready: boolean,
):
  | { gws: string; term?: { target: string; ws: WorkspaceId } }
  | "wait"
  | undefined {
  if (
    !ready ||
    machines.some(
      (m) => m.health === "pending" || (m.health === "up" && !m.focusKnown),
    )
  )
    return "wait";
  const r = rows.find((x) => x.health === "up");
  if (!r) return undefined;
  return isTermless(r)
    ? { gws: r.gws }
    : { gws: r.gws, term: { target: r.target, ws: r.band.id } };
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
   * 書かない。アイコンの色と、つながっていないときの丸に使う（tabMark.ts）。種類の違う Pane を並べた Tab では、中身（members）がそれぞれ持つ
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
  /** 2 つ以上の Pane を並べた Tab（ターミナルだけを分けた Tab も）。種類のアイコンの代わりに、分割のアイコンを出す（tabMark.ts）。Pane が 1 つなら省く */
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

/**
 * サイドバーに出す行（フォーカスしているワークスペース）と、その並びの中での位置。
 * フォーカスしている行が無ければ null（ワークスペースが 1 つも無いときなど）。
 */
export interface FocusedRow {
  row: Row;
  /** 並びの何番目か（1 から） */
  index: number;
  /** 全部でいくつか */
  total: number;
}

/** 一覧から、フォーカスしている行を取り出す。 */
export function focusedRow(rows: readonly Row[]): FocusedRow | null {
  const i = rows.findIndex((r) => r.band.focused);
  if (i < 0) return null;
  return { row: rows[i], index: i + 1, total: rows.length };
}

/** キーで移る向き。サイドバーで下・次は "next"、上・前は "prev"。 */
export type Step = "next" | "prev";

/**
 * サイドバーの次・前のワークスペース（1 列の並びで）の id。from（今のワークスペース。キーで続けて移っている途中なら向かっている先）から数える。
 * 端では反対の端へ回る。from が無い（または並びに無い）ときは、次なら先頭、前なら末尾。ワークスペースが 1 つも無ければ null。
 */
export function stepRow(
  rows: readonly { gws: string }[],
  from: string | null,
  step: Step,
): string | null {
  const n = rows.length;
  if (n === 0) return null;
  const i = from === null ? -1 : rows.findIndex((r) => r.gws === from);
  if (i < 0) return (step === "next" ? rows[0] : rows[n - 1]).gws;
  return rows[(i + (step === "next" ? 1 : n - 1)) % n].gws;
}

/** タブの段が、見せるかどうかを決めるときの、ある時点のタブ（#284）。 */
export interface TabsSnapshot {
  gws: string;
  keys: string[];
  shown: string;
}

/**
 * タブの段で、見える所までスクロールするタブのキー（無ければ undefined）。
 * - 初めて描いたとき・別のワークスペースに移ったとき・タブが空から一度に埋まったとき（起動直後に後から届く）：出しているタブ
 * - 出しているタブが替わったとき：出しているタブ（足したタブが出ることが多いので、足したタブより先）
 * - 出しているタブは同じで、タブが増えたとき：増えたうちの最後のタブ
 * - 減った・並べ替えただけのとき：スクロールしない
 */
export function tabToReveal(
  prev: TabsSnapshot | undefined,
  now: TabsSnapshot,
): string | undefined {
  const shown = now.keys.includes(now.shown) ? now.shown : undefined;
  if (!prev || prev.gws !== now.gws || prev.keys.length === 0) return shown;
  if (prev.shown !== now.shown) return shown;
  const added = now.keys.filter((k) => !prev.keys.includes(k));
  return added[added.length - 1];
}

/**
 * 並び list の中のワークスペース gid に一番近い、サイドバーの行（rows。gid そのものは行に無くてよい）。
 * 並びで後ろの行、無ければ前の行。行が 1 つも無ければ undefined。行に出なくなった今いるワークスペースから移る先。
 */
export function rowNear<R extends { gws: string }>(
  list: readonly { id: string }[],
  rows: readonly R[],
  gid: string,
): R | undefined {
  const at = (id: string) => list.findIndex((g) => g.id === id);
  const i = at(gid);
  const others = rows.filter((r) => r.gws !== gid);
  return (
    others.find((r) => at(r.gws) > i) ??
    [...others].reverse().find((r) => at(r.gws) < i) ??
    others[0]
  );
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const assert: typeof import("vitest").assert = import.meta.vitest.assert;
  const { addPage, reconcile } = await import("./membership.ts");
  const { paneKey, renameMixed } = await import("./mixed.ts");
  const { browserKey } = await import("./refs.ts");
  const { addEmptyWorkspace, addWorkspace, dbKey, EMPTY_GWS, termKey } =
    await import("./model.ts");
  const { setLang } = await import("../../i18n/index.ts");

  // 日本語の文で確かめる（画面の言葉の既定は英語）
  setLang("ja");

  /** root はフォルダ（省くか null ならフォルダ未定）。 */
  const ws = (
    w: Partial<Workspace> & { id: string; root?: string | null },
  ): Workspace => {
    const { root, ...rest } = w;
    const folder = root ?? null;
    return {
      folder,
      kind: folder === null ? null : "git",
      name: folder === null ? null : (folder.split("/").at(-1) ?? ""),
      terms: [`p-${w.id}`],
      ...rest,
    };
  };

  /**
   * マシンの一覧から、サイドバーの行を作る（ワークスペース 1 つ = ターミナルのタブ 1 つ = GUI のワークスペース 1 つ）。
   * state を渡すと、その GUI のワークスペースで作る。
   */
  function rowsOf(
    targets: string[],
    lists: Record<string, Workspace[]>,
    focus: { target: string; id: string } | null,
    opts: {
      states?: Record<string, SessionState | undefined>;
      colors?: Record<string, string>;
      legacy?: { target: string; id: string }[];
      state?: GwsState;
    } = {},
  ): Row[] {
    const groups = buildSidebar(
      targets,
      opts.states ?? {},
      lists,
      focus,
      opts.colors ?? {},
    );
    const state =
      opts.state ??
      reconcile(EMPTY_GWS, {
        lists: Object.fromEntries(
          Object.entries(lists).map(([t, l]) => [
            t,
            l.map((w) => ({ id: w.id, title: band(w, false).title })),
          ]),
        ),
        legacyOrder: opts.legacy,
      }).state;
    const group = (t: string) => groups.find((g) => g.target === t)!;
    return gwsRows(state, {
      groups,
      workspaces: lists,
      focus,
      pageNameOf: (t) => t.title,
      browser: new Map(),
      views: {},
      labelOf: machineLabel,
      colorOf: (t) => group(t).color,
      healthOf: (t) => group(t).health,
      appTitleOf: () => "",
    });
  }

  describe("band", () => {
    it("git のワークスペースは名前とブランチ", () => {
      const b = band(
        ws({ id: "a", root: "/src/shijimi-editor", branch: "main" }),
        false,
      );
      expect(b.title).toBe("shijimi-editor");
      expect(b.detail).toBe("main");
      expect(b.path).toBe(false);
      expect(b.root).toBe("/src/shijimi-editor");
    });

    it("2 行目は「ブランチ (short sha)」。detached HEAD なら「(sha)」、sha が読めなければブランチだけ", () => {
      const b = band(
        ws({ id: "a", root: "/src/x", branch: "main", sha: "9e11274" }),
        false,
      );
      expect(b.detail).toBe("main (9e11274)");
      expect(b.dir).toBe("");
      expect(b.branch).toBe("main");
      expect(b.sha).toBe("9e11274");
      expect(
        band(ws({ id: "d", root: "/src/x", sha: "9e11274" }), false).detail,
      ).toBe("(9e11274)");
      expect(
        band(ws({ id: "u", root: "/src/x", branch: "main" }), false).detail,
      ).toBe("main");
      expect(band(ws({ id: "e", root: "/src/x" }), false).detail).toBe("");
    });

    it("名前を変えた帯は、2 行目の先頭にディレクトリ名を足す。変えていない帯は足さない", () => {
      const l = band(
        ws({
          id: "a",
          root: "/src/shijimi-editor",
          branch: "main",
          sha: "9e11274",
          label: "エディタ",
        }),
        false,
      );
      expect(l.title).toBe("エディタ");
      expect(l.dir).toBe("shijimi-editor");
      expect(l.detail).toBe("shijimi-editor · main (9e11274)");
      const d = band(
        ws({ id: "b", root: "/src/x", sha: "9e11274", label: "名前" }),
        false,
      );
      expect(d.detail).toBe("x · (9e11274)");
      const n = band(
        ws({
          id: "c",
          root: "/src/x",
          kind: "cwd",
          sha: "9e11274",
          label: "名前",
        }),
        false,
      );
      expect(n.detail).toBe("x · git なし");
      expect(n.sha).toBe("");
      const plain = band(
        ws({ id: "p", root: "/src/x", branch: "main", sha: "9e11274" }),
        false,
        2,
      );
      expect(plain.dir).toBe("");
      expect(plain.detail).toBe("main (9e11274) #2");
      expect(band(ws({ id: "u", label: "メモ" }), false).dir).toBe("");
    });

    it("目印が無いワークスペースはルートのパスと「git なし」", () => {
      const b = band(
        ws({ id: "n", root: "/etc/nginx", kind: "cwd", name: "nginx" }),
        true,
      );
      expect(b.title).toBe("/etc/nginx");
      expect(b.path).toBe(true);
      expect(b.detail).toBe("git なし");
      expect(b.focused).toBe(true);
    });

    it("display があれば、パスの帯はそれを出す（root は絶対パスのまま）", () => {
      const b = band(
        ws({
          id: "h",
          root: "/Users/me/x",
          kind: "cwd",
          display: "~/x",
        }),
        false,
      );
      expect(b.title).toBe("~/x");
      expect(b.root).toBe("/Users/me/x");
    });

    it("つけた名前（label）があれば、自動の名前の代わりに出す。ブランチと「git なし」はそのまま、2 つ目の番号は付けない", () => {
      const g = band(
        ws({ id: "a", root: "/src/x", branch: "main", label: "作業用" }),
        false,
        2,
      );
      expect(g.title).toBe("作業用");
      expect(g.label).toBe("作業用");
      expect(g.autoTitle).toBe("x");
      expect(g.path).toBe(false);
      expect(g.detail).toBe("x · main");
      const n = band(
        ws({ id: "n", root: "/etc/nginx", kind: "cwd", label: "設定" }),
        false,
      );
      expect(n.title).toBe("設定");
      expect(n.path).toBe(false);
      expect(n.detail).toBe("nginx · git なし");
      expect(n.autoTitle).toBe("/etc/nginx");
    });

    it("フォルダ未定でも、つけた名前を出す。名前が無ければ label は空で、autoTitle が title と同じ", () => {
      const u = band(ws({ id: "u", label: "メモ" }), false);
      expect(u.title).toBe("メモ");
      expect(u.unset).toBe(false);
      expect(u.autoTitle).toBe(unsetTitle());
      const a = band(ws({ id: "a", root: "/src/x" }), false);
      expect(a.label).toBe("");
      expect(a.autoTitle).toBe(a.title);
    });

    it("フォルダ未定のワークスペースは「（フォルダ未定）」", () => {
      const b = band(ws({ id: "u" }), false);
      expect(b.title).toBe(unsetTitle());
      expect(b.unset).toBe(true);
      expect(b.path).toBe(false);
      expect(b.detail).toBe("");
      expect(b.root).toBe("");
    });

    it("同じフォルダの 2 つ目からは番号を付けて見分ける", () => {
      const g = buildSidebar(
        ["a"],
        {},
        {
          a: [
            ws({ id: "1", root: "/src/app", branch: "main" }),
            ws({ id: "2", root: "/src/app", branch: "main" }),
            ws({ id: "3" }),
            ws({ id: "4", root: "/src/app", branch: "main" }),
          ],
        },
        null,
      )[0];
      expect(g.bands.map((b) => [b.title, b.detail])).toStrictEqual([
        ["app", "main"],
        ["app", "main #2"],
        [unsetTitle(), ""],
        ["app", "main #3"],
      ]);
    });

    it("名前をつけたワークスペースは、同じフォルダの番号を数えない", () => {
      const g = buildSidebar(
        ["a"],
        {},
        {
          a: [
            ws({ id: "1", root: "/src/app", branch: "main", label: "作業用" }),
            ws({ id: "2", root: "/src/app", branch: "main" }),
          ],
        },
        null,
      )[0];
      expect(g.bands.map((b) => [b.title, b.detail])).toStrictEqual([
        ["作業用", "app · main"],
        ["app", "main"],
      ]);
    });

    it("ブランチが無ければ右は空", () => {
      const b = band(ws({ id: "s", root: "/x/notes", kind: "shijimi" }), false);
      expect(b.detail).toBe("");
    });
  });

  describe("health", () => {
    it("状態を 3 つに分ける", () => {
      expect(health({ kind: "connected", hello: {} as never })).toBe("up");
      expect(
        health({ kind: "reconnecting", attempt: 1, max: 3, reason: "" }),
      ).toBe("pending");
      expect(health({ kind: "failed", message: "x" })).toBe("down");
      expect(health(undefined)).toBe("down");
    });
  });

  describe("buildSidebar", () => {
    it("つなぎ先の順に見出しを並べ、帯は作った順、フォーカス中の帯に印を付ける", () => {
      const groups = buildSidebar(
        [LOCAL, "dev-vm"],
        { "dev-vm": { kind: "connected", hello: {} as never } },
        {
          "dev-vm": [
            ws({ id: "p", root: "/src/platform" }),
            ws({ id: "s", root: "/src/app" }),
          ],
        },
        { target: "dev-vm", id: "p" },
      );
      expect(groups.map((g) => [g.label, g.health])).toStrictEqual([
        ["ローカル", "down"],
        ["dev-vm", "up"],
      ]);
      expect(groups[0].bands).toStrictEqual([]);
      expect(groups[1].bands.map((b) => [b.id, b.focused])).toStrictEqual([
        ["p", true],
        ["s", false],
      ]);
    });

    it("マシンの色を付ける。決まっていなければ候補の最初の色", () => {
      const groups = buildSidebar(["a", "b"], {}, {}, null, { b: "#e5b567" });
      expect(groups.map((g) => g.color)).toStrictEqual([
        MACHINE_COLORS[0],
        "#e5b567",
      ]);
    });

    it("同じ id でも別のマシンの帯には印を付けない", () => {
      const groups = buildSidebar(
        ["a", "b"],
        {},
        { a: [ws({ id: "x", root: "/x" })], b: [ws({ id: "x", root: "/x" })] },
        { target: "b", id: "x" },
      );
      expect(groups[0].bands[0].focused).toBe(false);
      expect(groups[1].bands[0].focused).toBe(true);
    });
  });

  describe("gwsOfServeFocus（今いるワークスペースが無いときに入る先）", () => {
    const state: GwsState = {
      list: [
        {
          id: "g1",
          name: "",
          num: 1,
          tabs: [{ kind: "term", target: "a", ws: "x", title: "" }],
        },
        {
          id: "g2",
          name: "",
          num: 2,
          tabs: [{ kind: "term", target: "b", ws: "y", title: "" }],
        },
        { id: "g3", name: "", num: 3, tabs: [] },
      ],
    };

    it("kisui serve のフォーカスのターミナルのタブを持つワークスペースと、そのタブ（マシンの順で最初のもの）", () => {
      expect(gwsOfServeFocus(state, { a: null, b: "y" })).toStrictEqual({
        gws: state.list[1],
        term: { target: "b", ws: "y" },
      });
      expect(gwsOfServeFocus(state, { a: "x", b: "y" })?.gws.id).toBe("g1");
    });

    it("どのワークスペースにも入っていない・フォーカスが無ければ undefined", () => {
      expect(gwsOfServeFocus(state, { a: "gone", b: null })).toBeUndefined();
      expect(gwsOfServeFocus(state, {})).toBeUndefined();
    });
  });

  describe("gwsWithoutServeFocus（kisui serve のフォーカスがどこにも無いときに入る先）", () => {
    const up: SessionState = { kind: "connected", hello: {} as never };
    const lists = {
      a: [ws({ id: "a1", root: "/a" })],
      b: [ws({ id: "b1", root: "/b" })],
    };

    it("フォーカスが無いマシンだけなら、並びで最初の行と、そのタブに入る", () => {
      const rows = rowsOf(["a", "b"], lists, null, {
        states: { a: up, b: up },
      });
      expect(
        gwsWithoutServeFocus(
          rows,
          [
            { health: "up", focusKnown: true },
            { health: "up", focusKnown: true },
          ],
          true,
        ),
      ).toStrictEqual({ gws: rows[0].gws, term: { target: "a", ws: "a1" } });
    });

    it("いくつかのマシンのタブがあり、最後に使ったタブのマシンがつながっていなければ、つながっているマシンのタブを渡す", () => {
      const state: GwsState = {
        list: [
          {
            id: "g1",
            name: "",
            num: 1,
            term: { target: "a", ws: "a1" },
            tabs: [
              { kind: "term", target: "a", ws: "a1", title: "" },
              { kind: "term", target: "b", ws: "b1", title: "" },
            ],
          },
        ],
      };
      const rows = rowsOf(["a", "b"], lists, null, {
        state,
        states: { b: up },
      });
      expect(
        gwsWithoutServeFocus(
          rows,
          [
            { health: "down", focusKnown: false },
            { health: "up", focusKnown: true },
          ],
          true,
        ),
      ).toStrictEqual({ gws: "g1", term: { target: "b", ws: "b1" } });
    });

    it("つながる途中のマシンや、フォーカスを尋ね終えていないマシンがあるうちは待つ。失敗・切断したマシンは待たない", () => {
      const rows = rowsOf(["a", "b"], lists, null, { states: { a: up } });
      expect(
        gwsWithoutServeFocus(
          rows,
          [
            { health: "up", focusKnown: true },
            { health: "pending", focusKnown: false },
          ],
          true,
        ),
      ).toBe("wait");
      expect(
        gwsWithoutServeFocus(
          rows,
          [
            { health: "up", focusKnown: false },
            { health: "down", focusKnown: false },
          ],
          true,
        ),
      ).toBe("wait");
      expect(
        gwsWithoutServeFocus(
          rows,
          [
            { health: "up", focusKnown: true },
            { health: "down", focusKnown: false },
          ],
          true,
        ),
      ).toStrictEqual({ gws: rows[0].gws, term: { target: "a", ws: "a1" } });
    });

    it("マシン以外に待つものがあるうち（つなぎを始め終えていない・ブラウザのタブを読み終えていない）は待つ", () => {
      const rows = rowsOf(["a"], { a: lists.a }, null, { states: { a: up } });
      expect(
        gwsWithoutServeFocus(rows, [{ health: "up", focusKnown: true }], false),
      ).toBe("wait");
    });

    it("つながっている行が無ければ undefined", () => {
      const rows = rowsOf(["a"], { a: lists.a }, null, {});
      expect(
        gwsWithoutServeFocus(
          rows,
          [{ health: "down", focusKnown: false }],
          true,
        ),
      ).toBeUndefined();
    });
  });

  describe("gwsRows", () => {
    const lists = {
      a: [ws({ id: "a1", root: "/a1" }), ws({ id: "a2", root: "/a2" })],
      b: [ws({ id: "b1", root: "/b1" }), ws({ id: "b2", root: "/b2" })],
    };
    const up = { b: { kind: "connected", hello: {} as never } } as const;
    const ids = (rows: { band: { id: string } }[]) =>
      rows.map((r) => r.band.id);

    it("GUI のワークスペースの順に 1 列にする。マシンの名前・色・状態を添え、名前の無いものは ws1・ws2…", () => {
      const rows = rowsOf(["a", "b"], lists, null, {
        states: up,
        colors: { b: "#e5b567" },
      });
      expect(ids(rows)).toStrictEqual(["a1", "a2", "b1", "b2"]);
      expect(rows.map((r) => [r.target, r.machine, r.health])).toStrictEqual([
        ["a", "a", "down"],
        ["a", "a", "down"],
        ["b", "b", "up"],
        ["b", "b", "up"],
      ]);
      expect(rows[2].color).toBe("#e5b567");
      expect(rows.map((r) => r.band.title)).toStrictEqual([
        "ws1",
        "ws2",
        "ws3",
        "ws4",
      ]);
      expect(rows[0].band.label).toBe("");
      expect(rows[0].band.autoTitle).toBe("ws1");
      // タブが 1 つのワークスペースも、タブの行を 1 つ出す。最後のタブにも ✕ を出す（閉じると、ワークスペースも閉じる）
      expect(rows[0].tabs.items.map((i) => [i.kind, i.closable])).toStrictEqual(
        [["term", true]],
      );
    });

    it("ターミナルのタブの行：フォルダの行も git の行も出さず（#550）、マシンとフォルダはツールチップで見られる。ターミナルのタブが 2 つ以上なら ✕ を出す", () => {
      const l = {
        a: [
          ws({
            id: "a1",
            root: "/home/u/src/x",
            display: "~/src/x",
            branch: "main",
            sha: "9e11274",
          }),
          ws({ id: "a2", root: "/tmp/y", display: "/tmp/y", kind: "cwd" }),
        ],
      };
      const state: GwsState = {
        list: [
          {
            id: "g1",
            name: "",
            num: 1,
            tabs: [
              { kind: "term", target: "a", ws: "a1", title: "x" },
              { kind: "term", target: "a", ws: "a2", title: "y" },
            ],
          },
        ],
      };
      const [r] = rowsOf(["a"], l, null, {
        state,
        states: { a: { kind: "connected", hello: {} as never } },
        colors: { a: "#123456" },
      });
      expect(
        r.tabs.items.map((i) => [i.path, i.tip, i.closable]),
      ).toStrictEqual([
        ["", "a：/home/u/src/x", true],
        ["", "a：/tmp/y", true],
      ]);
      expect(r.tabs.items[0].machine).toStrictEqual({
        name: "a",
        color: "#123456",
        health: "up",
      });
      expect(r.tabs.items[0].term).toStrictEqual({ target: "a", ws: "a1" });
    });

    it("前の並び順の記録（#88）があれば、新しく作るワークスペースをその順に並べる", () => {
      const rows = rowsOf(["a", "b"], lists, null, {
        legacy: [
          { target: "b", id: "b2" },
          { target: "a", id: "a1" },
          { target: "gone", id: "x" },
        ],
      });
      expect(ids(rows)).toStrictEqual(["b2", "a1", "a2", "b1"]);
    });

    it("名前を付けたワークスペースは、その名前を帯に出し、フォルダ名を 2 行目に出す", () => {
      let state = reconcile(EMPTY_GWS, {
        lists: { a: [{ id: "a1", title: "a1" }] },
      }).state;
      state = { list: [{ ...state.list[0], name: "調査" }] };
      const [r] = rowsOf(["a"], { a: [lists.a[0]] }, null, { state });
      expect(r.band.title).toBe("調査");
      expect(r.band.label).toBe("調査");
      expect(r.band.dir).toBe("a1");
    });

    it("ターミナルのタブとブラウザのタブを、開いた順の 1 つの並びにして出す。切れているマシンのタブは薄く出す。ブラウザのタブは favicon も出す", () => {
      const state: GwsState = {
        list: [
          {
            id: "g1",
            name: "",
            num: 1,
            tabs: [
              { kind: "term", target: "a", ws: "a1", title: "a1" },
              { kind: "browser", id: "t1", name: "メモ" },
              { kind: "term", target: "b", ws: "b9", title: "古い名前" },
              { kind: "browser", id: "gone" },
            ],
          },
        ],
      };
      const groups = buildSidebar(["a", "b"], up, { a: [lists.a[0]] }, null);
      const [r] = gwsRows(state, {
        groups,
        workspaces: { a: [lists.a[0]] },
        focus: { target: "a", id: "a1" },
        pageNameOf: (t) => t.title,
        browser: new Map([
          [
            "t1",
            {
              id: "t1",
              target: "a",
              workspace: "a1",
              url: "https://x.example/p",
              title: "題",
              favicon: "data:image/png;base64,AAAA",
            },
          ],
        ]),
        views: { g1: "t1" },
        labelOf: machineLabel,
        colorOf: () => "#000",
        healthOf: (t) => groups.find((g) => g.target === t)!.health,
        appTitleOf: () => "",
      });
      expect(r.band.focused).toBe(true);
      expect(
        r.tabs.items.map((i) => [i.kind, i.title, i.path, i.health, i.favicon]),
      ).toStrictEqual([
        ["term", "a1", "", "down", undefined],
        [
          "browser",
          "メモ",
          "https://x.example/p",
          undefined,
          "data:image/png;base64,AAAA",
        ],
        ["term", "古い名前", "", "up", undefined],
      ]);
      expect(r.tabs.shown).toBe(JSON.stringify(["b", "t1"]));
      expect(r.tabs.focused).toBe(true);
    });

    it("ターミナルのタブが無いワークスペース（ブラウザのタブだけ）は、マシンの名前を出さずに行にする。出すブラウザのタブが 1 つも無ければ行を出さない（#257）", () => {
      const state: GwsState = {
        list: [
          {
            id: "g1",
            name: "調べもの",
            num: 1,
            tabs: [
              { kind: "browser", id: "t1" },
              { kind: "browser", id: "t2" },
            ],
          },
          {
            id: "g2",
            name: "",
            num: 2,
            tabs: [{ kind: "browser", id: "gone" }],
          },
        ],
      };
      const groups = buildSidebar(["a"], up, { a: [lists.a[0]] }, null);
      const tab = (id: string) => ({
        id,
        target: "a",
        workspace: "",
        url: `https://${id}.example/`,
        title: "",
      });
      const rows = gwsRows(state, {
        groups,
        workspaces: { a: [lists.a[0]] },
        focus: { target: "a", id: "a1" },
        current: "g1",
        pageNameOf: (t) => t.title,
        browser: new Map([
          ["t1", tab("t1")],
          ["t2", tab("t2")],
        ]),
        views: { g1: "t2" },
        labelOf: machineLabel,
        colorOf: () => "#000",
        healthOf: () => "up",
        appTitleOf: () => "",
      });
      expect(rows.length).toBe(1);
      const [r] = rows;
      expect(r.gws).toBe("g1");
      expect(r.target).toBe("");
      expect(r.machine).toBe("");
      expect(r.band.title).toBe("調べもの");
      expect(r.band.focused).toBe(true);
      expect(r.tabs.items.map((i) => [i.kind, i.closable])).toStrictEqual([
        ["browser", true],
        ["browser", true],
      ]);
      expect(r.tabs.shown).toBe(JSON.stringify(["b", "t2"]));
      // 出しているタブが決まっていなければ、最初のタブ
      const [r2] = gwsRows(state, {
        groups,
        workspaces: {},
        focus: null,
        pageNameOf: (t) => t.title,
        browser: new Map([["t1", tab("t1")]]),
        views: {},
        labelOf: machineLabel,
        colorOf: () => "#000",
        healthOf: () => "up",
        appTitleOf: () => "",
      });
      expect(r2.tabs.shown).toBe(JSON.stringify(["b", "t1"]));
      expect(r2.band.focused).toBe(false);
    });

    it("種類の違う Pane を並べた Tab は、1 行にまとめる。どの中身を出していても、その行が出しているタブになる（#753）", () => {
      const term = { kind: "term", target: "a", ws: "a1", title: "" } as const;
      const state: GwsState = {
        list: [
          {
            id: "g1",
            name: "",
            num: 1,
            tabs: [term, { kind: "browser", id: "t1" }],
            mixed: [
              {
                id: "m1",
                tree: {
                  dir: "right",
                  ratio: 0.5,
                  a: { pane: paneKey("a", "a1", "x") },
                  b: { pane: browserKey("t1") },
                },
              },
            ],
            term: { target: "a", ws: "a1" },
          },
        ],
      };
      const at = (view: string | undefined, name?: string) => {
        const s = name ? renameMixed(state, "m1", name) : state;
        const [r] = gwsRows(s, {
          groups: buildSidebar(["a"], up, { a: [lists.a[0]] }, null),
          workspaces: { a: [lists.a[0]] },
          focus: { target: "a", id: "a1" },
          pageNameOf: (t) => t.title,
          browser: new Map([
            [
              "t1",
              {
                id: "t1",
                target: "a",
                workspace: "a1",
                url: "https://x.example/",
                title: "題",
              },
            ],
          ]),
          views: view ? { g1: view } : {},
          labelOf: machineLabel,
          colorOf: () => "#000",
          healthOf: () => "up",
          appTitleOf: () => "",
        });
        return r.tabs;
      };
      const t = at("t1");
      expect(
        t.items.map((i) => [
          i.key,
          i.title,
          i.split,
          i.members?.map((m) => m.kind),
        ]),
      ).toStrictEqual([[termKey("a", "a1"), "a1", true, ["term", "browser"]]]);
      // 行に出さない名前も、ツールチップで見られる
      expect(t.items[0].tip).toBe("a1: a：/a1\n題: https://x.example/");
      expect(t.shown).toBe(termKey("a", "a1"));
      expect(t.active).toBe(browserKey("t1"));
      expect(at(undefined).active).toBe(termKey("a", "a1"));
      expect(at("t1", "作業").items[0].title).toBe("作業");
    });

    it("ターミナルのタブは、Pane を 2 つ以上並べていれば split が付く。ターミナルの場所に出す App は数えない", () => {
      const extra = (id: string, over?: string) => ({
        id,
        kind: "app" as const,
        path: "/a1",
        mime: "",
        size: 0,
        ...(over ? { over } : {}),
      });
      const splitOf = (w: Partial<Workspace>) =>
        rowsOf(["a"], { a: [ws({ id: "a1", root: "/a1", ...w })] }, null)[0]
          .tabs.items[0].split;
      expect(splitOf({ terms: ["p1"] })).toBeUndefined();
      expect(
        splitOf({ terms: ["p1"], extras: [extra("x1", "p1")] }),
      ).toBeUndefined();
      expect(splitOf({ terms: ["p1", "p2"] })).toBe(true);
      expect(splitOf({ terms: ["p1"], extras: [extra("x1")] })).toBe(true);
    });

    it("タブが 1 つも無い空のワークスペースも、名前だけの行にする（#307）。内蔵ブラウザを使っていなくても出す", () => {
      const state: GwsState = {
        list: [
          { id: "g1", name: "", num: 1, tabs: [] },
          { id: "g2", name: "あとで", num: 2, tabs: [] },
        ],
      };
      const groups = buildSidebar(["a"], up, { a: [lists.a[0]] }, null);
      const rows = gwsRows(state, {
        groups,
        workspaces: { a: [lists.a[0]] },
        focus: { target: "a", id: "a1" },
        current: "g2",
        pageNameOf: (t) => t.title,
        browser: new Map(),
        views: { g2: "gone" },
        labelOf: machineLabel,
        colorOf: () => "#000",
        healthOf: () => "up",
        appTitleOf: () => "",
      });
      expect(
        rows.map((r) => [r.gws, r.target, r.band.id, r.band.title]),
      ).toStrictEqual([
        ["g1", "", "g1", "ws1"],
        ["g2", "", "g2", "あとで"],
      ]);
      expect(rows.every(isTermless)).toBeTruthy();
      const r = rows[1];
      expect(r.band.focused).toBe(true);
      expect(r.tabs.items).toStrictEqual([]);
      expect(r.tabs.shown).toBe("");
      expect(r.tabs.focused).toBe(true);
    });

    it("今出しているターミナルのタブが切れているマシンのものなら、最後に分かった名前で薄く出す", () => {
      const state: GwsState = {
        list: [
          {
            id: "g1",
            name: "",
            num: 1,
            tabs: [{ kind: "term", target: "a", ws: "a1", title: "前の名前" }],
          },
        ],
      };
      const [r] = rowsOf(["a"], {}, null, { state });
      expect(r.health).toBe("down");
      expect(r.band.title).toBe("ws1");
      expect(r.band.dir).toBe("前の名前");
      expect(r.band.id).toBe("a1");
    });
  });

  describe("focusedRow", () => {
    const lists = {
      a: [ws({ id: "a1", root: "/a1" }), ws({ id: "a2", root: "/a2" })],
      b: [
        ws({ id: "b1", root: "/b1" }),
        ws({ id: "b2", root: "/b2" }),
        ws({ id: "b3", root: "/b3" }),
      ],
    };
    const rows = (focus: { target: string; id: string } | null) =>
      rowsOf(["a", "b"], lists, focus);

    it("フォーカスしている行と、並びの何番目か（1 から）・全部でいくつかを返す", () => {
      const f = focusedRow(rows({ target: "b", id: "b1" }));
      expect(f?.row.band.id).toBe("b1");
      expect(f?.index).toBe(3);
      expect(f?.total).toBe(5);
    });

    it("最後の行は、最後の番号", () => {
      const f = focusedRow(rows({ target: "b", id: "b3" }));
      expect(f?.index).toBe(5);
      expect(f?.total).toBe(5);
    });

    it("フォーカスが無ければ null", () => {
      expect(focusedRow(rows(null))).toBeNull();
      expect(focusedRow([])).toBeNull();
    });
  });

  describe("buildSidebar の見出し", () => {
    it("labelOf で名前を差し替え、「ローカル」だけ外せない", () => {
      const groups = buildSidebar([LOCAL, "dev"], {}, {}, null, {}, (t) =>
        t === "dev" ? "開発" : "ローカル",
      );
      expect(groups.map((g) => [g.label, g.removable])).toStrictEqual([
        ["ローカル", false],
        ["開発", true],
      ]);
    });
  });

  describe("buildSidebar の fixed", () => {
    it("fixedOf が true のマシンだけ fixed になる（省くと全部 false）", () => {
      const g = buildSidebar(
        [LOCAL, "dev"],
        {},
        {},
        null,
        {},
        undefined,
        (t) => t === "dev",
      );
      expect(g.map((x) => x.fixed)).toStrictEqual([false, true]);
      expect(
        buildSidebar([LOCAL, "dev"], {}, {}, null).map((x) => x.fixed),
      ).toStrictEqual([false, false]);
    });
  });

  describe("stepRow（キーで移る）", () => {
    const rows = ["a", "c", "b", "d"].map((gws) => ({ gws }));

    it("1 列の並びで、下へ・上へ（ターミナルのタブの有無やマシンによらず、並びのとおり）", () => {
      expect(stepRow(rows, "a", "next")).toBe("c");
      expect(stepRow(rows, "c", "prev")).toBe("a");
      const many = Array.from({ length: 12 }, (_, i) => ({ gws: `g${i}` }));
      expect(stepRow(many, "g9", "next")).toBe("g10");
    });

    it("返事を待つあいだに続けて押しても、向かっている先を起点にして進む", () => {
      let from = "a";
      const seen: string[] = [];
      for (let n = 0; n < 3; n++) {
        const next = stepRow(rows, from, "next");
        assert(next);
        from = next;
        seen.push(next);
      }
      expect(seen).toStrictEqual(["c", "b", "d"]);
    });

    it("端で反対の端へ回る。1 つだけなら自分に戻る", () => {
      expect(stepRow(rows, "d", "next")).toBe("a");
      expect(stepRow(rows, "a", "prev")).toBe("d");
      expect(stepRow([{ gws: "x" }], "x", "next")).toBe("x");
    });

    it("今のワークスペースが無ければ次は先頭・前は末尾。並びに無ければ同じ。1 つも無ければ null", () => {
      expect(stepRow(rows, null, "next")).toBe("a");
      expect(stepRow(rows, null, "prev")).toBe("d");
      expect(stepRow(rows, "gone", "next")).toBe("a");
      expect(stepRow([], null, "next")).toBeNull();
    });
  });

  describe("tabToReveal（#284）", () => {
    const snap = (gws: string, keys: string[], shown: string) => ({
      gws,
      keys,
      shown,
    });
    it("初めて描いたとき・別のワークスペースに移ったとき・空から一度に埋まったときは、出しているタブ", () => {
      expect(tabToReveal(undefined, snap("a", ["x", "y"], "y"))).toBe("y");
      expect(
        tabToReveal(snap("a", ["x"], "x"), snap("b", ["p", "q"], "q")),
      ).toBe("q");
      expect(
        tabToReveal(snap("a", [], ""), snap("a", ["x", "y", "z"], "x")),
      ).toBe("x");
    });
    it("出しているタブが替わったら、出しているタブ（足したタブより先）", () => {
      expect(
        tabToReveal(
          snap("a", ["x", "y"], "x"),
          snap("a", ["x", "y", "z"], "z"),
        ),
      ).toBe("z");
      expect(
        tabToReveal(snap("a", ["x", "y"], "x"), snap("a", ["x", "y"], "y")),
      ).toBe("y");
    });
    it("出しているタブが同じでタブが増えたら、増えた最後のタブ", () => {
      expect(
        tabToReveal(snap("a", ["x"], "x"), snap("a", ["x", "y", "z"], "x")),
      ).toBe("z");
    });
    it("減った・並べ替えただけなら、スクロールしない", () => {
      expect(
        tabToReveal(snap("a", ["x", "y"], "x"), snap("a", ["x"], "x")),
      ).toBeUndefined();
      expect(
        tabToReveal(snap("a", ["x", "y"], "x"), snap("a", ["y", "x"], "x")),
      ).toBeUndefined();
    });
  });

  describe("rowNear（行に出なくなった・閉じたワークスペースから移る先）", () => {
    const list = ["g1", "g2", "g3", "g4"].map((id) => ({ id }));

    it("並びで後ろの行、無ければ前の行。自分の行は選ばない", () => {
      const rows = [{ gws: "g1" }, { gws: "g3" }, { gws: "g4" }];
      // g2 は行に出ていない（隠れた）
      expect(rowNear(list, rows, "g2")?.gws).toBe("g3");
      expect(rowNear(list, rows, "g4")?.gws).toBe("g3");
      expect(rowNear(list, [{ gws: "g1" }, { gws: "g2" }], "g4")?.gws).toBe(
        "g2",
      );
    });

    it("ほかに行が無ければ undefined", () => {
      expect(rowNear(list, [{ gws: "g2" }], "g2")).toBeUndefined();
      expect(rowNear(list, [], "g2")).toBeUndefined();
    });
  });

  describe("DB のタブの行（#347）", () => {
    const lists = { a: [ws({ id: "a1", root: "/a1" })] };
    const db = (id: string, name?: string) =>
      ({
        kind: "db",
        id,
        target: "b",
        connection: "prod",
        ...(name ? { name } : {}),
      }) as const;
    function rows(views: Record<string, string>, name?: string): Row[] {
      let s = addWorkspace(EMPTY_GWS, "a", "a1", "a1", "g1");
      s = addPage(s, "g1", db("d1", name));
      s = addEmptyWorkspace(s, "", "g2");
      s = addPage(s, "g2", db("d2"));
      const groups = buildSidebar(["a", "b"], {}, lists, null, {});
      return gwsRows(s, {
        groups,
        workspaces: lists,
        focus: null,
        pageNameOf: (t) => t.title,
        browser: new Map(),
        views,
        labelOf: (t) => `M-${t}`,
        colorOf: (t) => `#${t}`,
        healthOf: (t) => (t === "b" ? "up" : "down"),
        appTitleOf: (key) => (key === dbKey("d1") ? "prod" : ""),
      });
    }

    it("名前は App が知らせた名前（付けた名前があればそれで、2 行目に App の名前）。マシンは接続を書いたマシン", () => {
      const item = rows({})[0].tabs.items[1];
      expect(item.kind).toBe("db");
      expect(item.key).toBe(dbKey("d1"));
      expect(item.title).toBe("prod");
      expect(item.path).toBe("");
      expect(item.machine).toStrictEqual({
        name: "M-b",
        color: "#b",
        health: "up",
      });
      expect(item.tip).toBe("M-b の prod");
      const named = rows({}, "main")[0].tabs.items[1];
      expect([named.title, named.path]).toStrictEqual(["main", "prod"]);
    });

    it("出しているタブ：views が DB のタブならそれ。ターミナルのタブが無いワークスペースは DB のタブ", () => {
      const r = rows({ g1: "d1" });
      expect(r[0].tabs.shown).toBe(dbKey("d1"));
      expect(r[1].tabs.shown).toBe(dbKey("d2"));
      const t = rows({})[0];
      expect(t.tabs.shown).toBe(termKey("a", "a1"));
    });
  });
}
