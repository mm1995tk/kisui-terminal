// コマンドの表（commands.ts）のコマンドを動かす。リーダーの葉と Shortcut の両方がここに来る。
// キーの割り当ては表にあり、ここは動きだけを持つ。動きの中身は各機能（features/）の操作で、
// Dialog を出す・キーを向けるなど画面の側ですることは CommandUi で受け取る。
import { T } from "../../i18n/index.ts";

import type { SplitDir } from "../../infrastructure/rpc/protocol.ts";
import type { Bookmarks } from "#apps/browser/features/bookmarksStore.ts";
import type { Downloads } from "#apps/browser/features/downloads.ts";
import type { BrowserOs } from "#apps/browser/features/os.ts";
import type { Pages } from "#apps/browser/features/pages.ts";
import { isNewTab } from "#apps/browser/features/newTab.ts";
import type { BrowserTab } from "#apps/browser/features/tabs.ts";
import type { BrowserTabs } from "#apps/browser/features/tabsStore.ts";
import {
  loginRefusal,
  NEEDS_PAGE,
  type BrowserOp,
} from "#apps/browser/features/window.ts";
import type { DbTabs } from "#apps/db/features/controller.ts";
import type { ShownPages } from "../workspaces/shownPages.ts";
import type { Failure, MascotStore } from "../mascot/mascotStore.ts";
import type { ReportProblem } from "../problem.ts";
import type { Proxy } from "../proxy/controller.ts";
import type { Scale } from "../scale/controller.ts";
import type { ScaleAction } from "../scale/scale.ts";
import type { Terminals } from "../serve-panes/controller.ts";
import type { Direction } from "../../panes/tree.ts";
import { focusLastNotified } from "../serve-panes/lastNotified.ts";
import type { Updates } from "../updates/store.ts";
import type { WorkspaceContext } from "../workspace-context/store.ts";
import type { Workspaces } from "../workspaces/controller.ts";
import type { Step } from "../workspaces/rows.ts";
import type { Detach } from "../workspaces/detach.ts";
import type { TermRef } from "../workspaces/model.ts";
import type { Beside } from "../serve-panes/paneMap.ts";
import type { TabPanes } from "../workspaces/tabPanes.ts";
import type { EmptyTabs } from "../workspaces/emptyTabs.ts";
import type { Tabs } from "../workspaces/tabs/controller.ts";
import type { Command, CommandId } from "./commands.ts";
import { currentTabKind, type TabKind } from "./tabWindow.ts";

/**
 * Workspace switcher を開いたときの初めの状態。ws は左のワークスペースの列にキーを置く（リーダーの w）。tab は右のタブの列（t）。
 */
export type SwitcherStart = "ws" | "tab";

/** コマンドが、画面の側に頼むこと（Dialog を出す・キーを向ける）。 */
export interface CommandUi {
  /** リサイズモードに入る・出る（Cmd+R / Ctrl+Shift+R） */
  toggleResizeMode(): void;
  /** サイドバーを開ける・閉じる（リーダーの b） */
  toggleSidebar(): void;
  /** サイドバーの幅とタブの段の境目を動かすリサイズモードに入る・出る（リーダーの B。#706） */
  toggleSidebarResize(): void;
  /** マシンのダイアログ（リーダーの m）を出す */
  openMachines(): void;
  /** Workspace switcher を出す（リーダーの w は ws、t は tab） */
  openWorkspaceSwitcher(start: SwitcherStart): void;
  /** 今出しているタブのペインの Dialog を出す（リーダーの p） */
  openPanes(): void;
  /**
   * キーを向けているペインの App の Dialog を出す（リーダーの a）。kind は、そのペインの種類。Dialog の無い App なら、出さずに false
   * （どの App に Dialog があるかは、画面の表が持つ。ui/main-window/tab-window/appWindows.tsx）
   */
  openAppWindow(kind: TabKind): boolean;
  /** クリップボードの履歴の Dialog を出す */
  openClipboardHistory(): void;
  /** キャラクターを選ぶ Dialog（リーダーの c s）を出す */
  openMascotPicker(): void;
  /** 設定の Dialog（Cmd+,・リーダーの `,`）を出す */
  openSettings(): void;
  /** キーの一覧（`?`）を出す。フォーカスがある場所（ツリー・CHANGES・動画・画像）のキーも出す */
  openKeyList(): void;
  /** URL バー（新しいタブのページなら検索欄）にキーを向ける */
  focusUrlBar(): void;
  /** App がサイドバーに出しているもの（DB の木など）にキーを向ける（#374。閉じているサイドバーは開く） */
  focusAppSide(): void;
  /** ページから押したときに覚えた「キーを戻す先」を捨てる */
  forgetPageReturn(): void;
  /** OS のクリップボードに入れ、書けたときだけ「コピーしました」を出す */
  copyToClipboard(text: string): Promise<void>;
  /** 右下の知らせのうち、いちばん新しいものを閉じる */
  dismissLastNotice(): void;
}

