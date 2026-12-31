// App の登録表のうち、Tab に置く App（内蔵ブラウザ・DB）の持ち物。kisui の持ち物（features/compose.ts）とのつなぎは、ここだけに書く。
// kisui がここから使うのは features/apps/tabApps.ts に書いたことだけで、残りは、App を描く側（views.tsx）が使う。

import { createBookmarks } from "#apps/browser/ui/gui/frontend/features/bookmarksStore.ts";
import { createBrowserCommands } from "#apps/browser/ui/gui/frontend/features/browserCommands.ts";
import { watchCookieMismatch } from "#apps/browser/ui/gui/frontend/features/cookieMismatch.ts";
import { createDownloads } from "#apps/browser/ui/gui/frontend/features/downloads.ts";
import { createBrowserKeyCommands } from "#apps/browser/ui/gui/frontend/features/keyCommands.ts";
import type { BrowserOs } from "#apps/browser/ui/gui/frontend/features/os.ts";
import { createPages } from "#apps/browser/ui/gui/frontend/features/pages.ts";
import { createBrowserTabs } from "#apps/browser/ui/gui/frontend/features/tabsStore.ts";
import type { DbConfigFiles } from "#apps/db/ui/gui/frontend/features/connectionForm.ts";
import { createDbTabs } from "#apps/db/ui/gui/frontend/features/controller.ts";
import { createDbCommands } from "#apps/db/ui/gui/frontend/features/dbCommands.ts";
import type { DbRelayOs } from "#apps/db/ui/gui/frontend/features/detachedRelay.ts";
import { createDbRelay } from "#apps/db/ui/gui/frontend/features/detachedRelayStore.ts";
import type { SaveTextFile } from "#apps/db/ui/gui/frontend/features/export.ts";
import { createDbKeyCommands } from "#apps/db/ui/gui/frontend/features/keyCommands.ts";
import type {
  AppHost,
  TabAppFeatures,
  TabAppSetup,
} from "../features/apps/tabApps.ts";
import { anyAskEach } from "../features/sessions/paneApproval.ts";
import { paneGrantActive } from "../features/sessions/paneGrant.ts";
import { dbKey, dbRefLabel, dbTabsOf } from "../features/workspaces/model.ts";

/** Tab に置く App が、外（Tauri の殻）に頼むこと。 */
export interface TabAppsOs {
  /** 内蔵ブラウザのタブ */
  browser: BrowserOs;
  /** DB のタブの結果の、ファイルへの書き出し（保存のダイアログ。#349） */
  saveFile: SaveTextFile;
  /** 手元の PC の config.local.toml の DB の接続を読む・書く（#486） */
  dbConfig: DbConfigFiles;
  /** Detached Window に置いた Database tab の中継（#611）。Tauri の無い所（テスト・Storybook）では渡さない（中継しない） */
  dbRelay?: DbRelayOs;
}

/** 作った App の持ち物の全部。 */
export type TabAppParts = ReturnType<typeof connect>;

/** Tab に置く App の作り方。Solid の所有者の中で 1 回だけ呼ぶ。 */
export function tabAppSetup(os: TabAppsOs): TabAppSetup<TabAppParts> {
  const browserTabs = createBrowserTabs({ os: os.browser });
  return {
    pageTabs: browserTabs,
    connect: (host) => connect(os, browserTabs, host),
  };
}

