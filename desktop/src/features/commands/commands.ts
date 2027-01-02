// コマンドの表（docs/key-design.md の 2 章の方針 7）。リーダー（Mac は Cmd+K、Linux は Ctrl+Shift+K）の木と、リーダーを通さず
// 1 回で押せる Shortcut を、ここ 1 か所に書く。リーダーを押すと出る案内と `?` の一覧の行（guide_rows.ts）、実際にキーを受ける判定
// （key_route.ts）、効く Shortcut（shortcuts.ts。設定で足したものも）は、どれもこの表から作る。だから案内と受けるキーはずれない。
//
// キーを足す・変えるときは LEADER を直す（足すだけなら、グループの children に leaf() を 1 つ足す）。
// 動きの中身は run.ts の runCommand が id で受ける。docs/key-design.md の表も一緒に直す。
// DOM には触らない。

import type { KeyLike } from "./guiKeys.ts";
import { T } from "../../i18n/index.ts";
import { matchSpec, parseSpec } from "./keyspec.ts";

// 画面の部品（.tsx）は、表から作るものも、ここから読む
export { helpRows, menuRows } from "./guide_rows.ts";
export {
  commandChoices,
  interceptKeys,
  setUserShortcuts,
  writeKey,
  type ListedShortcut,
} from "./shortcuts.ts";

/** コマンドの名前。動きは run.ts の runCommand が持つ。 */
export type CommandId =
  | "pane.focus"
  | "pane.split"
  | "pane.swap"
  | "pane.close"
  | "pane.zoom"
  | "pane.resize"
  | "sidebar.toggle"
  | "sidebar.resize"
  | "workspace.nth"
  | "workspace.step"
  | "workspace.last"
  | "workspace.new"
  | "workspace.switch"
  | "workspace.close"
  | "workspace.rename"
  | "workspace.move"
  | "tab.create"
  | "tab.new"
  | "tab.newPick"
  | "tab.close"
  | "tab.step"
  | "tab.move"
  | "tab.nth"
  | "tab.rename"
  | "tab.moveTo"
  | "tab.panes"
  | "tab.float"
  | "tab.detach"
  | "app.window"
  | "machine.dialog"
  | "clipboard.history"
  | "workspaceContext.open"
  | "workspaceContext.addCurrent"
  | "scale"
  | "notice.update"
  | "notice.dismiss"
  | "notice.focusNotified"
  | "mascot.select"
  | "mascot.reload"
  | "notice.openDownload"
  | "notice.revealDownload"
  | "browser.new"
  | "browser.incognito"
  | "browser.url"
  | "browser.back"
  | "browser.forward"
  | "browser.reload"
  | "browser.stop"
  | "browser.close"
  | "browser.external"
  | "browser.bookmark"
  | "browser.bookmarks"
  | "browser.find"
  | "browser.zoomIn"
  | "browser.zoomOut"
  | "browser.zoomReset"
  | "browser.copyUrl"
  | "browser.devtools"
  | "browser.login"
  | "browser.rename"
  | "db.open"
  | "db.tree"
  | "db.refresh"
  | "db.export"
  | "db.history"
  | "db.page"
  | "db.view"
  | "db.result"
  | "db.closeResult"
  | "db.elevate"
  | "db.elevateEnd"
  | "proxy.panel"
  | "proxy.close"
  | "proxy.stop"
  | "proxy.hold"
  | "settings.open"
  | "help.keys";

/** コマンドと、その引数（向き・番号など）。 */
export interface Command {
  id: CommandId;
  arg?: string | number;
}

/** Shortcut。OS ごとに 1 つ（無ければその OS には Shortcut が無い）。書き方は keyspec.ts の parseSpec。 */
export interface Shortcut {
  mac?: string;
  other?: string;
}

/**
 * リーダーの 1 段目の層：操作の相手。画面の場所（サイドバー・グリッド）では分けない。
 * window は kisui の Window、workspace は今のワークスペースとその中のタブの一覧、tab は今のタブとその中のペインの並び、app はキーを向けているペインの中身。
 */
export type Layer = "window" | "workspace" | "tab" | "app";

interface Common {
  label: string;
  /** 操作の相手（1 段目だけ）。案内と `?` の一覧で、層の見出しを付けて並べる */
  layer?: Layer;
  /** リーダーの案内（LeaderMenu.tsx）に出さない OS。`?` の一覧には、どの OS でも出す */
  hideInMenuOn?: "mac";
}

