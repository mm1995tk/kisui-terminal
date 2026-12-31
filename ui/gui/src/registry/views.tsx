// App の登録表のうち、描く部品。どの種類のペイン・Tab を、どの App の部品が描くか、App が Window に出す Dialog は何かを、ここだけに書く。
// Main Window と Detached Window の両方が使う。

import { createMemo, Show, type JSX } from "solid-js";

import { createBrowserApp } from "#apps/browser/ui/gui/frontend/ui/BrowserApp.tsx";
import { EditorField } from "#apps/editor/ui/gui/frontend/ui/EditorField.tsx";
import { EditorView } from "#apps/editor/ui/gui/frontend/ui/EditorView.tsx";
import { BookmarkDialog } from "#apps/browser/ui/gui/frontend/ui/BookmarkDialog.tsx";
import { DbApp } from "#apps/db/ui/gui/frontend/ui/DbApp.tsx";
import { DbDialogs } from "#apps/db/ui/gui/frontend/ui/DbDialogs.tsx";
import { DbWindow } from "#apps/db/ui/gui/frontend/ui/DbWindow.tsx";
import { BrowserWindow } from "#apps/browser/ui/gui/frontend/ui/BrowserWindow.tsx";
import { newTermLink } from "#apps/terminal/ui/gui/frontend/features/link.ts";
import { TerminalView } from "#apps/terminal/ui/gui/frontend/ui/TerminalView.tsx";
import { FileView } from "#apps/media/ui/gui/frontend/ui/FileView.tsx";
import { VideoView } from "#apps/media/ui/gui/frontend/ui/VideoView.tsx";
import type { ProgramApp } from "../ui/modules/apps/programView.ts";
import type { FileApps } from "../ui/modules/apps/fileApp.ts";
import type { TabApps } from "../ui/modules/apps/tabApp.ts";
import type { AppViews } from "../ui/modules/apps/view.ts";
import type { TabKind } from "../features/commands/tabWindow.ts";
import type { ReportProblem } from "../features/problem.ts";
import { browserKey } from "../features/workspaces/model.ts";
import type { TabPanes } from "../features/workspaces/tabPanes.ts";
import type { WindowEls } from "../ui/main-window/els.ts";
import type { TabAppParts, TabAppsOs } from "./tabApps.ts";

/** 別のプロセスで動く App。名前は、cmd/kisui/main.go の apps と同じにする */
export const APP_VIEWS: AppViews = { editor: EditorView };

/** kisui serve が動かす、ペインのプログラム（ターミナル） */
export const PROGRAM_APP: ProgramApp = {
  create: newTermLink,
  view: TerminalView,
};

/** ファイルのペインを描く部品。種類は、kisui serve が覚えているペインの kind */
export const FILE_APPS: FileApps = {
  video: VideoView,
  image: FileView,
  pdf: FileView,
};

type BrowserAppDeps = Parameters<typeof createBrowserApp>[0];

/** Main Window が、Tab に置く App を描くのに渡すもの。 */
export interface TabAppViewDeps {
  apps: TabAppParts;
  os: TabAppsOs;
  /** この PC のクリップボードの文字を読む（この PC で動く App の欄のため） */
  readClipboard: () => Promise<string>;
  /** 内蔵ブラウザのタブを使うか（設定の [gui.browser] enabled。#202） */
  browser: boolean;
  tabPanes: Pick<TabPanes, "shown" | "activate">;
  focusUi: BrowserAppDeps["focusUi"];
  setFocusError: ReportProblem;
  /** Window の中の画面全体の大きさ */
  zoom: BrowserAppDeps["views"]["zoom"];
  /** ページにキーがある間も、kisui が先に受けるキー */
  keys: BrowserAppDeps["views"]["keys"];
  /** リーダーの案内を出しているか */
  leaderOpen: BrowserAppDeps["views"]["leaderOpen"];
  /** Window の地を描く要素 */
  ground: BrowserAppDeps["views"]["ground"];
}

