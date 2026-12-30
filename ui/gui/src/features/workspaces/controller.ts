// GUI のワークスペース（#231）の持ち物と操作。
// ワークスペースは手元の GUI が持つ。中のターミナルのタブは、各マシンの kisui serve のワークスペース 1 つずつ。
// 名前・並び・中のタブは記録（KeyValueStore）に覚える（model.ts）。
// GUI のフォーカス（どのマシンの、どのワークスペースか）、ワークスペースを作る・閉じる・移る・並べ替える・名前を変える、を受け持つ。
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
import type { PageTabs } from "../apps/pageTabs.ts";
import type { ShownPages } from "./shownPages.ts";
import type { KeyValueStore } from "../keyValueStore.ts";
import type { ReportProblem } from "../problem.ts";
import {
  closeRefusal,
  type CloseForce,
  type CloseRefusal,
} from "../sessions/closing.ts";
import {
  CLOSE_CHECK_MS,
  worstOf,
  type AskPlace,
  type CloseAsk,
  heldIn,
} from "./closeAsk.ts";
import { MACHINE_COLORS } from "../sessions/colors.ts";
import type { Sessions } from "../sessions/controller.ts";
import type { Session } from "../sessions/session.ts";
import { creatableRows, machineRows } from "../sessions/machineList.ts";
import { grantRemainingText, paneGrants } from "../sessions/paneGrant.ts";
import { LOCAL } from "../sessions/shell.ts";
import { focusWorkspaceAndTerminal } from "./focusWorkspaceAndTerminal.ts";
import {
  addBrowserWorkspace,
  addEmptyWorkspace,
  addWorkspace,
  autoName,
  browserKey,
  displayName,
  dropTerm,
  EMPTY_GWS,
  gwsOfTerm,
  hiddenGws,
  loadGws,
  move as moveGws,
  moveBefore,
  gwsNameErrorText,
  gwsTabsOf,
  newGwsId,
  freeNum,
  reconcile,
  removePage,
  removeGws,
  rename as renameGws,
  repTerm,
  saveGws,
  setActiveTerm,
  termKey,
  termsOf,
  type Gws,
  type GwsState,
  type Lists,
  type TabRef,
} from "./model.ts";
import { changedTargets, tidy } from "./mixed.ts";
import { loadOrder } from "./order.ts";
import {
  band,
  buildSidebar,
  gwsOfServeFocus,
  gwsWithoutServeFocus,
  gwsRows,
  health,
  isTermless,
  rowNear,
  stepRow,
  type Row,
  type Step,
  type WorkspaceFocus,
} from "./rows.ts";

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
  s: Pick<Session, "createWorkspace" | "createWorkspaceAt">,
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
  shownPages: Pick<ShownPages, "views" | "contentOf" | "show" | "drop">;
  /** できなかったことを知らせる */
  setFocusError: ReportProblem;
  /** 今使っているペイン（ブラウザのタブを出していればそのページ）にキーを向ける */
  focusTerminal: () => void;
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
  // 名前・並び・中のタブは webview の localStorage に覚える（features/workspaces/model.ts）。
  // 内蔵ブラウザのタブ（#202）は GUI のワークスペースに属する。タブの中身と、ワークスペースごとに何を出しているかは tabs に持つ
  const [gws, setGwsState] = createSignal<GwsState>(
    loadGws(store) ?? EMPTY_GWS,
  );
  function setGws(next: GwsState | ((g: GwsState) => GwsState)) {
    const before = untrack(gws);
    // 1 つの Tab に並べた組（mixed.ts）を、いまある中身に合わせる
    const v = tidy(typeof next === "function" ? next(before) : next);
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
   * 戻ってよい（lastTab.ts）
   */
  const [arrival, setArrival] = createSignal<Arrival | undefined>();
  const arrive = (by: Arrival["by"]) => setArrival({ by });
  /**
   * ワークスペース gid に入る。term を渡せば、そのターミナルのタブを最後に使ったものにする（focus がそれになる）。
   * 今いる所に入り直すだけなら、人が選んだことにはしない（出ている Pane にキーが向いただけでも、ここを通る。tabPanes.ts の activate）。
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
      if (by === "app" || !stays) arrive(by);
      if (term) setGws((x) => setActiveTerm(x, term.target, term.ws));
      setCurrentId(gid);
    });
  }
  let focusSeq = 0;
  /** workspace.focus の返事を待っている（ワークスペースを移している途中） */
  let switching = false;
  /** 移している途中の行き先（switching の間だけ。マシンのワークスペースの key。termKey） */
  let switchingTo: string | undefined;
  // workspace.step で続けて移っている間か（リーダーを閉じるまで）。この間は App がサイドバーに出すものを隠し、
  // 1 つ移るごとにサイドバーが伸び縮みしないようにする（#140）
  const [walking, setWalking] = createSignal(false);

  /**
   * kisui serve のフォーカスを GUI のフォーカスに合わせ直す。
   * GUI のフォーカスのマシンへ、今のワークスペースを workspace.focus で送り直す。送るのは、
   * inFlightTo を渡したときは、それ（捨てた移動の行き先のマシン）が GUI のフォーカスのマシンのとき
   * （返事がまだなので、kisui serve のフォーカスは知っているものと違わない）。渡さないときは、知っている kisui serve のフォーカスが違うとき。
   */
  function resyncServeFocus(inFlightTo?: string) {
    const f = focus();
    const fs = f ? sessions()[f.target] : undefined;
    if (!f || !fs) return;
    if (inFlightTo !== undefined ? inFlightTo !== f.target : fs.focus === f.id)
      return;
    void fs.focusWorkspace(f.id).catch(() => {});
  }

  /** 帯を押した。前の知らせを消して、ワークスペースに移る（moveFocus）。 */
  async function focusWorkspace(target: string, id: WorkspaceId) {
    if (!sessions()[target]) return;
    setFocusError(null);
    await moveFocus(target, id);
  }

  /**
   * kisui serve に workspace.focus を送り、受け付けられたら GUI のフォーカスも移す。移れなければ、理由を知らせる。
   * 出ている知らせは消さない（ほかの操作の続きで移るときに、その操作が出した知らせを残すため）。
   */
  async function moveFocus(
    target: string,
    id: WorkspaceId,
    by: Arrival["by"] = "user",
  ) {
    const s = sessions()[target];
    if (!s) return;
    if (by === "user") arrive(by);
    const seq = ++focusSeq; // 続けて押したら、最後に押したものだけを使う
    switching = true;
    switchingTo = termKey(target, id);
    try {
      await s.focusWorkspace(id);
      if (seq !== focusSeq) return;
      switching = false;
      // そのターミナルのタブを持つ GUI のワークスペースに入り、そのタブを出す（右のペインは focus から決まる）
      const g = gwsOfTerm(untrack(gws), target, id);
      if (g) enter(g.id, { target, ws: id }, by);
    } catch (e) {
      if (seq !== focusSeq) return;
      switching = false;
      // フォーカスしているワークスペースを閉じた返事を待つあいだに押して失敗した、など
      resyncServeFocus();
      setFocusError({
        title: T("err.workspace.focus", { machine: labelOf(target) }),
        error: e instanceof Error ? e.message : String(e),
      });
    }
  }

  /**
   * 帯を押す・キーでワークスペースを移る。移れたら、そこで最後に使っていたペインにキーを向ける（#151）。
   * 帯を押すとキーがサイドバー（WebKit では body）に移るので、向け直さないと戻っても打てない。
   */
  function switchWorkspace(target: string, id: WorkspaceId) {
    // マシンにつながっていないタブは移れない。つなぎ直す案内を出す（タブは並びに残してある）
    if (!sessions()[target] || states()[target]?.kind !== "connected") {
      cannot(
        T("err.workspace.focus", { machine: labelOf(target) }),
        T("cannot.tab.disconnected", { machine: labelOf(target) }),
      );
      return Promise.resolve();
    }
    return focusWorkspaceAndTerminal(
      { focusWorkspace, current: focus, focusTerminal },
      target,
      id,
    );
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
  }): Promise<WorkspaceId | undefined> {
    const s = sessions()[target];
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
      await moveFocus(target, id, by); // 名前を付けられなかった知らせは、移ったあとも残す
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

  // 閉じてよいかを聞いているワークスペース
  const [confirmClose, setConfirmClose] = createSignal<CloseAsk | null>(null);
  /** 聞いた回数。失うものを調べている間に、聞くのをやめた・別のものを聞いたら、前の分は捨てる */
  let asks = 0;
  // 聞いているワークスペースが、ほかの理由で無くなったら、聞くのをやめる
  createEffect(() => {
    const c = confirmClose();
    if (!c || gws().list.some((g) => g.id === c.gws)) return;
    cancelClose();
    // 帯の中の問いに向いていたキーを、ペインに戻す
    if (c.place === "sidebar") focusTerminal();
  });
  /** 聞くのをやめる。 */
  function cancelClose() {
    asks++;
    setConfirmClose(null);
  }

  /**
   * ワークスペースを閉じてよいかを place で聞く（帯の ✕・Workspace switcher の x・Command workspace.close）。中に Pane が 1 つでもあれば
   * 聞き、Pane が 1 つも無い（タブが無い・空のタブだけの）ワークスペースは聞かずに閉じる。1 回で済むように、動いているプログラムと保存していないものを先に調べて、
   * 何を失うかも一緒に聞く。答えは answerClose。
   */
  async function askCloseWorkspace(gid: string, place: AskPlace = "dialog") {
    const g = untrack(gws).list.find((x) => x.id === gid);
    if (!g) return;
    cancelClose();
    if (g.tabs.every((r) => r.kind === "empty")) {
      await closeWorkspace(gid, false, place);
      return;
    }
    const turn = asks;
    const checks = termsOf(g).flatMap((r) =>
      states()[r.target]?.kind === "connected"
        ? [sessions()[r.target]!.closeCheck(r.ws)]
        : [],
    );
    let timer: ReturnType<typeof setTimeout> | undefined;
    const lost = worstOf(
      await Promise.race([
        Promise.all(checks),
        new Promise<never[]>((done) => {
          timer = setTimeout(() => done([]), CLOSE_CHECK_MS);
        }),
      ]),
    );
    clearTimeout(timer);
    if (turn !== asks || !untrack(gws).list.some((x) => x.id === gid)) return;
    const held = heldIn(g.tabs, deps.appStates);
    setConfirmClose({
      place,
      gws: gid,
      name: displayName(g),
      loss: lost ?? held,
    });
  }

  /** 閉じてよいかの問い（confirmClose）に答えた。確かめたこと（loss）までは、終わらせて閉じる。 */
  function answerClose(yes: boolean) {
    const c = untrack(confirmClose);
    cancelClose();
    if (!c) return;
    // 帯の中の問いに向いていたキーを、ペインに戻す（ほかの所は、出している画面が戻す）
    if (c.place === "sidebar") focusTerminal();
    if (yes)
      void closeWorkspace(
        c.gws,
        c.loss === "running" || c.loss === "unsaved" ? c.loss : false,
        c.place,
      );
  }

  /**
   * GUI のワークスペースを閉じる：中のターミナルのタブ（マシンのワークスペース）のターミナルを全部終わらせ、ブラウザのタブも閉じる。人には先に聞く（askCloseWorkspace）。
   * 聞いていないこと（プログラムが動いている・保存していない App がある）で断られたら、place で聞き直す（force は、聞いたこと。残りのタブは答えの後に続ける）。
   * マシンにつながっていないタブは、閉じられないので記録から外すだけ（マシンのワークスペースは残り、つながったらまた新しいワークスペースになる）。
   * 中のタブを全部閉じたら、ワークスペースを並びから外す（タブを閉じるだけではワークスペースは残るので。空のワークスペースもこれで閉じる。#307）。
   * 今いるワークスペースを閉じたら、サイドバーの 1 列で隣のワークスペース（マシンが違ってもよい）に移る。
   */
  async function closeWorkspace(
    gid: string,
    force: CloseForce = false,
    place: AskPlace = "dialog",
  ) {
    const g = untrack(gws).list.find((x) => x.id === gid);
    if (!g) return;
    setFocusError(null);
    try {
      const done = await closeWorkspaceNow(gid, force);
      if (done === "running" || done === "unsaved")
        setConfirmClose({
          place,
          gws: gid,
          name: displayName(g),
          loss: done,
        });
    } catch (e) {
      setFocusError({
        title: T("err.workspace.close", { name: displayName(g) }),
        error: e instanceof Error ? e.message : String(e),
      });
    }
  }

  /**
   * ワークスペース gid を、人に聞かずに閉じる。閉じる手順の本体で、closeWorkspace（帯の ✕・Command workspace.close）と
   * CLI の `kisui workspace close`（#512）が使う。force で確かめていないことがあれば、閉じずに、その理由を返す（Dialog を出すかは
   * 呼ぶ側が決める）。ほかの失敗は投げる。ワークスペースがもう無ければ "gone"。
   */
  async function closeWorkspaceNow(
    gid: string,
    force: CloseForce,
  ): Promise<"closed" | CloseRefusal | "gone"> {
    const g = untrack(gws).list.find((x) => x.id === gid);
    if (!g) return "gone";
    const wasCurrent = untrack(currentId) === gid;
    // 中のタブを閉じている間は、タブが無くなっても「タブがありません」の画面を出さない（閉じ終えたら隣へ移るので）
    setClosing((c) => new Set(c).add(gid));
    try {
      try {
        for (const r of termsOf(g)) {
          const s = sessions()[r.target];
          if (!s || states()[r.target]?.kind !== "connected") {
            setGws(dropTerm(untrack(gws), r.target, r.ws));
            continue;
          }
          await s.closeWorkspace(r.ws, force);
        }
        // ブラウザのタブも閉じる（ターミナルのタブが全部閉じたあとに）
        for (const r of g.tabs) if (r.kind === "browser") dropBrowserTab(r.id);
        // 最後に、ワークスペースそのものを並びから外す（記録からも消えるので、再起動しても戻らない）。
        // 今いるワークスペースなら、同じ書き換えの中で隣へ移る（今のワークスペースが無い間を作らない）
        const next = rowNear(untrack(gws).list, untrack(rows), gid);
        batch(() => {
          setGws((x) => removeGws(x, gid));
          if (untrack(currentId) === gid) setCurrentId(next?.gws ?? null);
        });
      } catch (e) {
        const refused = closeRefusal(e, force);
        if (refused) return refused;
        throw e;
      }
    } finally {
      // 閉じ終えた・断られた・失敗した（Dialog で続けるときは、また閉じ始める）
      setClosing((c) => {
        const n = new Set(c);
        n.delete(gid);
        return n;
      });
    }
    if (wasCurrent) focusTerminal();
    return "closed";
  }
  /** 中のタブを閉じている途中のワークスペースの id（空の画面を出さない。currentEmpty） */
  const [closing, setClosing] = createSignal<ReadonlySet<string>>(new Set());

  /** ブラウザのタブを、ページも記録もまとめて閉じる（出すタブの移り先は決めない）。 */
  function dropBrowserTab(id: string) {
    pageTabs.close(id);
    deps.shownPages.drop(id);
    setGws((x) => removePage(x, browserKey(id)));
  }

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
    return !!g && g.tabs.length === 0 && !closing().has(g.id);
  };
  /** ターミナルのタブを持たないワークスペースで、行に出る（選べる）もの（model.ts の hiddenGws でないもの）。 */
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
    const all = sessions();
    for (const [t, ws] of Object.entries(workspaces()))
      if (states()[t]?.kind === "connected")
        all[t]?.syncGws(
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
      Object.entries(untrack(sessions)).map(([t, s]) => ({
        health: health(untrack(states)[t]),
        focusKnown: s.focusKnown,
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
  // 。移る途中（switching）は、その返事に任せる
  createEffect(
    on(focus, (f) => {
      if (!f || switching) return;
      const s = untrack(sessions)[f.target];
      if (!s || untrack(states)[f.target]?.kind !== "connected") return;
      if (s.focus !== f.id) void s.focusWorkspace(f.id).catch(() => {});
    }),
  );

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

  /**
   * キーでワークスペースを移る（設定の Shortcut の workspace.step）。移ったら、そのワークスペースの欄にキーを向ける
   * （kisui serve が動いているワークスペースなら、kisui serve にキーが届く）。
   */
  async function goWorkspace(target: string, id: WorkspaceId) {
    // 返事を待つあいだに続けて押されたら、ここを起点に次を決める（focus() はまだ前のまま）
    const mine: WorkspaceFocus = { target, id };
    heading = mine;
    try {
      await switchWorkspace(target, id);
    } finally {
      if (heading === mine) heading = null;
    }
  }
  /** キーで移っている途中の、向かっている先（返事が返るまで focus() に反映されない）。無ければ null */
  let heading: WorkspaceFocus | null = null;

  /** 設定の Shortcut の workspace.step。サイドバーの次・前のワークスペースへ（1 列の並びで。端では反対の端へ回る）。 */
  function stepWs(step: Step) {
    // つながっていないマシンのタブは移れない（そこで止まらないよう、飛ばす）
    const list = rows().filter((r) => r.health === "up" || r.band.focused);
    // 返事を待つあいだに続けて押されたら、向かっている先から数える（今のワークスペースは、返事が来るまで前のまま）
    const from =
      (heading
        ? gwsOfTerm(untrack(gws), heading.target, heading.id)?.id
        : undefined) ?? untrack(currentId);
    const id = stepRow(list, from, step);
    const next = list.find((r) => r.gws === id);
    if (!next) return;
    setWalking(true);
    if (isTermless(next)) showGws(next.gws);
    else void goWorkspace(next.target, next.band.id);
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
      deps.shownPages.show(gid, { kind: "browser", id });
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

  // 名前をその場で変えている帯の GUI のワークスペース（current はつけている名前、auto は空にしたときの名前）、変えられなかった理由
  const [renamingWs, setRenamingWs] = createSignal<{
    gws: string;
    current: string;
    auto: string;
  } | null>(null);
  const [wsRenameError, setWsRenameError] = createSignal<string | undefined>();

  /** 帯の名前をその場で変える入力欄を開く（帯の鉛筆・メニュー、リーダーの w の Workspace switcher の r は行の中で変える。workspace.rename）。gid は GUI のワークスペースの id。 */
  function openWorkspaceRename(gid: string) {
    const g = gws().list.find((x) => x.id === gid);
    if (!g) return;
    // 閉じているサイドバーの中には入力欄が見えず、フォーカスも取れないので、先に開ける
    deps.revealSidebar();
    setWsRenameError(undefined);
    setRenamingWs({ gws: g.id, current: g.name, auto: autoName(g.num) });
  }

  /** ワークスペースの名前を決める（空なら、つけた名前を外して番号の名前に戻る）。名前の決まりに合わなければ、断る理由を返す（サイドバーの帯と Workspace switcher の共通の部分）。 */
  function renameWorkspace(gid: string, name: string): string | undefined {
    const bad = gwsNameErrorText(name);
    if (bad) return bad;
    setGws((g) => renameGws(g, gid, name));
    return undefined;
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

  /** 入力欄の Enter。断られたら入力欄の下に理由を出し、入力欄は開けておく。 */
  function submitWorkspaceRename(name: string) {
    const r = renamingWs();
    if (!r) return;
    const bad = renameWorkspace(r.gws, name);
    if (bad) {
      setWsRenameError(bad);
      return;
    }
    setRenamingWs(null);
    focusTerminal();
  }

  /** 入力欄の Esc（byKey）・フォーカスが外れたとき。Esc のときだけ、キーをターミナルに戻す。 */
  function cancelWorkspaceRename(byKey?: boolean) {
    if (!renamingWs()) return;
    setRenamingWs(null);
    if (byKey) focusTerminal();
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
    /** GUI のフォーカス（今いるワークスペースで出すターミナルのタブ。無ければ null） */
    focus,
    /** ワークスペースを移している途中なら、その行き先のターミナルのタブの key（termKey。途中でなければ undefined） */
    switchingTo: () => (switching ? switchingTo : undefined),
    /**
     * 移している途中の移動をやめる（返事は捨て、失敗も知らせない）。行き先のタブが閉じたとき（メモを書くエディタがすぐ終わった）に使う。
     * kisui serve のフォーカスが GUI のフォーカスと違えば、送り直す
     */
    cancelSwitch: () => {
      if (!switching) return;
      focusSeq++;
      switching = false;
      switchingTo = undefined;
      resyncServeFocus();
    },
    /** workspace.step で続けて移っている間か（リーダーを閉じるまで） */
    walking,
    /** リーダーを閉じた。続けて移る間は隠していた、App がサイドバーに出すものを出す */
    endWalk: () => setWalking(false),
    focusWorkspace,
    switchWorkspace,
    createWorkspace,
    createMachineWorkspace,
    /** 閉じてよいかを聞いているワークスペース（無ければ null） */
    confirmClose,
    cancelClose,
    askCloseWorkspace,
    answerClose,
    closeWorkspace,
    closeWorkspaceNow,
    moveWorkspace,
    dropBrowserTab,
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
    /** 今いるワークスペースの中で、人がページのタブを選んだ（kisui serve を通らない移り方） */
    chosen: () => arrive("user"),
    /** いま居るのが、タブが 1 つも無い空のワークスペースか */
    currentEmpty,
    showGws,
    goRow,
    /** 作ったばかりで、マシンの一覧の知らせがまだ届いていないターミナルのタブ（termKey） */
    justCreated,
    rows,
    currentTarget,
    goWorkspace,
    /** キーで移っている途中の、向かっている先（無ければ null） */
    heading: () => heading,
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
    /** 名前をその場で変えている帯のワークスペース（無ければ null） */
    renamingWs,
    wsRenameError,
    openWorkspaceRename,
    renameWorkspace,
    createEmptyWorkspace,
    /** Workspace switcher で名前を入れてワークスペースを作るときの、空にしたときの番号の名前 */
    newWorkspaceAuto: () => autoName(freeNum(untrack(gws).list)),
    /** Workspace switcher の行で名前を変え始めるときの、今の名前と、空にしたときの名前 */
    renameInit(gid: string) {
      const g = untrack(gws).list.find((x) => x.id === gid);
      return g ? { current: g.name, auto: autoName(g.num) } : undefined;
    },
    submitWorkspaceRename,
    cancelWorkspaceRename,
    firstList,
    serveFocusChanged,
  };
}
