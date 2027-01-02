// 場所のキー（docs/key-design.md の 5 章）の定義。動画のペイン・画像のペイン・Dialog（ダイアログ）の
// キーを、リーダーの木（commands.ts）と同じ流儀で、ここ 1 か所に書く。`?` の一覧（key_list_dialog.tsx）はこの表から作る。
// 実際にキーを受ける判定は、場所ごとのファイル（pane-apps/media-viewer/ui/features/media.ts・pane-apps/media-viewer/ui/views/image_view.ts・
// features/sessions/machine_list.ts・features/settings/keys.ts・pane-apps/browser/ui/features/bookmarks.ts・features/workspace_context/keys.ts・features/clipboard/history.ts・views/main_window/sidebar/switcher/switcher-key.ts・
// views/main_window/dialogs/panes_dialog-key.ts・pane-apps/db-client/ui/views/db_window-key.ts・pane-apps/browser/ui/views/browser_window-key.ts・pane-apps/db-client/ui/features/keys.ts）にあり、
// app/desktop/tests/place_keys.ts（Workspace switcher は switcher-key.ts のテスト、ターミナルのタブの Dialog は panes_dialog-key.ts のテスト、DB のタブの Dialog は db_window-key.ts のテスト、ブラウザのタブの Dialog は browser_window-key.ts のテスト）が「表に書いたキーを、その場所の判定が受ける」ことを確かめる。だから案内と受けるキーはずれない。
// Dialog の Key footer（共通フッタ）に出す今効く操作も、ここの表の行から作る（placeItem。決まりは docs/design/ui-ux-review.md の「ヒントとヘルプ」）。
// まだ新しい形にしていない Dialog（クリップボードの履歴・DB の履歴）は、基本操作の並びを basicHints で出す。
// 場所のキーはリーダーには載せない（その場所の中だけで効く）。キーを足すときは、判定と、ここの表と、docs/key-design.md を直す。
// DOM には触らない。

import { isComposingKey } from "#support/ui/ime.ts";
import type { KeyLike } from "./gui_keys.ts";
import { lang, T, type Lang } from "../../i18n/index.ts";

/** キーがそれぞれに決まっている場所。 */
export type Place =
  | "video"
  | "image"
  | "machines"
  | "settings"
  | "shortcuts"
  | "list"
  | "bookmarks"
  | "workspaceContext"
  | "picker"
  | "dbPicker"
  | "switcher"
  | "switcherTabs"
  | "emptyTab"
  | "termWindow"
  | "dbWindow"
  | "browserWindow"
  | "history"
  | "db"
  | "dbResult"
  | "dbTree"
  | "dbHistory"
  | "proxy"
  | "proxyEdit";

/** 表の 1 行。keys は一覧に出す書き方、probes は、判定が受けるはずのキー（KeyboardEvent.key。テストで使う）。 */
export interface PlaceKeyRow {
  keys: string;
  label: string;
  probes: readonly string[];
}

/** 場所ごとの表。title は `?` の一覧の見出し。 */
export interface PlaceKeys {
  title: string;
  lead?: string;
  rows: readonly PlaceKeyRow[];
}

const row = (
  keys: string,
  label: string,
  probes: readonly string[] = [keys],
): PlaceKeyRow => ({ keys, label, probes });

/** 一覧の行を選ぶキー（選ぶ Dialog と同じ。判定は features/sessions/machine_list.ts の pickerKey） */
const selectRows = (): PlaceKeyRow[] => [
  row("j k / ↓ ↑", T("place.row.nextPrev"), ["j", "k", "ArrowDown", "ArrowUp"]),
  row("g G / Home End", T("place.row.firstLast"), ["g", "G", "Home", "End"]),
  row("Ctrl+J / Ctrl+K", T("place.row.nextPrev"), []),
];

/** 番号のキー（Workspace switcher で、番号の行を開く） */
const DIGITS = ["1", "2", "3", "4", "5", "6", "7", "8", "9"];

/**
 * 場所ごとの、`?` の一覧に出す行の表。キーを実際に受けるのは各場所の判定（pane-apps/media-viewer/ui/features/media.ts など）で、
 * app/desktop/tests/place_keys.ts が、表のキーを判定が受けることを確かめる。
 */
