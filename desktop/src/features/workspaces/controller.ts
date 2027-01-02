// GUI のワークスペース（#231）の持ち物と操作。
// ワークスペースは手元の GUI が持つ。中のターミナルのタブは、各マシンの kisui serve のワークスペース 1 つずつ。
// 名前・並び・中のタブは記録（KeyValueStore）に覚える（saved_workspaces.ts）。
// GUI のフォーカス（どのマシンの、どのワークスペースか）、ワークスペースを作る・並べ替える、を受け持つ。ターミナルのタブへ移る（返事を待つ）のは switching.ts、閉じるのは closing.ts、名前を変えるのは renaming.ts。
// 中のタブを足す・閉じる・選ぶのは tabs/controller.ts。
// 画面にも Tauri にも触らない。キーをターミナルに向ける・サイドバーを開けるのは、受け取った関数に頼む。
import type { AppStates } from "../apps/states.ts";
import { T } from "../../i18n/index.ts";
import {
  batch,
  createEffect,
  createMemo,
  createSignal,
  on,
  untrack,
} from "solid-js";

import type {
  Workspace,
  WorkspaceId,
} from "../../infrastructure/rpc/protocol.ts";
import type { PageTabs } from "../apps/page_tabs.ts";
import {
  contentShower,
  type Showable,
  type ShownPagesOwner,
} from "./shown_pages.ts";
import type { KeyValueStore } from "../key_value_store.ts";
import type { ReportProblem } from "../problem.ts";
import { MACHINE_COLORS } from "../sessions/colors.ts";
import type { Sessions } from "../sessions/controller.ts";
import type { ServeWorkspaces } from "../sessions/serve_workspaces.ts";
import { creatableRows, machineRows } from "../sessions/machine_list.ts";
import { grantRemainingText, paneGrants } from "../sessions/pane_grant.ts";
import { LOCAL } from "../sessions/native.ts";
import { createWorkspaceClosing } from "./closing.ts";
import { createWorkspaceRenaming } from "./renaming.ts";
import { createWorkspaceSwitching } from "./switching.ts";
import { settle } from "./membership.ts";
import { reconcile, type Lists } from "./reconcile.ts";
import {
  addBrowserWorkspace,
  addEmptyWorkspace,
  addWorkspace,
  EMPTY_GWS,
  gwsOfTerm,
  move as moveGws,
  moveBefore,
  newGwsId,
  freeNum,
  refKey,
  setActiveTerm,
  termKey,
  termsOf,
  type Gws,
  type GwsState,
  type TabRef,
} from "./model.ts";
import { autoName, gwsNameErrorText, gwsTabsOf } from "./names.ts";
import { hiddenGws, repTerm } from "./shown_content.ts";
import { loadGws, saveGws } from "./saved_workspaces.ts";
import { changedTargets } from "./mixed.ts";
import { loadOrder } from "./order.ts";
import { gwsRows, isTermless, type Row, type WorkspaceFocus } from "./rows.ts";
import { band, buildSidebar, health } from "./machine_bands.ts";
import { gwsOfServeFocus, gwsWithoutServeFocus } from "./first_workspace.ts";
import { rowNear, stepRow, type Step } from "./row_position.ts";

/** 今いる所を決めたのは、人か、アプリか（createWorkspaces の arrival）。 */
export interface Arrival {
  by: "user" | "app";
}

/** ターミナルのタブの始め方。 */
export type TermStart =
  /**
   * シェル。from（同じマシンのターミナルのタブ）があれば、そのフォーカスしているペインの cwd で始める（from を知らない古い kisui serve は、
   * dir で始める）。どちらも無ければ、マシンの start_dir
   */
  | { kind: "shell"; dir?: string; from?: WorkspaceId }
  /** シェルを、dir でだけ始める。フォルダでなければ、ほかのフォルダでは始めずに断る（Workspace context のパス。#607） */
  | { kind: "onlyDir"; dir: string }
  /**
   * シェルの代わりに argv を動かす（Workspace context のメモを書く・プレビューする。#612）。古い kisui serve は断る。closeOnExit なら、
   * 終わればタブを閉じる（無ければ、出力と一緒に残る）
   */
  | { kind: "command"; argv: string[]; closeOnExit: boolean };

/** つないでいるマシン s に、ターミナルのタブを start の始め方で作ってもらう。 */
function startIn(
  s: Pick<ServeWorkspaces, "createWorkspace" | "createWorkspaceAt">,
  start: TermStart,
): Promise<{ id: WorkspaceId }> {
  switch (start.kind) {
    case "shell":
      return s.createWorkspace(start.dir, undefined, start.from);
    case "onlyDir":
      return s.createWorkspaceAt(start.dir);
    case "command":
      return s.createWorkspace(undefined, {
        argv: start.argv,
        name: "",
        closeOnExit: start.closeOnExit,
      });
  }
}