/** リーダーの下の、動きを行う 1 つ。 */
export interface Leaf extends Common {
  type: "leaf";
  /** 押すキー（どれでも同じ。`+` と `=` のように並べる） */
  keys: string[];
  run: Command;
  /** リーダーを通さず 1 回で押せる Shortcut（既定のもの） */
  shortcut?: Shortcut;
  /** 行ったあともリーダーを出ず、同じ一覧のまま次のキーを待つ（ペインを `j` `j` `l` と続けて移れる） */
  repeat?: boolean;
  /**
   * 案内（menuRows）と `?` の一覧（helpRows）では、同じ range.keys が続く葉を 1 行にまとめて出す（`j|k  結果の次・前のページ`）。キーを押したときの動きは葉ごと。
   */
  range?: { keys: string; label: string };
  /** Shortcut は、キーがペインに向いているときか、どこにも向いていないときだけ受ける（Cmd+W が、Dialog を閉じるのを防ぐため） */
  shortcutInPane?: boolean;
  /**
   * Shortcut は、内蔵ブラウザのタブを出しているときだけ受け、そのときは同じキーのほかの Shortcut より先に受ける
   * （Cmd+R / Ctrl+Shift+R は、ブラウザを出している間だけ読み込み直しにし、ほかのときはリサイズモードのまま）
   */
  shortcutInBrowser?: boolean;
}

/** 一段下の一覧に入る 1 つ。 */
export interface Group extends Common {
  type: "group";
  key: string;
  children: Node[];
}

/** リーダーの木の 1 つ。動きを行う葉か、一段下の一覧に入るグループ。 */
export type Node = Leaf | Group;

function leaf(
  keys: string | string[],
  label: string,
  run: Command,
  opts: Pick<
    Leaf,
    "repeat" | "shortcut" | "shortcutInPane" | "shortcutInBrowser" | "range"
  > = {},
): Leaf {
  return {
    type: "leaf",
    keys: typeof keys === "string" ? [keys] : keys,
    label,
    run,
    ...opts,
  };
}

function group(
  key: string,
  label: string,
  children: Node[],
  hideInMenuOn?: "mac",
): Group {
  return {
    type: "group",
    key,
    label,
    children,
    hideInMenuOn,
  };
}

/** リーダーに入るキー。Linux で Super を使わないのは、Windows（Win+K）や i3・sway で取られるため。Shift なしの Ctrl+K は shj に届く。 */
export const LEADER_SHORTCUT: Shortcut = {
  mac: "Cmd+K",
  other: "Ctrl+Shift+K",
};

/**
 * リーダーの木に載せず、設定の `[gui.shortcuts]` からだけ使えるコマンド（#296）。
 * ワークスペースの操作は、リーダーの `w` で始める Workspace switcher（views/main-window/sidebar/switcher/）に集めた。ここのコマンドは、それを開かずに 1 回で動かしたい人が、自分で Shortcut を足すために残す。
 * ペインの操作（分ける・入れ替える・閉じる・隠す・リサイズモード）は、リーダーの `p` で開くペインの Dialog（PanesDialog.tsx）に集めた。
 * そのうち、よく使う直接の操作は、既定の Shortcut を持ったままここに残す（Cmd+D など。shortcut）。
 * 木の外なので、リーダーの案内には出ない。`?` の一覧には、Shortcut（既定か、設定で足したもの）があるものだけを、木のあとに並べる（helpRows）。
 */
