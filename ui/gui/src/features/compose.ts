// メインウィンドウの機能の持ち物（各 controller）を作って、互いをつなぐ。
// 持ち物どうしは互いを呼ぶ（接続の知らせでフォーカスを直す、タブを閉じたらワークスペースを移る、など）。
// 先に作る側には、後で作る側を呼ぶ関数を渡す（呼ばれるのは、全部を作り終えたあと）。
// 外への頼みの本物（FeaturePorts）と、画面の側に頼むこと（FeatureUi・CommandUi）は、呼ぶ側（ui/main-window/page.tsx）が渡す。
// ここには動きを書かない。画面にも Tauri にも触らない。
import { createEffect, createSignal, untrack } from "solid-js";

import { createBookmarks } from "#apps/browser/features/bookmarksStore.ts";
import { askContextAdd } from "./workspace-context/addPrompt.ts";
import { createContextCommands } from "./workspace-context/contextCommands.ts";
import {
  createWorkspaceContext,
  type WorkspaceContextOs,
} from "./workspace-context/store.ts";
import { T } from "../i18n/index.ts";
import {
  dbKey,
  dbRefLabel,
  dbTabsOf,
  displayName,
  gwsOfTab,
  gwsOfTerm,
  refKey,
  type TabRef,
} from "./workspaces/model.ts";
import { watchCookieMismatch } from "#apps/browser/features/cookieMismatch.ts";
import { createDownloads } from "#apps/browser/features/downloads.ts";
import type { BrowserOs } from "#apps/browser/features/os.ts";
import { createPages } from "#apps/browser/features/pages.ts";
import { createShownPages } from "./workspaces/shownPages.ts";
import { createBrowserTabs } from "#apps/browser/features/tabsStore.ts";
import { createCommandRunner, type CommandUi } from "./commands/run.ts";
import { createDbTabs } from "#apps/db/features/controller.ts";
import type { DbRelayOs } from "#apps/db/features/detachedRelay.ts";
import { createDbRelay } from "#apps/db/features/detachedRelayStore.ts";
import type { DbConfigFiles } from "#apps/db/features/connectionForm.ts";
import type { SaveTextFile } from "#apps/db/features/export.ts";
import { createAppContexts } from "./apps/context.ts";
import { createAppStates } from "./apps/states.ts";
import type { KeyValueStore } from "./keyValueStore.ts";
import type { MascotOs } from "./mascot/mascot.ts";
import { createMascotStore } from "./mascot/mascotStore.ts";
import type { Problem } from "./problem.ts";
import { createScale } from "./scale/controller.ts";
import type { ApplyScale } from "./scale/scale.ts";
import { createSessions } from "./sessions/controller.ts";
import {
  anyAskEach,
  askPaneOp,
  askPaneOpen,
  cancelPaneApproval,
  cancelPaneApprovalsFrom,
  markAskEach,
  mustAskEach,
} from "./sessions/paneApproval.ts";
import { onPaneGrantEnd, paneGrantActive } from "./sessions/paneGrant.ts";
import { paneMachine } from "./sessions/paneMachine.ts";
import { createPaneRelay } from "./sessions/paneRelay.ts";
import { createWindowRun } from "./commands/windowRun.ts";
import { createGlobalCommands } from "./commands/globalCommands.ts";
import { createNoticeCommands } from "./commands/noticeCommands.ts";
import { createMascotCommands } from "./mascot/mascotCommands.ts";
import { askClipboardHistory } from "./clipboard/clipboardPrompt.ts";
import type { ListClipboardHistory } from "./clipboard/history.ts";
import { createClipboardCommands } from "./clipboard/historyCommand.ts";
import { createProxyCommands } from "./proxy/proxyCommands.ts";
import { createMachineCommands } from "./sessions/machineCommands.ts";
import type { ConfigMachine } from "./sessions/machines.ts";
import type { TermDefaults } from "./sessions/termDefaults.ts";
import { LOCAL, type ShellApi } from "./sessions/shell.ts";
import type { NewProgram } from "./serve-panes/program.ts";
import { createTerminals } from "./serve-panes/controller.ts";
import type { TermRelayOs } from "./serve-panes/detachedRelay.ts";
import { createTermRelay } from "./serve-panes/detachedRelayStore.ts";
import type { OpenUrlExternally } from "./urlOpen.ts";
import { createUpdates, type UpdatesOs } from "./updates/store.ts";
import { createSettings, type SettingsOs } from "./settings/controller.ts";
import type { SettingId, SettingValue } from "./settings/settings.ts";
import { createWorkspaces } from "./workspaces/controller.ts";
import {
  createDetach,
  type Detach,
  type DetachOs,
} from "./workspaces/detach.ts";
import { routePaneEvent } from "./workspaces/paneEvents.ts";
import { band } from "./workspaces/rows.ts";
import { createMic, type MicCapture } from "./mic/mic.ts";
import {
  createRestoreDetached,
  type RestoreDetachedOs,
} from "./workspaces/restoreDetached.ts";
import { layoutPanes } from "../panes/tree.ts";
import { createProxy, type Proxy } from "./proxy/controller.ts";
import { createTabs } from "./workspaces/tabs/controller.ts";
import { createPaneOpen } from "./workspaces/tabs/paneOpen.ts";
import {
  createTabCommands,
  tabEntries,
} from "./workspaces/tabs/tabCommands.ts";
import {
  displayTabOf,
  isForeignLeaf,
  paneKey,
  paneOfKey,
  setMixedTree,
  setSharedTree,
  sharedTree,
} from "./workspaces/mixed.ts";
import { createEmptyTabs } from "./workspaces/emptyTabs.ts";
import { createBeside } from "./workspaces/beside.ts";
import { createLastTab } from "./workspaces/lastTab.ts";
import { createTabRelay, type TabRelayOs } from "./workspaces/detachedTab.ts";
import { createTabPanes } from "./workspaces/tabPanes.ts";
import { createBrowserKeyCommands } from "#apps/browser/features/keyCommands.ts";
import { createDbKeyCommands } from "#apps/db/features/keyCommands.ts";
import { createDbCommands } from "#apps/db/features/dbCommands.ts";
import { createBrowserCommands } from "#apps/browser/features/browserCommands.ts";
import { createPaneCommands } from "./workspaces/paneCommands.ts";
import { createWorkspaceCommands } from "./workspaces/workspaceCommands.ts";
import type { WorkspaceId } from "../infrastructure/rpc/protocol.ts";