const buildPlaceKeys = (): Record<Place, PlaceKeys> => ({
  video: {
    title: T("place.video.title"),
    lead: T("place.video.lead"),
    rows: [
      row("Space k", T("place.video.play"), [" ", "k"]),
      row("← →", T("place.video.seek5"), ["ArrowLeft", "ArrowRight"]),
      row("j l", T("place.video.seek10"), ["j", "l"]),
      row("m", T("place.video.mute"), ["m"]),
      row("Esc", T("place.video.backTerminal"), ["Escape"]),
      row("?", T("place.row.keyList"), ["?"]),
    ],
  },
  image: {
    title: T("place.image.title"),
    lead: T("place.image.lead"),
    rows: [
      row("+ =", T("place.image.zoomIn"), ["+", "="]),
      row("-", T("place.image.zoomOut")),
      row("0", T("place.image.reset")),
      row("h j k l / ← ↓ ↑ →", T("place.image.pan"), [
        "h",
        "j",
        "k",
        "l",
        "ArrowLeft",
        "ArrowDown",
        "ArrowUp",
        "ArrowRight",
      ]),
      row("Esc", T("place.image.backTerminal"), ["Escape"]),
      row("?", T("place.row.keyList"), ["?"]),
    ],
  },
  machines: {
    title: T("place.machines.title"),
    lead: T("place.machines.lead"),
    rows: [
      row("j k / ↓ ↑", T("place.machines.nextPrev"), [
        "j",
        "k",
        "ArrowDown",
        "ArrowUp",
      ]),
      row("g G / Home End", T("place.machines.firstLast"), [
        "g",
        "G",
        "Home",
        "End",
      ]),
      row("Enter", T("place.machines.newTab")),
      row("a", T("place.machines.add"), ["a"]),
      row("r", T("place.machines.rename"), ["r"]),
      row("d", T("place.machines.remove"), ["d"]),
      row("x", T("place.machines.disconnect"), ["x"]),
      row("c", T("place.machines.reconnect"), ["c"]),
      row("t", T("place.machines.terminal"), ["t"]),
      row("p", T("place.machines.grant"), ["p"]),
      row("P", T("place.machines.grantEnd"), ["P"]),
      row("m", T("place.machines.micForget"), ["m"]),
      row("Esc", T("place.row.close"), []),
      row("?", T("place.row.keyList"), ["?"]),
    ],
  },
  // 設定の Dialog（Cmd+,・リーダーの `,`）と、その Shortcut の Dialog。判定は features/settings/keys.ts
  settings: {
    title: T("place.settings.title"),
    lead: T("place.settings.lead"),
    rows: [
      ...selectRows(),
      row("1 2 3 4", T("place.settings.section"), ["1", "2", "3", "4"]),
      row("h l / ← →", T("place.settings.step"), [
        "h",
        "l",
        "ArrowLeft",
        "ArrowRight",
      ]),
      row("Enter", T("place.settings.choose")),
      row("d", T("place.settings.reset")),
      row("R", T("place.settings.restart")),
      row("Esc", T("place.row.close"), []),
      row("?", T("place.row.keyList")),
    ],
  },
  shortcuts: {
    title: T("place.shortcuts.title"),
    lead: T("place.shortcuts.lead"),
    rows: [
      ...selectRows(),
      row("a", T("place.shortcuts.add")),
      row("Enter", T("place.shortcuts.choose")),
      row("d", T("place.shortcuts.remove")),
      row("Esc", T("place.row.close"), []),
      row("?", T("place.row.keyList")),
    ],
  },
  list: {
    title: T("place.list.title"),
    lead: T("place.list.lead"),
    rows: [
      row("Ctrl+J / Ctrl+K", T("place.list.step"), []),
      row("↓ ↑", T("place.list.step"), []),
    ],
  },
  // 内蔵ブラウザのブックマークの一覧（ブラウザのタブの Dialog の B。#205）。判定は pane-apps/browser/ui/features/bookmarks.ts の bookmarkKey（修飾キー付きのものは probes に書けないので、
  // bookmarks.ts のテストで確かめる）
  bookmarks: {
    title: T("place.bookmarks.title"),
    lead: T("place.bookmarks.lead"),
    rows: [
      row("↓ ↑ / Ctrl+J Ctrl+K", T("place.list.step"), [
        "ArrowDown",
        "ArrowUp",
      ]),
      row("Enter", T("place.bookmarks.open")),
      row("Ctrl+D", T("place.bookmarks.delete"), []),
      row("?", T("place.bookmarks.help")),
      row("Esc", T("place.row.close"), []),
    ],
  },
  // Workspace context と Global context の一覧（リーダーの r・g。#607・#736）。足す a m は、選んでいる行の区画に足す。判定は features/workspace_context/keys.ts の contextKey
  workspaceContext: {
    title: T("place.workspaceContext.title"),
    lead: T("place.workspaceContext.lead"),
    rows: [
      row("j k / ↓ ↑", T("place.row.nextPrev"), [
        "j",
        "k",
        "ArrowDown",
        "ArrowUp",
      ]),
      row("g G / Home End", T("place.row.firstLast"), [
        "g",
        "G",
        "Home",
        "End",
      ]),
      row("Enter", T("place.workspaceContext.open")),
      // パスを、今出している Terminal tab のペインを分けて開く（#610。そのタブのマシンのパスだけ）
      row("p", T("place.workspaceContext.pane")),
      row("o", T("place.workspaceContext.external")),
      // URL を、新しい Browser tab で開いて、Detached Window に出す（#617。内蔵ブラウザが無効なときは出さない）
      row("w", T("place.workspaceContext.window")),
      // 直す（URL とパスは入力欄で。メモは題を直してから $EDITOR で中身を書く。#612）
      row("e", T("place.workspaceContext.edit")),
      row("y", T("place.workspaceContext.copy")),
      row("a", T("place.workspaceContext.add")),
      row("m", T("place.workspaceContext.addMemo")),
      row("d", T("place.workspaceContext.remove")),
      row("Esc", T("place.row.close"), []),
      row("?", T("place.row.keyList")),
    ],
  },
  // 一覧から 1 つ選ぶ Dialog（マシン・移す先のワークスペース・ワークスペースの種類・キャラクター）。判定は features/sessions/machine_list.ts の pickerKey
  picker: {
    title: T("place.picker.title"),
    lead: T("place.picker.lead"),
    rows: [
      ...selectRows(),
      row("Enter", T("place.picker.choose")),
      row("?", T("place.row.keyList")),
      row("Esc", T("place.picker.cancel"), []),
    ],
  },
  // DB の接続を選ぶ Dialog（#347。足す・直す・消すは #486）。判定は pane-apps/db-client/ui/features/picker-keys.ts の dbPickerKey
  dbPicker: {
    title: T("place.dbPicker.title"),
    lead: T("place.dbPicker.lead"),
    rows: [
      row("j k / ↓ ↑", T("place.row.nextPrev"), [
        "j",
        "k",
        "ArrowDown",
        "ArrowUp",
      ]),
      row("g G / Home End", T("place.row.firstLast"), [
        "g",
        "G",
        "Home",
        "End",
      ]),
      row("Ctrl+J / Ctrl+K", T("place.row.nextPrev"), []),
      row("Enter", T("place.dbPicker.open")),
      row("a", T("place.dbPicker.add")),
      row("e", T("place.dbPicker.edit")),
      row("d", T("place.dbPicker.remove")),
      row("?", T("place.row.keyList")),
      row("Esc", T("place.picker.cancel"), []),
    ],
  },
  // Workspace switcher（リーダーの w・t）のワークスペースの列。判定は views/main_window/sidebar/switcher/switcher-key.ts の switcherKey
  // （表のキーを判定が受けることは、switcher-key.ts のテストが確かめる）
  switcher: {
    title: T("place.switcher.title"),
    lead: T("place.switcher.lead"),
    rows: [
      row("j k / ↓ ↑", T("place.switcher.nextPrev"), [
        "j",
        "k",
        "ArrowDown",
        "ArrowUp",
      ]),
      row("g G / Home End", T("place.row.firstLast"), [
        "g",
        "G",
        "Home",
        "End",
      ]),
      row("l / →", T("place.switcher.toTabs"), ["l", "ArrowRight"]),
      row("Enter", T("place.switcher.go")),
      row("1-9", T("place.switcher.number"), DIGITS),
      row("n", T("place.switcher.new")),
      row("N", T("place.switcher.newTab")),
      row("r", T("place.row.rename")),
      row("x", T("place.switcher.close")),
      row("J K", T("place.switcher.reorder"), ["J", "K"]),
      row("?", T("place.row.keyList")),
      row("Esc", T("place.picker.cancel"), ["Escape"]),
    ],
  },
  // 同じ Workspace switcher のタブの列
  switcherTabs: {
    title: T("place.switcherTabs.title"),
    lead: T("place.switcherTabs.lead"),
    rows: [
      row("j k / ↓ ↑", T("place.switcherTabs.nextPrev"), [
        "j",
        "k",
        "ArrowDown",
        "ArrowUp",
      ]),
      row("g G / Home End", T("place.row.firstLast"), [
        "g",
        "G",
        "Home",
        "End",
      ]),
      row("h / ←", T("place.switcherTabs.toWorkspaces"), ["h", "ArrowLeft"]),
      row("Enter", T("place.switcherTabs.show")),
      row("1-9", T("place.switcherTabs.number"), DIGITS),
      row("n", T("place.switcherTabs.new")),
      row("r", T("place.row.rename")),
      row("x", T("place.switcherTabs.close")),
      row("J K", T("place.switcherTabs.reorder"), ["J", "K"]),
      row("m", T("place.switcherTabs.hold")),
      row("?", T("place.row.keyList")),
      row("Esc", T("place.picker.cancel"), ["Escape"]),
    ],
  },
  // 空のタブ（リーダーの n）を出している間。判定は views/main_window/content/empty_tab-key.ts の emptyTabKey
  // （表のキーを判定が受けることは、empty_tab-key.ts のテストが確かめる）
  emptyTab: {
    title: T("place.emptyTab.title"),
    lead: T("place.emptyTab.lead"),
    rows: [
      row("j k / ↓ ↑", T("place.emptyTab.nextPrev"), [
        "j",
        "k",
        "ArrowDown",
        "ArrowUp",
      ]),
      row("g G / Home End", T("place.row.firstLast"), [
        "g",
        "G",
        "Home",
        "End",
      ]),
      row("Enter", T("place.emptyTab.open")),
      row("t", T("place.emptyTab.terminal")),
      row("b", T("place.emptyTab.browser")),
      row("B", T("place.emptyTab.incognito")),
      row("d", T("place.emptyTab.db")),
      row("Tab / Shift+Tab", T("place.emptyTab.machine"), ["Tab"]),
      row("x", T("place.emptyTab.close")),
      row("?", T("place.row.keyList")),
    ],
  },
  // ペインの Dialog（リーダーの p。#457）。判定は app/desktop/src/views/modules/panes_dialog/panes_dialog-key.ts の panesDialogKey
  // （表のキーを判定が受けることは、panes_dialog-key.ts のテストが確かめる）
  termWindow: {
    title: T("place.termWindow.title"),
    lead: T("place.termWindow.lead"),
    rows: [
      row("h j k l / ← ↓ ↑ →", T("place.termWindow.select"), [
        "h",
        "j",
        "k",
        "l",
        "ArrowLeft",
        "ArrowDown",
        "ArrowUp",
        "ArrowRight",
      ]),
      row("Enter", T("place.termWindow.focus")),
      row("s", T("place.termWindow.split")),
      row("H J K L", T("place.termWindow.swap"), ["H", "J", "K", "L"]),
      row("o", T("place.termWindow.leave")),
      row("f", T("place.termWindow.float")),
      row("x", T("place.termWindow.close")),
      row("z", T("place.termWindow.zoom")),
      row("r", T("place.termWindow.resize")),
      row("d", T("place.termWindow.detach")),
      row("?", T("place.row.keyList")),
      row("Esc", T("place.row.close"), []),
    ],
  },
  // DB のタブの Dialog（リーダーの a。#458）。判定は pane-apps/db-client/ui/views/db_window-key.ts の dbWindowKey
  // （表のキーを判定が受けることは、db_window-key.ts のテストが確かめる）
  dbWindow: {
    title: T("place.dbWindow.title"),
    lead: T("place.dbWindow.lead"),
    rows: [
      row("j k / ↓ ↑", T("place.dbWindow.select"), [
        "j",
        "k",
        "ArrowDown",
        "ArrowUp",
      ]),
      row("g G / Home End", T("place.row.firstLast"), [
        "g",
        "G",
        "Home",
        "End",
      ]),
      row("Enter", T("place.dbWindow.show")),
      row("x", T("place.dbWindow.close")),
      row("s", T("place.dbWindow.view")),
      row("f b", T("place.dbWindow.page"), ["f", "b"]),
      row("c", T("place.dbWindow.cancel")),
      row("e", T("place.dbWindow.export")),
      row("t", T("place.dbWindow.tree")),
      row("r", T("place.dbWindow.refresh")),
      row("h", T("place.dbWindow.history")),
      row("p", T("place.dbWindow.elevate")),
      row("P", T("place.dbWindow.elevateEnd")),
      row("?", T("place.row.keyList")),
      row("Esc", T("place.row.close"), []),
    ],
  },
  // ブラウザのタブの Dialog（リーダーの a。#459）。判定は pane-apps/browser/ui/views/browser_window-key.ts の browserWindowKey
  // （表のキーを判定が受けることは、browser_window-key.ts のテストが確かめる）。字ごとの操作の名前は、Dialog の行と同じ（pane-apps/browser/ui/features/window.ts）
  browserWindow: {
    title: T("place.browserWindow.title"),
    lead: T("place.browserWindow.lead"),
    rows: [
      row("j k / ↓ ↑", T("place.browserWindow.select"), [
        "j",
        "k",
        "ArrowDown",
        "ArrowUp",
      ]),
      row("g G / Home End", T("place.row.firstLast"), [
        "g",
        "G",
        "Home",
        "End",
      ]),
      row("Enter", T("place.browserWindow.run")),
      row("h / ←", T("leader.browser.back"), ["h", "ArrowLeft"]),
      row("l / →", T("leader.browser.forward"), ["l", "ArrowRight"]),
      row("r", T("leader.browser.reload")),
      row("c", T("leader.browser.stop")),
      row("u", T("leader.browser.url")),
      row("y", T("leader.browser.copyUrl")),
      row("e", T("leader.browser.external")),
      row("s", T("leader.browser.login")),
      row("/", T("leader.browser.find")),
      row("+ =", T("leader.browser.zoomIn"), ["+", "="]),
      row("-", T("leader.browser.zoomOut")),
      row("0", T("leader.browser.zoomReset")),
      row("b", T("leader.browser.bookmark")),
      row("B", T("leader.browser.bookmarks")),
      row("i", T("leader.browser.devtools")),
      row("?", T("place.row.keyList")),
      row("Esc", T("place.row.close"), []),
    ],
  },
  // クリップボードの履歴の Dialog（リーダーの y）。判定は features/clipboard/history.ts の historyKey（修飾キー付きのものは probes に書けないので、
  // history.ts のテストで確かめる）
  history: {
    title: T("place.history.title"),
    lead: T("place.history.lead"),
    rows: [
      row("↓ ↑ / Ctrl+J Ctrl+K", T("place.list.step"), [
        "ArrowDown",
        "ArrowUp",
      ]),
      row("Enter", T("place.history.paste")),
      row("Shift+Enter", T("place.history.putBack"), []),
      row("?", T("place.bookmarks.help")),
      row("Esc", T("place.row.close"), []),
    ],
  },
  // DB のタブの SQL の入力欄（#347）。判定は pane-apps/db-client/ui/features/keys.ts の dbEditorKey（修飾キー付きのものは probes に書けないので、
  // keys.ts のテストで確かめる）。入力欄では `?` は字なので、この一覧はリーダーの `?` で出す
  db: {
    title: T("place.db.title"),
    lead: T("place.db.lead"),
    rows: [
      row("Cmd+Enter / Ctrl+Enter", T("place.db.run"), []),
      row("Cmd+Option+Enter / Ctrl+Shift+Enter", T("place.db.runNew"), []),
      // エディタに閉じるものもやめるものも無いときだけ（判定は shj）
      row("Esc", T("place.db.cancel"), []),
    ],
  },
  // DB のタブの結果の表（#372）。判定は pane-apps/db-client/ui/features/keys.ts の dbResultKey（修飾キー付きのものは probes に書けないので、
  // keys.ts のテストで確かめる）。表をクリックするかフォーカスを向けたときだけ効く。`[` `]` は結果のタブの切り替え
  // （#404。dbResultTabKey）で、結果のタブの列にキーがあるときも効く
  dbResult: {
    title: T("place.dbResult.title"),
    lead: T("place.dbResult.lead"),
    rows: [
      row("Cmd+C / Ctrl+C", T("place.dbResult.copy"), []),
      row("s", T("place.dbResult.sort"), ["s"]),
      row("[ / ]", T("place.dbResult.step"), ["[", "]"]),
    ],
  },
  // DB のタブの履歴の Dialog（DB のタブの Dialog の h。#349・#458）。判定は pane-apps/db-client/ui/features/keys.ts の dbHistoryKey（修飾キー付きのものは probes に書けないので、
  // keys.ts のテストで確かめる）
  dbHistory: {
    title: T("place.dbHistory.title"),
    lead: T("place.dbHistory.lead"),
    rows: [
      row("↓ ↑ / Ctrl+J Ctrl+K", T("place.list.step"), [
        "ArrowDown",
        "ArrowUp",
      ]),
      row("Enter", T("place.dbHistory.choose")),
      row("?", T("place.bookmarks.help")),
      row("Esc", T("place.row.close"), []),
    ],
  },
  // プロキシのパネル（#409）。判定は features/proxy/keys.ts の proxyPanelKey
  proxy: {
    title: T("place.proxy.title"),
    lead: T("place.proxy.lead"),
    rows: [
      row("j k / ↓ ↑", T("place.row.nextPrev"), [
        "j",
        "k",
        "ArrowDown",
        "ArrowUp",
      ]),
      row("g G / Home End", T("place.row.firstLast"), [
        "g",
        "G",
        "Home",
        "End",
      ]),
      row("Tab / h l / ← →", T("place.proxy.side"), [
        "Tab",
        "h",
        "l",
        "ArrowLeft",
        "ArrowRight",
      ]),
      row("e", T("place.proxy.edit")),
      row("i", T("place.proxy.hold")),
      row("f", T("place.proxy.forward")),
      row("d", T("place.proxy.drop")),
      row("t", T("place.proxy.http")),
      row("Esc", T("place.proxy.back"), ["Escape"]),
      row("q", T("place.proxy.close")),
    ],
  },
  // プロキシのパネルの、要求を書き換える欄（#410。パネルの e）。判定は features/proxy/keys.ts の proxyEditKey（修飾キー付きのものは
  // probes に書けないので、keys.ts のテストで確かめる）
  proxyEdit: {
    title: T("place.proxyEdit.title"),
    lead: T("place.proxyEdit.lead"),
    rows: [
      row("Cmd+Enter / Ctrl+Enter", T("place.proxyEdit.send"), []),
      row("Esc", T("place.proxyEdit.cancel"), ["Escape"]),
    ],
  },
  // サイドバーの DB のタブの木（#348・#374）。判定は pane-apps/db-client/ui/features/keys.ts の dbTreeKey
  dbTree: {
    title: T("place.dbTree.title"),
    lead: T("place.dbTree.lead"),
    rows: [
      row("j k / ↓ ↑", T("place.row.nextPrev"), [
        "j",
        "k",
        "ArrowDown",
        "ArrowUp",
      ]),
      row("g G / Home End", T("place.row.firstLast"), [
        "g",
        "G",
        "Home",
        "End",
      ]),
      row("l / →", T("place.dbTree.expand"), ["l", "ArrowRight"]),
      row("h / ←", T("place.dbTree.collapse"), ["h", "ArrowLeft"]),
      row("Enter", T("place.dbTree.enter")),
      row("/", T("place.dbTree.filter")),
      row("s", T("place.dbTree.schema")),
      row("Esc", T("place.dbTree.back"), ["Escape"]),
    ],
  },
});

