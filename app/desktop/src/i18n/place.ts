// `?` の Dialog（キーの一覧）の、場所ごとの操作の文。
import type { Entries } from "./entry.ts";

export const place = {
  "place.row.nextPrev": "Next / previous row",
  "place.row.firstLast": "First / last row",
  "place.row.rename": "Rename",
  "place.row.keyList": "Key list",
  "place.video.title": "Video",
  "place.video.lead": {
    ja: "動画の中だけで効くキーです。",
    en: "Keys that work only inside a video.",
  },
  "place.video.play": "Play / pause",
  "place.video.seek5": "Back / forward 5 seconds",
  "place.video.seek10": "Back / forward 10 seconds",
  "place.video.mute": "Mute / unmute",
  "place.video.backTerminal": "Back to the terminal",
  "place.image.title": "Image",
  "place.image.lead": {
    ja: "画像の中だけで効くキーです。",
    en: "Keys that work only inside an image.",
  },
  "place.image.zoomIn": "Zoom in",
  "place.image.zoomOut": "Zoom out",
  "place.image.reset": "Back to the original size",
  "place.image.pan": "Move the visible area",
  "place.image.backTerminal": "Back to the terminal",
  "place.machines.title": "Machine dialog",
  "place.machines.lead": {
    ja: "リーダーの m で開くマシンのダイアログの中だけで効くキーです。",
    en: "Keys that work only inside the machine dialog opened by m in the leader.",
  },
  "place.machines.nextPrev": "Next / previous machine",
  "place.machines.firstLast": "First / last machine",
  "place.machines.add": "Add a machine",
  "place.machines.rename":
    "Rename (a machine from the config file cannot be renamed)",
  "place.machines.remove":
    "Remove from the list (a machine from the config file cannot be removed)",
  "place.machines.disconnect": "Disconnect",
  "place.machines.reconnect": "Reconnect / connect now",
  "place.machines.terminal":
    "Terminal settings: the start folder and the shell of new terminals (a machine from the config file cannot be changed)",
  "place.machines.newTab":
    "Create an empty tab in the current workspace, with the selected machine chosen for its pane",
  "place.row.close": "Close",
  "place.list.title": "Candidate / history list",
  "place.list.lead": {
    ja: "候補・履歴の一覧の中だけで効くキーです。",
    en: "Keys that work only inside a candidate or history list.",
  },
  "place.list.step": "Select the next / previous row",
  "place.bookmarks.title": "Bookmarks",
  "place.bookmarks.lead": {
    ja: "ブックマークの一覧（ブラウザのタブでリーダーの a → B）の中で効くキーです。字を打つと、題か URL で絞り込みます。",
    en: "Keys in the bookmark list (B in the dialog of a in the leader, on a browser tab). Type to filter by title or URL.",
  },
  "place.bookmarks.open":
    "Open the bookmark in a new tab of this workspace, or open / close the folder",
  "place.bookmarks.delete": "Delete the selected bookmark",
  "place.bookmarks.help": "Key list (when the filter is empty)",
  "place.settings.title": "Settings",
  "place.settings.lead": {
    ja: "設定の Dialog（リーダーの , で開く）の中だけで効くキーです。",
    en: "Keys that work only inside the settings dialog (, in the leader).",
  },
  "place.settings.section": "Go to the 1st–4th section",
  "place.settings.step": "Previous / next value",
  "place.settings.choose": "Next value, edit, or open",
  "place.settings.reset": "Back to the value before the change",
  "place.settings.restart": "Restart kisui-terminal (when a change needs it)",
  "place.shortcuts.title": "Shortcuts",
  "place.shortcuts.lead": {
    ja: "設定から開く Shortcut の Dialog の中だけで効くキーです。",
    en: "Keys that work only inside the Shortcuts dialog, opened from the settings.",
  },
  "place.shortcuts.add": "Add a Shortcut",
  "place.shortcuts.choose": "Change its operation",
  "place.shortcuts.remove": "Remove / turn off / back to the default",
  "place.picker.title": "Selection dialog",
  "place.picker.lead": {
    ja: "一覧から 1 つ選ぶダイアログ（マシン・ワークスペース・種類・キャラクター）の中で効くキーです。",
    en: "Keys in a dialog that asks you to choose one row (a machine, a workspace, a kind, a character).",
  },
  "place.picker.choose": "Choose the selected row",
  "place.picker.cancel": "Cancel without choosing",
  "place.dbPicker.title": "DB connection dialog",
  "place.dbPicker.lead": {
    ja: "つないでいる全部のマシンの DB の接続を並べるダイアログのキー。足す・直す・消すは、この PC の config.local.toml に書きます。",
    en: "Keys in the dialog that lists the DB connections of every connected machine. Adding, editing and removing write config.local.toml of this PC.",
  },
  "place.dbPicker.open": "Open a DB tab on the selected connection",
  "place.dbPicker.add": "Add a connection to this PC",
  "place.dbPicker.edit": "Edit the selected connection",
  "place.dbPicker.remove": "Delete the selected connection",
  "place.switcher.title": "Workspace switcher: workspace column",
  "place.switcher.lead": {
    ja: "左のワークスペースの列にキーがある間に効くキーです。行の左端のつかむ所をドラッグしても並べ替えられます。",
    en: "Keys that work while the left (workspace) column has the keys. You can also reorder by dragging the grip at the left of a row.",
  },
  "place.switcher.nextPrev": "Select the next / previous workspace",
  "place.switcher.toTabs": "Move to the tab column (when there are tabs)",
  "place.switcher.go": "Switch to the selected workspace",
  "place.switcher.number": "Switch to the workspace with that number",
  "place.switcher.new": "Create a workspace",
  "place.switcher.newTab":
    "Create an empty tab in the selected workspace (choose what to open after you go to it)",
  "place.switcher.close":
    "Close the selected workspace (y closes, n or Esc cancels)",
  "place.switcher.reorder": "Move the selected workspace down / up by one",
  "place.switcherTabs.title": "Workspace switcher: tab column",
  "place.switcherTabs.lead": {
    ja: "右のタブの列にキーがある間に効くキーです。タブの行のつかむ所をドラッグして、左のワークスペースの上へ運んでも移せます。",
    en: "Keys that work while the right (tab) column has the keys. You can also drag a tab row by its grip over a workspace on the left to move it there.",
  },
  "place.switcherTabs.nextPrev": "Select the next / previous tab",
  "place.switcherTabs.toWorkspaces": "Move to the workspace column",
  "place.switcherTabs.show": "Show the selected tab",
  "place.switcherTabs.number": "Show the tab with that number",
  "place.switcherTabs.new":
    "Create an empty tab (choose what to open after you show it)",
  "place.switcherTabs.close": "Close the selected tab",
  "place.switcherTabs.reorder": "Move the selected tab down / up by one",
  "place.switcherTabs.hold":
    "Pick up the selected tab (choose where with j k and h l, drop with Enter, cancel with Esc)",
  "place.history.title": "Clipboard history",
  "place.history.lead": {
    ja: "クリップボードの履歴のダイアログの中で効くキーです。字を打つと絞り込みます。",
    en: "Keys in the clipboard history dialog. Type to filter.",
  },
  "place.history.paste":
    "Paste the selected entry (or put it back on the clipboard when there is nowhere to paste)",
  "place.history.putBack": "Put the selected entry back on the clipboard",
  "place.machines.micForget":
    "Ask again before the machine uses the microphone of this computer",
  "place.termWindow.title": "Panes dialog",
  "place.termWindow.lead": {
    ja: "リーダーの p で開きます。どの App にキーがあっても同じです。地図でペインを選んでから操作します。",
    en: "Opened with p in the leader, whichever app has the keys. Select a pane on the map, then act on it.",
  },
  "place.termWindow.select": "Select the neighbor pane",
  "place.termWindow.focus": "Focus the selected pane and close the dialog",
  "place.termWindow.split":
    "Split the selected pane (then t b B d m for what to open, a terminal if omitted, Tab for the machine, and h j k l for the direction)",
  "place.termWindow.leave":
    "Move the selected pane out to its own tab (when different kinds of panes are side by side)",
  "place.termWindow.swap": "Swap the selected pane with its neighbor",
  "place.termWindow.float": "Float the selected pane / put it back",
  "place.termWindow.close": "Close the selected pane",
  "place.termWindow.zoom": "Show only the focused pane / restore",
  "place.termWindow.detach":
    "Move this tab to a Detached Window / back to the Main Window",
  "place.termWindow.resize": "Close the dialog and enter resize mode",
  "place.dbWindow.title": "Database tab dialog",
  "place.dbWindow.lead": {
    ja: "DB のペインにキーがあるときに、リーダーの a で開きます。結果のタブを選んでから操作するか、タブ全体に操作します。",
    en: "Opened with a in the leader while a database pane has the keys. Select a result tab, then act on it, or act on the whole tab.",
  },
  "place.dbWindow.select": "Select the next or previous result tab",
  "place.dbWindow.show": "Show the selected result tab and close the dialog",
  "place.dbWindow.close":
    "Close the selected result tab (cancels its SQL if it is running)",
  "place.dbWindow.view":
    "Show the selected result tab and switch between Data and Structure",
  "place.dbWindow.page":
    "Show the selected result tab and its next / previous page",
  "place.dbWindow.cancel": "Cancel the SQL that is running",
  "place.dbWindow.export": "Export the selected result tab (CSV, TSV or JSON)",
  "place.dbWindow.tree": "Move the keys to the schema tree in the sidebar",
  "place.dbWindow.refresh": "Reload the schema tree and the table structures",
  "place.dbWindow.history": "Pick a SQL from this connection's history",
  "place.dbWindow.elevate": "Elevate a permission for a time",
  "place.dbWindow.elevateEnd": "End the elevated permissions now",
  "place.browserWindow.title": "Browser tab dialog",
  "place.browserWindow.lead": {
    ja: "ブラウザのペインにキーがあるときに、リーダーの a で開きます。ページの状態を見て、操作を選んで Enter を押すか、その字を押します。",
    en: "Opened with a in the leader while a browser pane has the keys. Shows the state of the page; select an action and press Enter, or press its key.",
  },
  "place.browserWindow.select":
    "Select the next or previous action (skips the ones that cannot be done now)",
  "place.browserWindow.run": "Do the selected action",
  "place.machines.grant":
    "Allow the panes of the machine to work on panes of this computer, for a time",
  "place.machines.grantEnd": "End that before the time",
  "place.workspaceContext.title": "Workspace context",
  "place.workspaceContext.lead": {
    ja: "リーダーの r と g で開く一覧（今のワークスペースと Global context に登録した URL・フォルダ・メモ）の中だけで効くキーです。r はワークスペース、g は Global context の行から始まり、足すキーは、選んでいる行の側に足します。",
    en: "Keys in the list opened with r and g in the leader: the URLs, folders and memos registered to this workspace and to the Global context. r starts on the rows of the workspace, g on those of the Global context, and adding goes to the side of the selected row.",
  },
  "place.workspaceContext.open":
    "Open: a URL in a new browser tab of this workspace (the OS browser when the built-in browser is off), a folder in a new terminal tab on its machine, a memo in its preview",
  "place.workspaceContext.pane":
    "Open the folder in a new pane of the current terminal tab (only a folder on the machine of that tab)",
  "place.workspaceContext.external": "Open the URL in the OS browser",
  "place.workspaceContext.window":
    "Open the URL in a new browser tab and show it in a Detached Window (only while the built-in browser is on)",
  "place.workspaceContext.edit":
    "Edit: a URL or a folder in the entry fields (the URL or path, the title, the machine); for a memo, its title, then the memo with $EDITOR in a new terminal tab on this computer",
  "place.workspaceContext.copy": "Copy the URL or the path",
  "place.workspaceContext.add": "Add a URL or a folder",
  "place.workspaceContext.addMemo":
    "Add a memo (Markdown) and start editing it",
  "place.workspaceContext.remove": "Delete the selected item",
  "place.emptyTab.title": "Empty tab",
  "place.emptyTab.lead": {
    ja: "空のタブを出している間に効くキーです。選んだ種類のペインが、このタブにできます。",
    en: "Keys that work while an empty tab is shown. The kind you choose opens as a pane in this tab.",
  },
  "place.emptyTab.nextPrev": "Select the next / previous kind",
  "place.emptyTab.open": "Open the selected kind",
  "place.emptyTab.terminal": "Open a terminal",
  "place.emptyTab.browser": "Open a browser page",
  "place.emptyTab.incognito": "Open a private browser page",
  "place.emptyTab.db": "Open a database (choose a connection)",
  "place.emptyTab.machine":
    "Switch to the next / previous machine (when two or more are connected)",
  "place.emptyTab.close": "Close this tab",
  "place.db.title": "Database tab",
  "place.db.lead": {
    ja: "DB のタブの、SQL の入力欄のキー。結果は入力欄の下に出ます。",
    en: "Keys in the SQL input of a database tab. The result shows below it.",
  },
  "place.db.run":
    "Run the SQL (the result replaces the result tab that is shown; a tab is added when there is none)",
  "place.db.runNew": "Run the SQL and show the result in a new result tab",
  "place.db.cancel": "Cancel the SQL that is running",
  "place.dbResult.title": "Result table of a database tab",
  "place.dbResult.lead": {
    ja: "結果の表にフォーカスがあるときのキー。セルをクリックで選び、Shift+クリックかドラッグで範囲に広げます。",
    en: "Keys while the result table has focus. Click a cell to select it, and extend the selection with Shift+click or by dragging.",
  },
  "place.dbResult.copy":
    "Copy the selected cells (one cell as it is, more as TSV)",
  "place.dbResult.sort":
    "Sort by the column of the selected cell (each press: ascending, descending, none)",
  "place.dbResult.step":
    "Show the next or previous result tab (also on the row of result tabs above the result, where ← → work too)",
  "place.dbTree.title": "Schema tree of a database tab",
  "place.dbTree.lead": {
    ja: "サイドバーのスキーマの木（DB のタブを出している間に出る）のキー。テーブルを選ぶと、その中身（先頭の 100 行）を SELECT * で見ます。",
    en: "Keys in the schema tree in the sidebar, which is there while a database tab is shown. Choosing a table runs SELECT * on it (first 100 rows).",
  },
  "place.dbTree.expand": "Open the branch (or go into it)",
  "place.dbTree.collapse": "Close the branch (or go up)",
  "place.dbTree.enter": "Open or close a schema, show the rows of a table",
  "place.dbTree.filter":
    "Filter the tables by name (Enter, Esc or ↓ in the box goes back to the tree)",
  "place.dbTree.schema":
    "Choose the default schema of the connection (the list opens in place: type to filter, ↓ ↑ choose, Enter makes it the default, Esc closes)",
  "place.dbTree.back": "Back to the SQL input",
  "place.dbHistory.title": "SQL history of a database tab",
  "place.dbHistory.lead": {
    ja: "履歴のダイアログのキー。字を打つと絞り込めます。この接続の履歴だけを出します。",
    en: "Keys in the history dialog. Type to filter. Only this connection's history is shown.",
  },
  "place.dbHistory.choose": "Put the selected SQL in the input (it is not run)",
  "place.proxy.title": "Proxy panel",
  "place.proxy.lead": {
    ja: "このペインの HTTP・HTTPS の通信の一覧と、選んだ通信の要求と応答。",
    en: "The HTTP and HTTPS exchanges of this pane, and the request and the response of the selected one.",
  },
  "place.proxy.side": "Switch between the request and the response",
  "place.proxy.back": "Back to the pane (the panel stays open)",
  "place.proxy.close": "Close the panel (the pane stays on the proxy)",
  "place.proxy.edit":
    "Edit the request of the selected exchange and send it again (a held request: edit it and forward it)",
  "place.proxy.hold":
    "Hold the requests of this tab before they are sent, or stop holding them (the held requests then go on as they are)",
  "place.proxy.forward": "Forward the selected held request as it is",
  "place.proxy.drop":
    "Drop the selected held request (it is not sent; the page or the program gets 502)",
  "place.proxy.http":
    "Stop recording the HTTP and HTTPS of this pane, or record them again",
  "place.proxyEdit.title": "Editing a request",
  "place.proxyEdit.lead": {
    ja: "メソッド・URL・ヘッダー・本文を書き換えて、プロキシから送り直します。応答はパネルの一覧に出ます。ページやシェルには返りません。止めている要求のときは、ここで送ったものが元の要求の代わりに流れ、応答はページやシェルに返ります。",
    en: "Change the method, the URL, the headers and the body, and send it again through the proxy. The response shows up in the list of the panel; the page and the shell do not get it. For a held request, what you send here goes on in its place, and the page or the shell gets the response.",
  },
  "place.proxyEdit.send":
    "Send the request (a held request goes on with your changes)",
  "place.proxyEdit.cancel": "Stop editing (nothing is sent)",
} as const satisfies Entries;