/** 内蔵ブラウザのコマンドの名前（browser.*）。 */
type BrowserCommandId = Extract<CommandId, `browser.${string}`>;

/**
 * 今出しているブラウザのタブのページに行うコマンドと、その操作（ブラウザのタブの Dialog の操作と同じ）。
 * 作る・閉じる・名前を変える・ブックマークの一覧は、ページに行う操作ではないので、runBrowser が先に受ける。
 * browser.* のコマンドを足したら、ここか runBrowser の先に受ける側に足す（どちらにも無ければ型で分かる）。
 */
const PAGE_OPS: Record<
  Exclude<
    BrowserCommandId,
    | "browser.new"
    | "browser.incognito"
    | "browser.close"
    | "browser.rename"
    | "browser.bookmarks"
  >,
  BrowserOp
> = {
  "browser.url": "url",
  "browser.back": "back",
  "browser.forward": "forward",
  "browser.reload": "reload",
  "browser.stop": "stop",
  "browser.external": "external",
  "browser.bookmark": "bookmark",
  "browser.find": "find",
  "browser.zoomIn": "zoomIn",
  "browser.zoomOut": "zoomOut",
  "browser.zoomReset": "zoomReset",
  "browser.copyUrl": "copyUrl",
  "browser.devtools": "devtools",
  "browser.login": "login",
};

/** フォーカスしている Terminal tab（マシンと、そのマシンのワークスペース）を指す、タブの記録の形。 */
const termRef = (f: { target: string; id: string }): TermRef => ({
  kind: "term",
  target: f.target,
  ws: f.id,
  title: "",
});

/** 内蔵ブラウザのコマンドか。 */
const isBrowserCommand = (id: CommandId): id is BrowserCommandId =>
  id.startsWith("browser.");

/** createCommandRunner が返す持ち物。 */
export type CommandRunner = ReturnType<typeof createCommandRunner>;