let built: { lang: Lang; keys: Record<Place, PlaceKeys> } | undefined;

/**
 * 場所ごとの表を、今の言語で作る（呼ぶたびに引き直す。言語が変わらなければ同じものを返す）。言語を決める前に、この表を読み込む import（index.tsx の履歴の Dialog の
 * 部品からの import など）が通っても英語に固まらないよう、読み込んだときには作らず、使うときに作る（言語が変われば作り直す）。
 */
export function placeKeys(): Record<Place, PlaceKeys> {
  const l = lang();
  if (built?.lang !== l) built = { lang: l, keys: buildPlaceKeys() };
  return built.keys;
}

/**
 * 真ん中に出す Dialog（ModalCard）と、Workspace switcher の場所。
 * `?` の一覧は、リーダーの木を出さずに、そこのキーだけを出す（key_list_dialog.tsx）。
 */
const WINDOW_PLACES = new Set<Place>([
  "machines",
  "settings",
  "shortcuts",
  "bookmarks",
  "workspaceContext",
  "picker",
  "dbPicker",
  "switcher",
  "switcherTabs",
  "termWindow",
  "dbWindow",
  "browserWindow",
  "history",
  "dbHistory",
]);

/** Dialog（ModalCard）の場所か。 */
export function isWindowPlace(p: Place): boolean {
  return WINDOW_PLACES.has(p);
}