/** Main Window の Tab に置く App の部品を作る。持ち物（書きかけや結果）は apps が持つ。Solid の所有者の中で 1 回だけ呼ぶ。 */
export function createTabApps(deps: TabAppViewDeps): {
  apps: TabApps;
  /** 画面の並びが変わるより先に、内蔵ブラウザのページを動かす */
  movePagesAhead: WindowEls["movePagesAhead"];
} {
  const { db } = deps.apps;
  const browser = deps.browser ? createBrowser(deps) : undefined;
  return {
    apps: {
      db: {
        view: (props) => {
          const field = {
            view: EditorField,
            port: deps.apps.sqlFieldPort(),
            readClipboard: deps.readClipboard,
          };
          return <DbApp {...props} db={db} field={field} />;
        },
      },
      browser: browser && {
        view: browser.view,
        layers: ["http"],
        drawsDetached: true,
      },
    },
    movePagesAhead:
      browser && ((preview, change) => void browser.moveAhead(preview, change)),
  };
}

function createBrowser(deps: TabAppViewDeps) {
  const { pages, bookmarks, browserTabs } = deps.apps;
  const { tabPanes } = deps;
  const tabs = () => browserTabs.tabs().tabs;
  return createBrowserApp({
    pages,
    bookmarks,
    focusUi: deps.focusUi,
    findInTab: deps.os.browser.findInTab,
    views: {
      os: deps.os.browser,
      tabs,
      shown: createMemo(() => {
        // 1 つの Pane だけを出している間は、それだけ
        const t = tabPanes.shown();
        return (t?.refs ?? []).flatMap((r) =>
          r.kind === "browser" && (!t?.zoomed || t.active === browserKey(r.id))
            ? (tabs().find((b) => b.id === r.id) ?? [])
            : [],
        );
      }),
      active: () => pages.shownBrowserTab()?.id,
      onPageFocus: (id) => void tabPanes.activate(browserKey(id)),
      zoom: deps.zoom,
      keys: deps.keys,
      resolve: pages.resolveFor,
      onError: (title, error) => deps.setFocusError({ title, error }),
      onOpened: pages.pageOpened,
      onFailed: pages.pageFailed,
      leaderOpen: deps.leaderOpen,
      prepare: pages.preparing,
      ground: deps.ground,
    },
  });
}

/** App が、コマンドやペインの操作で Main Window に出す Dialog（DB の接続を選ぶ・パスワード、ブックマークの一覧など）。 */
export function AppDialogs(props: { apps: TabAppParts }): JSX.Element {
  // 持ち物は作り直さない
  const { db, bookmarks } = props.apps;
  return (
    <>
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
    </>
  );
}

/** App の Dialog（リーダーの `a`）に渡すもの。 */
export interface AppWindowProps {
  apps: TabAppParts;
  /** 閉じる。refocus なら、閉じたあと、今のペインにキーを向け直す */
  onClose: (refocus: boolean) => void;
  /** マシンの名前 */
  labelOf: (target: string) => string;
  /** マシンにつながっているか */
  connected: (target: string) => boolean;
  /** macOS か */
  mac: boolean;
  /** App がサイドバーに出しているものにキーを向ける */
  onFocusAppSide: () => void;
}

/**
 * どの種類のペインに、App の Dialog（リーダーの `a`）があるか。App に Dialog を足すときは、ここに 1 つ足す。リーダーの木・コマンド・
 * 案内は、この表を見るだけなので変えない（表に無い種類では、案内に `a` を出さない）。
 */
const APP_WINDOWS: Partial<
  Record<TabKind, (props: AppWindowProps) => JSX.Element>
> = {
  browser: (props) => (
    <BrowserWindow
      shown={props.apps.pages.shownBrowserTab}
      run={props.apps.browserKeys.runBrowserOn}
      onClose={props.onClose}
    />
  ),
  db: (props) => (
    <DbWindow
      db={props.apps.db}
      labelOf={props.labelOf}
      connected={props.connected}
      mac={props.mac}
      onFocusTree={props.onFocusAppSide}
      onClose={props.onClose}
    />
  ),
};

/** 種類 kind のペインの App の Dialog。無ければ undefined。 */
export function appWindowOf(
  kind: TabKind | undefined,
): ((props: AppWindowProps) => JSX.Element) | undefined {
  return kind && APP_WINDOWS[kind];
}