const SHORTCUT_ONLY: Leaf[] = [
  leaf("", T("leader.ws.next"), { id: "workspace.step", arg: "next" }),
  leaf("", T("leader.ws.prev"), { id: "workspace.step", arg: "prev" }),
  leaf("", T("leader.ws.moveDown"), { id: "workspace.move", arg: "down" }),
  leaf("", T("leader.ws.moveUp"), { id: "workspace.move", arg: "up" }),
  leaf("", T("leader.ws.last"), { id: "workspace.last" }),
  ...Array.from({ length: 9 }, (_, i) =>
    leaf("", T("leader.ws.nth", { n: i + 1 }), { id: "workspace.nth", arg: i }),
  ),
  leaf("", T("leader.ws.new"), { id: "workspace.new" }),
  leaf("", T("leader.ws.close"), { id: "workspace.close" }),
  leaf("", T("leader.ws.rename"), { id: "workspace.rename" }),
  // ペインの操作。ペインの Dialog（リーダーの `p`）の中のキーでするので、木には載せない（#457）。
  // 分ける（右・下）・閉じる・隠す・リサイズモードは、ターミナルの習慣に合わせた既定の Shortcut を残す
  leaf(
    "",
    T("leader.pane.split.right"),
    { id: "pane.split", arg: "right" },
    { shortcut: { mac: "Cmd+D", other: "Ctrl+Shift+D" } },
  ),
  leaf(
    "",
    T("leader.pane.split.down"),
    { id: "pane.split", arg: "down" },
    { shortcut: { mac: "Cmd+Shift+D", other: "Ctrl+Shift+E" } },
  ),
  // 隣のペインへ移る。ペインの移動は、ペインの Dialog（リーダーの `p`）の中の `h`・`j`・`k`・`l` でする。続けて押したい人が、自分で Shortcut を足す
  ...(["left", "down", "up", "right"] as const).map((dir) =>
    leaf(
      "",
      T(`leader.pane.focus.${dir}`),
      { id: "pane.focus", arg: dir },
      { repeat: true },
    ),
  ),
  leaf("", T("leader.pane.split.left"), { id: "pane.split", arg: "left" }),
  leaf("", T("leader.pane.split.up"), { id: "pane.split", arg: "up" }),
  ...(["left", "down", "up", "right"] as const).map((dir) =>
    leaf("", T(`leader.pane.swap.${dir}`), { id: "pane.swap", arg: dir }),
  ),
  leaf(
    "",
    T("leader.pane.close"),
    { id: "pane.close" },
    { shortcut: { mac: "Cmd+W" }, shortcutInPane: true },
  ),
  leaf(
    "",
    T("leader.pane.zoom"),
    { id: "pane.zoom" },
    { shortcut: { mac: "Cmd+Shift+Enter", other: "Ctrl+Shift+M" } },
  ),
  leaf(
    "",
    T("leader.pane.resize"),
    { id: "pane.resize" },
    { shortcut: { mac: "Cmd+R", other: "Ctrl+Shift+R" } },
  ),
  // タブの操作。Workspace switcher（リーダーの `t`）の中のキーでするので、木には載せない（#454）
  leaf("", T("leader.tab.new"), { id: "tab.new" }),
  leaf("", T("leader.tab.newPick"), { id: "tab.newPick" }),
  leaf("", T("leader.tab.close"), { id: "tab.close" }),
  leaf(
    "",
    T("leader.tab.next"),
    { id: "tab.step", arg: "next" },
    { repeat: true },
  ),
  leaf(
    "",
    T("leader.tab.prev"),
    { id: "tab.step", arg: "prev" },
    { repeat: true },
  ),
  leaf(
    "",
    T("leader.tab.moveDown"),
    { id: "tab.move", arg: "down" },
    { repeat: true },
  ),
  leaf(
    "",
    T("leader.tab.moveUp"),
    { id: "tab.move", arg: "up" },
    { repeat: true },
  ),
  ...Array.from({ length: 9 }, (_, i) =>
    leaf("", T("leader.tab.nth", { n: i + 1 }), { id: "tab.nth", arg: i }),
  ),
  leaf("", T("leader.tab.rename"), { id: "tab.rename" }),
  leaf("", T("leader.tab.moveTo"), { id: "tab.moveTo" }),
  // DB のタブを作る。リーダーの `n` で作る空のタブの中からするので、木には載せない（#456）
  leaf("", T("leader.db.open"), { id: "db.open" }),
  // DB のタブの操作。リーダーの `a` で開く DB のタブの Dialog（DbWindow.tsx）の中のキーでするので、木には載せない（#458）。
  // 設定の Shortcut に書いている人の設定を壊さないよう、また Dialog を開かずに 1 回で動かしたい人のために残す。DB のタブを出していなければ動かない（run.ts）
  leaf("", T("leader.db.tree"), { id: "db.tree" }),
  leaf("", T("leader.db.refresh"), { id: "db.refresh" }),
  leaf("", T("leader.db.export"), { id: "db.export" }),
  leaf("", T("leader.db.history"), { id: "db.history" }),
  leaf("", T("leader.db.view"), { id: "db.view" }),
  leaf("", T("leader.db.nextPage"), { id: "db.page", arg: "next" }),
  leaf("", T("leader.db.prevPage"), { id: "db.page", arg: "prev" }),
  leaf("", T("leader.db.nextResult"), { id: "db.result", arg: "next" }),
  leaf("", T("leader.db.prevResult"), { id: "db.result", arg: "prev" }),
  leaf("", T("leader.db.closeResult"), { id: "db.closeResult" }),
  leaf("", T("leader.db.elevate"), { id: "db.elevate" }),
  leaf("", T("leader.db.elevateEnd"), { id: "db.elevateEnd" }),
];