/**
 * Dialog の Key footer（共通フッタ）の 1 項目（今効く操作 1 つ）。keys は出すキー、label は操作の名前（日本語の Dialog でも英語。
 * i18n のキーは `<Dialog>.keys.<名前>`）。probes は、その操作で Dialog の判定が受けるはずのキー（KeyboardEvent.key。テストで使う）。
 */
export interface FooterItem {
  keys: string[];
  label: string;
  probes: readonly string[];
}

/**
 * Dialog の Key footer の 1 行。title は、その行の操作が何に効くか（「選んでいるタブ」など。説明の文なので、日本語の Dialog では日本語）。
 * items が空でも行は出す（見出しだけ。Key footer が出たり消えたりしないように）。決まりは docs/design/ui-ux-review.md の「ヒントとヘルプ」。
 */
export interface FooterRow {
  title: string;
  items: FooterItem[];
}

/**
 * どの Dialog でも同じ意味のキー（選ぶ j k・端の行 g G・列を移る h l・矢印・決める Enter・やめる／閉じる Esc・`?` の一覧・Ctrl+J / Ctrl+K）。
 * Dialog の Key footer には出さない（意味が変わる間を除く）。`?` の一覧（placeKeys()）には出す。
 */
export const COMMON_KEYS: ReadonlySet<string> = new Set([
  "j",
  "k",
  "h",
  "l",
  "ArrowDown",
  "ArrowUp",
  "ArrowLeft",
  "ArrowRight",
  "g",
  "G",
  "Home",
  "End",
  "Enter",
  "Escape",
  "?",
]);

