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
import { LOCAL } from "../sessions/shell.ts";
import { localLabel } from "../sessions/machines.ts";
import type { SessionState } from "../sessions/session.ts";
import { MACHINE_COLORS } from "../sessions/colors.ts";
import type { PageTab } from "../apps/pageTabs.ts";
import {
  autoName,
  displayName,
  pageKeys,
  refKey,
  repTerm,
  shownPage,
  termKey,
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
    if (!rep) {
      // ターミナルのタブが無いワークスペース。ブラウザのタブはあるのに 1 つも出せなければ（内蔵ブラウザを無効にしている）、行を出さない
      // （記録は残すので、有効に戻せばまた出る）。タブが 1 つも無い空のワークスペース（#307）は出す
      if (items.length === 0 && g.tabs.length > 0) return [];
      const shown = shownPage(g, ctx.views[g.id], (id) => ctx.browser.has(id));
      return [
        {
          gws: g.id,
          target: "",
          machine: "",
          color: ctx.colorOf(""),
          health: "up",
          band: bandOfTermless(g, focused),
          tabs: tabs(shown === undefined ? "" : refKey(shown)),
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
        tabs: tabs(shownKey(rep, ctx.views[g.id], [...made.values()])),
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

/** 出しているタブのキー。ページのタブを出している（view）ならそれ、そうでなければ rep のターミナルのタブ。 */
function shownKey(
  rep: TermRef,
  view: string | undefined,
  items: readonly TabItem[],
): string {
  if (view !== undefined)
    for (const k of pageKeys(view))
      if (items.some((i) => i.key === k)) return k;
  return termKey(rep.target, rep.ws);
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
