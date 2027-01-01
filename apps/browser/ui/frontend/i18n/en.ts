// 内蔵ブラウザの App の画面の文（English）。ja.ts とキーをそろえる（tools/checks/window/sentences.test.ts が見張る）。
/** 内蔵ブラウザの App の文の表（英語）。 */
export const en = {
  "bookmarks.keys.delete": "delete",
  "bookmarks.foot.selected": "Selected bookmark",
  "err.url.scheme": "Only http and https URLs can be opened: {url}",
  "err.url.otherMachine":
    "A program on a remote machine can open only the localhost of its own machine: {url}",
  "err.url.fromPage":
    "A page cannot open the localhost of a remote machine by itself: {url} (to open it, enter it in the URL bar)",
  "err.url.proxyMachine":
    "This tab is recording the traffic of its own machine, so it cannot open the localhost of another machine: {url} (open it in a new tab)",
  "err.browser.cookieMismatch":
    "Some cookies copied from the external browser were not stored in the built-in browser as sent",
  "cannot.browser.noTab.title": "No browser tab is shown",
  "cannot.browser.noTab.text":
    "Show a tab with t in the leader, or open a new one with n.",
  "cannot.browser.newTab.title": "No page is open in this tab",
  "cannot.browser.newTab.text":
    "This tab is still the new tab page. Open a page first.",
  "cannot.browser.login.title": "Cannot log in from the external browser",
  "cannot.browser.login.notAllowed":
    "{host} is not in [gui.browser] passkey_sites. Add the site there and restart kisui-terminal to log in to it from the external browser.",
  "cannot.browser.login.noSites":
    "No site is in [gui.browser] passkey_sites. Add the site there and restart kisui-terminal to log in to it from the external browser.",
  "cannot.browser.login.incognito":
    "A private tab cannot log in from the external browser (the copied cookies would stay in the external browser).",
  "cannot.browser.open.title": "Cannot open a tab",
  "cannot.browser.open.text":
    "There is no workspace. A tab opens under a workspace.",
  "err.page.open": "Could not open the page",
  "browserWindow.label": "This browser tab",
  "browserWindow.list": "Actions on this page",
  "browserWindow.keys.back": "back",
  "browserWindow.keys.forward": "forward",
  "browserWindow.keys.reload": "reload",
  "browserWindow.keys.stop": "stop loading",
  "browserWindow.keys.url": "edit URL",
  "browserWindow.keys.copyUrl": "copy URL",
  "browserWindow.keys.external": "external browser",
  "browserWindow.keys.login": "login",
  "browserWindow.keys.find": "find",
  "browserWindow.keys.zoomIn": "larger",
  "browserWindow.keys.zoomOut": "smaller",
  "browserWindow.keys.zoomReset": "original size",
  "browserWindow.keys.bookmark": "bookmark",
  "browserWindow.keys.bookmarks": "bookmarks",
  "browserWindow.keys.devtools": "DevTools",
  "browserWindow.foot.nav": "Navigate",
  "browserWindow.foot.page": "This page",
  "browserWindow.newTabTitle": "New tab",
  "browserWindow.incognito": "Private",
  "browserWindow.loading": "Loading {percent}%",
  "browserWindow.loadFailed": "Could not load",
  "browserWindow.proxy": "Recording traffic",
  "browserWindow.zoom": "Zoom {percent}%",
  "browserWindow.why.noPage": "No page is open in this tab yet",
  "browserWindow.why.noBack": "Nothing to go back to",
  "browserWindow.why.noForward": "Nothing to go forward to",
  "browserWindow.why.notZoomed": "Already at the original size",
  "browserWindow.why.notLoading": "The page is not loading",
  "newTab.name": "New tab",
  "newTab.title": "New tab",
  "newTab.incognito": "New private tab",
  "newTab.incognito.note":
    "Pages opened in this tab leave no login or data on disk.",
  "newTab.search": "Search or enter a URL",
  "newTab.hint":
    "Enter opens (a URL, or a Google search), or opens / closes a folder · ↓ ↑ (Ctrl+J/K) pick a bookmark · typing filters bookmarks",
  "newTab.bookmarks": "Bookmarks",
  "newTab.empty.none":
    "No bookmarks yet. Add a page you are viewing with {leader} a b.",
  "urlBar.label": "Address bar",
  "urlBar.loading": "Loading",
  "urlBar.placeholder": "Search or type a URL",
  "urlBar.invalid":
    "Only http and https URLs can be opened (not ones with a user name or password)",
  "browserCli.err.disabled":
    "The built-in browser is off, so there are no browser tabs. The user turns it on with enabled = true under [gui.browser] in the config file of the computer the window runs on, and starts kisui-terminal again.",
  "browserCli.err.reach":
    "A pane of {from} may use the browser tabs of the computer the window runs on only while the person at the window allows {from}: in the machine dialog, choose {from} and press p. Ask the user.",
  "browserCli.err.askEach":
    "A pane of this computer is set to ask the person every time, so a remote machine may not open a URL, the external browser, DevTools or a login in the browser of this computer, or read from it (the URL of a page, a find, the bookmarks). Ask the user to do it in the window.",
  "browserCli.err.notBrowser":
    'The tab "{tab}" is not a browser tab (kisui tab list prints the kind of each tab)',
  "browserCli.err.noView":
    'The tab "{tab}" has no page yet: the window has not shown it since it started (a page is made when the tab is first shown), or it is still opening. Ask the user to show the tab (kisui tab show), then try again.',
  "browserCli.err.noWorkspace":
    "The workspace of this pane is not in the window, so a browser tab cannot be added to it.",
  "browserCli.err.url":
    'Only an http or https URL with a host (no user name or password, at most 4096 bytes) can be opened: "{url}"',
  "browser.opening": "Opening {url}…",
  "browser.failed":
    "Could not open {url}. You can edit the URL with a u in the leader.",
  "browser.hidden":
    "The page is hidden while a dialog, notice or guide is shown",
  "browser.underFloat":
    "This page is hidden because the floating pane overlaps it. Move or hide the floating pane to see it",
  "browser.tooLow":
    "The pane is too low to show the page. Make the pane taller to see it",
  "browser.detached": "This page is shown in a Detached Window",
  "pageAsk.asks": "{from} asks:",
  "pageAsk.says": "{from} says:",
  "pageAsk.unknown": "This page",
  "pageAsk.input": "Answer to the page",
  "pageAsk.ok": "OK",
  "pageAsk.block": "Stop questions",
  "browser.loadFailed.title": "Could not open this page",
  "browser.loadFailed.retry": "Try again",
  "browser.loadFailed.certNote":
    "kisui-terminal does not open a page whose certificate it cannot trust, and there is no way to open it anyway.",
  "browser.loadFailed.cert-untrusted":
    "The certificate of the site is not trusted (self-signed, issued by an unknown authority, or issued for another name).",
  "browser.loadFailed.cert-expired": "The certificate of the site has expired.",
  "browser.loadFailed.cert-not-yet-valid":
    "The certificate of the site is not valid yet. Check the clock of this computer.",
  "browser.loadFailed.cert-name":
    "The certificate of the site was issued for a different name than the one you opened.",
  "browser.loadFailed.cert-other":
    "A secure connection to the site could not be made (a problem with its certificate).",
  "browser.loadFailed.host-not-found": "The name of the server was not found.",
  "browser.loadFailed.refused": "The server refused the connection.",
  "browser.loadFailed.timed-out": "The server did not answer in time.",
  "browser.loadFailed.offline":
    "This computer is not connected to the network.",
  "browser.loadFailed.lost": "The connection was cut while loading.",
  "browser.loadFailed.other": "The page could not be loaded.",
  "toast.bookmarked": "Bookmarked",
  "toast.browser.login":
    "Opened in the external browser. After you log in, press the button of the kisui-terminal extension",
  "toast.bookmarks.firefoxKept":
    "Bookmarks from Firefox cannot be deleted here (delete them in Firefox)",
  "bookmarks.title": "Bookmarks",
  "bookmarks.filter": "Filter bookmarks",
  "bookmarks.filterPlaceholder": "Type to filter by title or URL",
  "bookmarks.list": "Bookmarks",
  "bookmarks.firefox": "Firefox",
  "bookmarks.root.toolbar": "Bookmarks Toolbar",
  "bookmarks.root.menu": "Bookmarks Menu",
  "bookmarks.root.unfiled": "Other Bookmarks",
  "bookmarks.root.mobile": "Mobile Bookmarks",
  "bookmarks.empty.loading": "Loading…",
  "bookmarks.empty.failed": "Could not read the bookmarks",
  "bookmarks.empty.none":
    "No bookmarks yet. Add the page you are viewing with {leader} a b.",
  "bookmarks.empty.noMatch": "Nothing matches",
  "err.bookmarks.read": "Could not read your own bookmarks",
  "err.bookmarks.firefox":
    "Could not read the Firefox bookmarks: {reason} ({path})",
  "err.bookmarks.firefoxPermission":
    "Could not read the Firefox bookmarks: {reason} ({path}). Add kisui-terminal in System Settings > Privacy & Security > Full Disk Access.",
  "err.bookmarks.save": "Could not save the bookmarks",
  "err.devtools": "Could not open DevTools",
  "find.label": "Find in page",
  "find.placeholder": "Find in page",
  "find.notFound": "Not found",
  "find.hint": "Enter next · Shift+Enter previous · Esc close",
} as const satisfies Record<string, string>;