/**
 * 場所 place の `?` の一覧の表から、keys の行（書き方が同じ行）を引いて、Dialog の Key footer の 1 項目にする。
 * 出すキーと、テストで判定に通すキー（probes）は表の行のものを使うので（行が「h / ←」のように 1 つの操作に複数の書き方を持つときは、show で出すキーを選ぶ）、Key footer・`?` の一覧・判定がずれない。表に無ければ投げる（書き間違い）。
 */
export function placeItem(
  place: Place,
  keys: string,
  label: string,
  show?: string[],
): FooterItem {
  const r = placeKeys()[place].rows.find((x) => x.keys === keys);
  if (!r) throw new Error(`placeKeys().${place} has no row "${keys}"`);
  return { keys: show ?? keys.split(" "), label, probes: r.probes };
}

/**
 * 選ぶだけの小さな Dialog（一覧から 1 つ選ぶ Dialog）の Key footer。Dialog だけの操作は無い（選ぶ・決める・やめるは、どの Dialog でも同じキー）ので、
 * 何を選ぶかの見出しだけの 1 行を出す（Key footer はいつも出す。決まりは docs/design/ui-ux-review.md の「ヒントとヘルプ」の 11）。
 */
export function pickOnlyRows(title: string): FooterRow[] {
  return [{ title, items: [] }];
}