/** createWorkspaces が返す持ち物。 */
export type Workspaces = ReturnType<typeof createWorkspaces>;

/** GUI のワークスペースの持ち物を作る。フォーカスとワークスペースの記録を持ち、マシンの一覧に記録を合わせ、作る・閉じる・移る・並べ替える・名前を変えるを受け持つ。 */
export function createWorkspaces(deps: {
  /** ワークスペースの名前・並びなどの記録の置き場 */
  store: KeyValueStore | undefined;
  /** 内蔵ブラウザのタブを使うか（設定の [gui.browser] enabled。#202） */
  browser: boolean;
  sessions: Sessions;
  pageTabs: Omit<PageTabs, "setProxy">;
  /** ワークスペースごとに出しているページのタブ */
  shownPages: Pick<
    ShownPagesOwner,
    "views" | "contentOf" | "pageOf" | "show" | "drop"
  >;
  /** できなかったことを知らせる */
  setFocusError: ReportProblem;
  /** 今使っているペイン（ブラウザのタブを出していればそのページ）にキーを向ける */
  focusTerminal: () => void;
  /** 人が選んだ移動が、移らないまま終わった */
  gaveUp: () => void;
  /** ページから押したときに覚えた「キーを戻す先」を捨てる（新しいタブのページの検索欄にキーを向けるのを、ページに戻させない） */
  forgetPageReturn: () => void;
  /** 閉じているサイドバーを開ける（帯の中の入力欄は、閉じたままでは見えず、フォーカスも取れない） */
  revealSidebar: () => void;
  /** ターミナルのタブ（マシンのワークスペース）を、プロキシ（#409）に通しているか（タブの行に札を出す） */
  proxiedTerm: (target: string, ws: WorkspaceId) => boolean;
  /** ターミナルのタブで、ssh 先のプログラムがマイクで録っているか（#717。タブの行に札を出す）。渡さなければ、録っていない */
  micTerm?: (target: string, ws: WorkspaceId) => boolean;
  /** マシンに、マイクをいつも許しているか（#717。マシンのダイアログに出す）。渡さなければ、許していない */
  micAlways?: (target: string) => boolean;
  /** タブを、Detached Window に出しているか（#614。タブの行に印を出す）。渡さなければ、出していない */
  detached?: (ref: TabRef) => boolean;
  /** Tab に置いた App の知らせ。名前をタブの行に出し、失うものをワークスペースを閉じる問いに添える */
  appStates: Pick<AppStates, "titleOf" | "lossOf">;
}) {
  const { store, setFocusError, focusTerminal } = deps;
  const {
    sessions,
    serveOf,
    states,
    workspaces,
    targets,
    labelOf,
    fixedOf,
    colors,
    statusOf,
    serveFocuses,
    connectsBegun,
  } = deps.sessions;
  const { pageTabs } = deps;

  // ---- GUI のワークスペース（#231）----
  // ワークスペースは手元の GUI が持つ。中のターミナルのタブは、各マシンの kisui serve のワークスペース 1 つずつ。
  // 名前・並び・中のタブは webview の localStorage に覚える（saved_workspaces.ts）。
  // 内蔵ブラウザのタブ（#202）は GUI のワークスペースに属する。タブの中身と、ワークスペースごとに何を出しているかは tabs に持つ
  const [gws, setGwsState] = createSignal<GwsState>(
    loadGws(store) ?? EMPTY_GWS,
  );
  function setGws(next: GwsState | ((g: GwsState) => GwsState)) {
    const before = untrack(gws);
    // 1 つの Tab に並べた組と、最後に使ったターミナルのタブを、いまある中身に合わせる
    const v = settle(before, typeof next === "function" ? next(before) : next);
    if (v === before) return;
    setGwsState(v);
    saveGws(store, v);
  }
  // 並べた組の木が変わったら、中のターミナルのタブの、マシンの一覧の側の木も合わせる（terminal/layouts.ts）
  createEffect(
    on(gws, (now, before) => {
      if (before)
        for (const target of changedTargets(now, before))
          deps.sessions.layoutsOf(target)?.publish();
    }),
  );
  /**
   * いま居る GUI のワークスペースの id（#307）。今いるワークスペースは、これだけで決まる（ターミナルのタブの有無によらない）。
   * 変わるのは、ユーザーが移ったとき（帯・キー・タブを選ぶ。ターミナルのタブなら kisui serve が受け付けたあと）と、
   * 今のワークスペースが無くなったとき（閉じた・起動した直後で、まだ無い）だけ。タブを閉じても、kisui serve のフォーカスが変わっても移らない
   */
  const [currentId, setCurrentId] = createSignal<string | null>(null);
  /** GUI がフォーカスしているワークスペース */
  const currentGws = (): Gws | undefined => {
    const id = currentId();
    return id === null ? undefined : gws().list.find((g) => g.id === id);
  };
  /**
   * GUI のフォーカス（どのマシンの、どのターミナルのタブか）。今いるワークスペースで最後に使ったターミナルのタブ（Gws.term。無ければ最初のもの）。
   * 今いるワークスペースがターミナルのタブを持たなければ（ブラウザのタブだけ・空）null。右のペインのターミナル・ツリー・CHANGES はこれのもの。
   * ほかのワークスペースのターミナルを指すことは無い
   */
  const focus = createMemo<WorkspaceFocus | null>(
    () => {
      const g = currentGws();
      const t = g ? repTerm(g) : undefined;
      return t ? { target: t.target, id: t.ws } : null;
    },
    null,
    { equals: (a, b) => a?.target === b?.target && a?.id === b?.id },
  );
  /**
   * 今いるワークスペースで出している中身（キーを向けている Pane の中身）。タブが無ければ undefined。「今出しているのは何か」は、画面もコマンドも
   * App もこれで決める。focus と違い、ページのタブを出している間は、そのページになる（裏に残っているターミナルのタブではない）
   */
  const shownContent = createMemo((): TabRef | undefined => {
    const g = currentGws();
    return g && deps.shownPages.contentOf(g);
  });
  /**
   * 今いる所を最後に決めたのは、人（サイドバー・キー・Dialog・`kisui` コマンド）か、アプリ（起動した直後に、kisui serve のフォーカスや並びの
   * 最初へ入る・一覧が空のマシンにワークスペースを作って入る）か。まだ決めていなければ undefined。決めるたびに新しい値になる。
   * 人のときは、移り終える前（kisui serve の返事を待つ前）に変わる。アプリが入った所は仮のもので、起動する前に選んでいたタブに
   * 戻ってよい（last_tab.ts）
   */
  const [arrival, setArrival] = createSignal<Arrival | undefined>();
  const arrive = (by: Arrival["by"]) => setArrival({ by });
  /**
   * ワークスペース gid に入る。term を渡せば、そのターミナルのタブを最後に使ったものにする（focus がそれになる）。
   * 今いる所に入り直すだけなら、人が選んだことにはしない（出ている Pane にキーが向いただけでも、ここを通る。tab_panes.ts の activate）。
   */
  function enter(
    gid: string,
    term?: { target: string; ws: WorkspaceId },
    by: Arrival["by"] = "user",
  ) {
    const f = untrack(focus);
    const stays =
      untrack(currentId) === gid &&
      (!term || (f?.target === term.target && f.id === term.ws));
    batch(() => {
      // 人が別の所を選んだら、前に頼んだ移動の返事で、ここから離れない
      if (by === "user" && !stays) switching.ops.cancelSwitch();
      if (by === "app" || !stays) arrive(by);
      if (term) setGws((x) => setActiveTerm(x, term.target, term.ws));
      setCurrentId(gid);
    });
  }
  // workspace.step で続けて移っている間か（リーダーを閉じるまで）。この間は App がサイドバーに出すものを隠し、
  // 1 つ移るごとにサイドバーが伸び縮みしないようにする（#140）
  const [walking, setWalking] = createSignal(false);

  const switching = createWorkspaceSwitching({
    sessions: deps.sessions,
    gws,
    focus,
    enter,
    arrive,
    cannot,
    setFocusError,
    focusTerminal,
    gaveUp: deps.gaveUp,
    hidePage(gid) {
      const g = untrack(gws).list.find((x) => x.id === gid);
      const page = g && untrack(() => deps.shownPages.pageOf(g));
      if (page) deps.shownPages.show(gid, null);
      return page;
    },
    showAgain({ gid, page }) {
      const g = untrack(gws).list.find((x) => x.id === gid);
      if (!g?.tabs.some((r) => refKey(r) === refKey(page))) return;
      if (untrack(() => deps.shownPages.pageOf(g))) return;
      showByRule(gid, page);
      if (untrack(currentId) === gid) focusTerminal();
    },
  });
  const { moveFocus, switchWorkspace } = switching.ops;

  /**
   * ワークスペース gid で出すものを、決まりで中身 ref に替える（閉じたタブの次・プログラムが開いたページ・起動したときに戻るもの）。
   * 人が選んだのではないので、居る所も、返事を待っている移動も変えない。
   */
  const showByRule = contentShower(setGws, deps.shownPages);
  /**
   * 人が、ワークスペース gid で出すものに、中身 ref を選んだ（kisui serve を通らない移り方）。今いるワークスペースなら、前に頼んだ移動の
   * 返事を待っていてもやめて、後から選んだ所に留まる。ほかのワークスペースなら、そこへは移らない。
   */
  function showChosen(gid: string, ref: Showable) {
    batch(() => {
      showByRule(gid, ref);
      if (untrack(currentId) !== gid) return;
      switching.ops.cancelSwitch();
      arrive("user");
    });
  }

  /**
   * 見出しの [+]。フォルダ未定のワークスペースを作ってフォーカスし、そのターミナルにキーを向ける。
   * フォルダは、そのターミナルで cd すると決まる。
   */
  function createWorkspace(target: string, by: Arrival["by"] = "user") {
    // 新しいワークスペースは、ターミナルのタブ 1 つを持って、並びの一番下に入る
    return createMachineWorkspace({
      target,
      errKey: "err.workspace.create",
      by,
      place: (id) => setGws((g) => addWorkspace(g, target, id)),
    });
  }

  /**
   * マシンにワークスペース（ターミナルのタブ）を 1 つ作り、place で GUI の記録に入れ、フォーカスして、ターミナルにキーを向ける。
   * 記録には、マシンの一覧の知らせより先に入れてよい（二重には入らない）。作れなければ errKey の題で理由を伝える。
   * ワークスペースを作る・ターミナルのタブを足す操作の共通の部分。作ったワークスペースの id を返す（作れなければ undefined）。
   */
  async function createMachineWorkspace({
    target,
    errKey,
    place,
    start = { kind: "shell" },
    name,
    by = "user",
    hides,
  }: {
    target: string;
    errKey: "err.workspace.create" | "err.tab.add";
    place: (id: WorkspaceId) => void;
    /** 始め方。省くと、マシンの start_dir でシェル */
    start?: TermStart;
    /** 付ける名前（空なら付けない） */
    name?: string;
    /** 人が作るのか、アプリが自分で作るのか（arrival） */
    by?: Arrival["by"];
    /** ワークスペースの id。そこで出しているページのタブを隠して、作ったタブを出す（省くと、隠さない） */
    hides?: string;
  }): Promise<WorkspaceId | undefined> {
    const s = serveOf(target);
    if (!s) return undefined;
    if (by === "user") arrive(by);
    setFocusError(null);
    try {
      const { id } = await startIn(s, start);
      // 名前（空でなければ）は、ターミナルのタブの名前＝マシンのワークスペースの名前。付けられなくても、タブは作ってある
      if (name?.trim()) {
        try {
          await s.renameWorkspace(id, name.trim());
        } catch (e) {
          setFocusError({
            title: T("err.workspace.rename", { machine: labelOf(target) }),
            error: e instanceof Error ? e.message : String(e),
          });
        }
      }
      // 終われば閉じるコマンドがすぐ終わると、返事より先に、できた知らせと消えた知らせが届く。もう無いタブは入れない
      // （入れると、一覧に載らないので守る印が外れず、無いタブが残り続ける）
      if (s.wasRemoved(id)) return undefined;
      // 一覧の知らせが返事より先に届いていれば、整理はもう済んでいて印を外す機会が来ない。守る必要もないので印を付けない
      if (!untrack(workspaces)[target]?.some((w) => w.id === id))
        justCreated.add(termKey(target, id));
      place(id);
      await moveFocus({ target, id }, by, hides); // 名前を付けられなかった知らせは、移ったあとも残す
      if (focus()?.id === id) focusTerminal();
      return id;
    } catch (e) {
      setFocusError({
        title: T(errKey, { machine: labelOf(target) }),
        error: e instanceof Error ? e.message : String(e),
      });
      return undefined;
    }
  }

  const closing = createWorkspaceClosing({
    sessions: deps.sessions,
    gws,
    setGws,
    currentId,
    setCurrentId,
    rows: () => rows(),
    pageTabs,
    shownPages: deps.shownPages,
    appStates: deps.appStates,
    setFocusError,
    focusTerminal,
  });
  const renaming = createWorkspaceRenaming({
    gws,
    setGws,
    focusTerminal,
    revealSidebar: deps.revealSidebar,
  });

  const groups = createMemo(() =>
    buildSidebar(
      targets(),
      states(),
      workspaces(),
      focus(),
      colors(),
      labelOf,
      fixedOf,
    ),
  );

  /** 前の並び順の記録（Dialog の J・K）。初めてワークスペースを作るときの並びに使う */
  const legacyOrder = loadOrder(store);
  /**
   * いま居るのが、タブが 1 つも無い空のワークスペース（#307）か。右のペインに、タブが無いことを伝える画面を出す。
   * 閉じている途中のワークスペースは除く（中のタブを閉じ終えて隣へ移るまでの間に、空の画面がちらつかないように）
   */
  const currentEmpty = () => {
    const g = currentGws();
    return !!g && g.tabs.length === 0 && !closing.isClosing(g.id);
  };
  /** ターミナルのタブを持たないワークスペースで、行に出る（選べる）もの（shown_content.ts の hiddenGws でないもの）。 */
  const landable = (g: Gws) =>
    termsOf(g).length === 0 && !hiddenGws(g, deps.browser);
  // 今いるワークスペースが、居る間に行に出ないものになったら（内蔵ブラウザを使わないときに、最後のターミナルのタブを閉じ、
  // ブラウザのタブの記録だけが残った）、並びで一番近い行のワークスペースへ移る。行に無いワークスペースに居続けない
  createEffect(() => {
    const g = currentGws();
    if (!g || !hiddenGws(g, deps.browser)) return;
    const r = rowNear(gws().list, rows(), g.id);
    untrack(() => setCurrentId(r?.gws ?? null));
  });
  /**
   * 起動したとき、ターミナルのタブが無くて、ターミナルのタブを持たないワークスペースへ入る待ち（値は、ワークスペースを作るはずだったマシン）。
   * ブラウザのタブを読み終えても、そのようなワークスペースの行が無ければ（記録が読めなかった・消えていた）、そのマシンにワークスペースを作る
   */
  const [landing, setLanding] = createSignal<string | null>(null);
  createEffect(() => {
    const target = landing();
    if (target === null) return;
    if (currentGws()) {
      setLanding(null);
      return;
    }
    // ブラウザのタブを読み終えるまでは、ブラウザのタブだけのワークスペースの行が無い。読めてから、並びで最初のものへ移る
    if (deps.browser && !pageTabs.ready()) return;
    const r = rows().find(isTermless);
    setLanding(null);
    if (r) untrack(() => showGws(r.gws, "app"));
    else untrack(() => void createWorkspace(target, "app"));
  });
  /** ターミナルのタブを持たないワークスペースへ移る（ブラウザのタブがあればそのページに、空ならタブが無いことを伝える画面にキーを向ける）。kisui serve には何も送らない。 */
  function showGws(gid: string, by: Arrival["by"] = "user") {
    // 行に出ないワークスペース（内蔵ブラウザを使わないときの、ブラウザのタブの記録だけのもの）へは移らない
    const g = untrack(gws).list.find((x) => x.id === gid);
    if (g && termsOf(g).length === 0 && !landable(g)) return;
    batch(() => {
      arrive(by);
      setCurrentId(gid);
    });
    switching.ops.cancelSwitch(); // 前に頼んだ移動の返事で、ここから離れない
    focusTerminal();
  }
  /** サイドバーの行 r のワークスペースへ移る。ターミナルのタブがあればそのタブ、無ければブラウザのタブのページ。 */
  function goRow(r: Row) {
    if (isTermless(r)) showGws(r.gws);
    else void switchWorkspace(r.target, r.band.id);
  }
  /** 作ったばかりで、マシンの一覧の知らせがまだ届いていないターミナルのタブ（termKey）。reconcile が外さない */
  const justCreated = new Set<string>();
  const rows = createMemo(() =>
    gwsRows(gws(), {
      groups: groups(),
      workspaces: workspaces(),
      focus: focus(),
      current: currentGws()?.id ?? "",
      browser: new Map(pageTabs.list().map((t) => [t.id, t])),
      pageNameOf: pageTabs.nameOf,
      views: deps.shownPages.views(),
      labelOf,
      colorOf: (t) => colors()[t] ?? MACHINE_COLORS[0],
      healthOf: (t) => health(states()[t]),
      appTitleOf: deps.appStates.titleOf,
      proxiedTerm: deps.proxiedTerm,
      micTerm: deps.micTerm,
      detached: deps.detached,
    }),
  );
  /** つながって一覧が分かっているマシンの、ワークスペース（ターミナルのタブ）の一覧（reconcile に渡す形）。 */
  function knownLists(): Lists {
    const lists: Lists = {};
    for (const [t, ws] of Object.entries(workspaces()))
      if (states()[t]?.kind === "connected")
        lists[t] = ws.map((w) => ({ id: w.id, title: band(w, false).title }));
    return lists;
  }
  // マシンの一覧・ブラウザのタブに、ワークスペースの記録を合わせる（reconcile）
  createEffect(() => {
    const lists = knownLists();
    const browser =
      deps.browser && pageTabs.ready() ? pageTabs.list() : undefined;
    const r = reconcile(untrack(gws), {
      lists,
      browser,
      legacyOrder,
      keep: justCreated,
    });
    setGws(r.state);
    // 一覧に載ったら、もう守らなくてよい
    for (const [t, l] of Object.entries(lists))
      for (const w of l ?? []) justCreated.delete(termKey(t, w.id));
    // 持ち主のワークスペースが無くなったブラウザのタブも閉じる
    for (const id of r.close) {
      pageTabs.close(id);
      deps.shownPages.drop(id);
    }
  });
  // つながっているマシンそれぞれの kisui serve に、そのマシンのタブが入っているワークスペースの id と名前を知らせる（gws.set。
  // `kisui pane list` が出す。#502）。ワークスペースの記録（作る・名前を変える・タブを移す・閉じる）か、マシンのタブの一覧か、
  // つながりが変わるたびに、そのマシンの全部の分を渡す。前と同じ中身を同じ接続に送らないのは Session（syncGws）
  createEffect(() => {
    const s = gws();
    for (const [t, ws] of Object.entries(workspaces()))
      if (states()[t]?.kind === "connected")
        serveOf(t)?.syncGws(
          gwsTabsOf(
            s,
            t,
            ws.map((w) => w.id),
          ),
        );
  });
  /**
   * 今のワークスペースが無いとき（起動した直後・閉じて移り先も無いとき）は、kisui serve のフォーカスのターミナルのタブを持つワークスペースに入る。
   * 記録が読めた・一覧の知らせで整理が済んだ（gws が変わった）・kisui serve のフォーカスが分かった（serveFocusChanged）たびに試す。
   * 今のワークスペースがあるうちは、何もしない
   */
  function adoptServeFocus() {
    const id = untrack(currentId);
    const list = untrack(gws);
    if (id !== null && list.list.some((g) => g.id === id)) return;
    const hit = gwsOfServeFocus(list, serveFocuses());
    if (hit) {
      enter(hit.gws.id, hit.term, "app");
      return;
    }
    // どのマシンの kisui serve もフォーカスを持っていない（kisui serve が workspaces.json から戻して起動した）。並びで最初の行に入る
    const first = gwsWithoutServeFocus(
      untrack(rows),
      Object.keys(untrack(sessions)).map((t) => ({
        health: health(untrack(states)[t]),
        focusKnown: untrack(() => serveOf(t))?.focusKnown ?? false,
      })),
      // つなぎを始め終えるまでは、これから出てくるマシンを待つ。ブラウザのタブを読み終えるまでは、
      // ブラウザのタブだけのワークスペースの行が無いので、並びの最初を取り違えないように待つ
      untrack(connectsBegun) && !(deps.browser && !untrack(pageTabs.ready)),
    );
    if (first && first !== "wait") enter(first.gws, first.term, "app");
    else if (id !== null) setCurrentId(null);
  }
  createEffect(on(gws, () => adoptServeFocus()));
  // つながる途中だったマシンが失敗・切断に変わったら、待つのをやめて入る先を決め直す（ブラウザのタブを読み終えたときも）
  createEffect(
    on([states, connectsBegun, pageTabs.ready], () => adoptServeFocus()),
  );
  // GUI のフォーカスが変わったら（移った・閉じたタブの隣が出た）、そのマシンの kisui serve のフォーカスも合わせる
  createEffect(on(focus, switching.follow));

  // 直前に選んでいたワークスペース（workspace.last で戻る先）の GUI のワークスペースの id。
  // ターミナルのタブが無いワークスペースも覚えるので、focus ではなく今いるワークスペースの変化で覚える
  let lastWorkspace: string | null = null;
  createEffect(
    on(
      () => currentGws()?.id,
      (id, prev) => {
        if (prev && id !== prev) lastWorkspace = prev;
      },
    ),
  );

  /** 今のマシン（今のワークスペースのマシン。ワークスペースがまだ無ければ、先頭のマシン）。マシンのダイアログで最初に選ぶマシン。 */
  const currentTarget = (): string | undefined =>
    focus()?.target ?? groups()[0]?.target;

  /** 設定の Shortcut の workspace.step。サイドバーの次・前のワークスペースへ（1 列の並びで。端では反対の端へ回る）。 */
  function stepWs(step: Step) {
    // つながっていないマシンのタブは移れない（そこで止まらないよう、飛ばす）
    const list = rows().filter((r) => r.health === "up" || r.band.focused);
    // 返事を待つあいだに続けて押されたら、向かっている先から数える（今のワークスペースは、返事が来るまで前のまま）
    const to = switching.ops.heading();
    const from =
      (to ? gwsOfTerm(untrack(gws), to.target, to.id)?.id : undefined) ??
      untrack(currentId);
    const id = stepRow(list, from, step);
    const next = list.find((r) => r.gws === id);
    if (!next) return;
    setWalking(true);
    if (isTermless(next)) showGws(next.gws);
    else void switchWorkspace(next.target, next.band.id);
  }

  /**
   * 設定の Shortcut の workspace.move。今のワークスペースを 1 つ下・上へ動かし、順を覚える（再起動しても残る）。端では動かさない。
   * 続けて押せる（押すたびに、今の並びから動かす）。
   */
  function moveWs(dir: "up" | "down") {
    const g = currentGws();
    if (!g) return;
    const next = moveGws(gws(), g.id, dir);
    if (next) setGws(next);
  }

  /** ワークスペース gid を 1 つ下・上へ動かし、順を覚える（CLI の `kisui workspace move`。#512）。端では動かさず false。 */
  function moveWorkspace(gid: string, dir: "up" | "down"): boolean {
    const next = moveGws(untrack(gws), gid, dir);
    if (!next) return false;
    setGws(next);
    return true;
  }

  // ワークスペースを作るマシンを選んでいる Dialog（リーダーの w の Workspace switcher の n）
  const [pickingMachine, setPickingMachine] = createSignal(false);
  // ワークスペースの種類（ターミナルかブラウザか）を選んでいる Dialog（リーダーの w の Workspace switcher の n。内蔵ブラウザを有効にしているとき）
  const [pickingKind, setPickingKind] = createSignal(false);

  /**
   * リーダーの w の Workspace switcher の n。内蔵ブラウザを有効にしていれば、先にターミナルかブラウザかを選ぶ（#257）。無効なら、ターミナルのワークスペースを作る。
   */
  function newWorkspace() {
    if (deps.browser) setPickingKind(true);
    else newTerminalWorkspace();
  }

  /**
   * ターミナルのタブ 1 つのワークスペースを作る。どのマシンに作るかを選んでから作る。
   * つながっているマシンが 1 つしか無ければ選ぶ余地が無いので、Dialog を出さずにそこへ作る。1 つも無ければ、できないことを伝える。
   */
  function newTerminalWorkspace() {
    const up = creatableRows(machineList());
    if (up.length === 0) {
      cannot(T("cannot.workspace.title"), T("cannot.workspace.text"));
    } else if (up.length === 1) void createWorkspace(up[0].target);
    else setPickingMachine(true);
  }

  /**
   * ブラウザのタブ 1 つ（新しいタブのページ）のワークスペースを作って、そこへ移る。ターミナルのタブは無い。
   * タブの「開いたところ」のマシンは今のマシン（リモートの localhost の中継に使う）、ワークスペースは空。
   */
  function createBrowserWorkspace() {
    const gid = newGwsId();
    deps.forgetPageReturn();
    // batch で囲む（囲まないと、足した直後に整理の effect が別の id でワークスペースを作る。#416）
    batch(() => {
      const id = pageTabs.add({
        target: untrack(currentTarget) ?? LOCAL,
        workspace: "",
      });
      showChosen(gid, { kind: "browser", id });
      setGws((g) => addBrowserWorkspace(g, id, gid));
    });
    showGws(gid);
  }

  const machineList = () => {
    // 手元の PC のペインの操作を、時間を決めて許しているマシンには、残りの時間を出す（毎秒の now で更新する）
    const granted = paneGrants();
    const now = deps.sessions.now();
    return machineRows(
      groups(),
      statusOf,
      (t) => !!sessions()[t],
      (t) =>
        granted[t] !== undefined && granted[t] > now
          ? grantRemainingText(granted[t], now)
          : undefined,
      (t) => deps.micAlways?.(t) ?? false,
    );
  };

  /** できないことを、右下の知らせで伝える（リーダーの葉は、できないときでも押せてしまうため）。 */
  function cannot(title: string, error: string) {
    setFocusError({ title, error });
  }

  /**
   * Workspace switcher の `n`：名前を付けて、タブの無い空のワークスペースを並びの一番下に作る（#330。種類もマシンも選ばない。タブは作ったあとに足す）。
   * 名前が空なら番号の名前になる。名前の決まりに合わなければ、断る理由を返す。今いるワークスペースは変えない（Dialog で選ぶだけ）。
   */
  function createEmptyWorkspace(
    name: string,
  ): { id: string } | { error: string } {
    const bad = gwsNameErrorText(name);
    if (bad) return { error: bad };
    const id = newGwsId();
    setGws((g) => addEmptyWorkspace(g, name, id));
    return { id };
  }

  /**
   * つないで最初に分かった一覧（マシンごとに 1 回だけ）。空なら、ワークスペースを 1 つ作る（何も無い画面から始めない）。
   */
  function firstList(target: string, ws: Workspace[]) {
    // ターミナルのタブを持たないワークスペース（ブラウザのタブだけ・空）があれば、そこに居られるので作らない
    // （ブラウザのタブを読み終えたら、そこへ移る。上の effect）
    if (ws.length === 0) {
      if (untrack(gws).list.some(landable)) setLanding(target);
      else void createWorkspace(target, "app");
    }
  }

  /**
   * マシンの kisui serve のフォーカスが分かった・変わった。今いるワークスペースが無いときだけ（起動した直後）、そのタブのワークスペースに入る。
   * 今いるワークスペースがあれば移らない（GUI のワークスペースを決めるのは GUI。#307）
   */
  function serveFocusChanged() {
    adoptServeFocus();
  }

  return {
    ...switching.ops,
    ...closing.ops,
    ...renaming,
    /** GUI のフォーカス（今いるワークスペースで出すターミナルのタブ。無ければ null） */
    focus,
    /** workspace.step で続けて移っている間か（リーダーを閉じるまで） */
    walking,
    /** リーダーを閉じた。続けて移る間は隠していた、App がサイドバーに出すものを出す */
    endWalk: () => setWalking(false),
    createWorkspace,
    createMachineWorkspace,
    moveWorkspace,
    groups,
    gws,
    setGws,
    /** いま居る GUI のワークスペースの id（無ければ null）。今いるワークスペースはこれだけで決まる（#307） */
    currentId,
    currentGws,
    /** 今いるワークスペースで出している中身（タブが無ければ undefined） */
    shownContent,
    /** ワークスペース gid に入る（term を渡せば、そのターミナルのタブを出す）。kisui serve には、focus が変われば合わせる */
    enter,
    /** 今いる所を最後に決めたのは、人か、アプリか（まだ決めていなければ undefined） */
    arrival,
    showChosen,
    showByRule,
    /** いま居るのが、タブが 1 つも無い空のワークスペースか */
    currentEmpty,
    showGws,
    goRow,
    /** 作ったばかりで、マシンの一覧の知らせがまだ届いていないターミナルのタブ（termKey） */
    justCreated,
    rows,
    currentTarget,
    stepWs,
    moveWs,
    /** workspace.nth：サイドバーの上から n 番目（0 始まり）のワークスペースへ移る。足りなければ何もしない */
    goNth(n: number) {
      const r = rows()[n];
      if (r) goRow(r);
    },
    /** workspace.last：直前に選んでいたワークスペースへ戻る */
    goLast() {
      const r = rows().find((x) => x.gws === lastWorkspace);
      if (r) goRow(r);
    },
    /** ワークスペース gid を 1 つ下・上へ動かす（Workspace switcher の J・K）。端では動かさない */
    reorder(gid: string, dir: "up" | "down") {
      const next = moveGws(untrack(gws), gid, dir);
      if (next) setGws(next);
    },
    /** ワークスペース gid を before の前へ動かす（ドラッグ。before が null なら最後へ） */
    dropBefore(gid: string, before: string | null) {
      const next = moveBefore(untrack(gws), gid, before);
      if (next) setGws(next);
    },
    /** ワークスペースを作るマシンを選んでいる途中か（リーダーの w の Workspace switcher の n） */
    pickingMachine,
    closeMachinePicker: () => setPickingMachine(false),
    /** ワークスペースの種類（ターミナルかブラウザか）を選んでいる途中か */
    pickingKind,
    closeKindPicker: () => setPickingKind(false),
    newWorkspace,
    newTerminalWorkspace,
    createBrowserWorkspace,
    machineList,
    /** つながっていて、ワークスペースを作れるマシン */
    creatable: () => creatableRows(machineList()),
    cannot,
    createEmptyWorkspace,
    /** Workspace switcher で名前を入れてワークスペースを作るときの、空にしたときの番号の名前 */
    newWorkspaceAuto: () => autoName(freeNum(untrack(gws).list)),
    firstList,
    serveFocusChanged,
  };
}