/**
 * SHORTCUT_ONLY と同じ扱いで、内蔵ブラウザを有効にしたときだけ使えるコマンド（設定の [gui.browser] enabled。setBrowserEnabled）。
 * ブラウザのタブを作るのは、空のタブ（リーダーの `n`）の中からする（#456）。
 * ページへの操作は、リーダーの `a` で開くブラウザの Dialog（BrowserWindow.tsx）の中のキーでするので、木には載せない（#459）。
 * 閉じる・名前を変えるは、Workspace switcher（リーダーの `t`）のタブ共通の操作。browser.close・browser.rename は、設定の Shortcut に書いた人の設定を壊さないよう残す。
 * 読み込み直す・ページ内検索・ページの大きさは、ブラウザを出している間だけ効く既定の Shortcut を持ったまま残す（ターミナルにキーが無い間だけなので、シェル・shj とぶつからない）。
 */
const SHORTCUT_ONLY_BROWSER: Leaf[] = [
  leaf("", T("leader.browser.new"), { id: "browser.new" }),
  leaf("", T("leader.browser.incognito"), { id: "browser.incognito" }),
  leaf("", T("leader.browser.url"), { id: "browser.url" }),
  leaf("", T("leader.browser.back"), { id: "browser.back" }, { repeat: true }),
  leaf(
    "",
    T("leader.browser.forward"),
    { id: "browser.forward" },
    { repeat: true },
  ),
  leaf(
    "",
    T("leader.browser.reload"),
    { id: "browser.reload" },
    {
      shortcut: { mac: "Cmd+R", other: "Ctrl+Shift+R" },
      shortcutInBrowser: true,
    },
  ),
  // #449。読み込み中のときだけ働く。ページにキーがある間の Esc も同じ
  leaf("", T("leader.browser.stop"), { id: "browser.stop" }),
  leaf("", T("leader.browser.close"), { id: "browser.close" }),
  leaf("", T("leader.browser.external"), { id: "browser.external" }),
  leaf("", T("leader.browser.bookmark"), { id: "browser.bookmark" }),
  leaf("", T("leader.browser.bookmarks"), { id: "browser.bookmarks" }),
  // ページ内検索。ブラウザを出している間は Cmd+F / Ctrl+F（ターミナルが見えていないので、シェルや shj のキーとぶつからない）
  leaf(
    "",
    T("leader.browser.find"),
    { id: "browser.find" },
    {
      shortcut: { mac: "Cmd+F", other: "Ctrl+F" },
      shortcutInBrowser: true,
    },
  ),
  // ページの大きさ。画面全体の大きさ（scale）と同じ Shortcut を、ブラウザを出している間はページに使う（ふつうのブラウザと同じ習慣）
  leaf(
    "",
    T("leader.browser.zoomIn"),
    { id: "browser.zoomIn" },
    {
      repeat: true,
      shortcut: { mac: "Cmd+=", other: "Ctrl+=" },
      shortcutInBrowser: true,
    },
  ),
  leaf(
    "",
    T("leader.browser.zoomOut"),
    { id: "browser.zoomOut" },
    { repeat: true, shortcut: { mac: "Cmd+-" }, shortcutInBrowser: true },
  ),
  leaf(
    "",
    T("leader.browser.zoomReset"),
    { id: "browser.zoomReset" },
    {
      shortcut: { mac: "Cmd+0", other: "Ctrl+0" },
      shortcutInBrowser: true,
    },
  ),
  leaf("", T("leader.browser.copyUrl"), { id: "browser.copyUrl" }),
  leaf("", T("leader.browser.devtools"), { id: "browser.devtools" }),
  // #276。パスキーを待たずに、外のブラウザでログインして Cookie を戻す
  leaf("", T("leader.browser.login"), { id: "browser.login" }),
  leaf("", T("leader.browser.rename"), { id: "browser.rename" }),
];

/** nodes に、案内と `?` の一覧で見出しにする層を付ける。 */
function inLayer(layer: Layer, nodes: Node[]): Node[] {
  return nodes.map((n) => ({ ...n, layer }));
}

/**
 * リーダーの木。1 段目から下へ。1 段目は、操作の相手（層。Layer）ごとに並べる。操作を足すときは、画面のどこに出るかでなく、何に対する操作かで層を選ぶ
 * （サイドバーの幅は Window、サイドバーに出ているタブの一覧はワークスペース、ファイルツリーは App の操作）。
 * URL のヒントモードに入るキー（#51）は、その Issue が、ここに葉を足して入れる。足すまでは、案内にも出ない。
 * 画像のペインの拡大・縮小（#93）は、リーダーに載せない場所のキー（docs/key-design.md の 5 章。#115 で作る定義）に足す。
 * 文は i18n の表から引く（言語は起動時に決まるので、この木は言語を選んだあとに読み込む）。
 */