/** Dialog の Key footer（共通フッタ）に出すヒントの 1 項目（support/ui/components/key_guide/key_guide.tsx の KeyHint と同じ形）。 */
export interface BasicHint {
  keys: string[];
  label: string;
}

/**
 * Dialog の Key footer（共通フッタ）に出す基本操作（まだ今効く操作の行の形（FooterRow）にしていない Dialog が使う。使う Dialog が無くなったら消す）。どの Dialog でも「選ぶ → 移る → 決める → `?` → やめる・閉じる」の順に並べ、
 * 同じ役割には同じ字を使う。これより詳しい操作（作る・名前を変える・並べ替えるなど）は、`?` の一覧（placeKeys()）にだけ出す。
 * - select：選ぶ行を動かすキー。省くと j k（入力欄に字を打つ Dialog は ↓ ↑ を渡す）
 * - move：選ぶ以外の移るキー（Workspace switcher の列を移る h・l）
 * - decide：Enter で決める操作の字。省くと Enter を出さない（Enter で決めるものが無い Dialog）
 * - help：`?` が今効くか。省くと効く。効かない間（絞り込みに字を打っている間・`?` の一覧を出せない Dialog）は false を渡し、出さない
 * - end：Esc が、決めずにやめる（cancel）のか、見終えて閉じる（close）のか
 */
