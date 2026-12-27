// メインウィンドウの入口。機能の持ち物（features/）とこの画面の表示用の状態を作り、割り付け（layout.tsx）に部品を並べる。
// ここには動きを書かない。接続・ワークスペース・タブ・ブラウザーなどの状態と操作は features/ の各 controller にあり（つなぐのは features/compose.ts）、
// キーの入力（keys.ts）・キーの行き先（focus.ts）・Pane border の大きさ（paneResize.ts）は、この画面の表示用の状態として隣に置く。
// 配置と依存の向きの決まりは docs/design/frontend-structure.md。
//
// 画面の中身：
// - 左のサイドバーに、Workspace band と中のタブ、キーを向けている Pane の App が出すもの（ファイルの木など）を出す（sidebar/）。
// - 右のペインに、フォーカスしているワークスペースのターミナル（内蔵ブラウザのタブを出していればそのページ、DB のタブならその画面）を出す（content/）。
// - Dialog（接続・ワークスペース・ブックマークなど）と、右下の知らせ・リーダーの案内を、上に重ねて出す。
import {
  createEffect,
  createMemo,
  createSignal,
  onMount,
  Show,
  untrack,
  type JSX,
} from "solid-js";

import { T } from "../../i18n/index.ts";
import { OsClipboard } from "../../features/clipboard/osClipboard.ts";
import {
  interceptKeys,
  setBrowserEnabled,
  setUserShortcuts,
} from "../../features/commands/commands.ts";
import { IS_MAC } from "../../features/commands/guiKeys.ts";
import { placeOf } from "../../features/commands/placeKeys.ts";
import { createFeatures } from "../../features/compose.ts";
import type { Problem } from "../../features/problem.ts";
import type { ConfigMachine } from "../../features/sessions/machines.ts";
import type { TermDefaults } from "../../features/sessions/termDefaults.ts";
import { browserKey } from "../../features/workspaces/model.ts";
import { closeAsks } from "../../features/workspaces/closeAsk.ts";
import { moveMachineRecords } from "../../features/sessions/moveRecords.ts";
import { paneMachine } from "../../features/sessions/paneMachine.ts";
import { PortsContext, type Ports } from "../ports.ts";
// ここから下の、CSS を持つ部品の import は、順を変えない。CSS の規則は import の順に並び、同じ強さの規則は後のものが勝つ。
// 順は、キーの一覧 → トースト → サイドバー（Workspace switcher も） → 割り付け → ターミナル → 空のワークスペース → 登録した App → リーダーの案内（cssOrder.test.ts が見張る）。
import {
  KeyListDialog,
  openKeyList,
} from "../modules/commands/KeyListDialog.tsx";
import {
  CopiedToast,
  copiedNotice,
  showToast,
} from "./notifications/CopiedToast.tsx";
import { ScaleToast, showScale } from "./notifications/ScaleToast.tsx";
import { Sidebar } from "./sidebar/Sidebar.tsx";
import { WorkspaceDialogs } from "./workspaces/WorkspaceDialogs.tsx";
import { MainWindowLayout } from "./layout.tsx";
import { ContentArea } from "./content/ContentArea.tsx";
import {
  APP_VIEWS,
  createTabApps,
  FILE_APPS,
  PROGRAM_APP,
} from "./content/apps/registry.tsx";
// ここまで
import { ClipboardDialog } from "./clipboard/ClipboardDialog.tsx";
import {
  ClipboardHistoryDialog,
  openClipboardHistory,
} from "./clipboard/ClipboardHistoryDialog.tsx";
import { leaderPath, LeaderMenu } from "./commands/LeaderMenu.tsx";
import { BookmarkDialog } from "#apps/browser/ui/BookmarkDialog.tsx";
import type { WindowEls } from "./els.ts";
import { TransferDialog } from "./file-transfer/TransferDialog.tsx";
import { MicDialog } from "./mic/MicDialog.tsx";
import { createFocus } from "./focus.ts";
import { createGuiKeys } from "./keys.ts";
import { MascotDialog } from "./mascot/MascotDialog.tsx";
import { SettingsDialogs } from "./settings/SettingsDialogs.tsx";
import { copyAndNotify } from "./notifications/copiedNotice.ts";
import { Notices } from "./notifications/Notices.tsx";
import { createNotices } from "./notifications/notices.ts";
import { UpdateBar } from "./notifications/UpdateBar.tsx";
import { createPaneResize } from "./paneResize.ts";
import { createAppSide } from "./sidebar/appSide.ts";
import { createSwitching } from "./sidebar/switcher/createSwitching.ts";
import { ResizeBar } from "./ResizeBar.tsx";
import { sizeOf } from "./panes.ts";
import { ConfigError } from "./sessions/ConfigError.tsx";
import { DbDialogs } from "#apps/db/ui/DbDialogs.tsx";
import { SessionDialogs } from "./sessions/SessionDialogs.tsx";
import { TabWindows, type OpenTabWindow } from "./tab-window/TabWindows.tsx";
import { appWindowOf } from "./tab-window/appWindows.tsx";
import { WorkspaceContextDialog } from "./workspace-context/WorkspaceContextDialog.tsx";
import { ContextAddDialog } from "./workspace-context/ContextAddDialog.tsx";