export const LEADER: Node[] = [
  ...inLayer("window", [
    leaf("b", T("leader.sidebar"), { id: "sidebar.toggle" }),
    // サイドバーの幅（h l）と、タブの段とその下の欄の境目（j k）を動かすリサイズモード（#706）。b の Shift
    leaf("B", T("leader.sidebar.resize"), { id: "sidebar.resize" }),
    leaf("m", T("leader.machine"), { id: "machine.dialog" }),
    // Global context（#736）。r と同じ Dialog を、Global context の行を選んで開く
    leaf("g", T("leader.globalContext"), {
      id: "workspaceContext.open",
      arg: "global",
    }),
    leaf(
      "y",
      T("leader.clipboard"),
      { id: "clipboard.history" },
      { shortcut: { mac: "Cmd+Shift+H", other: "Ctrl+Shift+H" } },
    ),
    // 画面全体の大きさ。ページの大きさは、ブラウザの Dialog（browser.zoomIn など）。
    // Mac は Cmd+= / Cmd+- / Cmd+0 が共通の操作なので、案内には出さない。Linux は Ctrl+- が端末の Ctrl+_ と同じ信号で Shortcut が無く、
    // `v -` しか小さくするキーが無いので出す。`?` の一覧には、どの OS でも出す
    group(
      "v",
      T("leader.scale.group"),
      [
        leaf(
          ["+", "="],
          T("leader.scale.in"),
          { id: "scale", arg: "in" },
          { repeat: true, shortcut: { mac: "Cmd+=", other: "Ctrl+=" } },
        ),
        // Linux の Ctrl+- は端末の C-_（shj の挿入モードのコメントの切り替え、シェルの undo）と同じ符号なので、Shortcut にしない
        leaf(
          "-",
          T("leader.scale.out"),
          { id: "scale", arg: "out" },
          { repeat: true, shortcut: { mac: "Cmd+-" } },
        ),
        leaf(
          "0",
          T("leader.scale.reset"),
          { id: "scale", arg: "reset" },
          { shortcut: { mac: "Cmd+0", other: "Ctrl+0" } },
        ),
      ],
      "mac",
    ),
    // Notice（info の `i`）
    group("i", T("leader.notice.group"), [
      leaf("u", T("leader.notice.update"), { id: "notice.update" }),
      leaf("d", T("leader.notice.dismiss"), { id: "notice.dismiss" }),
      leaf("g", T("leader.notice.focusNotified"), {
        id: "notice.focusNotified",
      }),
      leaf("o", T("leader.notice.openDownload"), { id: "notice.openDownload" }),
      leaf("f", T("leader.notice.revealDownload"), {
        id: "notice.revealDownload",
      }),
    ]),
    group("c", T("leader.mascot.group"), [
      leaf("s", T("leader.mascot.select"), { id: "mascot.select" }),
      leaf("r", T("leader.mascot.reload"), { id: "mascot.reload" }),
    ]),
    // 設定の Dialog。字は Shortcut（Mac の、アプリの設定を開く共通のキー）と同じ
    leaf(
      ",",
      T("leader.settings"),
      { id: "settings.open" },
      { shortcut: { mac: "Cmd+,", other: "Ctrl+," } },
    ),
    leaf("?", T("help.keys"), { id: "help.keys" }),
  ]),
  ...inLayer("workspace", [
    // Workspace switcher を、ワークスペースの一覧から始める。ワークスペースの操作（移る・作る・名前を変える・閉じる・並べ替える）は、その中のキーでする（#296）
    leaf(
      "w",
      T("leader.ws.switch"),
      { id: "workspace.switch" },
      { shortcut: { mac: "Cmd+Shift+W", other: "Ctrl+Shift+W" } },
    ),
    // Workspace switcher を、サイドバーのタブの一覧から始める。タブの操作（移る・作る・閉じる・並べ替える・名前を変える・別のワークスペースへ移す）は、その中のキーでする（#454）
    leaf("t", T("leader.tab.switch"), { id: "workspace.switch", arg: "tab" }),
    // 空のタブを作って出す。中に作る Pane の種類（ターミナル・ブラウザ・DB）は、そのタブで選ぶ（placeKeys.ts の emptyTab）
    leaf("n", T("leader.tab.create"), { id: "tab.create" }),
    // Workspace context（#607。今のワークスペースに登録した URL とパスの一覧の Dialog を開く。作業の資料 reference の r）。Dialog の中のキーは、場所のキー（placeKeys.ts の workspaceContext）
    leaf("r", T("leader.workspaceContext"), { id: "workspaceContext.open" }),
    // 今見ているものを、入力せずに今のワークスペースの Workspace context に足す（#610。Browser tab ならそのページの URL、Terminal tab なら
    // キーを向けているペインの作業ディレクトリとマシン）。一覧を開く r の Shift（登録する register の R）
    leaf("R", T("leader.workspaceContext.addCurrent"), {
      id: "workspaceContext.addCurrent",
    }),
  ]),
  ...inLayer("tab", [
    // 今出しているタブのペインの Dialog。どの App にキーがあっても、同じ Dialog を開く
    leaf(
      "p",
      T("leader.tab.panes"),
      { id: "tab.panes" },
      { shortcut: { mac: "Cmd+Shift+P", other: "Ctrl+Shift+P" } },
    ),
    // 浮かせた Pane（Floating Pane）を右端に隠す・出す。浮かせる・元の場所に戻すのは、ペインの Dialog の f
    leaf("f", T("leader.tab.float"), { id: "tab.float" }),
    // 今出しているタブを、別の Window（Detached Window。#606）へ移す。もう Detached Window にあるタブなら、Main Window へ戻す
    // （同じ操作で行き来する。#614。detach の d）。Detached Window でも同じキー（detachedLeader）で、そのタブを Main Window へ戻す
    leaf("d", T("leader.tab.detach"), { id: "tab.detach" }),
  ]),
  ...inLayer("app", [
    // キーを向けているペインの App の Dialog。Dialog の無い App（ターミナルなど）では、案内に出さない（menuRows の hidden）
    leaf("a", T("leader.app.window"), { id: "app.window" }),
    // プロキシ（#409。キーを向けているペインの HTTP・HTTPS の通信を記録して見る。pro**x**y の x）。パネルの中だけで使う操作は、場所のキー（placeKeys.ts の proxy）
    group("x", T("leader.proxy.group"), [
      leaf("p", T("leader.proxy.panel"), { id: "proxy.panel" }),
      leaf("c", T("leader.proxy.close"), { id: "proxy.close" }),
      leaf("s", T("leader.proxy.stop"), { id: "proxy.stop" }),
      // 要求を、行き先に送る前に止める・止めるのをやめる（#411。intercept の i）
      leaf("i", T("leader.proxy.hold"), { id: "proxy.hold" }),
    ]),
  ]),
];

