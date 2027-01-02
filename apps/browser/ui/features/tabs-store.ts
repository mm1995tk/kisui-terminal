// 内蔵ブラウザのタブ（#202）の持ち物。タブの中身（URL・題・表示の大きさ）。
// 開いていたタブは native 側がデータのフォルダに覚え、再起動したら戻す（tabs.ts・browser.rs）。
// 画面にも Tauri にも触らない。native 側への頼みは BrowserOs（os.ts）で受け取る。
import { createSignal, onCleanup, untrack } from "solid-js";

import type { PageTabs } from "#desktop/features/apps/page_tabs.ts";
import type { BrowserOs } from "./os.ts";
import { NEW_TAB_URL } from "./new_tab.ts";
import {
  addTab,
  closeTab,
  EMPTY_TABS,
  fromStored,
  newTabId,
  tabTitle,
  toStored,
  updateTab,
  type TabsState,
} from "./tabs.ts";

/** createBrowserTabs が返す持ち物。 */
export type BrowserTabs = ReturnType<typeof createBrowserTabs>;

/** ブラウザのタブの持ち物を作る。タブの中身を持ち、変わったら少し待ってから native 側に覚えさせる。 */
export function createBrowserTabs(deps: {
  os: Pick<BrowserOs, "loadTabs" | "saveTabs" | "closeTabView">;
}) {
  const { loadTabs, saveTabs, closeTabView } = deps.os;
  const [tabs, setTabsState] = createSignal<TabsState>(EMPTY_TABS);
  /** 覚えていたブラウザのタブを読み終えたか（読む前の空のまま、ワークスペースの記録からブラウザのタブを外さないため） */
  const [tabsReady, setTabsReady] = createSignal(false);
  /** 覚えていたタブを読み終えたか（読む前に空のまま書いて、覚えていたものを消さないため） */
  let tabsLoaded = false;
  let saveTimer: ReturnType<typeof setTimeout> | undefined;
  function setTabs(next: TabsState | ((t: TabsState) => TabsState)) {
    const before = untrack(tabs);
    const v = typeof next === "function" ? next(before) : next;
    if (v === before) return;
    setTabsState(v);
    if (!tabsLoaded) return;
    // ページの遷移のたびに書かないよう、少し待ってまとめて書く
    clearTimeout(saveTimer);
    saveTimer = setTimeout(() => {
      void saveTabs(toStored(untrack(tabs))).catch((e: unknown) =>
        console.warn("browser tabs:", e),
      );
    }, 500);
  }
  onCleanup(() => clearTimeout(saveTimer));

  /** 覚えていたタブを読む（起動したときに 1 回）。読めなくても、読み終えたことにする（空から始める）。 */
  async function load(): Promise<void> {
    try {
      // 閉じたワークスペースのタブは、reconcile が捨てる（読み終えたあと、一覧が分かっていれば）
      const t = fromStored(await loadTabs());
      // 読むあいだに開いたタブも残す
      const opened = untrack(tabs);
      setTabsState({ tabs: [...t.tabs, ...opened.tabs] });
    } catch (e) {
      console.warn("browser tabs:", e);
    }
    tabsLoaded = true;
    setTabsReady(true);
  }

  /** kisui（ワークスペース・タブ・プロキシ）に渡す口 */
  const forKisui: PageTabs = {
    list: () => tabs().tabs,
    ready: tabsReady,
    nameOf: (t) => tabTitle(t),
    add: ({ target, workspace, url = NEW_TAB_URL, title = "" }) => {
      const id = newTabId();
      setTabs((s) => addTab(s, { id, target, workspace, url, title }));
      return id;
    },
    close: (id) => {
      void closeTabView(id).catch(() => {});
      setTabs((s) => closeTab(s, id));
    },
    setProxy: (id, proxy) => setTabs((s) => updateTab(s, id, { proxy })),
  };

  return {
    ...forKisui,
    tabs,
    setTabs,
    /** 覚えていたブラウザのタブを読み終えたか */
    tabsReady,
    load,
  };
}