/** 機能が外に頼むこと（本物は infrastructure/。index.tsx が組み立てる）。 */
export interface FeaturePorts {
  /** 接続（ssh・kisui attach）と設定ファイル */
  shell: ShellApi;
  /** 小さな記録の置き場（使えない環境では undefined。そのときは覚えない） */
  store: KeyValueStore | undefined;
  /** 内蔵ブラウザのタブ */
  browser: BrowserOs;
  /** 外部ブラウザ */
  openUrl: OpenUrlExternally;
  /** Window の中の画面全体の大きさ */
  applyScale: ApplyScale;
  /** キャラクター */
  mascot: MascotOs;
  /** 新しい版 */
  updates: UpdatesOs;
  /** 設定の画面（設定ファイルの値を読む・config.local.toml に書く） */
  settings: SettingsOs;
  /** DB のタブの結果の、ファイルへの書き出し（保存のダイアログ。#349） */
  exportFile: SaveTextFile;
  /** 手元の PC の config.local.toml の DB の接続を読む・書く（#486） */
  dbConfig: DbConfigFiles;
  /** クリップボードの履歴（Dialog と `kisui clipboard history`。#517） */
  clipboardHistory: ListClipboardHistory;
  /** マイク（ssh 先の `kisui arecord` に音を渡す。#717）。使えない環境では undefined */
  mic?: MicCapture;
  /** Detached Window に置いた Terminal tab の中継（#609）。Tauri の無い所（テスト・Storybook）では渡さない（中継しない） */
  termRelay?: TermRelayOs;
  /** Detached Window に置いた Database tab の中継（#611）。Tauri の無い所（テスト・Storybook）では渡さない（中継しない） */
  dbRelay?: DbRelayOs;
  /** Detached Window に出している Tab の並びの中継（#753）。Tauri の無い所（テスト・Storybook）では渡さない（中継しない） */
  tabRelay?: TabRelayOs;
  /** タブを Detached Window へ移す・戻す（#614）。Tauri の無い所（テスト・Storybook）では渡さない（その操作はできない） */
  detach?: DetachOs;
  /** 前の起動で Detached Window にあったタブを開き直す（#616）。Tauri の無い所（テスト・Storybook）では渡さない（開き直さない） */
  restoreDetached?: RestoreDetachedOs;
  /** Workspace context（#607）を覚える */
  workspaceContext: WorkspaceContextOs;
}

/** 機能が、画面の側に頼むこと（キーを向ける・スクロールを戻す・短い知らせを出す）。 */
export interface FeatureUi {
  /** 今使っているペイン（ブラウザのタブを出していればそのページ）にキーを向ける */
  focusTerminal(): void;
  /** ページから押したときに覚えた「キーを戻す先」を捨てる */
  forgetPageReturn(): void;
  /** 閉じているサイドバーを開ける */
  revealSidebar(): void;
  /** ページ内検索の欄の入力欄にキーを向ける */
  focusFind(): void;
  /** OS のクリップボードに入れ、書けたときだけ「コピーしました」を出す */
  copyToClipboard(text: string): Promise<void>;
  /** 変えた大きさを少しの間見せる */
  showScale(v: number): void;
  /** 少しの間だけ出る短い知らせ */
  showToast(text: string): void;
  /** プロキシのパネル（#409）にキーを向ける */
  focusProxyPanel(): void;
  /** 設定の画面で、設定 id の値が変わった（書いていなければ undefined） */
  settingChanged(id: SettingId, value: SettingValue | undefined): void;
}