/**
 * Detached Window（タブを 1 つ表示する別の Window。#606）のリーダーの木（#614）。Main Window のリーダー（LEADER）と同じキーで、
 * その Window にあるタブに行える操作だけを並べる。Detached Window には、ワークスペースの一覧もサイドバーも無いので：
 * - `w` `t`（ワークスペースやタブを切り替える）は、Main Window を前に出して、そこで Workspace switcher を開く。
 * - `n` は、Main Window を前に出して、そこに空のタブを作る。
 * - `d` は、このタブを Main Window へ戻す。
 * - `p` は、ペインの Dialog。ペインを移る・入れ替える・リサイズモードに入るのも、ここのキーでする。
 *   並べていない Browser tab・Database tab では出さない（panes が false）。App の Dialog（`a`）は、この Window には無い。
 * 動かすのは Detached Window の画面の側で、コマンドの id は Main Window と同じものを使う。
 * 文は i18n の表から引く（言語は起動時に決まる）。
 */
export function detachedLeader(panes: boolean): Node[] {
  return [
    ...inLayer("workspace", [
      leaf("w", T("leader.ws.switch"), { id: "workspace.switch" }),
      leaf("t", T("leader.tab.switch"), { id: "workspace.switch", arg: "tab" }),
      leaf("n", T("leader.tab.create"), { id: "tab.create" }),
    ]),
    ...inLayer("tab", [
      ...(panes ? [leaf("p", T("leader.tab.panes"), { id: "tab.panes" })] : []),
      leaf("d", T("leader.tab.attach"), { id: "tab.detach" }),
    ]),
  ];
}

/** 内蔵ブラウザのコマンド（SHORTCUT_ONLY_BROWSER）を使えるか。設定で有効にしたときだけ、画面（views/main-window/page.tsx）が true にする。 */
let browserEnabled = false;

/** 内蔵ブラウザのコマンド（SHORTCUT_ONLY_BROWSER）を、Shortcut・設定の Shortcut・`?` の一覧で使えるようにするか（設定の [gui.browser] enabled）。 */
export function setBrowserEnabled(on: boolean): void {
  browserEnabled = on;
}

const SHORTCUT_ONLY_ALL = [...SHORTCUT_ONLY, ...SHORTCUT_ONLY_BROWSER];