export function basicHints(o: {
  select?: string[];
  move?: readonly BasicHint[];
  decide?: string;
  help?: boolean;
  end: "cancel" | "close";
}): BasicHint[] {
  return [
    { keys: o.select ?? ["j", "k"], label: T("basic.select") },
    ...(o.move ?? []),
    ...(o.decide === undefined ? [] : [{ keys: ["Enter"], label: o.decide }]),
    ...(o.help === false ? [] : [{ keys: ["?"], label: T("basic.help") }]),
    {
      keys: ["Esc"],
      label: o.end === "cancel" ? T("basic.cancel") : T("basic.close"),
    },
  ];
}

/** `?`（Shift+/ など、`?` の字が出るキー）か。修飾キー（Shift 以外）を押していれば違う。 */
export function isHelpKey(e: KeyLike): boolean {
  return (
    e.key === "?" && !e.ctrlKey && !e.metaKey && !e.altKey && !isComposingKey(e)
  );
}

/**
 * ダイアログの一覧で、Ctrl+J は次の行（1）、Ctrl+K は前の行（-1）。ほかは 0。
 * Shift・Alt・Cmd を重ねたものは受けない（Ctrl+Shift+K はリーダーなど、ほかのキーに残す）。
 */
export function listStep(e: KeyLike): 1 | -1 | 0 {
  if (!e.ctrlKey || e.metaKey || e.altKey || e.shiftKey || isComposingKey(e))
    return 0;
  const k = e.key.toLowerCase();
  if (k === "j") return 1;
  if (k === "k") return -1;
  return 0;
}

const PLACES = new Set<string>([
  "video",
  "image",
  "machines",
  "db",
  "emptyTab",
  "dbResult",
  "dbTree",
  "proxy",
  "proxyEdit",
]);

/**
 * 今フォーカスがある場所（要素か、その祖先に data-place を付けたもの）。一覧を出す場所のキー（`list` は出さない）。
 * リーダーの `?` が、その場所のキーも出すために使う。
 */
export function placeOf(
  el: { closest?: (s: string) => { dataset: DOMStringMap } | null } | null,
): Place | undefined {
  const p = el?.closest?.("[data-place]")?.dataset.place;
  return p && PLACES.has(p) ? (p as Place) : undefined;
}