/** タブを Detached Window へ移す・戻す操作が無いとき（Tauri の無い所）の、コマンドの相手。 */
const NO_DETACH: Pick<Detach, "toggle" | "reveal" | "shown"> = {
  toggle: () => {},
  reveal: () => false,
  shown: () => undefined,
};

/** createFeatures が返す、メインウィンドウの機能の持ち物の全部。 */
export type Features = ReturnType<typeof createFeatures>;

/** メインウィンドウの機能の持ち物を全部作り、互いをつないで返す。Solid の所有者（コンポーネントか createRoot）の中で 1 回だけ呼ぶ。 */
export function createFeatures(deps: {
  ports: FeaturePorts;
  /** 手元の設定ファイルで決めたマシン */
  config: ConfigMachine[];
  /** 手元のマシンの、新しいターミナルが始まるフォルダとシェル（設定の [server] start_dir・shell。#485） */
  localTerminal?: TermDefaults | null;
  /** 起動のときから出しておく、できなかったこと（前の版の、Window で足したマシンの記録を移せなかった、など） */
  startupProblem?: Problem;
  /** 内蔵ブラウザのタブを使うか（設定の [gui.browser] enabled。#202） */
  browser: boolean;
  /** macOS か */
  mac: boolean;
  /** ペインのプログラムを受け持つものの作り方（App の登録表から） */
  newProgram: NewProgram;
  ui: FeatureUi;
  commandUi: CommandUi;
}) {
  const { ports, browser, ui } = deps;
  const store = ports.store;
  // ワークスペースに移れなかった・ファイルを開けなかったなど、できなかったことの知らせ（見出しと本文）。無ければ null
  const [focusError, setFocusError] = createSignal<Problem | null>(
    deps.startupProblem ?? null,
  );
  const focusTerminal = () => ui.focusTerminal();
  const forgetPageReturn = () => ui.forgetPageReturn();

  // プロキシの持ち物（下で作る）。サイドバーの行は、作る前から引かれるので、作ったあとに知らせる
  const [proxyMade, setProxyMade] = createSignal<Proxy | undefined>();
  // タブを Detached Window へ移す・戻す操作（下で作る）。サイドバーの行は、作る前から引かれるので、作ったあとに知らせる
  const [detachMade, setDetachMade] = createSignal<Detach | undefined>();
  const updates = createUpdates(ports.updates);
  const mascot = createMascotStore(ports.mascot);
  const settings = createSettings({
    os: ports.settings,
    mac: deps.mac,
    setFocusError: (p) => setFocusError(p),
    changed: (id, value) => ui.settingChanged(id, value),
  });
  const sessions = createSessions({
    api: ports.shell,
    store,
    config: deps.config,
    localTerminal: deps.localTerminal,
    newProgram: deps.newProgram,
    report: (p) => setFocusError(p),
    hooks: {
      termChanged: () => terminals.changed(),
      firstList: (target, list) => workspaces.firstList(target, list),
      serveFocus: () => workspaces.serveFocusChanged(),
      termRemote: (t, ws) => termRelay?.holder(t, ws) !== undefined,
      sharedTrees: {
        get: (t, ws) => sharedTree(untrack(workspaces.gws), t, ws),
        set: (t, ws, tree) =>
          workspaces.setGws((s) => setSharedTree(s, t, ws, tree)),
        foreign: isForeignLeaf,
      },
      pane: (target, ev, s) =>
        routePaneEvent(
          {
            paneShow: terminals.paneShow,
            paneShowExtra: terminals.paneShowExtra,
            openUrlFor: pages.openUrlFor,
            checkNow: updates.checkNow,
            openTab: (t, rq) => openTab(t, rq),
            relay: (from, m, rq, by) => relay(from, m, rq, by),
            relayCancel: cancelPaneApproval,
            dbPropose: (t, rq) => db.propose(t, rq),
            dbProposeCancel: (t, id) => db.cancelPropose(t, id),
            windowRun: (from, rq) => windowRun.run(from, rq),
            windowRunCancel: (from, id) => windowRun.cancel(from, id),
            micStart: (t, ev, link) => mic.start(t, ev, link),
            micStop: (t, id) => mic.stop(t, id),
          },
          target,
          ev,
          s,
        ),
    },
  });
  const terminals = createTerminals({
    sessions: sessions.sessions,
    workspaces: sessions.workspaces,
    termGroups: sessions.termGroups,
    focus: () => workspaces.focus(),
    focusTerminal,
    detached: (t, id) => termRelay?.holder(t, id) !== undefined,
    mixedZoom: (t, id) => tabPanes.mixedZoom(t, id),
  });
  // Detached Window に置いた Terminal tab の、kisui serve との間の中継（#609）
  const termRelay =
    ports.termRelay &&
    createTermRelay({
      os: ports.termRelay,
      sessions: sessions.sessions,
      port: sessions.layoutsOf,
      workspaces: sessions.workspaces,
      // Detached Window を閉じると、そのタブも閉じる。Main Window でタブを閉じるときと同じ手順（プログラムが動いていれば確認の Dialog）
      closeTab: async (machine, ws) => {
        await tabs.closeTermTab(machine, ws);
        return !gwsOfTerm(workspaces.gws(), machine, ws);
      },
    });
  const browserTabs = createBrowserTabs({ os: ports.browser });
  const shownPages = createShownPages({
    hasBrowser: (id) => browserTabs.tabs().tabs.some((t) => t.id === id),
  });
  // ssh 先の `kisui arecord`（Claude Code の /voice）に、このコンピュータのマイクの音を渡す（#717）
  const mic = createMic({
    capture: ports.mic,
    store,
    labelOf: (t) => sessions.labelOf(t),
    tabTitle: (t, ws) => {
      const w = sessions.workspaces()[t]?.find((x) => x.id === ws);
      return w ? band(w, false).title : "";
    },
  });
  // Tab に置いた App の知らせ（名前と、閉じると失うもの）
  const appStates = createAppStates();
  const workspaces = createWorkspaces({
    store,
    browser,
    sessions,
    pageTabs: browserTabs,
    shownPages,
    setFocusError,
    focusTerminal,
    forgetPageReturn,
    revealSidebar: () => ui.revealSidebar(),
    proxiedTerm: (target, ws) =>
      proxyMade()?.isProxiedTerm(target, ws) ?? false,
    micTerm: (target, ws) => mic.recording(target, ws),
    micAlways: (target) => mic.alwaysAllowed(target),
    detached: (ref) => detachMade()?.isDetached(ref) ?? false,
    appStates,
  });
  const db = createDbTabs({
    store,
    sessions,
    workspaces,
    shownPages,
    activateTab: (gid, ref) => tabs.activateTab(gid, ref),
    focusTerminal,
    saveFile: ports.exportFile,
    copyToClipboard: (text) => ui.copyToClipboard(text),
    showToast: (text) => ui.showToast(text),
    configDb: ports.dbConfig,
    tell: (id, m) => appStates.tell(dbKey(id), m),
  });
  createEffect(() =>
    appStates.keep(
      new Set(workspaces.gws().list.flatMap((g) => g.tabs.map(refKey))),
    ),
  );
  const openTab = createPaneOpen({
    browser,
    sessions,
    gws: workspaces.gws,
    setGws: workspaces.setGws,
    justCreated: workspaces.justCreated,
  });
  // ssh 先のマシンから手元の PC への頼みは、人が時間を決めて許している間だけ通し、ペインを作る頼みは人に聞く
  const relay = createPaneRelay({
    sessions,
    openTab,
    local: {
      granted: paneGrantActive,
      askOpen: askPaneOpen,
      askOp: askPaneOp,
      anyAskEach,
      mustAskEach,
      markAskEach,
    },
  });
  // 許可が終わったら（時間が来た・途中で終えた）、そのマシンの、聞いている途中の頼みを断る
  onPaneGrantEnd(cancelPaneApprovalsFrom);
  const pages = createPages({
    os: ports.browser,
    browser,
    mac: deps.mac,
    browserTabs,
    shownPages,
    workspaces,
    machines: () =>
      sessions
        .targets()
        .map((target) => ({ target, label: sessions.labelOf(target) })),
    openUrlExternally: ports.openUrl,
    removeTab: (id, back) => tabs.removeTab(id, back),
    relayToProxy: async (scope, port, local) =>
      untrack(proxyMade)?.relayLoopback(scope, port, local),
    setFocusError,
    focusTerminal,
    forgetPageReturn,
    focusFind: () => ui.focusFind(),
    showScale: (v) => ui.showScale(v),
  });
  const bookmarks = createBookmarks({
    os: ports.browser,
    openTab: (url, title) => tabs.openBrowserTab(url, title),
    newTabPageId: pages.newTabPageId,
    showToast: (text) => ui.showToast(text),
    setFocusError,
    cannot: workspaces.cannot,
    focusTerminal,
  });
  const downloads = createDownloads({
    os: ports.browser,
    browser,
    setFocusError,
  });
  watchCookieMismatch({ os: ports.browser, browser, setFocusError });
  const tabs = createTabs({
    sessions,
    workspaces,
    pageTabs: browserTabs,
    shownPages,
    pages,
    appStates,
    setFocusError,
    focusTerminal,
    revealSidebar: () => ui.revealSidebar(),
    revealDetached: (ref) => void detachMade()?.reveal(ref),
  });
  // 空のタブを作り、中に作る Pane の種類とマシンを選ぶ
  const emptyTabs = createEmptyTabs({
    sessions,
    workspaces,
    tabs,
    pageTabs: browserTabs,
    db,
    browser,
  });
  // 今出している Tab の Pane（種類の違う Pane を並べた Tab も）。画面・ペインのコマンド・リサイズモードが使う
  const tabPanes = createTabPanes({
    workspaces,
    pageTabs: browserTabs,
    shownPages,
    groupOf: terminals.groupOf,
    termZoom: {
      zoomed: terminals.isZoomed,
      can: terminals.canZoomWs,
      set: (t, ws, on) => void terminals.zoomWs(t, ws, on),
    },
    splitTerminal: (at, dir, opts) => terminals.splitPane(dir, at, opts),
    closePage: (ref) => void tabs.closePage(ref),
    labelOf: sessions.labelOf,
    appTitleOf: appStates.titleOf,
    focusTerminal,
  });
  // Detached Window に置いた Database tab の中継（#611）。接続と、書きかけの SQL・結果は Main Window の画面が持ったまま
  const dbRef = (id: string) =>
    dbTabsOf(workspaces.gws()).find((r) => r.id === id);
  const dbRelay =
    ports.dbRelay &&
    createDbRelay({
      os: ports.dbRelay,
      tabs: {
        exists: (id) => dbRef(id) !== undefined,
        sql: (id) => db.draftOf(id),
        head: (id) => {
          const ref = dbRef(id);
          return {
            connection: ref ? dbRefLabel(ref) : "",
            elevated: db.elevatedOf(id),
            dialect: db.catalogOf(id).kind,
          };
        },
        run: (id) => db.runOf(id),
        // 出している結果のタブのテーブルの構造（Main Window の画面と同じ）
        structure: (id) => db.structureOf(id),
        setDraft: (id, sql) => db.setDraft(id, sql),
        runSelection: (id, text, from, to, into) =>
          void db.runSelection(id, text, from, to, into),
        stepPage: (id, step) => void db.stepPage(id, step),
        sortBy: (id, column) => void db.sortBy(id, column),
        cancel: (id) => db.cancel(id),
        showResult: (id, r) => db.showResult(id, r),
        stepResultTab: (id, step) => void db.stepResultTab(id, step),
        closeResult: (id, r) => void db.closeResult(id, r),
        keepResult: (id, r) => db.keepResult(id, r),
        showView: (id, view) => void db.showView(id, view),
      },
      askedTab: () => db.passwordAsk()?.tab ?? db.proposeAsk()?.tab,
      // Detached Window を閉じると、そのタブも閉じる（Main Window でタブを閉じるときと同じ。書きかけの SQL があれば確認の Dialog）
      closeTab: (id) => {
        const ref = dbRef(id);
        if (ref) void tabs.closePage(ref);
        return !dbRef(id);
      },
    });
  // タブを Detached Window へ移す・戻す操作（#614）。タブを今持っている Window は、種類ごとの中継（Terminal tab・Database tab）と、
  // ページの記録（Browser tab）が知っている
  const holderOf = (r: TabRef): string | undefined =>
    r.kind === "term"
      ? termRelay?.holder(r.target, r.ws)
      : r.kind === "db"
        ? dbRelay?.holder(r.id)
        : browserTabs.tabs().tabs.find((t) => t.id === r.id)?.detached;
  /** タブ r と、1 つの Tab に並べている中身（r も入る） */
  const membersOf = (r: TabRef): readonly TabRef[] => {
    const g = gwsOfTab(workspaces.gws(), refKey(r));
    return (g && displayTabOf(g, refKey(r))?.refs) ?? [r];
  };
  // Detached Window に出している Tab の並び（#753）。持ち主は Main Window の画面のまま
  // Detached Window の操作で、閉じてよいかを聞く Dialog を出したら、Main Window を前に出す（Dialog は Main Window に出る）
  createEffect(() => {
    const c = tabs.confirmCloseTab();
    if (c?.place === "dialog" && c.refs.some((r) => holderOf(r) !== undefined))
      ports.dbRelay?.focusMain().catch(() => {});
  });
  const tabRelay =
    ports.tabRelay &&
    createTabRelay({
      os: ports.tabRelay,
      gws: workspaces.gws,
      holder: holderOf,
      selected: shownPages.keyOf,
      titleOf: (id) => browserTabs.tabs().tabs.find((t) => t.id === id)?.title,
      machineOf: (target) => paneMachine(sessions, target),
      contextOf: (key) => appContextOf(key),
      setTree: (id, tree) =>
        workspaces.setGws((s) => setMixedTree(s, id, tree)),
      closePage: (ref) => void tabs.closePage(ref),
    });
  /** 今出しているタブ。ページのタブを出していればそれ、そうでなければフォーカスしているターミナルのタブ */
  const shownTab = (): TabRef | undefined => {
    const g = workspaces.currentGws();
    const f = workspaces.focus();
    if (!g) return undefined;
    return (
      shownPages.pageOf(g) ??
      g.tabs.find(
        (r) => r.kind === "term" && r.target === f?.target && r.ws === f.id,
      )
    );
  };
  const detach = ports.detach
    ? createDetach({
        os: ports.detach,
        holder: holderOf,
        members: membersOf,
        tabs: () => workspaces.gws().list.flatMap((g) => g.tabs),
        closeTabs: (refs) => tabs.closeTogether(refs),
        tabOf: (label) =>
          workspaces
            .gws()
            .list.flatMap((g) => g.tabs)
            .find((r) => holderOf(r) === label),
        activeIn: (label) => tabRelay?.activeIn(label),
        shown: shownTab,
        connected: (r) =>
          r.kind === "browser" ||
          (r.kind !== "empty" &&
            sessions.states()[r.target]?.kind === "connected"),
        activate: (r) => {
          const g = gwsOfTab(workspaces.gws(), refKey(r));
          if (g) tabs.activateTab(g.id, r);
        },
        openSwitcher: (start) => deps.commandUi.openWorkspaceSwitcher(start),
        newTab: () => commands.runCommand({ id: "tab.create" }),
        report: setFocusError,
        cannot: workspaces.cannot,
        pageReady: (r) => pages.whenPage(r.id),
      })
    : undefined;
  setDetachMade(detach);
  // 前の起動で Detached Window にあったタブを、前の位置と大きさの Detached Window に開き直す（#616）。タブが戻るのを待ってから、
  // ふつうの「移す」命令を呼ぶ（殻が、覚えていた位置と大きさで Window を作る）
  const restoreDetach = detach;
  if (restoreDetach && ports.restoreDetached)
    createRestoreDetached({
      os: ports.restoreDetached,
      view: {
        tabs: () => workspaces.gws().list.flatMap((g) => g.tabs),
        members: membersOf,
        browser,
        browserReady: browserTabs.tabsReady,
        browserUrl: (id) =>
          browserTabs.tabs().tabs.find((t) => t.id === id)?.url,
        connected: (m) => sessions.states()[m]?.kind === "connected",
        serveWorkspaces: (m) => sessions.workspaces()[m]?.map((w) => w.id),
        holder: holderOf,
      },
      open: async (tab) => {
        // Browser tab は、ページ（子の webview）を作ってから移す（まだ出していないタブには、ページが無い）
        for (const r of membersOf(tab))
          if (r.kind === "browser" && !(await pages.preparePage(r.id)))
            throw new Error("cannot open the page");
        // 出しているタブでも、Window を前に出さない（起動の直後は Main Window のターミナルがキーを受ける。#601）
        await restoreDetach.restore(tab);
      },
    });
  // 選んでいるターミナルのタブを覚え、起動したときに戻る（ssh の先のタブは、マシンにつながって一覧に出てから）
  const lastTab = createLastTab({
    store,
    gws: workspaces.gws,
    currentGws: workspaces.currentGws,
    arrival: workspaces.arrival,
    shown: shownTab,
    lastTerm: () => {
      const f = workspaces.focus();
      return f ? { target: f.target, ws: f.id } : undefined;
    },
    listOf: (target) =>
      sessions.states()[target]?.kind === "connected"
        ? sessions.workspaces()[target]?.map((w) => w.id)
        : undefined,
    known: (target) =>
      !sessions.connectsBegun() || sessions.targets().includes(target),
    answering: () =>
      sessions.asks().length > 0 || sessions.installing() !== undefined,
    show: (gid, t) => {
      // 一覧が空のマシンにワークスペースを作った直後の、そこへ移る返事を待っていたら、それに戻されないようにする
      workspaces.cancelSwitch();
      shownPages.show(gid, null);
      workspaces.enter(gid, t, "app");
      focusTerminal();
    },
  });
  /**
   * 今出している Terminal tab（その Workspace の id・マシン・そのマシンの kisui serve のワークスペースの id）。
   * ページのタブ（ブラウザ・DB・空のタブ）を出している間は、裏に Terminal tab が残っていても undefined。
   */
  const shownTerminalTab = ():
    { gid: string; target: string; ws: WorkspaceId } | undefined => {
    const g = workspaces.currentGws();
    const f = workspaces.focus();
    return g && f && !shownPages.pageOf(g)
      ? { gid: g.id, target: f.target, ws: f.id }
      : undefined;
  };
  const workspaceContext = createWorkspaceContext({
    os: ports.workspaceContext,
    current: () => {
      const g = workspaces.currentGws();
      return g
        ? { id: g.id, name: displayName(g), machine: g.term?.target ?? LOCAL }
        : undefined;
    },
    machines: () =>
      workspaces
        .machineList()
        .map((r) => ({ target: r.target, label: r.label })),
    machineOf: (target) => {
      const r = workspaces.machineList().find((x) => x.target === target);
      if (!r) return undefined;
      return {
        label: r.label,
        connected: sessions.states()[target]?.kind === "connected",
        canOpenDir: sessions.sessions()[target]?.canRequireDir ?? false,
        canOpenPane: sessions.sessions()[target]?.canTermDir ?? false,
      };
    },
    openUrl: (gid, url, external) => {
      const g = workspaces.gws().list.find((x) => x.id === gid);
      if (!g) return Promise.reject(new Error(T("workspaceContext.err.gone")));
      // 開いたところ（リモートのマシンの localhost 系の URL を、どのマシンの中継で開くか）は、そのワークスペースのタブから決まる
      if (browser && !external)
        return tabs.newBrowserTabAt(g, url).then(() => {});
      return pages.openOutside(tabs.browserOrigin(g).target, url);
    },
    // 内蔵ブラウザが有効で、タブを別の Window に出せる（殻がある）ときだけ。Browser tab を作るのも移すのも、いつもの道（newBrowserTabAt・detach）
    canOpenInWindow: () => browser && detach !== undefined,
    openUrlInWindow: async (gid, url) => {
      const g = workspaces.gws().list.find((x) => x.id === gid);
      if (!g) throw new Error(T("workspaceContext.err.gone"));
      if (!browser || !detach)
        throw new Error(T("workspaceContext.cant.windowOff"));
      const id = await tabs.newBrowserTabAt(g, url);
      // 中継の用意を待つ間に別のワークスペースへ移ると、足したタブは出ておらず、ページは作られない（画面は出しているタブのページだけを作る）。
      // 待たずに、移さない理由を伝える（タブは、そのワークスペースに残る）
      if (pages.shownBrowserTab()?.id !== id) {
        workspaces.cannot(
          T("cannot.detach.title"),
          T("workspaceContext.cant.windowNotShown"),
        );
        return;
      }
      await detach.detachNew({ kind: "browser", id });
    },
    openDir: (gid, target, path) => tabs.newTerminalTabAt(gid, target, path),
    // メモ（#612）は Window のある PC のファイルなので、いつも手元のマシンのペインで書く・プレビューする
    runLocal: (gid, argv, closeOnExit) =>
      tabs.newCommandTabAt(gid, LOCAL, argv, closeOnExit),
    shownTerminal: () => {
      const t = shownTerminalTab();
      return t ? { gid: t.gid, machine: t.target } : undefined;
    },
    openDirInPane: async (target, path) => {
      // 1 つのタブに 1 つのマシン：出している Terminal tab のマシンのパスだけを、そのタブのペインで開く
      const t = shownTerminalTab();
      if (!t || t.target !== target)
        throw new Error(T("workspaceContext.cant.paneNoTab"));
      await terminals.openPaneIn(path);
    },
    looking: () => {
      const page = pages.shownBrowserTab();
      if (page)
        return {
          kind: "page",
          url: page.url,
          title: page.title,
          incognito: page.incognito === true,
        };
      const t = shownTerminalTab();
      const s = t ? sessions.sessions()[t.target] : undefined;
      if (!t || !s) return undefined;
      // キーを向けているペインがターミナルでなければ（動画など）、pane を付けずに聞く（フォーカスしているターミナルのペインの値が返る）
      const g = terminals.termGroup();
      const pane = g?.activeExtra ? undefined : g?.active?.id;
      return {
        kind: "pane",
        machine: t.target,
        cwd: () => s.paneCwd(t.ws, pane),
      };
    },
    showToast: (text) => ui.showToast(text),
    copyToClipboard: (text) => ui.copyToClipboard(text),
    setFocusError,
    cannot: workspaces.cannot,
    focusTerminal,
  });
  /** App に渡す、Tab の中身 key（refKey）のいるワークスペースのコンテキスト */
  const appContextOf = createAppContexts({
    sessions,
    gws: workspaces.gws,
    itemsNow: workspaceContext.itemsNow,
  });
  // 今出している Tab に、種類の違う Pane を並べる・外す（ペインの Dialog。#753）
  const beside = createBeside({
    sessions,
    workspaces,
    pageTabs: browserTabs,
    tabs,
    db,
    tabPanes,
    browser: deps.browser,
    detached: (ref) => detachMade()?.isDetached(ref) ?? false,
    cannot: workspaces.cannot,
    focusTerminal,
  });
  const proxy = createProxy({
    sessions,
    workspaces,
    tabPanes,
    terminalsOf: (target, ws) => {
      const g = terminals.groupOf(target, ws);
      return g && { ids: g.list.map((l) => l.id), active: g.activeId };
    },
    // 下に足す（パネルが場所の右側を使うので、左右に分けるより広く使える）
    addTerminal: async ({ target, ws, term }) => {
      const leaf = paneKey(target, ws, term);
      const opts = { proxy: true };
      if (layoutPanes(untrack(tabPanes.shown)?.tree).includes(leaf)) {
        const added = await tabPanes.split("down", leaf, opts);
        return added && paneOfKey(added)?.pane;
      }
      // 出していないタブ（CLI が指した）：キーは動かさない
      const g = terminals.groupOf(target, ws);
      return g && (await g.add("down", term, opts)) ? g.activeId : undefined;
    },
    pageTabs: browserTabs,
    machineOfPage: pages.machineOf,
    setFocusError,
    focusTerminal,
    forgetPageReturn,
    focusPanel: () => ui.focusProxyPanel(),
  });
  setProxyMade(proxy);
  const scale = createScale({
    store,
    applyScale: ports.applyScale,
    showScale: (v) => ui.showScale(v),
  });
  const browserKeys = createBrowserKeyCommands({
    pages,
    browserTabs,
    bookmarks,
    os: ports.browser,
    currentGws: workspaces.currentGws,
    newTab: (g, incognito) => void tabs.newBrowserTab(g, incognito),
    closePane: () => void tabPanes.close(),
    renameTab: tabs.renameCurrentTab,
    cannot: workspaces.cannot,
    setFocusError,
    showToast: (text) => ui.showToast(text),
    ui: deps.commandUi,
  });
  const commands = createCommandRunner({
    workspaces,
    tabs,
    emptyTabs,
    tabPanes,
    beside,
    terminals,
    shownPages,
    apps: {
      browser: browserKeys.run,
      db: createDbKeyCommands({
        db,
        cannot: workspaces.cannot,
        focusAppSide: () => deps.commandUi.focusAppSide(),
        focusTerminal,
      }),
    },
    workspaceContext,
    downloads,
    updates,
    mascot,
    scale,
    proxy,
    detach: detach ?? NO_DETACH,
    showToast: (text) => ui.showToast(text),
    focusTerminal,
    ui: deps.commandUi,
  });
  /** Machine target の Terminal tab（そのマシンの serve のワークスペース ws）の、Sidebar の名前（見つからなければ undefined） */
  const termTabName = (target: string, ws: string): string | undefined =>
    tabEntries(workspaces.gws(), workspaces.rows()).find(
      (e) => e.ref.kind === "term" && e.target === target && e.ref.ws === ws,
    )?.name;
  // Window に頼む、Pane の中のコマンド（`kisui tab` など。#511）。CLI を足すときは、受け持ちの表をここに足す
  const windowRun = createWindowRun([
    createTabCommands({
      sessions,
      gws: workspaces.gws,
      rows: workspaces.rows,
      tabs,
      appStates,
      browser,
      granted: paneGrantActive,
      anyAskEach,
    }),
    createWorkspaceCommands({
      sessions,
      gws: workspaces.gws,
      rows: workspaces.rows,
      workspaces,
      tabs,
      appStates,
      browser,
      granted: paneGrantActive,
      anyAskEach,
    }),
    createContextCommands({
      sessions,
      gws: workspaces.gws,
      itemsOf: (gid) => workspaceContext.itemsOf(gid),
      addTo: (gid, item) => workspaceContext.addTo(gid, item),
      fix: (item) => workspaceContext.fix(item),
      ask: askContextAdd,
      machineLabel: (target) => sessions.labelOf(target),
      // 頼んだ Machine の Terminal tab から探す（手元の PC の Pane も、リモートの Machine の Pane も頼める）
      tabName: (c) => termTabName(c.from, c.tab),
    }),
    createBrowserCommands({
      sessions,
      gws: workspaces.gws,
      rows: workspaces.rows,
      browser,
      browserTabs,
      tabs,
      pages,
      bookmarks,
      os: ports.browser,
      granted: paneGrantActive,
      anyAskEach,
    }),
    createPaneCommands({
      sessions,
      termGroups: sessions.termGroups,
      tabPanes,
      gws: workspaces.gws,
      rows: workspaces.rows,
      tabs,
      terminals,
      relay,
      granted: paneGrantActive,
    }),
    createDbCommands({
      sessions,
      gws: workspaces.gws,
      rows: workspaces.rows,
      browser,
      db,
      granted: paneGrantActive,
      anyAskEach,
    }),
    // 手元の PC の Pane の頼みだけを受ける（Machine の設定を変え、接続を切れるので。machineCommands.ts）
    createMachineCommands({
      sessions,
      machineList: () => workspaces.machineList(),
    }),
    createGlobalCommands({
      runCommand: (c) => commands.runCommand(c),
    }),
    createNoticeCommands({
      runCommand: (c) => commands.runCommand(c),
      updates,
      downloads,
    }),
    createMascotCommands({ mascot }),
    createClipboardCommands({
      list: ports.clipboardHistory,
      ask: askClipboardHistory,
      // 頼むのは手元の PC の Pane だけ（remote を書かない）なので、手元の PC の Terminal tab から探す
      tabName: (c) => termTabName(LOCAL, c.tab),
    }),
    createProxyCommands({
      proxy,
      gws: workspaces.gws,
      rows: workspaces.rows,
    }),
  ]);

  return {
    /** できなかったことの知らせ（無ければ null） */
    focusError,
    setFocusError,
    updates,
    mascot,
    settings,
    appStates,
    appContextOf,
    sessions,
    terminals,
    termRelay,
    browserTabs,
    shownPages,
    workspaces,
    pages,
    db,
    bookmarks,
    workspaceContext,
    downloads,
    tabs,
    emptyTabs,
    tabPanes,
    beside,
    scale,
    proxy,
    detach,
    lastTab,
    mic,
    commands,
    browserKeys,
  };
}
