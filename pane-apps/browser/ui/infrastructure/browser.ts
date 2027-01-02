// BrowserOs（pane-apps/browser/ui/features/os.ts）の本物。内蔵ブラウザのタブ（#202）の、Tauri の native 側（pane-apps/browser/native/src/browser.rs）の命令と知らせ。
// それぞれが何をするかは、BrowserOs の説明にある。

import type { DownloadDone } from "#desktop/features/apps/downloads.ts";
import { invoke } from "@tauri-apps/api/core";
import { listen } from "@tauri-apps/api/event";

import type { KeyLike } from "#desktop/features/commands/gui_keys.ts";
import type { BrowserOs, RefusedMove, TabPopup } from "../features/os.ts";
import type { PageAskEvent } from "../features/page_ask.ts";

/** BrowserOs の本物。native 側の `browser_*`・`download_*` の命令と `browser-*` の知らせを呼ぶ。 */
export const tauriBrowser: BrowserOs = {
  openTab: (tab, url, keys, incognito, b, proxy, proxyCa, proxyLoopback) =>
    invoke("browser_open", {
      tab,
      url,
      keys,
      incognito,
      proxy: proxy ?? null,
      proxyCa: proxyCa ?? null,
      proxyLoopback: proxyLoopback ?? null,
      ...b,
    }),
  resolveTabUrl: (target, url) =>
    invoke("browser_resolve_url", { target, url }),
  tellMachineHosts: (hosts, aliases) =>
    invoke("browser_machine_hosts", { hosts, aliases }),
  moveTab: (tab, b) => invoke("browser_bounds", { tab, ...b }),
  showTabView: (tab, visible) => invoke("browser_visible", { tab, visible }),
  focusTab: (tab) => invoke("browser_focus", { tab }),
  goTab: (tab, url) => invoke("browser_go", { tab, url }),
  navTab: (tab, action) => invoke("browser_nav", { tab, action }),
  stopTab: (tab) => invoke("browser_stop", { tab }),
  answerTab: (tab, id, { ok, text, block }) =>
    invoke("browser_dialog_answer", { tab, id, ok, text, block }),
  zoomTab: (tab, zoom) => invoke("browser_zoom", { tab, zoom }),
  findInTab: (tab, text, mode) => invoke("browser_find", { tab, text, mode }),
  openTabDevtools: (tab) => invoke("browser_devtools", { tab }),
  startPasskeyLogin: (tab) => invoke("browser_passkey_login", { tab }),
  loadBookmarks: () => invoke("browser_bookmarks_load"),
  loadFirefoxBookmarks: () => invoke("browser_firefox_bookmarks_load"),
  saveBookmarks: (bookmarks) => invoke("browser_bookmarks_save", { bookmarks }),
  closeTabView: (tab) => invoke("browser_close", { tab }),
  discardTabView: (tab) => invoke("browser_discard", { tab }),
  loadTabs: () => invoke("browser_tabs_load"),
  saveTabs: (data) => invoke("browser_tabs_save", { data }),
  onTabPage: (h) =>
    listen<{ tab: string; url: string; loading: boolean }>(
      "browser-page",
      (e) => h(e.payload),
    ),
  onTabLoadFailed: (h) =>
    listen<{ tab: string; url: string; reason: string; detail: string }>(
      "browser-load-failed",
      (e) => h(e.payload),
    ),
  onTabLoadCleared: (h) =>
    listen<{ tab: string }>("browser-load-cleared", (e) => h(e.payload)),
  onTabLoading: (h) =>
    listen<{ tab: string; loading: boolean; progress: number }>(
      "browser-loading",
      (e) => h(e.payload),
    ),
  onTabHistory: (h) =>
    listen<{ tab: string; back: boolean; forward: boolean }>(
      "browser-history",
      (e) => h(e.payload),
    ),
  onTabRefused: (h) =>
    listen<{ tab: string; url: string; kind: RefusedMove }>(
      "browser-refused",
      (e) => h(e.payload),
    ),
  onTabEscape: (h) =>
    listen<{ tab: string }>("browser-escape", (e) => h(e.payload)),
  onTabFocus: (h) =>
    listen<{ tab: string }>("browser-focus", (e) => h(e.payload)),
  onTabGround: (h) =>
    listen<{ tab: string; color: string }>("browser-ground", (e) =>
      h(e.payload),
    ),
  onTabTitle: (h) =>
    listen<{ tab: string; title: string }>("browser-title", (e) =>
      h(e.payload),
    ),
  onTabFavicon: (h) =>
    listen<{ tab: string; icon: string }>("browser-favicon", (e) =>
      h(e.payload),
    ),
  onTabKey: (h) =>
    listen<KeyLike & { tab: string }>("browser-key", (e) => h(e.payload)),
  onTabPopup: (h) => listen<TabPopup>("browser-popup", (e) => h(e.payload)),
  onTabClosed: (h) =>
    listen<{ tab: string }>("browser-closed", (e) => h(e.payload)),
  onTabDetached: (h) =>
    listen<{ tab: string; label: string | null }>("browser-detached", (e) =>
      h({ tab: e.payload.tab, label: e.payload.label }),
    ),
  onTabAsk: (h) => listen<PageAskEvent>("browser-dialog", (e) => h(e.payload)),
  onDownload: (h) =>
    listen<DownloadDone>("browser-download", (e) => h(e.payload)),
  onCookieMismatch: (h) =>
    listen<string[]>("browser-cookie-mismatch", (e) => h(e.payload)),
  openDownload: (id) => invoke("download_open", { id }),
  revealDownload: (id) => invoke("download_reveal", { id }),
  enableOverlay: () => invoke("browser_overlay_enable"),
  layerTab: (tab, overlay) => invoke("browser_layer", { tab, overlay }),
};