function connect(
  os: TabAppsOs,
  browserTabs: ReturnType<typeof createBrowserTabs>,
  host: AppHost,
) {
  const { store, browser, sessions, workspaces, shownPages, ui } = host;
  const { setFocusError } = host;
  const focusTerminal = () => host.focusTerminal();
  const db = createDbTabs({
    store,
    sessions,
    workspaces,
    activateTab: (gid, ref) => host.tabs().activateTab(gid, ref),
    focusTerminal,
    saveFile: os.saveFile,
    copyToClipboard: (text) => ui.copyToClipboard(text),
    showToast: (text) => ui.showToast(text),
    configDb: os.dbConfig,
    tell: (id, m) => host.tell(dbKey(id), m),
  });
  const pages = createPages({
    os: os.browser,
    browser,
    mac: host.mac,
    browserTabs,
    shownPages,
    workspaces,
    machines: () =>
      sessions
        .targets()
        .map((target) => ({ target, label: sessions.labelOf(target) })),
    openUrlExternally: host.openUrlExternally,
    removeTab: (id, back) =>
      host.tabs().removeTab({ kind: "browser", id }, back),
    relayToProxy: host.relayToProxy,
    setFocusError,
    focusTerminal,
    forgetPageReturn: host.forgetPageReturn,
    focusFind: () => ui.focusFind(),
    showScale: (v) => ui.showScale(v),
  });
  const bookmarks = createBookmarks({
    os: os.browser,
    openTab: (url, title) => host.tabs().openBrowserTab(url, title),
    newTabPageId: pages.newTabPageId,
    showToast: (text) => ui.showToast(text),
    setFocusError,
    cannot: workspaces.cannot,
    focusTerminal,
  });
  const downloads = createDownloads({
    os: os.browser,
    browser,
    setFocusError,
  });
  watchCookieMismatch({ os: os.browser, browser, setFocusError });
  /** DB の SQL の入力欄は、エディタの画面で書く */
  const sqlFieldPort = () =>
    host.fieldPort({ app: "editor", name: "query.sql" });
  // Detached Window に置いた Database tab の中継（#611）。接続と、書きかけの SQL・結果は Main Window の画面が持ったまま
  const dbRef = (id: string) =>
    dbTabsOf(workspaces.gws()).find((r) => r.id === id);
  const dbRelay =
    os.dbRelay &&
    createDbRelay({
      os: os.dbRelay,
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
        fieldPort: sqlFieldPort,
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
        if (ref) void host.tabs().closePage(ref);
        return !dbRef(id);
      },
    });
  const browserKeys = createBrowserKeyCommands({
    pages,
    browserTabs,
    bookmarks,
    os: os.browser,
    currentGws: workspaces.currentGws,
    newTab: (g, incognito) => void host.tabs().newBrowserTab(g, incognito),
    closePane: () => void host.tabPanes().close(),
    renameTab: () => host.tabs().renameCurrentTab(),
    cannot: workspaces.cannot,
    setFocusError,
    showToast: (text) => ui.showToast(text),
    ui: host.commandUi,
  });
  const commandTables = {
    sessions,
    gws: workspaces.gws,
    rows: workspaces.rows,
    browser,
    granted: paneGrantActive,
    anyAskEach,
  };
  return {
    browserTabs,
    pages,
    bookmarks,
    db,
    sqlFieldPort,
    downloads,
    browserKeys,
    commands: {
      browser: browserKeys.run,
      db: createDbKeyCommands({
        db,
        cannot: workspaces.cannot,
        focusAppSide: () => host.commandUi.focusAppSide(),
        focusTerminal,
      }),
    },
    /** 手元の PC の設定に書いた DB の接続の数（読めなければ undefined） */
    connectionCount: async (): Promise<number | undefined> => {
      await db.loadLocal();
      const l = db.localDb();
      return l && l.local.length + l.fixed.length;
    },
    onPageKey: browser ? os.browser.onTabKey : undefined,
    holderOf: (r) =>
      r.kind === "db"
        ? dbRelay?.holder(r.id)
        : browserTabs.list().find((t) => t.id === r.id)?.detached,
    windowCommands: () => [
      createBrowserCommands({
        ...commandTables,
        browserTabs,
        tabs: host.tabs(),
        pages,
        bookmarks,
        os: os.browser,
      }),
      createDbCommands({ ...commandTables, db }),
    ],
  } satisfies TabAppFeatures & Record<string, unknown>;
}
