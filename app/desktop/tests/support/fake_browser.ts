// 内蔵ブラウザの、偽の native 側。覚えているタブを返し、頼まれたことを覚え、native 側からの知らせを送る。
import type { BrowserOs } from "#pane-apps/browser/ui/features/os.ts";
import type { StoredTabs } from "#pane-apps/browser/ui/features/tabs.ts";
import { LOCAL } from "../../src/features/sessions/native.ts";

/** 知らせ 1 種類の、受け手を覚える所（on）と、送る道具（send）。 */
function signalOf<E>() {
  const all = new Set<(e: E) => void>();
  return {
    on: async (h: (e: E) => void) => {
      all.add(h);
      return () => void all.delete(h);
    },
    send: (e: E) => all.forEach((h) => h(e)),
  };
}

/** 知らせの受け手の登録 F が受け取るもの */
type EventOf<F> = F extends (h: (e: infer E) => void) => unknown ? E : never;

export function fakeBrowser(
  stored: StoredTabs = { tabs: [] } as unknown as StoredTabs,
) {
  const calls: string[] = [];
  const off = async () => () => {};
  const signals = {
    /** ページの URL が替わった */
    page: signalOf<EventOf<BrowserOs["onTabPage"]>>(),
    /** 読み込み中か・進み具合 */
    loading: signalOf<EventOf<BrowserOs["onTabLoading"]>>(),
    /** 読み込みが失敗した */
    loadFailed: signalOf<EventOf<BrowserOs["onTabLoadFailed"]>>(),
    /** ページの中で Esc が押された */
    escape: signalOf<EventOf<BrowserOs["onTabEscape"]>>(),
    /** ページが開こうとした URL を断った */
    refused: signalOf<EventOf<BrowserOs["onTabRefused"]>>(),
    /** 戻る先・進む先の有無 */
    history: signalOf<EventOf<BrowserOs["onTabHistory"]>>(),
    /** ページを持つ Window が替わった */
    detached: signalOf<EventOf<BrowserOs["onTabDetached"]>>(),
    /** ページが閉じた */
    closed: signalOf<EventOf<BrowserOs["onTabClosed"]>>(),
    /** ページが問い（confirm など）を出した */
    ask: signalOf<EventOf<BrowserOs["onTabAsk"]>>(),
  };
  /** native 側に渡したマシンの名前（渡した順） */
  const machineHosts: {
    hosts: Parameters<BrowserOs["tellMachineHosts"]>[0];
    aliases: Parameters<BrowserOs["tellMachineHosts"]>[1];
  }[] = [];
  const os: BrowserOs = {
    openTab: async () => {},
    // native 側は、リモートのマシンの localhost を、手元の待ち受けの URL に替えて返す
    resolveTabUrl: async (target, url) =>
      target === LOCAL
        ? url
        : url.replace("//localhost:3000", "//127.0.0.1:23456"),
    tellMachineHosts: async (hosts, aliases) =>
      void machineHosts.push({ hosts, aliases }),
    moveTab: async () => {},
    showTabView: async () => {},
    focusTab: async () => {},
    goTab: async (tab, url) => void calls.push(`go ${tab} ${url}`),
    navTab: async (tab, action) => void calls.push(`nav ${tab} ${action}`),
    stopTab: async (tab) => void calls.push(`stop ${tab}`),
    answerTab: async (tab, id, a) =>
      void calls.push(`answer ${tab} ${id} ${a.ok} ${a.text} ${a.block}`),
    zoomTab: async () => {},
    findInTab: async () => false,
    openTabDevtools: async () => {},
    startPasskeyLogin: async () => "opened",
    loadBookmarks: async () => [],
    loadFirefoxBookmarks: async () => ({}),
    saveBookmarks: async () => {},
    closeTabView: async (tab) => void calls.push(`close ${tab}`),
    discardTabView: async (tab) => void calls.push(`discard ${tab}`),
    loadTabs: async () => stored,
    saveTabs: async () => {},
    onTabPage: signals.page.on,
    onTabFocus: off,
    onTabGround: off,
    onTabTitle: off,
    onTabFavicon: off,
    onTabKey: off,
    onTabPopup: off,
    onTabClosed: signals.closed.on,
    onTabDetached: signals.detached.on,
    onTabLoadFailed: signals.loadFailed.on,
    onTabLoadCleared: off,
    onTabLoading: signals.loading.on,
    onTabHistory: signals.history.on,
    onTabRefused: signals.refused.on,
    onTabEscape: signals.escape.on,
    onTabAsk: signals.ask.on,
    onDownload: off,
    onCookieMismatch: off,
    openDownload: async () => {},
    revealDownload: async () => {},
    enableOverlay: async () => false,
    layerTab: async () => {},
  };
  /** native 側からの知らせを送る */
  const send = Object.fromEntries(
    Object.entries(signals).map(([name, s]) => [name, s.send]),
  ) as { [K in keyof typeof signals]: (typeof signals)[K]["send"] };
  return { os, calls, send, machineHosts };
}