if (import.meta.vitest) {
  const { afterEach, describe, expect, it } = import.meta.vitest;
  const { setLang } = await import("../../i18n/index.ts");
  const { composing, press, presses } =
    await import("../../../tests/support/keys.ts");

  afterEach(() => setLang("en"));

  it("表は、使うときの言語で出る（読み込みの時点で英語に固めない）。操作の名前は、日本語の Dialog でも英語のまま", () => {
    expect(placeKeys().machines.lead).toMatch(/^Keys that work only/);
    setLang("ja");
    expect(placeKeys().machines.lead).toBe(
      "リーダーの m で開くマシンのダイアログの中だけで効くキーです。",
    );
    expect(placeKeys().machines.title).toBe("Machine dialog");
  });

  it("Dialog でない場所は、リーダーが効くペインと、その中の場所だけ。Dialog の表には、`?`（キーの一覧）と Esc の行がある", () => {
    const places = Object.keys(placeKeys()) as Place[];
    expect(new Set(places.filter((p) => !isWindowPlace(p)))).toStrictEqual(
      new Set<Place>([
        "video",
        "image",
        "list",
        "emptyTab",
        "db",
        "dbResult",
        "dbTree",
        "proxy",
        "proxyEdit",
      ]),
    );
    for (const p of places.filter(isWindowPlace))
      expect(
        placeKeys()[p].rows.map((r) => r.keys),
        p,
      ).toStrictEqual(expect.arrayContaining(["?", "Esc"]));
  });

  it("pickOnlyRows（選ぶだけの小さな Dialog の Key footer。#489）は、見出しだけの 1 行。選ぶ Dialog の表には、どの Dialog でも同じキーと、その別のキーしか無い", () => {
    expect(pickOnlyRows("Mascot")).toStrictEqual([
      { title: "Mascot", items: [] },
    ]);
    expect(placeKeys().picker.rows.map((r) => r.keys)).toStrictEqual([
      "j k / ↓ ↑",
      "g G / Home End",
      "Ctrl+J / Ctrl+K",
      "Enter",
      "?",
      "Esc",
    ]);
  });

  it("placeItem は、表の行からキーと probes を引く。表に無い行は投げる", () => {
    expect(placeItem("browserWindow", "h / ←", "back", ["h"])).toStrictEqual({
      keys: ["h"],
      label: "back",
      probes: ["h", "ArrowLeft"],
    });
    expect(placeItem("browserWindow", "+ =", "zoom").keys).toStrictEqual([
      "+",
      "=",
    ]);
    expect(() => placeItem("picker", "x", "")).toThrow(/picker/);
  });

  describe("basicHints（Dialog の Key footer の基本操作）", () => {
    it.each<[Parameters<typeof basicHints>[0], string[][]]>([
      // 選ぶ → 移る → 決める → `?` → やめる・閉じる の順。Esc の名前だけが、やめるか閉じるかで変わる
      [
        {
          move: [{ keys: ["l"], label: "tabs" }],
          decide: "go",
          end: "close",
        },
        [
          ["j k", "select"],
          ["l", "tabs"],
          ["Enter", "go"],
          ["?", "key list"],
          ["Esc", "close"],
        ],
      ],
      // 決めるものが無い Dialog は Enter を、`?` が効かない間は `?` を出さない。字を打つ Dialog は ↓ ↑ で選ぶ
      [
        { select: ["↓", "↑"], help: false, end: "cancel" },
        [
          ["↓ ↑", "select"],
          ["Esc", "cancel"],
        ],
      ],
    ])("%j", (o, want) => {
      // 操作の名前は、日本語の Dialog でも英語
      setLang("ja");
      expect(
        basicHints(o).map((h) => [h.keys.join(" "), h.label]),
      ).toStrictEqual(want);
    });
  });

  it("listStep は、Ctrl+J を次（1）、Ctrl+K を前（-1）にする。入力欄に打つ字、ほかの修飾キーを重ねたもの（Ctrl+Shift+K はリーダー）、変換中は受けない", () => {
    expect(listStep(press("Ctrl+j"))).toBe(1);
    expect(listStep(press("Ctrl+k"))).toBe(-1);
    // Caps Lock などで大文字でも同じ
    expect(listStep(press("Ctrl+J", { shiftKey: false }))).toBe(1);
    for (const [k, e] of presses(
      "j k Ctrl+n Ctrl+Shift+K Ctrl+Alt+k Ctrl+Cmd+j",
    ))
      expect(listStep(e), k).toBe(0);
    for (const e of composing("Ctrl+j")) expect(listStep(e)).toBe(0);
  });

  it("isHelpKey は、`?` の字が出るキー。ほかの修飾キーを重ねたものと、変換中は受けない", () => {
    expect(isHelpKey(press("?"))).toBe(true);
    for (const [k, e] of presses("/ Ctrl+? Cmd+? Alt+?"))
      expect(isHelpKey(e), k).toBe(false);
    for (const e of composing("?")) expect(isHelpKey(e)).toBe(false);
  });

  it("placeOf は、フォーカスがある要素か祖先の data-place の場所。無い・知らない・一覧（list）なら undefined", () => {
    const el = (place?: string) => ({
      closest: (s: string) =>
        s === "[data-place]" && place ? { dataset: { place } } : null,
    });
    expect(placeOf(el("dbTree"))).toBe("dbTree");
    for (const e of [el(), el("other"), el("list"), null])
      expect(placeOf(e)).toBeUndefined();
  });
}