/**
 * 起動したら、先に手元の設定ファイルの [[gui.machines]] を読む。間違いがあれば、場所・行・理由だけを出して、ほかは何もしない
 * （どこにもつながない）。読めたら、前の版が localStorage に記録した「Window で足したマシン」を config.local.toml に移し（初めの 1 度だけ）、
 * 本体（MainWindow）を出す。
 * ports は外（Tauri の殻・記録）への頼みの本物で、index.tsx が組み立てて渡す。
 */
export function MainWindowPage(props: { ports: Ports }): JSX.Element {
  const api = props.ports.shell;
  const [loaded, setLoaded] = createSignal<
    | {
        config: ConfigMachine[];
        localTerminal?: TermDefaults | null;
        browser: boolean;
        shortcutProblems: string[];
        passkeyRejected: string[];
        tabsHeight?: number;
        startupProblem?: Problem;
      }
    | { error: string }
    | null
  >(null);
  onMount(() => {
    api.configGui().then(
      async (g) => {
        // 前の版の記録を移す。移せなかったマシンは、知らせに出す（起動は止めない）
        const moved = await moveMachineRecords({
          api,
          store: props.ports.store,
          config: g.machines,
        });
        // 内蔵ブラウザ（#202）は、設定で有効にしたときだけ、ブラウザの操作（ブラウザのタブの Dialog と、設定の Shortcut の browser.*）を使えるようにする
        setBrowserEnabled(g.browser);
        // Shortcut の間違い（読めないキー・知らないコマンド）では止めず、Notice で知らせる
        const shortcutProblems = setUserShortcuts(g.shortcuts, IS_MAC);
        setLoaded({
          config: moved.machines,
          localTerminal: g.localTerminal,
          startupProblem: moved.problem,
          browser: g.browser,
          shortcutProblems,
          // passkey_sites の公開サフィックスの項目（使わない）。内蔵ブラウザを使うときだけ知らせる
          passkeyRejected: g.browser ? g.passkeyRejected : [],
          tabsHeight: g.sidebarTabsHeight ?? undefined,
        });
      },
      (e) => setLoaded({ error: String(e) }),
    );
  });
  return (
    <PortsContext.Provider value={props.ports}>
      <Show when={loaded()}>
        {(l) => {
          const v = l();
          return "error" in v ? (
            <ConfigError message={v.error} />
          ) : (
            <MainWindow
              ports={props.ports}
              config={v.config}
              localTerminal={v.localTerminal}
              browser={v.browser}
              tabsHeight={v.tabsHeight}
              shortcutProblems={v.shortcutProblems}
              passkeyRejected={v.passkeyRejected}
              startupProblem={v.startupProblem}
            />
          );
        }}
      </Show>
    </PortsContext.Provider>
  );
}