/** コマンドを動かす関数（runCommand）を作る。コマンドの id を、各機能の操作か、画面の側に頼むこと（CommandUi）に振り分ける。 */
export function createCommandRunner(deps: {
  workspaces: Workspaces;
  tabs: Tabs;
  /** 空のタブを作る */
  emptyTabs: Pick<EmptyTabs, "open">;
  /** 今出している Tab に、種類の違う Pane を並べる */
  beside: { port: Pick<Beside, "add"> };
  /** タブを Detached Window へ移す・戻す（#614） */
  detach: Pick<Detach, "toggle" | "reveal" | "shown">;
  terminals: Terminals;
  /** 今出している Tab の Pane（種類の違う Pane を並べた Tab も） */
  tabPanes: Pick<
    TabPanes,
    "shown" | "move" | "swap" | "split" | "close" | "setZoom"
  >;
  browserTabs: BrowserTabs;
  /** ワークスペースごとに出しているページのタブ */
  shownPages: Pick<ShownPages, "show">;
  pages: Pages;
  db: Pick<
    DbTabs,
    | "shownDbTab"
    | "openPicker"
    | "reloadCatalog"
    | "openExport"
    | "openHistory"
    | "stepPage"
    | "stepResultTab"
    | "closeResult"
    | "reloadStructure"
    | "showView"
    | "openElevate"
    | "endElevation"
  >;
  bookmarks: Bookmarks;
  workspaceContext: Pick<WorkspaceContext, "openDialog" | "addCurrent">;
  downloads: Downloads;
  updates: Updates;
  mascot: MascotStore;
  scale: Scale;
  proxy: Pick<Proxy, "openPanel" | "closePanel" | "stopCurrent" | "toggleHold">;
  os: Pick<BrowserOs, "openTabDevtools" | "startPasskeyLogin">;
  setFocusError: ReportProblem;
  /** 少しの間だけ出る短い知らせ */
  showToast: (text: string) => void;
  /** 今使っているペイン（ブラウザのタブを出していればそのページ）にキーを向ける */
  focusTerminal: () => void;
  ui: CommandUi;
}) {
  const { setFocusError, focusTerminal, ui, updates } = deps;
  const {
    focus,
    currentGws,
    cannot,
    stepWs,
    moveWs,
    newWorkspace,
    askCloseWorkspace,
    openWorkspaceRename,
  } = deps.workspaces;
  const {
    shownBrowserTab,
    currentTab,
    currentPage,
    openPageOutside,
    openFind,
    changePageZoom,
    navPage,
    stopPage,
  } = deps.pages;
  const { tabPanes } = deps;
  /** 今の Pane の隣にターミナルを足す。種類の違う Pane を並べた Tab では、ページや DB の隣にも足せる。 */
  function split(dir: SplitDir) {
    const t = tabPanes.shown();
    return t?.mixed && t.active !== undefined
      ? deps.beside.port.add("terminal", dir, t.active)
      : tabPanes.split(dir);
  }
  const { newBrowserTab, addTerminalTab, closeCurrentTab, stepTab } = deps.tabs;
  const { openTabDevtools, startPasskeyLogin } = deps.os;
  const { bookmarkPage } = deps.bookmarks;
  const { lastDownload, useDownload } = deps.downloads;
  const { changeScale } = deps.scale;

  /**
   * パスキーを待たずに、タブのサイトを外のブラウザで開き、そのサイトのログインを待つ（#276。ブラウザのタブの Dialog の `s`・設定の Shortcut の browser.login）。
   * 許可サイト（passkey_sites）か・シークレットのタブかは殻が決め、使えなければ理由を Notice に出す。
   */
  function loginExternally(tab: string, url: string) {
    startPasskeyLogin(tab).then(
      (r) => {
        if (r === "opened") deps.showToast(T("toast.browser.login"));
        else cannot(T("cannot.browser.login.title"), loginRefusal(r, url));
      },
      (e: unknown) =>
        setFocusError({
          title: T("cannot.browser.login.title"),
          error: e instanceof Error ? e.message : String(e),
        }),
    );
  }

  /**
   * ブラウザのタブ t のページに、操作 op を行う。設定の Shortcut（browser.*）と、ブラウザのタブの Dialog（リーダーの a。#459）の両方がここを通る
   * （処理を 2 か所に書かない）。t を決めるのは呼ぶ側：Shortcut は今出しているタブ、Dialog は開いたときのタブ。
   * ページが要る操作（NEEDS_PAGE）を新しいタブのページに頼まれたら、何もしない（Shortcut は currentPage が先に断り、Dialog は行に理由を出している）。
   */
  function browserOn(t: BrowserTab, op: BrowserOp) {
    if (NEEDS_PAGE.has(op) && isNewTab(t)) return;
    switch (op) {
      case "url":
        // ページから押したときに覚えた「戻す先」を捨てる（検索の欄と同じ。openFind）
        ui.forgetPageReturn();
        ui.focusUrlBar();
        break;
      case "back":
      case "forward":
      case "reload":
        navPage(t.id, op);
        break;
      case "stop":
        // 読み込み中でなければ何もしない（ページの Esc と同じ）
        stopPage(t.id);
        break;
      case "external":
        openPageOutside(t);
        break;
      case "bookmark":
        bookmarkPage(t);
        break;
      case "bookmarks":
        deps.bookmarks.openDialog();
        break;
      case "find":
        openFind(t);
        break;
      case "zoomIn":
        changePageZoom(t, "in");
        break;
      case "zoomOut":
        changePageZoom(t, "out");
        break;
      case "zoomReset":
        changePageZoom(t, "reset");
        break;
      case "copyUrl":
        void ui.copyToClipboard(t.url);
        break;
      case "devtools":
        openTabDevtools(t.id).catch((e: unknown) =>
          setFocusError({
            title: T("err.devtools"),
            error: e instanceof Error ? e.message : String(e),
          }),
        );
        break;
      case "login":
        loginExternally(t.id, t.url);
        break;
    }
  }

  /** ブラウザのタブ tab（id）のページに、操作 op を行う（ブラウザのタブの Dialog。#459）。タブがもう無ければ何もしない。 */
  function runBrowserOn(tab: string, op: BrowserOp) {
    const t = deps.browserTabs.tabs().tabs.find((x) => x.id === tab);
    if (t) browserOn(t, op);
  }

  /**
   * 内蔵ブラウザのコマンド（リーダーの木の外の browser.*。既定の Shortcut（読み込み直す・ページ内検索）と設定の Shortcut から来る。
   * #459 までのリーダーの o のグループと、#456 までの o n・o N）。今出しているブラウザのタブに行う。
   */
  function runBrowser(id: BrowserCommandId) {
    switch (id) {
      case "browser.new":
      case "browser.incognito": {
        const g = currentGws();
        if (!g)
          cannot(T("cannot.browser.open.title"), T("cannot.browser.open.text"));
        else newBrowserTab(g, id === "browser.incognito");
        return;
      }
      // 閉じる・名前を変えるは、タブ共通の処理（tab.close・tab.rename と同じ）。ブラウザのタブを出しているときだけ動かす
      // （設定の Shortcut に書いた人の設定を壊さないために残したコマンド。#459）
      case "browser.close":
        // ほかの Pane と並べているページなら、そのページだけを閉じる
        if (currentTab()) tabPanes.close();
        return;
      case "browser.rename":
        if (currentTab()) deps.tabs.renameCurrentTab();
        return;
      // ブックマークの一覧は、今のタブが無くても開ける（開くと、今のワークスペースの新しいタブに出る）
      case "browser.bookmarks":
        deps.bookmarks.openDialog();
        return;
    }
    const op = PAGE_OPS[id];
    const t = NEEDS_PAGE.has(op) ? currentPage() : currentTab();
    if (t) browserOn(t, op);
  }

  /**
   * 今出しているタブの種類（無ければ undefined）。リーダーの a で開く Dialog の種類を決めるのも、
   * 出している Dialog を閉じるか（種類が変わったか）と、リーダーの案内に a を出すかを画面が決めるのも、これを使う（決め方を 2 か所に書かない）。
   */
  const shownKind = (): TabKind | undefined =>
    currentTabKind({
      shownBrowserTab,
      shownDbTab: deps.db.shownDbTab,
      shownEmptyTab: deps.tabs.shownEmptyTab,
      focus,
    });

  /** キャラクターの読み直し・選び直しの結果。できなかったときは、その理由を伝える */
  function failed(f: Failure) {
    if (f) cannot(f.title, f.error);
  }

  /** リーダーの `c s` の Dialog で選んだキャラクターに替える。できなかったときは、その理由を伝える */
  function chooseMascot(name: string) {
    void deps.mascot.choose(name).then(failed);
  }

  /**
   * コマンドの表（commands.ts）のコマンドを動かす。リーダーの葉と Shortcut の両方がここに来る。
   * キーの割り当ては表にあり、ここは動きだけを持つ。
   */
  function runCommand(c: Command) {
    const f = focus();
    // 種類の違う Pane を並べた Tab なら、どの Pane も見えているので、ペインの操作は、そのまま今の Pane に行う
    const mixed = tabPanes.shown()?.mixed !== undefined;
    if (isBrowserCommand(c.id)) {
      runBrowser(c.id);
      return;
    }
    // 空のタブには、まだペインが無い。ペインを閉じる（Cmd+W）は、空のタブを閉じる
    if (c.id.startsWith("pane.") && shownKind() === "empty") {
      if (c.id === "pane.close") tabPanes.close();
      else cannot(T("cannot.pane.none.title"), T("cannot.pane.emptyTab"));
      return;
    }
    // ターミナルのタブが無いワークスペース（ブラウザのタブだけ・空）には、ペインが無い（focus が null）
    if (c.id.startsWith("pane.") && !mixed && currentGws() && !f) {
      cannot(T("cannot.pane.none.title"), T("cannot.pane.none.text"));
      return;
    }
    // フォーカスしている Terminal tab を Detached Window に出している間は、Main Window からはそのペインが見えない。
    // ペインの操作（Cmd+W・Cmd+D・リサイズモードなど）は、見えないペインを動かさないよう止めて、Detached Window を前に出す
    // （その Window で、同じ操作ができる。#614）
    if (
      c.id.startsWith("pane.") &&
      !mixed &&
      f &&
      deps.terminals.termDetached()
    ) {
      deps.detach.reveal(termRef(f));
      return;
    }
    // 種類の違う Pane を並べた Tab を Detached Window に出している間も同じ（#753）
    if (c.id.startsWith("pane.") && mixed) {
      const t = deps.detach.shown();
      if (t && deps.detach.reveal(t)) return;
    }
    // ページのタブ（ブラウザのタブ・DB のタブ）を出している間のペインの操作は、まずグリッドに戻す（見えないペインは動かさない）。
    // ペインを閉じる（Cmd+W・設定の Shortcut の pane.close）は、戻すだけで閉じない（どのペインが閉じるか見えないまま閉じないため）
    if (
      c.id.startsWith("pane.") &&
      c.id !== "pane.resize" &&
      !mixed &&
      f &&
      (shownBrowserTab() || deps.db.shownDbTab())
    ) {
      const g = currentGws();
      if (g) deps.shownPages.show(g.id, null);
      focusTerminal();
      if (c.id === "pane.close") return;
    }
    switch (c.id) {
      case "pane.focus":
        // 隠している間は、隣の欄が見えないので移らない
        tabPanes.move(c.arg as Direction);
        break;
      case "pane.swap":
        // 隠している間は、隣の欄が見えないので入れ替えない。フォーカスは今の欄についていく
        if (!tabPanes.shown()?.zoomed) tabPanes.swap(c.arg as Direction);
        break;
      case "pane.split":
        void split(c.arg as SplitDir);
        break;
      case "pane.close":
        // どの欄も閉じられる。最後のターミナルなら、serve がタブごと閉じる
        tabPanes.close();
        break;
      case "pane.zoom":
        tabPanes.setZoom();
        break;
      case "pane.resize":
        // 入る・出るの両方（Cmd+R / Ctrl+Shift+R）
        ui.toggleResizeMode();
        break;
      case "db.open":
        deps.db.openPicker();
        break;
      case "db.tree":
      case "db.refresh": {
        // サイドバーの木（#348・#374）の操作：DB のタブを出している間だけ
        const tab = deps.db.shownDbTab();
        if (!tab) {
          cannot(T("cannot.dbTree.title"), T("cannot.dbTree.text"));
          break;
        }
        // db.tree は木にキーを向ける（キーだけで j k と Enter に移れる。閉じているサイドバーは開く）。入力欄へは木の Esc で戻る
        if (c.id === "db.tree") {
          ui.focusAppSide();
          break;
        }
        if (c.id === "db.refresh") {
          void deps.db.reloadCatalog(tab.id);
          // 選んだテーブルの構造（#379）も聞き直す
          deps.db.reloadStructure(tab.id);
        }
        focusTerminal();
        break;
      }
      case "db.export":
      case "db.history": {
        // 結果の書き出しと履歴の呼び出し（#349）：DB のタブを出している間だけ
        const tab = deps.db.shownDbTab();
        if (!tab) {
          cannot(T("cannot.dbTree.title"), T("cannot.dbTree.text"));
          break;
        }
        if (c.id === "db.history") {
          void deps.db.openHistory(tab.id);
          break;
        }
        if (!deps.db.openExport(tab.id))
          cannot(T("cannot.dbExport.title"), T("cannot.dbExport.text"));
        break;
      }
      case "db.view": {
        // 結果の場所の「データ」と「Structure」の切り替え（#379）：木でテーブルを選んだ DB のタブを出している間だけ
        const tab = deps.db.shownDbTab();
        if (!tab) {
          cannot(T("cannot.dbTree.title"), T("cannot.dbTree.text"));
          break;
        }
        if (!deps.db.showView(tab.id))
          cannot(T("cannot.dbView.title"), T("cannot.dbView.text"));
        break;
      }
      case "db.elevate":
      case "db.elevateEnd": {
        // 権限を、時間を決めて強める・時間の前に戻す（#383）：DB のタブを出している間だけ。その接続（の変種）の権限に行う
        const tab = deps.db.shownDbTab();
        if (!tab) {
          cannot(T("cannot.dbTree.title"), T("cannot.dbTree.text"));
          break;
        }
        if (c.id === "db.elevate") void deps.db.openElevate(tab.id);
        else void deps.db.endElevation(tab.id);
        break;
      }
      case "db.page": {
        // 結果のページ送り（#373）：DB のタブを出している間だけ。実行している間に押した分は、結果が来てから順に送る（controller.ts の queuedSteps）
        const tab = deps.db.shownDbTab();
        if (!tab) {
          cannot(T("cannot.dbTree.title"), T("cannot.dbTree.text"));
          break;
        }
        const step = c.arg === "prev" ? "prev" : "next";
        const why = deps.db.stepPage(tab.id, step);
        if (why === "none")
          cannot(T("cannot.dbPage.title"), T("cannot.dbPage.none"));
        else if (why === "edge")
          cannot(
            T("cannot.dbPage.title"),
            T(
              step === "next" ? "cannot.dbPage.noNext" : "cannot.dbPage.noPrev",
            ),
          );
        break;
      }
      case "db.result":
      case "db.closeResult": {
        // 結果のタブ（#404）の切り替えと、閉じる：DB のタブを出している間だけ。端のタブ・タブが無いときは何もしない
        const tab = deps.db.shownDbTab();
        if (!tab) {
          cannot(T("cannot.dbTree.title"), T("cannot.dbTree.text"));
          break;
        }
        if (c.id === "db.result")
          deps.db.stepResultTab(tab.id, c.arg === "prev" ? -1 : 1);
        else deps.db.closeResult(tab.id);
        break;
      }
      case "workspace.nth":
        // サイドバーの上から順に（1 列の並びで）。足りなければ何もしない
        deps.workspaces.goNth(c.arg as number);
        break;
      case "workspace.step":
        stepWs(c.arg as Step);
        break;
      case "workspace.move":
        moveWs(c.arg as "up" | "down");
        break;
      case "workspace.last":
        deps.workspaces.goLast();
        break;
      case "workspace.new":
        newWorkspace();
        break;
      case "workspace.switch":
        ui.openWorkspaceSwitcher(c.arg === "tab" ? "tab" : "ws");
        break;
      case "workspace.close": {
        const g = currentGws();
        if (g) void askCloseWorkspace(g.id);
        break;
      }
      case "workspace.rename": {
        const g = currentGws();
        if (g) openWorkspaceRename(g.id);
        break;
      }
      case "tab.create": {
        // 空のタブを作る。中に作る Pane の種類は、そのタブで選ぶ。ワークスペースが無ければ、先に作れるように Workspace switcher を出す
        const g = currentGws();
        if (g) deps.emptyTabs.open(g.id);
        else ui.openWorkspaceSwitcher("ws");
        break;
      }
      case "tab.new":
      case "tab.newPick":
        void addTerminalTab(c.id === "tab.newPick");
        break;
      case "tab.close":
        closeCurrentTab();
        break;
      case "tab.step":
        stepTab(c.arg as Step);
        break;
      case "tab.move":
        deps.tabs.moveCurrentTab(c.arg as "up" | "down");
        break;
      case "tab.nth":
        // サイドバーの上から n 番目（出ているタブだけを数える）
        deps.tabs.goNthTab(c.arg as number);
        break;
      case "tab.rename":
        deps.tabs.renameCurrentTab();
        break;
      case "tab.moveTo":
        deps.tabs.openTabMove();
        break;
      case "tab.panes": {
        const kind = shownKind();
        const t = deps.detach.shown();
        if (kind === "empty")
          cannot(T("cannot.tabPanes.title"), T("cannot.pane.emptyTab"));
        else if (!kind)
          cannot(T("cannot.tabPanes.title"), T("cannot.tabPanes.noTab"));
        // Detached Window に出しているタブのペインは、その Window にある（Main Window では、見えないペインを操作しない。#614）
        else if (!t || !deps.detach.reveal(t)) ui.openPanes();
        break;
      }
      case "app.window": {
        // 種類の違う Pane を並べた Tab を Detached Window に出していれば、その Window を前に出す（どの Pane にキーがあるかは、その Window で見る。#753）
        const shown = mixed ? deps.detach.shown() : undefined;
        if (shown && deps.detach.reveal(shown)) break;
        const kind = shownKind();
        if (kind === "empty")
          cannot(T("cannot.appWindow.title"), T("cannot.pane.emptyTab"));
        else if (!kind || !ui.openAppWindow(kind))
          cannot(T("cannot.appWindow.title"), T("cannot.appWindow.text"));
        break;
      }
      case "tab.detach": {
        // 今出しているタブを、Detached Window へ移す。もう Detached Window にあるタブなら、Main Window へ戻す（#614）
        const t = deps.detach.shown();
        if (!t) cannot(T("cannot.detach.title"), T("cannot.detach.noTab"));
        else deps.detach.toggle(t);
        break;
      }
      case "machine.dialog":
        ui.openMachines();
        break;
      case "sidebar.toggle":
        ui.toggleSidebar();
        break;
      case "sidebar.resize":
        ui.toggleSidebarResize();
        break;
      case "clipboard.history":
        ui.openClipboardHistory();
        break;
      case "workspaceContext.open":
        // 今のワークスペースの Workspace context と、Global context の一覧（#607・#736）。ワークスペースが無ければ、できないことを伝える
        deps.workspaceContext.openDialog(
          c.arg === "global" ? "global" : "workspace",
        );
        break;
      case "workspaceContext.addCurrent":
        // 今見ているもの（Browser tab のページの URL・今のペインの作業ディレクトリとマシン）を、入力せずに足す（#610）。
        // 足せなければ、理由を伝える
        void deps.workspaceContext.addCurrent();
        break;
      case "scale":
        changeScale(c.arg as ScaleAction);
        break;
      case "notice.update":
        // 「新しい版があります」の「更新して再起動」。`kisui update` と同じく調べ直してから入れるので、「あとで」で
        // 知らせを閉じていても効く。新しい版が無いときだけ断る
        void updates.updateNow().then((r) => {
          if (r?.status === "failed")
            cannot(
              T("cannot.update.title"),
              T("cannot.update.checkFailed", { error: r.error }),
            );
          else if (r) cannot(T("cannot.update.title"), T("cannot.update.text"));
        });
        break;
      case "notice.dismiss":
        if (updates.info()) updates.dismiss();
        else ui.dismissLastNotice();
        break;
      case "notice.openDownload":
      case "notice.revealDownload": {
        const d = lastDownload();
        if (d)
          void useDownload(
            d,
            c.id === "notice.openDownload" ? "open" : "reveal",
          );
        else cannot(T("cannot.download.title"), T("cannot.download.text"));
        break;
      }
      case "notice.focusNotified":
        focusLastNotified();
        break;
      case "proxy.panel":
        // パネルを開く（まだなら、今のタブをプロキシに通し始める）。もう開いていれば、キーをパネルに向ける
        void deps.proxy.openPanel();
        break;
      case "proxy.close":
        deps.proxy.closePanel();
        break;
      case "proxy.stop":
        void deps.proxy.stopCurrent();
        break;
      case "proxy.hold":
        // 今のタブの要求を、行き先に送る前に止める・止めるのをやめる（#411）
        void deps.proxy.toggleHold();
        break;
      case "mascot.select":
        ui.openMascotPicker();
        break;
      case "mascot.reload":
        void deps.mascot.reloadCurrent().then(failed);
        break;
      case "settings.open":
        ui.openSettings();
        break;
      case "help.keys":
        ui.openKeyList();
        break;
    }
  }

  return { runCommand, runBrowserOn, chooseMascot, shownTabKind: shownKind };
}