/**
 * 木の外の葉（設定の Shortcut から使えるコマンド。既定の Shortcut を持つものもある）。内蔵ブラウザのものは、有効にしたときだけ。
 * 有効かが変わらなければ、同じ配列を返す。
 */
export function outsideLeaves(): readonly Leaf[] {
  return browserEnabled ? SHORTCUT_ONLY_ALL : SHORTCUT_ONLY;
}

/** リーダーの木の中の位置（リーダーを押してから押したキー）。[] はリーダーを押した直後の 1 段目。 */
export type Path = readonly string[];

/** path の一覧（そのグループの children）。path が葉や無い所を指すなら undefined。 */
export function childrenAt(
  path: Path,
  root: Node[] = LEADER,
): Node[] | undefined {
  let list = root;
  for (const k of path) {
    const g = list.find((n): n is Group => n.type === "group" && n.key === k);
    if (!g) return undefined;
    list = g.children;
  }
  return list;
}

/** shortcut の、今の OS の書き方。この OS に Shortcut が無ければ undefined。 */
export function shortcutOf(
  s: Shortcut | undefined,
  mac: boolean,
): string | undefined {
  return mac ? s?.mac : s?.other;
}

/** リーダーのキー（この OS の書き方）。 */
export function leaderKeyName(mac: boolean): string {
  return shortcutOf(LEADER_SHORTCUT, mac) ?? "";
}

/** この OS で、リーダーに入るキーか。 */
export function isLeaderKey(e: KeyLike, mac: boolean): boolean {
  const s = shortcutOf(LEADER_SHORTCUT, mac);
  return !!s && matchSpec(e, parseSpec(s));
}

