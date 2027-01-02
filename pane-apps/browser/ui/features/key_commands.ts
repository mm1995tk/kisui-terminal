// 内蔵ブラウザのコマンド（browser.*）が何をするか。キーの割り当てと名前は kisui の表（app/desktop/src/features/commands/commands.ts）にある。
// ページへの操作は、設定の Shortcut からも、ブラウザのタブの Dialog（リーダーの a。window.ts）からも来る。

import { T } from "../i18n/index.ts";
import type { AppCommand } from "#desktop/features/apps/commands.ts";
import type { ReportProblem } from "#desktop/features/problem.ts";
import type { Gws } from "#desktop/features/workspaces/model.ts";
import type { Bookmarks } from "./bookmarks-store.ts";
import { isNewTab } from "./new_tab.ts";
import type { BrowserOs } from "./os.ts";
import type { Pages } from "./pages.ts";
import type { BrowserTab } from "./tabs.ts";
import type { BrowserTabs } from "./tabs-store.ts";
import { loginRefusal, NEEDS_PAGE, type BrowserOp } from "./window.ts";

/** 内蔵ブラウザのコマンドの名前（browser.*）。 */
type BrowserCommandId = AppCommand<"browser">["id"];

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

/** コマンドが、画面の側に頼むこと。 */
export interface BrowserCommandUi {
  /** URL バー（新しいタブのページなら検索欄）にキーを向ける */
  focusUrlBar(): void;
  /** ページから押したときに覚えた「キーを戻す先」を捨てる */
  forgetPageReturn(): void;
  /** OS のクリップボードに入れ、書けたときだけ「コピーしました」を出す */
  copyToClipboard(text: string): Promise<void>;
}

/** 内蔵ブラウザのコマンドを動かすものを作る。 */
export function createBrowserKeyCommands(deps: {
  pages: Pages;
  browserTabs: Pick<BrowserTabs, "tabs">;
  bookmarks: Pick<Bookmarks, "openDialog" | "bookmarkPage">;
  os: Pick<BrowserOs, "openTabDevtools" | "startPasskeyLogin">;
  /** 今いるワークスペース */
  currentGws: () => Gws | undefined;
  /** ワークスペース g に、新しいタブのページを足して出す */
  newTab: (g: Gws, incognito: boolean) => void;
  /** 今のペインを閉じる */
  closePane: () => void;
  /** 今のタブの名前を変える欄を出す */
  renameTab: () => void;
  /** できないことを伝える */
  cannot: (title: string, text: string) => void;
  setFocusError: ReportProblem;
  /** 少しの間だけ出る短い知らせ */
  showToast: (text: string) => void;
  ui: BrowserCommandUi;
}) {
  const { currentGws, cannot, setFocusError, ui } = deps;
  const {
    currentTab,
    currentPage,
    openPageOutside,
    openFind,
    changePageZoom,
    navPage,
    stopPage,
  } = deps.pages;
  const { bookmarkPage } = deps.bookmarks;
  const { openTabDevtools, startPasskeyLogin } = deps.os;

  /**
   * パスキーを待たずに、タブのサイトを外のブラウザで開き、そのサイトのログインを待つ（#276。ブラウザのタブの Dialog の `s`・設定の Shortcut の browser.login）。
   * 許可サイト（passkey_sites）か・シークレットのタブかは native 側が決め、使えなければ理由を Notice に出す。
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
  function runOn(t: BrowserTab, op: BrowserOp) {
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
    if (t) runOn(t, op);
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
        else deps.newTab(g, id === "browser.incognito");
        return;
      }
      // 閉じる・名前を変えるは、タブ共通の処理（tab.close・tab.rename と同じ）。ブラウザのタブを出しているときだけ動かす
      // （設定の Shortcut に書いた人の設定を壊さないために残したコマンド。#459）
      case "browser.close":
        // ほかの Pane と並べているページなら、そのページだけを閉じる
        if (currentTab()) deps.closePane();
        return;
      case "browser.rename":
        if (currentTab()) deps.renameTab();
        return;
      // ブックマークの一覧は、今のタブが無くても開ける（開くと、今のワークスペースの新しいタブに出る）
      case "browser.bookmarks":
        deps.bookmarks.openDialog();
        return;
    }
    const op = PAGE_OPS[id];
    const t = NEEDS_PAGE.has(op) ? currentPage() : currentTab();
    if (t) runOn(t, op);
  }

  return { run: (c: AppCommand<"browser">) => runBrowser(c.id), runBrowserOn };
}