function MainWindow(props: {
  ports: Ports;
  /** 手元の設定ファイルで決めたマシン */
  config: ConfigMachine[];
  /** 手元のマシンの、新しいターミナルが始まるフォルダとシェル（設定の [server] start_dir・shell。#485） */
  localTerminal?: TermDefaults | null;
  /** 内蔵ブラウザのタブを使うか（設定の [gui.browser] enabled。#202） */
  browser: boolean;
  /** 設定の [gui.shortcuts] の間違い（あれば Notice に出す） */
  shortcutProblems: string[];
  /** 設定の [gui.browser] passkey_sites の、公開サフィックスなので使わない項目（あれば Notice に出す） */
  passkeyRejected: string[];
  /** タブの段の高さの上限の元の値（設定の [gui.sidebar] tabs-height。サイドバーの高さに対する %）。無ければ 40 */
  tabsHeight?: number;
  /** 起動のときから右下に出しておく、できなかったこと（前の版のマシンの記録を移せなかった） */
  startupProblem?: Problem;
}): JSX.Element {
  // 設定は起動のときに 1 回読んだもの。設定の Dialog（settings/）で変えたものだけが、あとから替わる
  const { ports, browser } = props;
  const els: WindowEls = {};
  const clipboard = new OsClipboard(
    () => navigator.clipboard,
    (e) => console.warn("clipboard:", e),
  );
  /** OS のクリップボードに入れ、書けたときだけ「コピーしました」を出す。 */
  async function copyToClipboard(text: string) {
    await copyAndNotify(
      () => clipboard.write(text),
      () => copiedNotice.show(),
    );
  }
  // マシンのダイアログ（リーダーの m）を出しているか
  const [machinesOpen, setMachinesOpen] = createSignal(false);
  // キャラクターを選ぶ Dialog（リーダーの c s）を出しているか
  const [mascotPicking, setMascotPicking] = createSignal(false);
  // タブの段の高さの上限の元の値（設定の Dialog で替わる）
  const [tabsHeight, setTabsHeight] = createSignal(props.tabsHeight);
  // ペインの Dialog（リーダーの p）か、App の Dialog（リーダーの a）を出しているか（出していれば、どれか）
  const [tabWindow, setTabWindow] = createSignal<OpenTabWindow | undefined>();

  // ---- 機能の持ち物（features/）。画面の側ですること（下で作る resize・focusUi・notices）は、呼ばれたときに引く ----
  const {
    focusError,
    setFocusError,
    updates,
    mascot,
    settings,
    sessions,
    terminals,
    browserTabs,
    browserKeys,
    workspaces,
    pages,
    db,
    appContextOf,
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
  } = createFeatures({
    ports,
    config: props.config,
    localTerminal: props.localTerminal,
    startupProblem: props.startupProblem,
    browser,
    mac: IS_MAC,
    newProgram: PROGRAM_APP.create,
    ui: {
      // Workspace switcher の中で、出しているタブを閉じたときなどは、キーを Workspace switcher に置いたままにする
      focusTerminal: () => {
        if (!switching.isOpen()) focusUi.focusTerminal();
      },
      forgetPageReturn: () => focusUi.forgetPageReturn(),
      revealSidebar: () => {
        if (!untrack(resize.sidebarOpen)) resize.changeSidebarOpen(true);
      },
      focusFind: () => focusUi.focusFind(),
      copyToClipboard,
      showScale,
      showToast,
      focusProxyPanel: () => focusUi.focusProxyPanel(),
      settingChanged: (id, value) => {
        if (id !== "gui.sidebar.tabs-height") return;
        setTabsHeight(typeof value === "number" ? value : undefined);
        // 境目を動かして決めた高さがあると、変えた設定が見えないので、捨てる
        resize.resetSize("tabs");
      },
    },
    commandUi: {
      // Cmd+R / Ctrl+Shift+R：今のタブのペインどうしの境目を動かすリサイズモードに入る・出る。境目が無ければ入らずに伝える（#706）
      toggleResizeMode: () => {
        if (resize.resizeMode()) resize.exitResize();
        else if (!resize.enterResize("panes"))
          showToast(T("termWindow.note.resize"));
      },
      toggleSidebar: () => resize.toggleSidebar(),
      // リーダーの B：サイドバーの幅とタブの段の境目を動かすリサイズモードに入る・出る（閉じていれば開いてから。#706）
      toggleSidebarResize: () => {
        if (resize.resizeScope() === "sidebar") {
          resize.exitResize();
          return;
        }
        if (!resize.sidebarOpen()) resize.changeSidebarOpen(true);
        resize.enterResize("sidebar");
      },
      openMachines: () => setMachinesOpen(true),
      openWorkspaceSwitcher: (start) => switching.open(start),
      openPanes: () => setTabWindow("panes"),
      openAppWindow: (kind) => {
        if (!appWindowOf(kind)) return false;
        setTabWindow(kind);
        return true;
      },
      openClipboardHistory,
      openMascotPicker: () => setMascotPicking(true),
      openSettings: () => {
        // ほかの Dialog の上には重ねない（下の Dialog が透けて、字が読めない）。Shortcut は、Dialog を出していても届く
        if (!document.querySelector("dialog[open]")) void settings.open();
      },
      openKeyList: () => openKeyList(placeOf(document.activeElement)),
      focusUrlBar: () => focusUi.focusUrlBar(),
      focusAppSide: () => appSide.focus(),
      forgetPageReturn: () => focusUi.forgetPageReturn(),
      copyToClipboard,
      dismissLastNotice: () => notices().at(-1)?.dismiss?.(),
    },
  });

  // ---- この画面の表示用の状態（Pane border の大きさ・キーの行き先・知らせ・キーの入力）----
  const focusTerminal = () => focusUi.focusTerminal();
  // 右の欄の配置（隠している間は 1 つだけ出るので、分けていないものとする）
  const termLayout = () => {
    const t = tabPanes.shown();
    if (t?.mixed) return t.zoomed ? undefined : t.tree;
    return terminals.zoomed() ? undefined : terminals.termLayout();
  };
  const resize = createPaneResize({
    store: ports.store,
    tabsHeight,
    els,
    rows: workspaces.rows,
    tabPanes,
    termLayout,
    appShown: () => appSide.shown(),
    focusTerminal,
  });
  const appSide = createAppSide({
    sidebarOpen: resize.sidebarOpen,
    openSidebar: () => resize.changeSidebarOpen(true),
    walking: workspaces.walking,
    focusPane: focusTerminal,
  });
  const focusUi = createFocus({
    els,
    browser,
    focus: workspaces.focus,
    currentId: workspaces.currentId,
    workspaces: sessions.workspaces,
    shownBrowserTab: pages.shownBrowserTab,
    newTabShown: () => pages.newTabPageId() !== undefined,
    shownDbTab: db.shownDbTab,
    shownEmptyTab: tabs.shownEmptyTab,
    emptyShown: workspaces.currentEmpty,
    resizeMode: resize.resizeMode,
    inLeader: () => keys.inLeader(),
  });
  const tabApps = createTabApps({
    db,
    browser: browser
      ? {
          pages,
          bookmarks,
          focusUi,
          views: {
            os: ports.browser,
            tabs: () => browserTabs.tabs().tabs,
            shown: createMemo(() => {
              // 1 つの Pane だけを出している間は、それだけ
              const t = tabPanes.shown();
              return (t?.refs ?? []).flatMap((r) =>
                r.kind === "browser" &&
                (!t?.zoomed || t.active === browserKey(r.id))
                  ? (browserTabs.tabs().tabs.find((b) => b.id === r.id) ?? [])
                  : [],
              );
            }),
            active: () => pages.shownBrowserTab()?.id,
            onPageFocus: (id) => void tabPanes.activate(browserKey(id)),
            zoom: scale.scale,
            keys: () => interceptKeys(IS_MAC),
            resolve: pages.resolveFor,
            onError: (title, error) => setFocusError({ title, error }),
            onOpened: pages.pageOpened,
            onFailed: pages.pageFailed,
            leaderOpen: () => leaderPath() !== null,
            prepare: pages.preparing,
            ground: () => els.ground,
          },
        }
      : undefined,
  });
  els.movePagesAhead = tabApps.movePagesAhead;
  createEffect(() => {
    const error = ports.ground.imageError();
    if (error !== undefined)
      setFocusError({ title: T("notice.windowImage.title"), error });
  });
  const notices = createNotices({
    shortcutProblems: props.shortcutProblems,
    passkeyRejected: props.passkeyRejected,
    focusError,
    setFocusError,
    sessions,
    downloads,
  });
  const keys = createGuiKeys({
    els,
    shell: ports.shell,
    onTabKey: browser ? ports.browser.onTabKey : undefined,
    resizeMode: resize.resizeMode,
    resizeKey: resize.resizeKey,
    shownBrowserTab: pages.shownBrowserTab,
    shownDbTab: db.shownDbTab,
    shownEmptyTab: tabs.shownEmptyTab,
    termGroup: terminals.termGroup,
    mixedShown: () => tabPanes.shown()?.mixed !== undefined,
    runCommand: (c) => {
      // Workspace switcher を開いている間のリーダーと Shortcut：ほかの操作は、閉じてからする
      if (c.id !== "workspace.switch" && c.id !== "help.keys")
        switching.leave();
      return commands.runCommand(c);
    },
    touched: lastTab.touched,
    endWalk: workspaces.endWalk,
    focusUi,
  });

  // 閉じてよいかを聞いているもの
  const asks = closeAsks(workspaces, tabs);
  // Workspace switcher（リーダーの w・t）
  const switching = createSwitching({
    workspaces,
    tabs,
    emptyTabs,
    asks,
    focusUi,
  });

  return (
    <MainWindowLayout
      ref={(el) => (els.app = el)}
      resizing={resize.resizeMode()}
      sidebarOpen={resize.sidebarOpen()}
      sidebarWidth={sizeOf(resize.sizes(), "sidebar")}
      termLayout={termLayout()}
      tabsPct={resize.tabsPct()}
      tabsFixed={resize.sizes().tabs !== undefined}
      litSidebar={resize.lit("sidebar")}
      litTabs={resize.lit("tabs")}
      machineColor={sessions.colors()[workspaces.focus()?.target ?? ""]}
      ground={ports.ground}
      zoom={scale.scale}
      groundRef={(el) => (els.ground = el)}
      onSidebarResize={(e) => resize.dragBorder("sidebar", e)}
      onSidebarResizeReset={() => resize.resetSize("sidebar")}
      sidebar={
        <Sidebar
          rows={workspaces.rows()}
          onNew={workspaces.newWorkspace}
          // ヘッダーの名前を押すと、Workspace switcher（リーダーの w）を開く
          onSwitch={() => switching.open("ws")}
          switcher={switching.switcher()}
          onTab={tabs.selectTab}
          onTabClose={(gid, key) => {
            asks.cancel(); // 別の行で聞いていたら、やめる
            tabs.closeTabRow(gid, key, "sidebar");
          }}
          onTabRename={tabs.renameTabRow}
          tabRenaming={
            tabs.renamingTab()
              ? { ...tabs.renamingTab()!, error: tabs.tabRenameError() }
              : null
          }
          onTabRenameSubmit={(name) => void tabs.submitTabRename(name)}
          onTabRenameCancel={tabs.cancelTabRename}
          onAddTab={emptyTabs.open}
          onTabMove={tabs.moveTabBefore}
          appSide={appSide}
          onClose={(gid) => {
            asks.cancel();
            void workspaces.askCloseWorkspace(gid, "sidebar");
          }}
          asking={asks.at("sidebar")}
          onAskAnswer={(yes) => asks.answer("sidebar", yes)}
          onAskLeave={asks.cancel}
          onRenameWorkspace={workspaces.openWorkspaceRename}
          renaming={
            workspaces.renamingWs()
              ? {
                  ...workspaces.renamingWs()!,
                  error: workspaces.wsRenameError(),
                }
              : null
          }
          onRenameSubmit={workspaces.submitWorkspaceRename}
          onRenameCancel={workspaces.cancelWorkspaceRename}
          onTabsResize={resize.dragTabs}
          onTabsResizeReset={() => resize.resetSize("tabs")}
          ref={(el) => (els.nav = el)}
        />
      }
      content={
        <ContentArea
          ref={(el) => (els.main = el)}
          empty={workspaces.currentEmpty()}
          terminals={terminals}
          tabPanes={tabPanes}
          emptyTabs={emptyTabs}
          detached={(r) => detach?.isDetached(r) ?? false}
          appViews={APP_VIEWS}
          program={PROGRAM_APP.view}
          fileApps={FILE_APPS}
          tabApps={tabApps.apps}
          contextOf={appContextOf}
          discardAsked={asks.discarding()}
          focus={workspaces.focus}
          pages={pages}
          proxy={proxy}
          connected={(target) =>
            sessions.states()[target]?.kind === "connected"
          }
          labelOf={sessions.labelOf}
          machineOf={(target) => paneMachine(sessions, target)}
          focusUi={focusUi}
          sidebar={appSide.host}
          litSplit={resize.litSplit()}
        />
      }
    >
      <SessionDialogs
        sessions={sessions}
        machineList={workspaces.machineList}
        currentTarget={workspaces.currentTarget}
        machinesOpen={machinesOpen()}
        onCloseMachines={() => setMachinesOpen(false)}
        hasWorkspace={() => !!workspaces.currentGws()}
        onMicForget={(target) => mic.forget(target)}
        onNewTab={(target) => {
          // 先にマシンのダイアログを閉じる（閉じたときにフォーカスが戻るより後に、空のタブへキーを向ける）。設定の Dialog から開いていれば、それも閉じる
          setMachinesOpen(false);
          settings.close();
          const g = workspaces.currentGws();
          if (g) emptyTabs.open(g.id, target);
        }}
      />
      <WorkspaceDialogs workspaces={workspaces} tabs={tabs} asks={asks} />
      <TabWindows
        open={tabWindow()}
        shown={commands.shownTabKind()}
        onClose={(refocus) => {
          setTabWindow(undefined);
          if (refocus) focusTerminal();
        }}
        tabPanes={tabPanes}
        beside={beside}
        accent={sessions.colors()[terminals.termTarget() ?? ""]}
        onResizeMode={() => resize.enterResize("panes")}
        db={db}
        labelOf={sessions.labelOf}
        connected={(t) => sessions.states()[t]?.kind === "connected"}
        mac={IS_MAC}
        onFocusAppSide={() => appSide.focus()}
        onDetach={() => commands.runCommand({ id: "tab.detach" })}
        shownBrowserTab={pages.shownBrowserTab}
        runBrowser={browserKeys.runBrowserOn}
      />
      <Show when={mascotPicking()}>
        <MascotDialog
          list={mascot.list}
          onChoose={(name) => {
            setMascotPicking(false);
            commands.chooseMascot(name);
          }}
          onCancel={() => setMascotPicking(false)}
        />
      </Show>
      <SettingsDialogs
        settings={settings}
        now={{
          machines: () => workspaces.machineList().length,
          mascot: mascot.mascot,
          mascotName: () =>
            mascot.list().then(
              (l) => l.current ?? undefined,
              () => undefined,
            ),
          dbConnections: async () => {
            await db.loadLocal();
            const l = db.localDb();
            return l && l.local.length + l.fixed.length;
          },
        }}
        covered={machinesOpen() || mascotPicking()}
        onOpen={(d) => {
          if (d === "machines") setMachinesOpen(true);
          else if (d === "mascot") setMascotPicking(true);
          else {
            // 接続を選ぶと、そのタブに移る
            settings.close();
            db.openPicker();
          }
        }}
      />
      <DbDialogs db={db} />
      <Show when={bookmarks.bookmarkDialog()}>
        <BookmarkDialog
          own={bookmarks.bookmarks()}
          firefox={bookmarks.firefoxBookmarks()}
          failed={bookmarks.failed()}
          onOpen={bookmarks.openBookmark}
          onDelete={bookmarks.deleteBookmark}
          onCancel={bookmarks.closeDialog}
        />
      </Show>
      <Show when={workspaceContext.dialog()} keyed>
        {(d) => (
          <WorkspaceContextDialog
            name={d.name}
            items={workspaceContext.items()}
            globalItems={workspaceContext.globalItems()}
            start={d.start}
            failed={workspaceContext.failed()}
            machines={workspaceContext.machines()}
            defaultMachine={d.machine}
            machineOf={workspaceContext.machineOf}
            cannotDo={workspaceContext.cannotDo}
            onOpen={workspaceContext.open}
            onCopy={workspaceContext.copy}
            onAdd={workspaceContext.add}
            onRemove={workspaceContext.remove}
            onReplace={workspaceContext.replace}
            onPreviewMemo={(item, scope) =>
              workspaceContext.openMemo(item, "preview", scope)
            }
            onAddMemo={workspaceContext.addMemo}
            onEditMemo={workspaceContext.editMemo}
            onCancel={workspaceContext.closeDialog}
          />
        )}
      </Show>
      <ClipboardDialog />
      <ContextAddDialog />
      <ClipboardHistoryDialog />
      <TransferDialog />
      <MicDialog />
      <CopiedToast overPage={!!pages.shownBrowserTab()} />
      <ScaleToast overPage={!!pages.shownBrowserTab()} />
      <Show when={resize.resizeBarState()}>
        {(s) => <ResizeBar state={s()} overPage={!!pages.shownBrowserTab()} />}
      </Show>
      <LeaderMenu
        mascot={mascot}
        appWindow={() => !!appWindowOf(commands.shownTabKind())}
      />
      <KeyListDialog />
      <Notices notices={notices()}>
        <UpdateBar updates={updates} />
      </Notices>
    </MainWindowLayout>
  );
}