if (import.meta.vitest) {
  const { afterEach, describe, expect, it } = import.meta.vitest;
  const { commandName } = await import("./shortcuts.ts");

  afterEach(() => setBrowserEnabled(false));

  /** 葉ごとに「押すキー コマンド」。続けて押せる葉には * を付ける */
  const lines = (list: readonly Node[], path = ""): string[] =>
    list.flatMap((n) =>
      n.type === "group"
        ? lines(n.children, `${path}${n.key} `)
        : `${path}${n.keys.join("|")} ${commandName(n.run)}${n.repeat ? "*" : ""}`,
    );

  /** 木を、続く同じ層ごとに */
  const byLayer = (tree: Node[]) =>
    tree
      .filter((n, i) => n.layer !== tree[i - 1]?.layer)
      .map(({ layer }) => [
        layer,
        lines(tree.filter((n) => n.layer === layer)),
      ]);

  describe("リーダーの木（docs/key-design.md の表）", () => {
    it("Main Window の木は、層ごとに続けて並ぶ。Dialog や空のタブの中でする操作（ペイン・タブ・DB・ブラウザ）は載せない", () => {
      expect(byLayer(LEADER)).toStrictEqual([
        [
          "window",
          [
            "b sidebar.toggle",
            "B sidebar.resize",
            "m machine.dialog",
            "g workspaceContext.open:global",
            "y clipboard.history",
            "v +|= scale:in*",
            "v - scale:out*",
            "v 0 scale:reset",
            "i u notice.update",
            "i d notice.dismiss",
            "i g notice.focusNotified",
            "i o notice.openDownload",
            "i f notice.revealDownload",
            "c s mascot.select",
            "c r mascot.reload",
            ", settings.open",
            "? help.keys",
          ],
        ],
        [
          "workspace",
          [
            "w workspace.switch",
            "t workspace.switch:tab",
            "n tab.create",
            "r workspaceContext.open",
            "R workspaceContext.addCurrent",
          ],
        ],
        ["tab", ["p tab.panes", "f tab.float", "d tab.detach"]],
        [
          "app",
          [
            "a app.window",
            "x p proxy.panel",
            "x c proxy.close",
            "x s proxy.stop",
            "x i proxy.hold",
          ],
        ],
      ]);
    });

    it("Detached Window の木（#614）は、そのタブに行える操作だけ。ペインの Dialog を開けないタブには p が無い", () => {
      const tab = ["d tab.detach"];
      const workspace = [
        "workspace",
        ["w workspace.switch", "t workspace.switch:tab", "n tab.create"],
      ];
      expect(byLayer(detachedLeader(true))).toStrictEqual([
        workspace,
        ["tab", ["p tab.panes", ...tab]],
      ]);
      expect(byLayer(detachedLeader(false))).toStrictEqual([
        workspace,
        ["tab", tab],
      ]);
    });

    it("同じ一覧の中で、キーが重ならない", () => {
      const check = (list: readonly Node[]) => {
        const keys = list.flatMap((n) => (n.type === "group" ? n.key : n.keys));
        expect(keys).toStrictEqual([...new Set(keys)]);
        for (const n of list) if (n.type === "group") check(n.children);
      };
      check(LEADER);
      check(detachedLeader(true));
    });
  });

  it("木の外のコマンドは、設定の Shortcut に書いた名前なので、無くさない。browser.* は、内蔵ブラウザが有効なときだけ（#202）", () => {
    const names = () => [
      ...new Set(outsideLeaves().map((n) => n.run.id + (n.repeat ? "*" : ""))),
    ];
    const of = (group: string, ids: string) =>
      ids.split(" ").map((n) => `${group}.${n}`);
    const always = [
      ...of("workspace", "step move last nth new close rename"),
      ...of("pane", "split focus* swap close zoom resize"),
      ...of("tab", "new newPick close step* move* nth rename moveTo"),
      ...of("db", "open tree refresh export history view page result"),
      ...of("db", "closeResult elevate elevateEnd"),
    ];
    expect(names()).toStrictEqual(always);
    setBrowserEnabled(true);
    expect(names()).toStrictEqual([
      ...always,
      ...of("browser", "new incognito url back* forward* reload stop close"),
      ...of("browser", "external bookmark bookmarks find zoomIn* zoomOut*"),
      ...of("browser", "zoomReset copyUrl devtools login rename"),
    ]);
  });

  describe("既定の Shortcut", () => {
    /** 既定の Shortcut を持つ葉（内蔵ブラウザのものも） */
    const withShortcut = () => {
      setBrowserEnabled(true);
      const leaves = (list: readonly Node[]): Leaf[] =>
        list.flatMap((n) => (n.type === "group" ? leaves(n.children) : n));
      return leaves([...LEADER, ...outsideLeaves()]).flatMap((n) =>
        n.shortcut ? [{ ...n, shortcut: n.shortcut }] : [],
      );
    };

    it("コマンドごとの、Mac と Linux のキー", () => {
      expect(
        withShortcut().map((n) => [
          commandName(n.run),
          n.shortcut.mac,
          n.shortcut.other,
        ]),
      ).toStrictEqual([
        ["clipboard.history", "Cmd+Shift+H", "Ctrl+Shift+H"],
        ["scale:in", "Cmd+=", "Ctrl+="],
        ["scale:out", "Cmd+-", undefined],
        ["scale:reset", "Cmd+0", "Ctrl+0"],
        ["settings.open", "Cmd+,", "Ctrl+,"],
        ["workspace.switch", "Cmd+Shift+W", "Ctrl+Shift+W"],
        ["tab.panes", "Cmd+Shift+P", "Ctrl+Shift+P"],
        ["pane.split:right", "Cmd+D", "Ctrl+Shift+D"],
        ["pane.split:down", "Cmd+Shift+D", "Ctrl+Shift+E"],
        ["pane.close", "Cmd+W", undefined],
        ["pane.zoom", "Cmd+Shift+Enter", "Ctrl+Shift+M"],
        ["pane.resize", "Cmd+R", "Ctrl+Shift+R"],
        ["browser.reload", "Cmd+R", "Ctrl+Shift+R"],
        ["browser.find", "Cmd+F", "Ctrl+F"],
        ["browser.zoomIn", "Cmd+=", "Ctrl+="],
        ["browser.zoomOut", "Cmd+-", undefined],
        ["browser.zoomReset", "Cmd+0", "Ctrl+0"],
      ]);
    });

    it.each([true, false])(
      "リーダーのキーとも、互いにも重ならない。重なってよいのは、ブラウザを出している間だけのものとほか（Mac：%s）",
      (mac) => {
        for (const inBrowser of [true, false]) {
          const keys = withShortcut()
            .filter((n) => !!n.shortcutInBrowser === inBrowser)
            .flatMap((n) => shortcutOf(n.shortcut, mac) ?? []);
          keys.push(leaderKeyName(mac));
          expect(keys).toStrictEqual([...new Set(keys)]);
        }
      },
    );

    it("Linux は、シェルと shj のキーを奪わない：Ctrl+Shift+字か、Ctrl+= Ctrl+0 Ctrl+,。ブラウザを出している間だけは Ctrl+F も", () => {
      const free = (key: string) => /^Ctrl\+(Shift\+[A-Z]|[=0,])$/.test(key);
      expect(free(leaderKeyName(false))).toBe(true);
      expect(
        withShortcut()
          .filter((n) => n.shortcut.other && !free(n.shortcut.other))
          .map((n) => [n.shortcut.other, n.shortcutInBrowser]),
      ).toStrictEqual([["Ctrl+F", true]]);
    });
  });
}
