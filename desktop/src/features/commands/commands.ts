// コマンドの表（docs/key-design.md の 2 章の方針 7）。リーダー（Mac は Cmd+K、Linux は Ctrl+Shift+K）の木と、リーダーを通さず
// 1 回で押せる Shortcut を、ここ 1 か所に書く。リーダーを押すと出る案内（LeaderMenu.tsx）、`?` の一覧（KeyListDialog.tsx）、
// 実際にキーを受ける判定（route）は、どれもこの表から作る。だから案内と受けるキーはずれない。
//
// キーを足す・変えるときは LEADER を直す（足すだけなら、グループの children に leaf() を 1 つ足す）。
// 動きの中身は run.ts の runCommand が id で受ける。docs/key-design.md の表も一緒に直す。
// DOM には触らない。

import { isComposingKey } from "#ui-kit/ime.ts";
import type { KeyLike } from "./guiKeys.ts";
import { T } from "../../i18n/index.ts";
import {
  isKey,
  isModifierOnly,
  matchSpec,
  parseSpec,
  type KeySpec,
} from "./keyspec.ts";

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
  if (on === browserEnabled) return;
  browserEnabled = on;
  shortcutCache.clear();
}

/** 木の外の葉（設定の Shortcut から使えるコマンド。既定の Shortcut を持つものもある）。内蔵ブラウザのものは、有効にしたときだけ。 */
export function outsideLeaves(): Leaf[] {
  return browserEnabled
    ? [...SHORTCUT_ONLY, ...SHORTCUT_ONLY_BROWSER]
    : SHORTCUT_ONLY;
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

/**
 * 一覧の中で、キー e に当たるもの。キーは修飾キー無し（Shift だけは許す）。
 * 打った字（e.key）で探す。字が分からないとき（かな漢字変換中などで key が Process・Unidentified になる）だけ、
 * 物理キー（e.code）で探す。AZERTY など QWERTY 以外の配列で、別の字の葉に当たらないようにするため。
 */
function nodeFor(list: Node[], e: KeyLike): Node | undefined {
  if (e.ctrlKey || e.metaKey || e.altKey) return undefined;
  const unknown = isComposingKey(e) || e.key === "Unidentified";
  const find = (by: "key" | "code") =>
    list.find((n) =>
      n.type === "group"
        ? matchLeaderKey(n.key, e, by)
        : n.keys.some((k) => matchLeaderKey(k, e, by)),
    );
  // Shift を押しているときは、大文字の葉（`J` `K`）を先に探す。小文字の葉は Shift を押していても当たるので、後にしないと大文字の葉に届かない
  const upper = e.shiftKey
    ? list.find(
        (n) =>
          n.type === "leaf" &&
          n.keys.some(
            (k) =>
              /^[A-Z]$/.test(k) &&
              (e.key === k || (unknown && e.code === `Key${k}`)),
          ),
      )
    : undefined;
  return upper ?? find("key") ?? (unknown ? find("code") : undefined);
}

function matchLeaderKey(k: string, e: KeyLike, by: "key" | "code"): boolean {
  if (by === "code") {
    const c = e.code ?? "";
    if (/^[a-z]$/.test(k)) return c === `Key${k.toUpperCase()}`;
    if (/^[0-9]$/.test(k))
      return !e.shiftKey && (c === `Digit${k}` || c === `Numpad${k}`);
    if (k === "-") return c === "Minus" || c === "NumpadSubtract";
    if (k === "=" || k === "+") return c === "Equal" || c === "NumpadAdd";
    return false;
  }
  // 字は Shift を押していても（Caps Lock でも）当たる。記号は、その記号そのもの（`?` は Shift+/）
  if (/^[a-z]$/.test(k)) return e.key.toLowerCase() === k;
  if (/^[0-9]$/.test(k)) return !e.shiftKey && e.key === k;
  return e.key === k;
}

/** リーダーの案内の 1 行。 */
export interface MenuRow {
  keys: string;
  label: string;
  group: boolean;
  /** この行から始まる層の見出し（1 段目で、層が替わる最初の行だけ） */
  heading?: string;
}

/** 層の見出し。 */
function layerTitle(layer: Layer): string {
  return T(`leader.layer.${layer}`);
}

/**
 * 案内に出す行。この OS で出さないもの（hideInMenuOn）は除き、range が同じ葉の並びは 1 行にまとめる。
 * `?` の一覧（helpRows）は、この OS で出さないものも含めて全部出す（range のまとめ方は同じ）。
 * hidden が真を返すコマンドの葉も除く（今は動かない操作。Dialog の無い App での `a`）。押したときの動きは変えない。
 */
export function menuRows(
  path: Path,
  mac: boolean,
  root: Node[] = LEADER,
  hidden: (run: Command) => boolean = () => false,
): MenuRow[] {
  const out: MenuRow[] = [];
  let lastRange: string | undefined;
  let layer: Layer | undefined;
  const add = (n: Node, row: MenuRow) => {
    out.push(
      n.layer && n.layer !== layer
        ? { ...row, heading: layerTitle(n.layer) }
        : row,
    );
    layer = n.layer;
  };
  for (const n of childrenAt(path, root) ?? []) {
    if (mac && n.hideInMenuOn === "mac") continue;
    if (n.type === "leaf" && hidden(n.run)) continue;
    const range = n.type === "leaf" ? n.range : undefined;
    if (range) {
      if (lastRange !== range.keys)
        add(n, { keys: range.keys, label: range.label, group: false });
      lastRange = range.keys;
      continue;
    }
    lastRange = undefined;
    add(n, { keys: nodeKeys(n), label: n.label, group: n.type === "group" });
  }
  return out;
}

/** 表示用：一覧の 1 行のキー（葉が複数のキーを持つなら「+ =」のように並べる）。 */
export function nodeKeys(n: Node): string {
  return n.type === "group" ? n.key : n.keys.join(" ");
}

/** shortcut の、今の OS の書き方。この OS に Shortcut が無ければ undefined。 */
export function shortcutOf(
  s: Shortcut | undefined,
  mac: boolean,
): string | undefined {
  return mac ? s?.mac : s?.other;
}

// ---- Shortcut（リーダーを通さず 1 回で押せるキー）----

interface ShortcutEntry {
  spec: string;
  command: Command;
  inPane: boolean;
  /** 内蔵ブラウザのタブを出しているときだけ受ける（葉の shortcutInBrowser） */
  inBrowser: boolean;
  /** 押しっぱなしの繰り返しを受けるか（葉の repeat） */
  repeat: boolean;
}

/** 葉の既定の Shortcut（この OS のもの）を集める。 */
function collect(
  list: Node[],
  mac: boolean,
  out: ShortcutEntry[],
): ShortcutEntry[] {
  for (const n of list) {
    if (n.type === "group") {
      collect(n.children, mac, out);
      continue;
    }
    const spec = shortcutOf(n.shortcut, mac);
    if (spec)
      out.push({
        spec,
        command: n.run,
        inPane: !!n.shortcutInPane,
        inBrowser: !!n.shortcutInBrowser,
        repeat: !!n.repeat,
      });
  }
  return out;
}

const shortcutCache = new Map<
  boolean,
  { spec: ReturnType<typeof parseSpec>; entry: ShortcutEntry }[]
>();

/** この OS の Shortcut。ブラウザを出しているときだけのもの（inBrowser）を先に並べる（同じキーのほかの Shortcut より先に受けるため）。 */
function shortcuts(mac: boolean) {
  let v = shortcutCache.get(mac);
  if (!v) {
    // 同じキーは、設定で足した Shortcut が既定のものに勝つ
    // 木の葉と、木の外の葉（ペインの直接の操作など）の両方
    const all = collect([...LEADER, ...outsideLeaves()], mac, [])
      .map((entry) => ({ spec: parseSpec(entry.spec), entry }))
      .filter(({ spec }) => !userEntries.some((u) => sameSpec(u.spec, spec)));
    const user = userEntries.flatMap((u) =>
      u.command
        ? [
            {
              spec: u.spec,
              entry: {
                spec: u.text,
                command: u.command,
                inPane: false,
                inBrowser: false,
                repeat: u.repeat,
              },
            },
          ]
        : [],
    );
    v = [
      ...all.filter(({ entry }) => entry.inBrowser),
      ...all.filter(({ entry }) => !entry.inBrowser),
      ...user,
    ];
    shortcutCache.set(mac, v);
  }
  return v;
}

/** 内蔵ブラウザのページに渡す、ページにキーがあっても受けるキー（browser.rs の KeySpec）。 */
export interface InterceptKey extends KeySpec {
  /** リーダー（押したあとのキーも続けて受ける） */
  enter: boolean;
}

/** ページにキーがある間も受けるキー：リーダーと、すべての Shortcut。 */
export function interceptKeys(mac: boolean): InterceptKey[] {
  const leader = shortcutOf(LEADER_SHORTCUT, mac);
  return [
    ...(leader ? [{ ...parseSpec(leader), enter: true }] : []),
    ...shortcuts(mac).map(({ spec }) => ({ ...spec, enter: false })),
  ];
}

/** この OS で、リーダーに入るキーか。 */
export function isLeaderKey(e: KeyLike, mac: boolean): boolean {
  const s = shortcutOf(LEADER_SHORTCUT, mac);
  return !!s && matchSpec(e, parseSpec(s));
}

/**
 * e が当たる、リーダーを通さない Shortcut のコマンド。無ければ null。
 * ブラウザを出しているときだけの Shortcut（shortcutInBrowser）は見ない（route が受ける）。
 */
export function shortcutCommand(e: KeyLike, mac: boolean): Command | null {
  for (const { spec, entry } of shortcuts(mac))
    if (!entry.inBrowser && matchSpec(e, spec)) return entry.command;
  return null;
}

// ---- ユーザーが設定ファイルで足す Shortcut（[gui.shortcuts]。docs/key-design.md の 4.3）----

/** 設定ファイルに書いた Shortcut 1 つ（native 側の ConfigShortcut）。command は「コマンドの名前」か「名前:引数」、既定の Shortcut を消すなら none。 */
export interface UserShortcut {
  key: string;
  command: string;
  /** どのファイルに書いたか（0 が config.toml、1 が config.local.toml）。省くと 0 */
  source?: number;
}

interface UserEntry {
  /** 書いたとおりのキー（`?` の一覧に出す） */
  text: string;
  spec: KeySpec;
  /** 動かすコマンド。無ければ（none）、同じキーの既定の Shortcut を消すだけ */
  command?: Command;
  repeat: boolean;
  /** 一覧で行を決める鍵（`id` か `id:引数`） */
  name?: string;
  /** どのファイルに書いたか（大きいほど後で、同じキーならそちらが勝つ） */
  source: number;
}

let userEntries: UserEntry[] = [];

/** コマンドの名前（`id` か `id:引数`）。 */
function commandName(c: Command): string {
  return c.arg === undefined ? c.id : `${c.id}:${c.arg}`;
}

/** 木の中の葉を、コマンドの名前で引けるようにしたもの。 */
function leavesByName(list: Node[], out = new Map<string, Leaf>()) {
  for (const n of list) {
    if (n.type === "group") leavesByName(n.children, out);
    else if (!out.has(commandName(n.run))) out.set(commandName(n.run), n);
  }
  return out;
}

const MODIFIER_NAMES: Record<string, string> = {
  cmd: "Cmd",
  command: "Cmd",
  ctrl: "Ctrl",
  control: "Ctrl",
  shift: "Shift",
  alt: "Alt",
  option: "Alt",
};

/** 書いたキーを parseSpec の書き方にそろえる（修飾キーの大文字小文字・別名を許す）。読めなければ throw。 */
function parseUserKey(text: string): KeySpec {
  let s = text.trim();
  // キーが + 自身（"Ctrl++"）のとき
  const keyIsPlus = s.endsWith("+");
  if (keyIsPlus) s = s.slice(0, -1).replace(/\+$/, "");
  const parts = s === "" ? [] : s.split("+");
  const keyPart = keyIsPlus ? "+" : (parts.pop() ?? "");
  if (!keyPart) throw new Error(T("shortcut.err.noKey"));
  const mods = parts.map((m) => {
    const name = MODIFIER_NAMES[m.trim().toLowerCase()];
    if (!name) throw new Error(T("shortcut.err.modifier", { m }));
    return name;
  });
  let name = keyPart;
  if (keyPart.length > 1) {
    name = KEY_NAMES[keyPart.toLowerCase()];
    if (!name) throw new Error(T("shortcut.err.key", { key: keyPart }));
  }
  const spec = parseSpec([...mods, name].join("+"));
  if (!spec.ctrl && !spec.alt && !spec.meta)
    throw new Error(T("shortcut.err.needModifier"));
  return spec;
}

/** キーの名前（最後の部分）。大文字小文字を問わず、この書き方にそろえる。1 文字は字・数字・記号。 */
const KEY_NAMES: Record<string, string> = {
  enter: "Enter",
  tab: "Tab",
  escape: "Escape",
  esc: "Escape",
  backspace: "Backspace",
  space: "Space",
  arrowleft: "ArrowLeft",
  left: "ArrowLeft",
  arrowright: "ArrowRight",
  right: "ArrowRight",
  arrowup: "ArrowUp",
  up: "ArrowUp",
  arrowdown: "ArrowDown",
  down: "ArrowDown",
  ...Object.fromEntries(
    Array.from({ length: 12 }, (_, i) => [`f${i + 1}`, `F${i + 1}`]),
  ),
};

/** 同じキーに当たるか。+ と = は同じキーで、Shift も見ない（matchSpec と同じ） */
function sameSpec(a: KeySpec, b: KeySpec): boolean {
  const plus = (s: KeySpec) => s.key === "+" || s.key === "=";
  return (
    a.ctrl === b.ctrl &&
    a.alt === b.alt &&
    a.meta === b.meta &&
    (plus(a) ? plus(b) : a.key === b.key && a.shift === b.shift)
  );
}

/**
 * 設定ファイルの Shortcut を受け入れる。読めたものだけを使い、読めなかったものの理由を返す（呼んだ側が Notice に出す。起動は止めない）。
 * 同じキーの既定の Shortcut は、設定のほうが勝つ（既定の Shortcut を消すだけなら command に none）。
 * setBrowserEnabled のあとに呼ぶ（内蔵ブラウザを使わないときの browser.* は、使えるコマンドに入らない）。
 */
export function setUserShortcuts(list: UserShortcut[], mac: boolean): string[] {
  const problems: string[] = [];
  const leaves = leavesByName([...LEADER, ...outsideLeaves()]);
  const out: UserEntry[] = [];
  const leader = parseSpec(shortcutOf(LEADER_SHORTCUT, mac) ?? "Ctrl+Shift+K");
  for (const { key, command, source = 0 } of list) {
    const where = `gui.shortcuts."${key}"`;
    let spec: KeySpec;
    try {
      spec = parseUserKey(key);
    } catch (e) {
      problems.push(`${where}: ${e instanceof Error ? e.message : String(e)}`);
      continue;
    }
    if (sameSpec(spec, leader)) {
      problems.push(`${where}: ${T("shortcut.err.leader")}`);
      continue;
    }
    let entry: UserEntry;
    if (command === "none") {
      entry = { text: key, spec, repeat: false, source };
    } else {
      const leaf = leaves.get(command);
      if (!leaf) {
        problems.push(`${where}: ${T("shortcut.err.noCommand", { command })}`);
        continue;
      }
      entry = {
        text: key,
        spec,
        command: leaf.run,
        repeat: !!leaf.repeat,
        name: command,
        source,
      };
    }
    // 同じキーは、後のファイル（config.local.toml）が勝つ。同じファイルに 2 回書いたら間違い
    const at = out.findIndex((o) => sameSpec(o.spec, spec));
    if (at < 0) out.push(entry);
    else if (out[at].source === source)
      problems.push(`${where}: ${T("shortcut.err.twice")}`);
    else if (out[at].source < source) out[at] = entry;
  }
  userEntries = out;
  shortcutCache.clear();
  return problems;
}

/** 設定の画面（Shortcuts の Dialog）に並べる Shortcut 1 つ。 */
export interface ListedShortcut {
  /** 書いたとおりのキー */
  key: string;
  /** コマンドの名前。既定の Shortcut を消しているだけなら none */
  command: string;
  /** 操作の名前（`?` の一覧と同じ） */
  label: string;
  /** どこで決めたか。無ければ既定の Shortcut */
  source?: number;
}

/** この OS の Shortcut を、既定のものと設定で足したものを合わせて並べる（既定のものが先）。 */
export function listShortcuts(mac: boolean): ListedShortcut[] {
  const leaves = leavesByName([...LEADER, ...outsideLeaves()]);
  const label = (name: string) => leaves.get(name)?.label ?? "";
  // 同じキーが、ブラウザを出している間だけ別の操作になるものは、1 行にまとめる（設定で同じキーを書くと、両方に代わるため）
  const byDefault: { key: string; command: string; label: string }[] = [];
  for (const e of collect([...LEADER, ...outsideLeaves()], mac, [])) {
    const command = commandName(e.command);
    const same = byDefault.find((d) => d.key === e.spec);
    if (same) same.label += ` / ${label(command)}`;
    else byDefault.push({ key: e.spec, command, label: label(command) });
  }
  return [
    ...byDefault.filter(({ key }) => {
      const spec = parseSpec(key);
      return !userEntries.some((u) => sameSpec(u.spec, spec));
    }),
    ...userEntries.map((u) => {
      const was = byDefault.find((d) => sameSpec(parseSpec(d.key), u.spec));
      const name = u.name ?? "none";
      return {
        key: u.text,
        command: name,
        label: u.name ? label(u.name) : (was?.label ?? ""),
        source: u.source,
      };
    }),
  ];
}

/** Shortcut を付けられるコマンドの名前と、操作の名前。 */
export function commandChoices(): { command: string; label: string }[] {
  return [...leavesByName([...LEADER, ...outsideLeaves()])].map(
    ([command, l]) => ({ command, label: l.label }),
  );
}

/**
 * 押したキーを、設定ファイルに書く書き方（"Cmd+Shift+D"）にする。修飾キーだけを押している間は null。
 * Shortcut にできないキー（修飾キーが無い・リーダーと同じ）は、理由を error に入れて返す。
 */
export function writeKey(
  e: KeyLike,
  mac: boolean,
): { key: string; error?: string } | null {
  if (isComposingKey(e) || isModifierOnly(e)) return null;
  const c = e.code ?? "";
  // Option や Shift で字が替わるキーは、物理キーの字で書く（字のまま打てるなら、その字。配列が違うと、物理キーの字とは違う）
  const letter = /^[a-z]$/i.test(e.key)
    ? e.key
    : (/^Key([A-Z])$/.exec(c)?.[1] ?? /^Digit(\d)$/.exec(c)?.[1]);
  // + と = は、Shift の有る無しを見ないので（matchSpec）、= だけで書く
  const plus = !letter && isKey(e, "=");
  const name = plus ? "=" : (letter ?? (c === "Space" ? "Space" : e.key));
  const key = [
    e.metaKey && "Cmd",
    e.ctrlKey && "Ctrl",
    e.altKey && "Alt",
    e.shiftKey && !plus && "Shift",
    name.length === 1 ? name.toUpperCase() : name,
  ]
    .filter(Boolean)
    .join("+");
  let spec: KeySpec;
  try {
    spec = parseUserKey(key);
  } catch (err) {
    return { key, error: err instanceof Error ? err.message : String(err) };
  }
  if (isLeaderKey(e, mac)) return { key, error: T("shortcut.err.leader") };
  // 設定に、同じキーを別の書き方（"ctrl+n"）で書いてあれば、その書き方で書く（2 つに分かれないように）
  const same = userEntries.find((u) => sameSpec(u.spec, spec));
  return { key: same?.text ?? key };
}

// ---- キーの受け方 ----

/** キーを受ける状態。leader は、リーダーに入っているときの木の中の位置（入っていなければ null）。 */
export interface RouterState {
  leader: Path | null;
  /**
   * リーダーを最後のキーで出た直後。そのキーを押しっぱなしにして出る繰り返し（repeat）を、ターミナルに送らないために捨てる。
   * 次の押し直し（repeat でない keydown）か keyup で解く。
   */
  swallow: boolean;
  /** リーダーを Esc で出たとき付く（ほかの出方では付かない）。次にリーダーに入るまで残る。キーの処理（views/main-window/keys.ts）は、リーダーを出たときにだけ読んで、閉じ方を画面のキャラクターに伝える */
  escaped?: boolean;
}

/** リーダーに入っておらず、繰り返しも捨てていない、初めの状態。 */
export const IDLE: RouterState = { leader: null, swallow: false };

/** キーを受けるときの周りの様子。 */
export interface Env {
  mac: boolean;
  /** ダイアログが出ている（リーダーに入らない） */
  dialogOpen: boolean;
  /** リサイズモードの中（リーダーに入らない） */
  resizeMode: boolean;
  /** キーがペインに向いているか、どこにも向いていない（shortcutInPane の Shortcut を受ける条件） */
  inPane: boolean;
  /** 内蔵ブラウザのタブを出している（shortcutInBrowser の Shortcut を受ける条件。リサイズモードの中は受けない） */
  browser?: boolean;
  /** リーダーの木。省くと Main Window のもの（LEADER）。Detached Window は、その Window でできる操作だけの木（detachedLeader）を渡す */
  tree?: Node[];
  /** 偽なら、リーダーを通さない Shortcut を受けない（リーダーのキーだけを受ける）。省くと受ける。Detached Window は、自分の Shortcut の受け方を持つ。Main Window は、設定の画面で Shortcut にするキーを待つ間だけ偽にする */
  shortcuts?: boolean;
}

/** route の結果。consume なら、呼んだ側は preventDefault と stopPropagation をして、ターミナルに送らない。 */
export type Routed =
  | { consume: false; state: RouterState }
  | { consume: true; state: RouterState; run?: Command; repeat?: boolean };

/**
 * キー 1 つをどう受けるか。リーダーに入っていないときは、リーダーのキー・Shortcut に当たるものだけを受け、ほかは一切受けない
 * （shj やシェルにそのまま届く）。リーダーに入っている間は、すべてのキーを受ける（一覧に無いキーは捨てて出る）。
 */
export function route(state: RouterState, e: KeyLike, env: Env): Routed {
  if (state.leader) return inLeader(state, state.leader, e, env);

  if (state.swallow) {
    if (e.repeat) return { consume: true, state };
    state = IDLE;
  }
  if (isComposingKey(e)) return { consume: false, state };

  const canEnter = !env.dialogOpen && !env.resizeMode;
  if (isLeaderKey(e, env.mac)) {
    if (!canEnter) return { consume: false, state };
    return e.repeat
      ? { consume: true, state }
      : { consume: true, state: { leader: [], swallow: false } };
  }
  if (env.shortcuts === false) return { consume: false, state };
  for (const { spec, entry } of shortcuts(env.mac)) {
    if (!matchSpec(e, spec)) continue;
    if (entry.inBrowser && (!env.browser || env.resizeMode)) continue;
    if (entry.inPane && !env.inPane) return { consume: false, state };
    return {
      consume: true,
      state,
      run: entry.command,
      repeat: entry.repeat,
    };
  }
  return { consume: false, state };
}

function inLeader(
  state: RouterState,
  path: Path,
  e: KeyLike,
  env: Env,
): Routed {
  const stay = { consume: true as const, state };
  const out = {
    consume: true as const,
    state: { leader: null, swallow: true },
  };
  if (isModifierOnly(e)) return stay;
  const list = childrenAt(path, env.tree) ?? [];
  const node = nodeFor(list, e);
  const leafNode = node?.type === "leaf" ? node : undefined;
  // 押しっぱなしの繰り返しは、続けて押せる葉のほかは捨てる（出ない。入るときのキーの繰り返しで、すぐ出てしまわないように）
  if (e.repeat && !leafNode?.repeat) return stay;
  if (isLeaderKey(e, env.mac)) return out;
  if (e.key === "Escape")
    return { consume: true, state: { ...out.state, escaped: true } };
  if (e.key === "Backspace" && !e.ctrlKey && !e.metaKey && !e.altKey)
    return path.length === 0
      ? out
      : { consume: true, state: { leader: path.slice(0, -1), swallow: false } };
  if (!node) return out;
  if (node.type === "group")
    return {
      consume: true,
      state: { leader: [...path, node.key], swallow: false },
    };
  return {
    consume: true,
    run: node.run,
    repeat: node.repeat,
    state: node.repeat ? state : out.state,
  };
}

/** keyup：押しっぱなしの繰り返しを捨てるのをやめる。 */
export function afterKeyUp(state: RouterState): RouterState {
  return state.swallow ? { ...state, swallow: false } : state;
}

// ---- 全部のキーの一覧（`?`）----

/** 一覧の 1 行。 */
export interface HelpRow {
  /** リーダーを押してから押すキー（"v" "+ ="）。見出しの行と、木の外の操作（Shortcut だけの操作）の行は [] */
  path: string[];
  label: string;
  group: boolean;
  /** 見出しの行（層の名前か「Shortcuts only」。押すキーは無い） */
  heading?: boolean;
  /** この OS の Shortcut（Cmd+D など）。無ければ undefined */
  shortcut?: string;
  depth: number;
}

/**
 * 木を上から順に平らにした一覧。設定で足した Shortcut は、そのコマンドの最初の行に添える。
 * 案内（menuRows）と同じく、range が同じ葉の並び（`h` `j` `k` `l` など）は 1 行にまとめる（キーは `h|j|k|l`）。
 * まとめた行の Shortcut は、葉ごとの Shortcut に、どのキーのものかを添えて並べる。
 * 1 段目は、層ごとに見出しの行を付けて並べる。
 * 木のあとに、木の外の操作のうち Shortcut（既定か、設定で足したもの）があるものを、見出しの行を付けて並べる
 * （ペインを分ける Cmd+D など。リーダーのあとに押すキーは無いので、path は []）。
 */
export function helpRows(mac: boolean): HelpRow[] {
  const used = new Set<string>();
  const out: HelpRow[] = [];
  let layer: Layer | undefined;
  let nodes: Node[] = [];
  const flush = () => {
    if (layer && nodes.length > 0)
      out.push(
        {
          path: [],
          label: layerTitle(layer),
          group: true,
          heading: true,
          depth: 0,
        },
        ...rowsOf(mac, nodes, [], used),
      );
    nodes = [];
  };
  for (const n of LEADER) {
    if (n.layer !== layer) flush();
    layer = n.layer;
    nodes.push(n);
  }
  flush();
  const outside = outsideLeaves().flatMap((n): HelpRow[] => {
    const shortcut = shortcutsFor(n, mac, used).join(", ");
    return shortcut
      ? [{ path: [], label: n.label, group: false, shortcut, depth: 1 }]
      : [];
  });
  if (outside.length > 0)
    out.push(
      {
        path: [],
        label: T("leader.direct.group"),
        group: true,
        heading: true,
        depth: 0,
      },
      ...outside,
    );
  return out;
}

/**
 * 1 つのノードの Shortcut（この OS のもの）の並び。
 * 設定で同じキーを別のコマンドに割り当てた既定の Shortcut は、もう効かないので出さない。
 * 設定で足した Shortcut は、そのコマンドの最初の 1 回（used に無いとき）だけ、既定の Shortcut のあとに添える。
 */
function shortcutsFor(n: Node, mac: boolean, used: Set<string>): string[] {
  const out: string[] = [];
  const own = n.type === "leaf" ? shortcutOf(n.shortcut, mac) : undefined;
  if (own && !userEntries.some((u) => sameSpec(u.spec, parseSpec(own))))
    out.push(own);
  if (n.type === "leaf") {
    const name = commandName(n.run);
    if (!used.has(name)) {
      used.add(name);
      out.push(
        ...userEntries.filter((u) => u.name === name).map((u) => u.text),
      );
    }
  }
  return out;
}

function rowsOf(
  mac: boolean,
  list: Node[],
  path: string[],
  used: Set<string>,
): HelpRow[] {
  const out: HelpRow[] = [];
  /** いま 1 行にまとめている range（連続する葉だけをまとめる）。Shortcut は 1 つずつ、どのキーのものかを添える */
  let merging: { keys: string; row: HelpRow; shortcuts: string[] } | undefined;
  const flush = () => {
    if (merging)
      merging.row.shortcut = merging.shortcuts.join(", ") || undefined;
    merging = undefined;
  };
  for (const n of list) {
    const shortcuts = shortcutsFor(n, mac, used);
    if (n.type === "leaf" && n.range) {
      if (merging?.keys !== n.range.keys) {
        flush();
        const row: HelpRow = {
          path: [...path, n.range.keys],
          label: n.range.label,
          group: false,
          depth: path.length,
        };
        out.push(row);
        merging = { keys: n.range.keys, row, shortcuts: [] };
      }
      merging.shortcuts.push(...shortcuts.map((s) => `${s} (${nodeKeys(n)})`));
      continue;
    }
    flush();
    out.push({
      path: [...path, nodeKeys(n)],
      label: n.label,
      group: n.type === "group",
      shortcut: shortcuts.join(", ") || undefined,
      depth: path.length,
    });
    if (n.type === "group")
      out.push(...rowsOf(mac, n.children, [...path, n.key], used));
  }
  flush();
  return out;
}

/** リーダーのキー（この OS の書き方）。 */
export function leaderKeyName(mac: boolean): string {
  return shortcutOf(LEADER_SHORTCUT, mac) ?? "";
}

if (import.meta.vitest) {
  const { afterAll, beforeAll, describe, expect, it } = import.meta.vitest;
  const assert: typeof import("vitest").assert = import.meta.vitest.assert;

  const MAC = true;
  const LINUX = false;

  function key(k: string, mods = "", code?: string): KeyLike {
    return {
      key: k,
      code:
        code ??
        (k.length === 1 && /[a-z]/i.test(k) ? `Key${k.toUpperCase()}` : ""),
      ctrlKey: mods.includes("c"),
      shiftKey: mods.includes("s"),
      altKey: mods.includes("a"),
      metaKey: mods.includes("m"),
    };
  }

  const env = (mac: boolean, over: Partial<Env> = {}): Env => ({
    mac,
    dialogOpen: false,
    resizeMode: false,
    inPane: true,
    ...over,
  });

  /** リーダーを押す（この OS のキー）。 */
  const LEADER_KEY = (mac: boolean) =>
    mac ? key("k", "m", "KeyK") : key("K", "cs", "KeyK");

  /** キーを順に押して、動かしたコマンドと、受けなかった（ターミナルに届く）キーの数を返す。 */
  function press(mac: boolean, keys: KeyLike[], e: Partial<Env> = {}) {
    let state: RouterState = IDLE;
    const runs: Command[] = [];
    const passed: KeyLike[] = [];
    for (const k of keys) {
      const r = route(state, k, env(mac, e));
      state = r.state;
      if (!r.consume) passed.push(k);
      else if (r.run) runs.push(r.run);
    }
    return { state, runs, passed };
  }

  function treeLeaves(
    list: Node[],
    path: string[] = [],
  ): { path: string[]; node: Node }[] {
    return list.flatMap((n) => [
      { path: [...path, n.type === "group" ? n.key : n.keys[0]], node: n },
      ...(n.type === "group" ? treeLeaves(n.children, [...path, n.key]) : []),
    ]);
  }

  /** 今使う木の葉とグループと、木の外の葉（Shortcut だけの操作。path は ["(Shortcut だけ)"]）。 */
  function leaves(): { path: string[]; node: Node }[] {
    return [
      ...treeLeaves(LEADER),
      ...outsideLeaves().map((node) => ({ path: ["(Shortcut だけ)"], node })),
    ];
  }

  /** ノードの既定の Shortcut（この OS のもの）。Shortcut を持つのは葉だけ。 */
  const shortcutOn = (node: Node, mac: boolean): string | undefined =>
    node.type === "leaf"
      ? mac
        ? node.shortcut?.mac
        : node.shortcut?.other
      : undefined;

  describe("コマンドの表", () => {
    it("同じ一覧の中で、キーが重ならない", () => {
      const check = (list: Node[], where: string) => {
        const seen = new Set<string>();
        for (const n of list) {
          for (const k of n.type === "group" ? [n.key] : n.keys) {
            expect(seen.has(k), `${where} で ${k} が重なっている`).toBe(false);
            seen.add(k);
          }
          if (n.type === "group") {
            expect(n.children.length > 0, `${n.label} が空`).toBeTruthy();
            check(n.children, `${where} ${n.key}`);
          }
        }
      };
      check(LEADER, "1 段目");
    });

    it("Shortcut は OS ごとに重ならず、リーダーのキーとも重ならない", () => {
      for (const mac of [MAC, LINUX]) {
        const seen = new Map<string, string>();
        seen.set(leaderKeyName(mac), "リーダー");
        for (const { path, node } of leaves()) {
          const s = shortcutOn(node, mac);
          if (!s) continue;
          expect(
            seen.has(s),
            `${s}（${path.join(" ")}）が ${seen.get(s)} と重なっている`,
          ).toBe(false);
          seen.set(s, path.join(" "));
        }
      }
    });

    it("Linux の Shortcut は Ctrl+Shift+字か、何も奪わない Ctrl+=・Ctrl+0・Ctrl+, だけ（Super・Ctrl 単独・Alt は使わない）", () => {
      for (const { node } of leaves()) {
        const s = shortcutOn(node, LINUX);
        if (!s) continue;
        expect(
          /^Ctrl\+Shift\+[A-Z]$/.test(s) ||
            ["Ctrl+=", "Ctrl+0", "Ctrl+,"].includes(s),
          s,
        ).toBeTruthy();
      }
      expect(leaderKeyName(LINUX)).toMatch(/^Ctrl\+Shift\+K$/);
      expect(leaderKeyName(MAC)).toBe("Cmd+K");
    });

    it("キーの定義の、docs/key-design.md の表のとおりの並び（#51 のキーはまだ無い。#93 は場所のキーで、ここには足さない）", () => {
      const rows = helpRows(MAC).map((r) => r.path.join(" "));
      expect(rows).toStrictEqual([
        // 空の行は、層の見出し（Window・Workspace・Tab・App）
        "",
        "b",
        "B",
        "m",
        "g",
        "y",
        "v",
        "v + =",
        "v -",
        "v 0",
        "i",
        "i u",
        "i d",
        "i g",
        "i o",
        "i f",
        "c",
        "c s",
        "c r",
        ",",
        "?",
        "",
        "w",
        "t",
        "n",
        "r",
        "R",
        "",
        "p",
        "f",
        "d",
        "",
        "a",
        "x",
        "x p",
        "x c",
        "x s",
        "x i",
        // 木の外の、Shortcut だけの操作（見出しの行と、Mac で既定の Shortcut がある 5 つ）。リーダーのあとに押すキーは無い
        "",
        "",
        "",
        "",
        "",
        "",
      ]);
    });

    it("旧 d のグループ（DB のタブの操作）は木に無い（#458）。d は Detached Window へ移す・戻す葉（#614）。DB のタブの操作のコマンドは木の外に残り、設定の Shortcut で使える", () => {
      for (const mac of [MAC, LINUX]) {
        for (const k of ["t", "r", "e", "h", "s", "j", "]", "x", "p"]) {
          const r = press(mac, [LEADER_KEY(mac), key("d"), key(k)]);
          expect(r.runs, k).toStrictEqual([{ id: "tab.detach" }]);
          expect(r.state.leader).toBeNull();
        }
      }
      const ids = (list: Node[]): string[] =>
        list.flatMap((n) => (n.type === "leaf" ? [n.run.id] : ids(n.children)));
      const tree = ids(LEADER);
      const outside = outsideLeaves().map((l) => l.run.id);
      for (const id of [
        "db.tree",
        "db.refresh",
        "db.export",
        "db.history",
        "db.view",
        "db.page",
        "db.result",
        "db.closeResult",
        "db.elevate",
        "db.elevateEnd",
      ] as const) {
        expect(tree.includes(id), id).toBe(false);
        expect(outside.includes(id), id).toBe(true);
      }
      // 既定の Shortcut は無いので、`?` の一覧にも出ない
      expect(
        helpRows(MAC).some((r) => r.label === T("leader.db.history")),
      ).toBe(false);
    });

    it("p はペインの Dialog、a はキーを向けているペインの App の Dialog を開く、1 つずつの葉。既定の Shortcut（Cmd+Shift+P / Ctrl+Shift+P）は p だけ", () => {
      for (const [k, id, shortcut] of [
        ["p", "tab.panes", { mac: "Cmd+Shift+P", other: "Ctrl+Shift+P" }],
        ["a", "app.window", undefined],
      ] as const) {
        const n = LEADER.find((x) => x.type === "leaf" && x.keys.includes(k));
        assert(n && n.type === "leaf");
        expect(n.run).toStrictEqual({ id });
        expect(n.shortcut).toStrictEqual(shortcut);
        expect(childrenAt([k])).toBeUndefined();
        for (const mac of [MAC, LINUX]) {
          const r = press(mac, [LEADER_KEY(mac), key(k)]);
          expect(r.runs).toStrictEqual([{ id }]);
          expect(r.state.leader).toBeNull();
        }
      }
    });

    it("1 段目のキーは、どれも層を持ち、層ごとに続けて並ぶ", () => {
      const keysOf = (n: Node) => (n.type === "group" ? n.key : n.keys[0]);
      const layers = new Map<string | undefined, string[]>();
      for (const n of LEADER)
        layers.set(n.layer, [...(layers.get(n.layer) ?? []), keysOf(n)]);
      expect([...layers]).toStrictEqual([
        ["window", ["b", "B", "m", "g", "y", "v", "i", "c", ",", "?"]],
        ["workspace", ["w", "t", "n", "r", "R"]],
        ["tab", ["p", "f", "d"]],
        ["app", ["a", "x"]],
      ]);
      expect(
        LEADER.map((n) => n.layer).filter((l, i, all) => l !== all[i - 1]),
      ).toStrictEqual(["window", "workspace", "tab", "app"]);
    });

    it("案内と `?` の一覧は、層が替わる所に見出しを出す", () => {
      const titles = ["Window", "Workspace", "Tab", "App"];
      const rows = menuRows([], LINUX);
      expect(
        rows.flatMap((r) => (r.heading ? [[r.heading, r.keys]] : [])),
      ).toStrictEqual([
        ["Window", "b"],
        ["Workspace", "w"],
        ["Tab", "p"],
        ["App", "a"],
      ]);
      // 一段下の一覧には、見出しは無い
      expect(menuRows(["x"], LINUX).every((r) => !r.heading)).toBeTruthy();
      const help = helpRows(LINUX).filter((r) => r.heading);
      expect(help.map((r) => r.label).slice(0, 4)).toStrictEqual(titles);
      expect(help.every((r) => r.path.length === 0)).toBeTruthy();
    });

    it("Dialog の無い App では、案内に a を出さず、App の見出しは次の行に付く", () => {
      const rows = menuRows([], LINUX, LEADER, (c) => c.id === "app.window");
      expect(rows.some((r) => r.keys === "a")).toBe(false);
      expect(rows.find((r) => r.keys === "x")?.heading).toBe("App");
    });

    it("表示の大きさの Shortcut は、ブラウザを出している間はページに、ほかでは画面全体に効く。リーダーの v はいつも画面全体", () => {
      for (const [mac, k] of [
        [MAC, key("=", "m", "Equal")],
        [LINUX, key("=", "c", "Equal")],
      ] as const) {
        expect(press(mac, [k]).runs).toStrictEqual([
          { id: "scale", arg: "in" },
        ]);
        setBrowserEnabled(true);
        try {
          expect(press(mac, [k], { browser: true }).runs).toStrictEqual([
            { id: "browser.zoomIn" },
          ]);
          expect(
            press(mac, [LEADER_KEY(mac), key("v"), key("-")], { browser: true })
              .runs,
          ).toStrictEqual([{ id: "scale", arg: "out" }]);
        } finally {
          setBrowserEnabled(false);
        }
      }
    });

    it("ペイン 1 つずつの操作は木に無い（ペインの Dialog がする）。h j k l も木に無い（#597 で外した）", () => {
      for (const mac of [MAC, LINUX]) {
        // Cmd+Shift+P / Ctrl+Shift+P は、ペインの Dialog を直接開く（#597）。ターミナルには届かない
        const P = mac ? key("P", "ms", "KeyP") : key("P", "cs", "KeyP");
        const direct = press(mac, [P]);
        expect(direct.runs).toStrictEqual([{ id: "tab.panes" }]);
        expect(direct.passed.length).toBe(0);
      }
      const ids = (list: Node[]): string[] =>
        list.flatMap((n) => (n.type === "leaf" ? [n.run.id] : ids(n.children)));
      const inTree = new Set(ids(LEADER));
      for (const id of [
        "pane.split",
        "pane.swap",
        "pane.close",
        "pane.zoom",
        "pane.resize",
      ])
        expect(inTree.has(id as Command["id"]), id).toBe(false);
      // 隣のペインへ移る h j k l は木に無い（#597）
      expect(inTree.has("pane.focus")).toBe(false);
    });

    it("木の外の操作のうち Shortcut があるものは、`?` の一覧の最後に、見出しの行を付けて並ぶ", () => {
      const tail = (mac: boolean) => {
        const rows = helpRows(mac);
        const at = rows.findIndex((r) => r.label === T("leader.direct.group"));
        return rows.slice(at).map((r) => [r.label, r.shortcut ?? "", r.group]);
      };
      expect(tail(MAC)).toStrictEqual([
        [T("leader.direct.group"), "", true],
        [T("leader.pane.split.right"), "Cmd+D", false],
        [T("leader.pane.split.down"), "Cmd+Shift+D", false],
        [T("leader.pane.close"), "Cmd+W", false],
        [T("leader.pane.zoom"), "Cmd+Shift+Enter", false],
        [T("leader.pane.resize"), "Cmd+R", false],
      ]);
      // Linux には、ペインを閉じる Shortcut が無い（行も出ない）
      expect(tail(LINUX)).toStrictEqual([
        [T("leader.direct.group"), "", true],
        [T("leader.pane.split.right"), "Ctrl+Shift+D", false],
        [T("leader.pane.split.down"), "Ctrl+Shift+E", false],
        [T("leader.pane.zoom"), "Ctrl+Shift+M", false],
        [T("leader.pane.resize"), "Ctrl+Shift+R", false],
      ]);
    });

    it("w はグループではなく、Workspace switcher を開く 1 つの葉（#296）。その下にほかの操作は無く、Cmd+1〜9 も無い", () => {
      const w = LEADER.find((n) => n.type === "leaf" && n.keys.includes("w"));
      assert(w && w.type === "leaf");
      expect(w.run).toStrictEqual({ id: "workspace.switch" });
      expect(w.shortcut).toStrictEqual({
        mac: "Cmd+Shift+W",
        other: "Ctrl+Shift+W",
      });
      expect(childrenAt(["w"])).toBeUndefined();
      for (const mac of [MAC, LINUX])
        expect(
          helpRows(mac).some((r) => r.shortcut && /\+[1-9]$/.test(r.shortcut)),
        ).toBe(false);
    });
  });

  describe("リーダー", () => {
    for (const mac of [MAC, LINUX]) {
      const L = LEADER_KEY(mac);
      const os = mac ? "Mac" : "Linux";

      it(`${os}：リーダーを押すと入り、次のキーで動き、行ったら出る`, () => {
        const r = press(mac, [L, key("x"), key("p")]);
        expect(r.runs).toStrictEqual([{ id: "proxy.panel" }]);
        expect(r.state.leader).toBeNull();
        expect(r.passed).toStrictEqual([]);
      });

      it(`${os}：グループに入ると、案内の位置が一段下がる`, () => {
        expect(press(mac, [L]).state.leader).toStrictEqual([]);
        expect(press(mac, [L, key("x")]).state.leader).toStrictEqual(["x"]);
        // w と t はグループではなく、Dialog を開く葉（入った先は無く、リーダーを出る）。t は右のタブの列にキーを置いて開く（#454）
        const w = press(mac, [L, key("w")]);
        expect(w.runs).toStrictEqual([{ id: "workspace.switch" }]);
        expect(w.state.leader).toBeNull();
        const t = press(mac, [L, key("t")]);
        expect(t.runs).toStrictEqual([{ id: "workspace.switch", arg: "tab" }]);
        expect(t.state.leader).toBeNull();
      });

      it(`${os}：続けて押せる葉は、行ってもリーダーを出ない`, () => {
        const r = press(mac, [L, key("v"), key("-"), key("-")]);
        expect(r.runs).toStrictEqual([
          { id: "scale", arg: "out" },
          { id: "scale", arg: "out" },
        ]);
        expect(r.state.leader).toStrictEqual(["v"]);
        // 続けて押せない葉は出る
        expect(press(mac, [L, key("y")]).state.leader).toBeNull();
      });

      it(`${os}：Esc で出る。Backspace は一段戻り、一番上では出る`, () => {
        expect(press(mac, [L, key("Escape")]).state.leader).toBeNull();
        expect(
          press(mac, [L, key("x"), key("Backspace")]).state.leader,
        ).toStrictEqual([]);
        expect(press(mac, [L, key("Backspace")]).state.leader).toBeNull();
      });

      it(`${os}：リーダーのキーをもう 1 度押しても出る`, () => {
        expect(press(mac, [L, L]).state.leader).toBeNull();
        expect(press(mac, [L, key("x"), L]).state.leader).toBeNull();
      });

      it(`${os}：一覧に無いキーは捨てて（ターミナルに送らない）出る`, () => {
        const r = press(mac, [L, key("q")]);
        expect(r.state.leader).toBeNull();
        expect(r.runs).toStrictEqual([]);
        expect(r.passed).toStrictEqual([]);
        // 出たあとのキーは、いつもどおりターミナルに届く
        expect(press(mac, [L, key("q"), key("q")]).passed.length).toStrictEqual(
          1,
        );
      });

      it(`${os}：修飾キーだけを押しても出ない（Shift を押して ? を打てる）`, () => {
        const r = press(mac, [L, key("Shift", "s"), key("?", "s", "Slash")]);
        expect(r.runs).toStrictEqual([{ id: "help.keys" }]);
      });

      it(`${os}：Ctrl・Cmd・Option を押した字は一覧のキーに当たらない`, () => {
        expect(press(mac, [L, key("h", "c")]).runs).toStrictEqual([]);
        expect(press(mac, [L, key("h", "m")]).runs).toStrictEqual([]);
        expect(press(mac, [L, key("h", "a")]).runs).toStrictEqual([]);
      });

      it(`${os}：変換中・ダイアログ・リサイズモードの中では入らない`, () => {
        expect(
          press(mac, [{ ...L, isComposing: true }]).state.leader,
        ).toStrictEqual(null);
        // 変換を確定する Enter が keyCode 229 で来たときと同じ見分け方（ime.ts の isComposingKey）
        expect(press(mac, [{ ...L, keyCode: 229 }]).state.leader).toStrictEqual(
          null,
        );
        const d = press(mac, [L], { dialogOpen: true });
        expect(d.state.leader).toBeNull();
        expect(d.passed.length).toBe(1);
        expect(press(mac, [L], { resizeMode: true }).state.leader).toBeNull();
      });

      it(`${os}：入るキーの押しっぱなしの繰り返しで、出てしまわない`, () => {
        const r = press(mac, [L, { ...L, repeat: true }, key("y")]);
        expect(r.runs).toStrictEqual([{ id: "clipboard.history" }]);
      });

      it(`${os}：最後のキーを押しっぱなしにした繰り返しは、ターミナルに送らない。離すと解ける`, () => {
        let s: RouterState = IDLE;
        for (const k of [L, key("q")]) s = route(s, k, env(mac)).state;
        // L のあとは [] の位置なので q は一覧に無い。出て、swallow になる
        const rep = route(s, { ...key("q"), repeat: true }, env(mac));
        expect(rep.consume).toBe(true);
        const up = afterKeyUp(rep.state);
        expect(route(up, key("q"), env(mac)).consume).toBe(false);
        // 押し直せば（repeat でない）、keyup が無くても解ける
        expect(route(rep.state, key("q"), env(mac)).consume).toBe(false);
      });
    }

    it("Cmd+Shift+W / Ctrl+Shift+W は、リーダーを通さずに Workspace switcher を開く。グループに 1 回で入る Shortcut は無い（#457）", () => {
      expect(press(MAC, [key("W", "ms", "KeyW")]).runs).toStrictEqual([
        { id: "workspace.switch" },
      ]);
      const r = press(LINUX, [key("W", "cs", "KeyW")]);
      expect(r.runs).toStrictEqual([{ id: "workspace.switch" }]);
      // Shortcut では、リーダーに入らない
      expect(r.state.leader).toBeNull();
    });

    it("Mac の Cmd+K は Linux では、Linux の Ctrl+Shift+K は Mac ではリーダーに入らない", () => {
      expect(press(LINUX, [LEADER_KEY(MAC)]).state.leader).toBeNull();
      expect(press(MAC, [LEADER_KEY(LINUX)]).state.leader).toBeNull();
    });
  });

  describe("リーダーを押したとき以外は、キーがターミナル（shj やシェル）に届く", () => {
    // shijimi-editor の README の「Keys」にあるキーと、シェルでよく使うキー（docs/key-design.md の 8 章）。
    const shjKeys: [string, KeyLike][] = [
      ["Space", key(" ", "", "Space")],
      ["Space（Shift）", key(" ", "s", "Space")],
      [":", key(":", "s", "Semicolon")],
      ["F1", key("F1")],
      ["Ctrl+K", key("k", "c", "KeyK")],
      ["Ctrl+P", key("p", "c", "KeyP")],
      ["Ctrl+B", key("b", "c", "KeyB")],
      ["Ctrl+E", key("e", "c", "KeyE")],
      ["Ctrl+G", key("g", "c", "KeyG")],
      ["Ctrl+`", key("`", "c", "Backquote")],
      ["Ctrl+J", key("j", "c", "KeyJ")],
      ["Ctrl+S", key("s", "c", "KeyS")],
      ["Ctrl+W", key("w", "c", "KeyW")],
      ["Ctrl+Tab", key("Tab", "c")],
      ["Ctrl+\\", key("\\", "c", "Backslash")],
      ["Ctrl+1", key("1", "c", "Digit1")],
      ["Ctrl+2", key("2", "c", "Digit2")],
      ["Ctrl+Q", key("q", "c", "KeyQ")],
      ["Alt+R", key("r", "a", "KeyR")],
      ["Alt+A", key("a", "a", "KeyA")],
      ["Alt+I", key("i", "a", "KeyI")],
      ["Alt+C", key("c", "a", "KeyC")],
      ["Alt+←", key("ArrowLeft", "a")],
      ["Alt+→", key("ArrowRight", "a")],
      ["Ctrl+Alt+D", key("d", "ca", "KeyD")],
      ["Ctrl+Alt+U", key("u", "ca", "KeyU")],
      ["Ctrl+O", key("o", "c", "KeyO")],
      ["Ctrl+I", key("i", "c", "KeyI")],
      ["Ctrl+C", key("c", "c", "KeyC")],
      ["Ctrl+X", key("x", "c", "KeyX")],
      ["Ctrl+Z", key("z", "c", "KeyZ")],
      ["Ctrl+F", key("f", "c", "KeyF")],
      ["Ctrl+D", key("d", "c", "KeyD")],
      ["Ctrl+R", key("r", "c", "KeyR")],
      ["Ctrl+H", key("h", "c", "KeyH")],
      ["Ctrl+M", key("m", "c", "KeyM")],
      ["Ctrl+Shift+←（選択）", key("ArrowLeft", "cs")],
      ["Ctrl+Shift+→（選択）", key("ArrowRight", "cs")],
      ["Ctrl+Shift+↑", key("ArrowUp", "cs")],
      ["Ctrl+Shift+↓", key("ArrowDown", "cs")],
      ["Ctrl+Shift+Home", key("Home", "cs")],
      ["Ctrl+Shift+End", key("End", "cs")],
      ["Ctrl+Shift+Z（やり直し）", key("Z", "cs", "KeyZ")],
      ["Ctrl+_", key("_", "cs", "Minus")],
      ["Ctrl+/", key("/", "c", "Slash")],
      ["Ctrl+-（Linux で消した）", key("-", "c", "Minus")],
      ["Ctrl+Shift+V（貼り付け）", key("V", "cs", "KeyV")],
      ["Ctrl+Shift+C（コピー）", key("C", "cs", "KeyC")],
      ["Cmd+Option+←（Mac で消した）", key("ArrowLeft", "ma")],
      ["Cmd+Option+→", key("ArrowRight", "ma")],
      ["Esc", key("Escape")],
      ["Backspace", key("Backspace")],
      ["Tab", key("Tab")],
      ["h", key("h")],
      ["j", key("j")],
      ["k", key("k")],
      ["l", key("l")],
      ["?", key("?", "s", "Slash")],
      ["+", key("+", "s", "Equal")],
      ["Enter", key("Enter")],
    ];

    for (const mac of [MAC, LINUX]) {
      for (const [name, k] of shjKeys) {
        // Linux の Ctrl+Shift+矢印など、Mac でも Ctrl のキーはそのまま届く。Mac で Cmd を含むものだけは別に確かめる
        if (!mac && k.metaKey) continue;
        it(`${mac ? "Mac" : "Linux"}：${name}`, () => {
          const r = press(mac, [k]);
          expect(r.passed.length, "受けてはいけない").toBe(1);
          expect(r.runs).toStrictEqual([]);
          expect(r.state.leader).toBeNull();
        });
      }
    }

    it("リーダーを出たあと（Esc・行った後）は、また届く", () => {
      for (const mac of [MAC, LINUX]) {
        const L = LEADER_KEY(mac);
        const r = press(mac, [
          L,
          key("Escape"),
          key(" ", "", "Space"),
          key("h"),
        ]);
        expect(r.passed.length).toBe(2);
      }
    });

    it("リーダーに入っている間だけ、字をリーダーが受ける", () => {
      const L = LEADER_KEY(LINUX);
      const r = press(LINUX, [key("h"), L, key("h"), key("h")]);
      // 1 つ目の h はターミナルへ。L のあとの h は葉に当たらない（#597 で外した）ので、何も動かさずリーダーを出て、次の h はターミナルへ
      expect(r.passed.length).toBe(2);
      expect(r.runs.length).toBe(0);
    });
  });

  describe("Shortcut（リーダーを通さずに 1 回で押せるキー）", () => {
    const cmd = (mac: boolean, k: KeyLike) => shortcutCommand(k, mac);

    it("Mac は Cmd のキー", () => {
      expect(cmd(MAC, key("d", "m", "KeyD"))).toStrictEqual({
        id: "pane.split",
        arg: "right",
      });
      expect(cmd(MAC, key("D", "ms", "KeyD"))).toStrictEqual({
        id: "pane.split",
        arg: "down",
      });
      expect(cmd(MAC, key("Enter", "ms"))).toStrictEqual({ id: "pane.zoom" });
      expect(cmd(MAC, key("r", "m", "KeyR"))).toStrictEqual({
        id: "pane.resize",
      });
      expect(cmd(MAC, key("H", "ms", "KeyH"))).toStrictEqual({
        id: "clipboard.history",
      });
      expect(cmd(MAC, key("w", "m", "KeyW"))).toStrictEqual({
        id: "pane.close",
      });
      // Cmd+1〜9 は無い（ワークスペースは、リーダーの w の Workspace switcher で選ぶ。#296）
      expect(cmd(MAC, key("1", "m", "Digit1"))).toBeNull();
      expect(cmd(MAC, key("9", "m", "Digit9"))).toBeNull();
      expect(cmd(MAC, key("0", "m", "Digit0")) !== null).toBe(true);
    });

    it("Mac は表示の大きさの Cmd = + - 0。Shift 付きの + も受ける", () => {
      expect(cmd(MAC, key("=", "m", "Equal"))).toStrictEqual({
        id: "scale",
        arg: "in",
      });
      expect(cmd(MAC, key("+", "ms", "Equal"))).toStrictEqual({
        id: "scale",
        arg: "in",
      });
      expect(cmd(MAC, key("-", "m", "Minus"))).toStrictEqual({
        id: "scale",
        arg: "out",
      });
      expect(cmd(MAC, key("0", "m", "Digit0"))).toStrictEqual({
        id: "scale",
        arg: "reset",
      });
      expect(cmd(MAC, key("_", "ms", "Minus"))).toBeNull();
    });

    it("Linux は Ctrl+Shift+字。表示の大きさは Ctrl+= と Ctrl+0 だけで、Ctrl+- は無い", () => {
      expect(cmd(LINUX, key("D", "cs", "KeyD"))).toStrictEqual({
        id: "pane.split",
        arg: "right",
      });
      expect(cmd(LINUX, key("E", "cs", "KeyE"))).toStrictEqual({
        id: "pane.split",
        arg: "down",
      });
      expect(cmd(LINUX, key("M", "cs", "KeyM"))).toStrictEqual({
        id: "pane.zoom",
      });
      expect(cmd(LINUX, key("R", "cs", "KeyR"))).toStrictEqual({
        id: "pane.resize",
      });
      expect(cmd(LINUX, key("H", "cs", "KeyH"))).toStrictEqual({
        id: "clipboard.history",
      });
      expect(cmd(LINUX, key("=", "c", "Equal"))).toStrictEqual({
        id: "scale",
        arg: "in",
      });
      expect(cmd(LINUX, key("+", "cs", "Equal"))).toStrictEqual({
        id: "scale",
        arg: "in",
      });
      expect(cmd(LINUX, key("0", "c", "Digit0"))).toStrictEqual({
        id: "scale",
        arg: "reset",
      });
      expect(cmd(LINUX, key("-", "c", "Minus"))).toBeNull();
    });

    it("消したキー：Mac の Ctrl+Shift+M、Cmd+Option+矢印、Linux の Ctrl+Shift+矢印・Ctrl+-、Linux の Cmd+W と Ctrl+数字", () => {
      expect(cmd(MAC, key("M", "cs", "KeyM"))).toBeNull();
      expect(cmd(MAC, key("ArrowLeft", "ma"))).toBeNull();
      expect(cmd(MAC, key("ArrowLeft", "cs"))).toBeNull();
      expect(cmd(LINUX, key("ArrowLeft", "cs"))).toBeNull();
      expect(cmd(LINUX, key("-", "c", "Minus"))).toBeNull();
      expect(cmd(LINUX, key("w", "m", "KeyW"))).toBeNull();
      expect(cmd(LINUX, key("W", "cs", "KeyW"))).toStrictEqual({
        id: "workspace.switch",
      });
      expect(cmd(LINUX, key("1", "c", "Digit1"))).toBeNull();
      expect(cmd(LINUX, key("1", "a", "Digit1"))).toBeNull();
    });

    it("route：Shortcut は受けて、コマンドを返す。押しっぱなしの繰り返しは、表示の大きさの + と - だけ", () => {
      const s = IDLE;
      const k = { ...key("d", "m", "KeyD"), repeat: true };
      const r = route(s, k, env(MAC));
      expect(r.consume).toBe(true);
      expect(r.consume && r.repeat).toStrictEqual(false);
      const big = route(
        s,
        { ...key("=", "m", "Equal"), repeat: true },
        env(MAC),
      );
      expect(big.consume && big.repeat).toStrictEqual(true);
    });

    it("Cmd+W は、キーがペインにも向いていない所（入力欄など）では受けない", () => {
      const k = key("w", "m", "KeyW");
      expect(route(IDLE, k, env(MAC, { inPane: true })).consume).toBe(true);
      expect(route(IDLE, k, env(MAC, { inPane: false })).consume).toBe(false);
    });

    it("リサイズモードの中でも、Cmd+R（出る）は受ける", () => {
      const r = route(
        IDLE,
        key("r", "m", "KeyR"),
        env(MAC, { resizeMode: true }),
      );
      expect(r.consume && r.run).toStrictEqual({ id: "pane.resize" });
    });

    it("かな漢字変換中は受けない", () => {
      const k = { ...key("d", "m", "KeyD"), isComposing: true };
      expect(route(IDLE, k, env(MAC)).consume).toBe(false);
    });
  });

  describe("案内の一覧（`?`）", () => {
    it("Shortcut は、この OS のものだけを出す", () => {
      const mac = helpRows(MAC);
      const lin = helpRows(LINUX);
      const split = T("leader.pane.split.down");
      expect(mac.find((r) => r.label === split)?.shortcut).toBe("Cmd+Shift+D");
      expect(lin.find((r) => r.label === split)?.shortcut).toBe("Ctrl+Shift+E");
      // ペインを閉じる Shortcut は Mac だけ（Linux には行も無い）
      const close = T("leader.pane.close");
      expect(mac.find((r) => r.label === close)?.shortcut).toBe("Cmd+W");
      expect(lin.find((r) => r.label === close)).toBeUndefined();
      expect(
        lin.find((r) => r.path.join(" ") === "v -")?.shortcut,
      ).toBeUndefined();
      expect(mac.find((r) => r.path.join(" ") === "w")?.shortcut).toBe(
        "Cmd+Shift+W",
      );
    });

    it("案内に出るキーは、すべて実際に受ける（表から作るので、ずれない）", () => {
      const L = LEADER_KEY(MAC);
      for (const { path, node } of treeLeaves(LEADER)) {
        if (node.type !== "leaf") continue;
        const first = node.keys[0];
        // 葉の最初のキーで動くか。`+` と大文字は Shift を伴う
        const press1 = (k: string): KeyLike =>
          k === "?" || k === "+" || /^[A-Z]$/.test(k) ? key(k, "s") : key(k);
        const seq = [
          L,
          ...path.slice(0, -1).map((k) => press1(k)),
          press1(first),
        ];
        const r = press(MAC, seq);
        expect(r.runs, path.join(" ")).toStrictEqual([node.run]);
      }
    });
  });

  describe("keyspec", () => {
    it("Shortcut の書き方を読み、修飾キーが多くても少なくても当たらない", () => {
      const s = parseSpec("Cmd+Shift+D");
      expect(matchSpec(key("D", "ms", "KeyD"), s)).toBe(true);
      expect(matchSpec(key("d", "m", "KeyD"), s)).toBe(false);
      expect(matchSpec(key("D", "mas", "KeyD"), s)).toBe(false);
      expect(matchSpec(key("D", "cms", "KeyD"), s)).toBe(false);
      expect(() => parseSpec("Super+K")).toThrow();
    });
  });

  describe("リーダーの中の字の当たり方", () => {
    const L = LEADER_KEY(LINUX);

    it("打った字（key）で探す。AZERTY の q（物理キーは KeyA）は、a の葉に当たらない", () => {
      const r = press(LINUX, [L, key("q", "", "KeyA")]);
      expect(r.runs).toStrictEqual([]);
      expect(r.state.leader).toBeNull();
      // 同じ配列で、字が a なら（物理キーは KeyQ）a の葉
      expect(press(LINUX, [L, key("a", "", "KeyQ")]).runs).toStrictEqual([
        { id: "app.window" },
      ]);
    });

    it("かな漢字変換中など、字が分からないときだけ、物理キーで探す", () => {
      const ime = (code: string): KeyLike => ({
        ...key("Process", "", code),
        isComposing: true,
      });
      expect(press(LINUX, [L, key("i"), ime("KeyD")]).runs).toStrictEqual([
        { id: "notice.dismiss" },
      ]);
      expect(press(LINUX, [L, ime("Digit1")]).runs).toStrictEqual([]);
    });
  });

  describe("リーダーの案内（menuRows）", () => {
    const keysOf = (path: string[], mac: boolean) =>
      menuRows(path, mac).map((r) => r.keys);

    it("Mac では表示の大きさのグループ（v）を案内に出さず、Linux では出す", () => {
      expect(keysOf([], MAC).includes("v")).toBe(false);
      expect(keysOf([], LINUX).includes("v")).toBe(true);
    });

    it("v の中の案内は、Linux では + - 0 の 3 行", () => {
      expect(
        menuRows(["v"], LINUX).map((r) => [r.keys, r.label]),
      ).toStrictEqual([
        ["+ =", T("leader.scale.in")],
        ["-", T("leader.scale.out")],
        ["0", T("leader.scale.reset")],
      ]);
    });

    it("`?` の一覧（helpRows）には、どの OS でも v の 3 つが載る", () => {
      for (const mac of [MAC, LINUX]) {
        const paths = helpRows(mac).map((r) => r.path.join(" "));
        for (const p of ["v", "v + =", "v -", "v 0"])
          expect(
            paths.includes(p),
            `${mac ? "Mac" : "Linux"} に ${p}`,
          ).toBeTruthy();
      }
    });

    it("t は、案内の板を持たない葉（#454）。旧 t の下のキーは、木にも `?` の一覧にも無い", () => {
      expect(childrenAt(["t"])).toBeUndefined();
      expect(
        helpRows(LINUX).some((r) => r.path[0] === "t" && r.path.length > 1),
      ).toBe(false);
    });

    it("Notice は i のグループ（#456）。a は無く、新しい版に更新する u がある。n の下には無い", () => {
      expect(keysOf(["i"], MAC)).toStrictEqual(["u", "d", "g", "o", "f"]);
      expect(childrenAt(["n"])).toBeUndefined();
      for (const mac of [MAC, LINUX]) {
        // 旧 n u は、Notice の操作を動かさない（n で空のタブを作ってリーダーを出るので、u はリーダーでは受けない）
        expect(
          press(mac, [LEADER_KEY(mac), key("n"), key("u")]).runs,
        ).toStrictEqual([{ id: "tab.create" }]);
        expect(
          press(mac, [LEADER_KEY(mac), key("i"), key("u")]).runs,
        ).toStrictEqual([{ id: "notice.update" }]);
      }
    });

    it("n は、空のタブを作る葉（種類は、空のタブの中で選ぶ）。種類ごとの作るキー（旧 o n・o N・d n）は木に無い", () => {
      for (const mac of [MAC, LINUX]) {
        const r = press(mac, [LEADER_KEY(mac), key("n")]);
        expect(r.runs).toStrictEqual([{ id: "tab.create" }]);
        expect(r.state.leader).toBeNull();
        // d は葉（#614）。押すと動いてリーダーを出る
        const d = press(mac, [LEADER_KEY(mac), key("d"), key("n")]);
        expect(d.runs).toStrictEqual([{ id: "tab.detach" }]);
        expect(d.state.leader).toBeNull();
      }
      const ids = (list: Node[]): string[] =>
        list.flatMap((n) => (n.type === "leaf" ? [n.run.id] : ids(n.children)));
      for (const id of [
        "browser.new",
        "browser.incognito",
        "db.open",
        "tab.new",
      ])
        expect(ids(LEADER).includes(id), id).toBe(false);
    });

    it("リーダーの 1 段目に h j k l は無い（#597）。Tab も無い", () => {
      const rows = (path: string[]) =>
        menuRows(path, LINUX).map((r) => [r.keys, r.label]);
      expect(!rows([]).some((r) => r[0] === "Tab")).toBeTruthy();
      for (const k of ["h", "j", "k", "l"])
        expect(press(LINUX, [LEADER_KEY(LINUX), key(k)]).runs.length, k).toBe(
          0,
        );
      // 旧 p のグループ（分ける・入れ替える向き）は無い（#457）
      expect(rows(["p"])).toStrictEqual([]);
    });

    it("`?` の一覧でも、向きと番号の同種の操作は 1 行にまとまり、Shortcut はどのキーのものかを添えて残る。押したときの動きは葉ごとで変わらない", () => {
      const rows = helpRows(MAC);
      const paths = rows.map((r) => r.path.join(" "));
      expect(!paths.includes("h|j|k|l")).toBeTruthy();
      for (const k of ["h", "j", "k", "l"])
        expect(!paths.includes(k), k).toBeTruthy();
      // 番号指定（1–9）の行は、#454 で t の下から無くなり、木のどこにも無い
      expect(!paths.some((p) => /(^| )[1-9]$/.test(p))).toBeTruthy();
      // 案内（menuRows）と一覧（helpRows）で、まとめる行は同じ
      for (const p of [[], ["x"]]) {
        const menu = menuRows(p, MAC)
          .filter((r) => !r.group && /[|]/.test(r.keys))
          .map((r) => [...p, r.keys].join(" "));
        for (const m of menu) expect(paths.includes(m), m).toBeTruthy();
      }
      expect(press(LINUX, [LEADER_KEY(LINUX), key("Tab")]).runs.length).toBe(0);
    });

    it("t は、Workspace switcher を、右のタブの列にキーを置いて開く葉（#454）。後に押したキーは、リーダーでは受けない", () => {
      const r = press(LINUX, [LEADER_KEY(LINUX), key("t")]);
      expect(r.runs).toStrictEqual([{ id: "workspace.switch", arg: "tab" }]);
      expect(r.state.leader).toBeNull();
      // リーダーを出たあとの n は、リーダーの葉には当たらない（Dialog の中のキーとして扱われる）
      expect(
        press(LINUX, [LEADER_KEY(LINUX), key("t"), key("n")]).runs,
      ).toStrictEqual([{ id: "workspace.switch", arg: "tab" }]);
    });

    it("m は、グループではなくマシンのダイアログを開く葉（中の操作はダイアログのキー）", () => {
      const r = press(LINUX, [LEADER_KEY(LINUX), key("m")]);
      expect(r.runs).toStrictEqual([{ id: "machine.dialog" }]);
      expect(r.state.leader).toBeNull();
      expect(keysOf([], MAC).includes("m")).toBe(true);
    });
  });

  describe("リーダーの閉じ方（キャラクターが案内を押していくかの見分け）", () => {
    for (const [os, mac] of [
      ["mac", true],
      ["linux", false],
    ] as const) {
      const L = LEADER_KEY(mac);
      it(`${os}：Esc で出たときだけ escaped が付く`, () => {
        expect(press(mac, [L, key("Escape")]).state.escaped).toBe(true);
        expect(press(mac, [L, key("x"), key("Escape")]).state.escaped).toBe(
          true,
        );
      });
      it(`${os}：リーダーのキー・Backspace・一覧に無いキー・操作の実行で出たときは付かない`, () => {
        expect(press(mac, [L, L]).state.escaped).not.toBe(true);
        expect(press(mac, [L, key("Backspace")]).state.escaped).not.toBe(true);
        expect(press(mac, [L, key("F13")]).state.escaped).not.toBe(true);
        expect(press(mac, [L, key("y")]).state.escaped).not.toBe(true);
      });
    }
  });

  describe("内蔵ブラウザ（#202。設定で有効にしたときだけ）", () => {
    /** 木の外の、ブラウザのコマンドの id（並べた順） */
    const browserIds = () =>
      outsideLeaves()
        .filter((n) => n.run.id.startsWith("browser."))
        .map((n) => n.run.id);

    it("有効にしていなければ、ブラウザのコマンドは Shortcut にも `?` の一覧にも無く、設定の Shortcut にも書けない", () => {
      setBrowserEnabled(false);
      expect(browserIds()).toStrictEqual([]);
      expect(
        !helpRows(MAC).some((r) => r.label === T("leader.browser.reload")),
      ).toBeTruthy();
      // Cmd+R はリサイズモードのまま
      expect(
        press(MAC, [key("r", "m", "KeyR")], { browser: true }).runs,
      ).toStrictEqual([{ id: "pane.resize" }]);
      expect(
        setUserShortcuts([{ key: "Ctrl+Alt+B", command: "browser.back" }], MAC),
      ).toStrictEqual([
        `gui.shortcuts."Ctrl+Alt+B": ${T("shortcut.err.noCommand", { command: "browser.back" })}`,
      ]);
      setUserShortcuts([], MAC);
    });

    it("リーダーの o のグループは無い（#459。ページへの操作は、リーダーの a で開くブラウザのタブの Dialog の中のキー）", () => {
      for (const on of [false, true]) {
        setBrowserEnabled(on);
        expect(childrenAt(["o"])).toBeUndefined();
        expect(!helpRows(MAC).some((r) => r.path[0] === "o")).toBeTruthy();
        expect(!menuRows([], MAC).some((r) => r.keys === "o")).toBeTruthy();
        for (const k of ["u", "h", "b", "B", "x", "R", "j"]) {
          const r = press(MAC, [
            LEADER_KEY(MAC),
            key("o"),
            key(k, /^[A-Z]$/.test(k) ? "s" : ""),
          ]);
          expect(r.runs, `o ${k}`).toStrictEqual([]);
          expect(r.state.leader).toBeNull();
        }
      }
      setBrowserEnabled(false);
    });

    describe("有効にしたとき", () => {
      beforeAll(() => setBrowserEnabled(true));
      afterAll(() => setBrowserEnabled(false));

      it("ブラウザのコマンドは、全部木の外（設定の Shortcut だけ）にある。#459 までのリーダーの o の葉と、#456 までの o n・o N", () => {
        expect(browserIds()).toStrictEqual([
          "browser.new",
          "browser.incognito",
          "browser.url",
          "browser.back",
          "browser.forward",
          "browser.reload",
          "browser.stop",
          "browser.close",
          "browser.external",
          "browser.bookmark",
          "browser.bookmarks",
          "browser.find",
          "browser.zoomIn",
          "browser.zoomOut",
          "browser.zoomReset",
          "browser.copyUrl",
          "browser.devtools",
          "browser.login",
          "browser.rename",
        ]);
        // 続けて押せるのは、戻る・進むと、ページを大きく・小さくする
        const repeat = outsideLeaves()
          .filter((n) => n.run.id.startsWith("browser.") && n.repeat)
          .map((n) => n.run.id);
        expect(repeat).toStrictEqual([
          "browser.back",
          "browser.forward",
          "browser.zoomIn",
          "browser.zoomOut",
        ]);
        // `?` の一覧では、既定の Shortcut を持つ読み込み直す・ページ内検索・ページの大きさだけが、木のあとの「Shortcut だけ」の行に出る
        const outside = helpRows(MAC).filter((r) => r.path.length === 0);
        for (const [label, shortcut] of [
          [T("leader.browser.reload"), "Cmd+R"],
          [T("leader.browser.find"), "Cmd+F"],
          [T("leader.browser.zoomIn"), "Cmd+="],
        ])
          expect(outside.find((r) => r.label === label)?.shortcut, label).toBe(
            shortcut,
          );
        expect(
          !outside.some((r) => r.label === T("leader.browser.back")),
        ).toBeTruthy();
      });

      it("設定の Shortcut に、ブラウザのコマンド（閉じる・名前を変えるも）を書ける（#459 で木から外しても、書いた設定は壊れない）", () => {
        expect(
          setUserShortcuts(
            [
              { key: "Ctrl+Alt+B", command: "browser.bookmark" },
              { key: "Ctrl+Alt+H", command: "browser.back" },
              { key: "Ctrl+Alt+X", command: "browser.close" },
              { key: "Ctrl+Alt+R", command: "browser.rename" },
            ],
            LINUX,
          ),
        ).toStrictEqual([]);
        expect(
          press(LINUX, [
            key("b", "ca"),
            key("h", "ca"),
            key("x", "ca"),
            key("r", "ca"),
          ]).runs,
        ).toStrictEqual([
          { id: "browser.bookmark" },
          { id: "browser.back" },
          { id: "browser.close" },
          { id: "browser.rename" },
        ]);
        setUserShortcuts([], LINUX);
      });

      for (const mac of [MAC, LINUX]) {
        const os = mac ? "Mac" : "Linux";
        const R = mac ? key("r", "m", "KeyR") : key("R", "cs", "KeyR");

        it(`${os}：ブラウザを出している間だけ、Cmd+R / Ctrl+Shift+R は読み込み直す。ほかのときはリサイズモード`, () => {
          expect(press(mac, [R], { browser: true }).runs).toStrictEqual([
            { id: "browser.reload" },
          ]);
          expect(press(mac, [R]).runs).toStrictEqual([{ id: "pane.resize" }]);
          // リサイズモードの中は、出る（リサイズモードのキーを先にする）
          expect(
            press(mac, [R], { browser: true, resizeMode: true }).runs,
          ).toStrictEqual([{ id: "pane.resize" }]);
          // リサイズモードを出るキーの判定（panes.ts）は、ブラウザの Shortcut に取られない
          expect(shortcutCommand(R, mac)?.id).toBe("pane.resize");
        });

        it(`${os}：ブラウザを出している間だけ、${mac ? "Cmd+F" : "Ctrl+F"} はページ内検索（#205）。ほかのときはターミナルに届く`, () => {
          const F = mac ? key("f", "m", "KeyF") : key("f", "c", "KeyF");
          expect(press(mac, [F], { browser: true }).runs).toStrictEqual([
            { id: "browser.find" },
          ]);
          const r = press(mac, [F]);
          expect(r.runs).toStrictEqual([]);
          expect(r.passed.length).toBe(1);
          // リサイズモードの中は受けない
          expect(
            press(mac, [F], { browser: true, resizeMode: true }).runs,
          ).toStrictEqual([]);
          // ページにキーがある間も受ける
          expect(
            interceptKeys(mac).some(
              (k) =>
                k.key === "f" && k.meta === mac && k.ctrl === !mac && !k.shift,
            ),
          ).toBeTruthy();
        });
      }

      it("Shortcut は、ブラウザを出しているときだけのものを除いて OS ごとに重ならない（ブラウザだけのものどうしも重ならない）", () => {
        for (const mac of [MAC, LINUX]) {
          for (const inBrowser of [false, true]) {
            const seen = new Map<string, string>();
            for (const { path, node } of leaves()) {
              if (
                node.type === "leaf" &&
                !!node.shortcutInBrowser !== inBrowser
              )
                continue;
              if (node.type === "group") continue;
              const s = shortcutOn(node, mac);
              if (!s) continue;
              expect(seen.has(s), `${s}（${path.join(" ")}）`).toBe(false);
              seen.set(s, path.join(" "));
            }
          }
        }
      });

      it("Linux で Ctrl 単独を使う Shortcut は、ブラウザを出している間だけの Ctrl+F（ページ内検索）だけ", () => {
        for (const { node } of leaves()) {
          const s = shortcutOn(node, LINUX);
          if (
            !s ||
            /^Ctrl\+Shift\+[A-Z]$/.test(s) ||
            ["Ctrl+=", "Ctrl+0", "Ctrl+,"].includes(s)
          )
            continue;
          expect(s).toBe("Ctrl+F");
          expect(node.type === "leaf" && node.shortcutInBrowser).toBeTruthy();
        }
      });

      it("ページに渡すキーは、リーダーとすべての Shortcut（木の外の、ペインの Shortcut も）。リーダーだけが、続くキーも受ける", () => {
        for (const mac of [MAC, LINUX]) {
          const keys = interceptKeys(mac);
          const has = (s: string, enter: boolean) =>
            keys.some(
              (k) =>
                JSON.stringify({ ...parseSpec(s), enter }) ===
                JSON.stringify(k),
            );
          expect(has(mac ? "Cmd+K" : "Ctrl+Shift+K", true)).toBeTruthy();
          expect(has(mac ? "Cmd+Shift+W" : "Ctrl+Shift+W", false)).toBeTruthy();
          // ペインの Dialog の Shortcut（#597）は渡す。続くキーは受けない
          expect(has(mac ? "Cmd+Shift+P" : "Ctrl+Shift+P", false)).toBeTruthy();
          expect(has(mac ? "Cmd+R" : "Ctrl+Shift+R", false)).toBeTruthy();
          expect(has(mac ? "Cmd+D" : "Ctrl+Shift+D", false)).toBeTruthy();
          // Cmd+C・Cmd+V（ページのコピー・貼り付け）は渡さない
          expect(!has(mac ? "Cmd+C" : "Ctrl+Shift+C", false)).toBeTruthy();
          expect(!has(mac ? "Cmd+V" : "Ctrl+Shift+V", false)).toBeTruthy();
        }
      });
    });
  });

  describe("設定で足す Shortcut（[gui.shortcuts]）", () => {
    afterAll(() => setUserShortcuts([], LINUX));

    it("リーダーから外した h j k l のコマンド（pane.focus。#597）は、設定の Shortcut に足せ、`?` の一覧には Shortcut のある分だけ出る", () => {
      expect(
        setUserShortcuts(
          [
            { key: "Ctrl+Alt+J", command: "pane.focus:down" },
            { key: "Ctrl+Alt+H", command: "pane.focus:left" },
          ],
          LINUX,
        ),
      ).toStrictEqual([]);
      const rows = helpRows(LINUX);
      const of = (label: string) =>
        rows.find((r) => r.label === label)?.shortcut;
      expect(of(T("leader.pane.focus.left"))).toBe("Ctrl+Alt+H");
      expect(of(T("leader.pane.focus.down"))).toBe("Ctrl+Alt+J");
      expect(of(T("leader.pane.focus.up"))).toBeUndefined();
      // 押しっぱなしの繰り返しも受ける（リーダーにあったときの葉と同じ）
      const held = route(IDLE, { ...key("j", "ca"), repeat: true }, env(LINUX));
      expect(held.consume && held.repeat).toBe(true);
      expect(press(LINUX, [key("j", "ca"), key("h", "ca")]).runs).toStrictEqual(
        [
          { id: "pane.focus", arg: "down" },
          { id: "pane.focus", arg: "left" },
        ],
      );
    });

    it("木の外のペインの操作（#457）は、設定の Shortcut に足せる。既定の Shortcut のある行には並べて出し、無いものは行が増える", () => {
      expect(
        setUserShortcuts(
          [
            { key: "Ctrl+Alt+J", command: "pane.split:down" },
            { key: "Ctrl+Alt+H", command: "pane.split:left" },
            { key: "Ctrl+Alt+S", command: "pane.swap:right" },
            { key: "Ctrl+Alt+A", command: "tab.panes" },
          ],
          LINUX,
        ),
      ).toStrictEqual([]);
      expect(
        press(LINUX, [key("h", "ca"), key("s", "ca"), key("a", "ca")]).runs,
      ).toStrictEqual([
        { id: "pane.split", arg: "left" },
        { id: "pane.swap", arg: "right" },
        { id: "tab.panes" },
      ]);
      const rows = helpRows(LINUX);
      const of = (label: string) =>
        rows.find((r) => r.label === label)?.shortcut;
      expect(of(T("leader.pane.split.down"))).toBe("Ctrl+Shift+E, Ctrl+Alt+J");
      expect(of(T("leader.pane.split.left"))).toBe("Ctrl+Alt+H");
      expect(of(T("leader.pane.swap.right"))).toBe("Ctrl+Alt+S");
      expect(of(T("leader.pane.swap.left"))).toBeUndefined();
      // 木の葉（p）に足した Shortcut は、既定の Shortcut（#597）と並んで、その行に出る
      expect(rows.find((r) => r.path.join(" ") === "p")?.shortcut).toBe(
        "Ctrl+Shift+P, Ctrl+Alt+A",
      );
    });

    it("書いたキーでコマンドを動かし、引数も渡せる。ターミナルに届かない", () => {
      const problems = setUserShortcuts(
        [
          { key: "ctrl+alt+n", command: "workspace.new" },
          { key: "Alt+J", command: "pane.focus:down" },
          { key: "Ctrl++", command: "scale:in" },
        ],
        LINUX,
      );
      expect(problems).toStrictEqual([]);
      const r = press(LINUX, [key("n", "ca"), key("j", "a"), key("+", "c")]);
      expect(r.runs).toStrictEqual([
        { id: "workspace.new" },
        { id: "pane.focus", arg: "down" },
        { id: "scale", arg: "in" },
      ]);
      expect(r.passed.length).toBe(0);
      // 足していないキーは今までどおりターミナルに届く
      expect(press(LINUX, [key("j", "")]).passed.length).toBe(1);
    });

    it("リーダーの木に無いワークスペースのコマンド（#296）も、Shortcut に足せる（引数つきも）。`?` の一覧では、w の下ではなく、最後の Shortcut だけの操作に並ぶ", () => {
      const problems = setUserShortcuts(
        [
          { key: "Ctrl+Alt+1", command: "workspace.nth:0" },
          { key: "Ctrl+Alt+J", command: "workspace.step:next" },
          { key: "Ctrl+Alt+K", command: "workspace.move:up" },
          { key: "Ctrl+Alt+L", command: "workspace.last" },
          { key: "Ctrl+Alt+X", command: "workspace.close" },
          { key: "Ctrl+Alt+R", command: "workspace.rename" },
        ],
        LINUX,
      );
      expect(problems).toStrictEqual([]);
      const r = press(LINUX, [
        key("1", "ca"),
        key("j", "ca"),
        key("k", "ca"),
        key("l", "ca"),
        key("x", "ca"),
        key("r", "ca"),
      ]);
      expect(r.runs).toStrictEqual([
        { id: "workspace.nth", arg: 0 },
        { id: "workspace.step", arg: "next" },
        { id: "workspace.move", arg: "up" },
        { id: "workspace.last" },
        { id: "workspace.close" },
        { id: "workspace.rename" },
      ]);
      const rows = helpRows(LINUX);
      expect(
        !rows.some((r) => r.path[0] === "w" && r.path.length > 1),
      ).toBeTruthy();
      expect(rows.find((r) => r.label === T("leader.ws.close"))?.shortcut).toBe(
        "Ctrl+Alt+X",
      );
    });

    it("同じキーの既定の Shortcut に勝ち、none なら既定の Shortcut を消すだけ", () => {
      expect(
        setUserShortcuts(
          [
            { key: "Ctrl+Shift+D", command: "pane.close" },
            { key: "Ctrl+Shift+E", command: "none" },
          ],
          LINUX,
        ),
      ).toStrictEqual([]);
      expect(press(LINUX, [key("D", "cs")]).runs).toStrictEqual([
        { id: "pane.close" },
      ]);
      expect(press(LINUX, [key("E", "cs")]).passed.length).toBe(1);
      // `?` の一覧：消した・奪われた既定の Shortcut は出ず、足した Shortcut は最初の行に出る
      const rows = helpRows(LINUX);
      const of = (label: string) => rows.find((r) => r.label === label);
      expect(of(T("leader.pane.split.right"))).toBeUndefined();
      expect(of(T("leader.pane.split.down"))).toBeUndefined();
      expect(of(T("leader.pane.close"))?.shortcut).toBe("Ctrl+Shift+D");
    });

    it("間違いは理由を返し、ほかの Shortcut は使う", () => {
      const problems = setUserShortcuts(
        [
          { key: "Ctrl+Alt+X", command: "nothing.here" },
          { key: "Hyper+X", command: "workspace.new" },
          { key: "j", command: "workspace.new" },
          { key: "Ctrl+Shift+K", command: "workspace.new" },
          { key: "Ctrl+Alt+B", command: "browser.new" },
          { key: "Ctrl+Alt+Y", command: "clipboard.history" },
        ],
        LINUX,
      );
      expect(problems.length).toBe(5);
      expect(problems[0]).toMatch(/nothing\.here/);
      expect(problems[1]).toMatch(/Hyper/);
      expect(problems[3].endsWith(T("shortcut.err.leader"))).toBeTruthy();
      // 内蔵ブラウザを使わないときは、browser.* は使えない
      expect(problems[4]).toMatch(/browser\.new/);
      expect(press(LINUX, [key("y", "ca")]).runs).toStrictEqual([
        { id: "clipboard.history" },
      ]);
    });

    it("キーの名前は大文字小文字を問わず受け、無い名前は間違いにする", () => {
      const problems = setUserShortcuts(
        [
          { key: "Ctrl+Alt+enter", command: "workspace.new" },
          { key: "Ctrl+Alt+Left", command: "pane.focus:left" },
          { key: "Ctrl+Alt+Foo", command: "workspace.new" },
        ],
        LINUX,
      );
      expect(problems.length).toBe(1);
      expect(problems[0]).toMatch(/Foo/);
      const r = press(LINUX, [key("Enter", "ca"), key("ArrowLeft", "ca")]);
      expect(r.runs).toStrictEqual([
        { id: "workspace.new" },
        { id: "pane.focus", arg: "left" },
      ]);
    });

    it("同じキーを別の書き方で 2 つのファイルに書いたら、後のファイルが勝つ。同じファイルなら間違い", () => {
      const problems = setUserShortcuts(
        [
          { key: "Ctrl+Alt+N", command: "workspace.new", source: 0 },
          { key: "ctrl+alt+n", command: "workspace.close", source: 1 },
          { key: "Ctrl+Alt+M", command: "workspace.new", source: 0 },
          { key: "control+alt+m", command: "workspace.close", source: 0 },
        ],
        LINUX,
      );
      expect(problems.length).toBe(1);
      expect(press(LINUX, [key("n", "ca")]).runs).toStrictEqual([
        { id: "workspace.close" },
      ]);
      expect(press(LINUX, [key("m", "ca")]).runs).toStrictEqual([
        { id: "workspace.new" },
      ]);
    });

    it("木から外したタブを作るコマンド（#456。旧 o n・o N・d n）も、Shortcut に足せる。browser.* は、内蔵ブラウザが有効なときだけ", () => {
      const list = [
        { key: "Ctrl+Alt+D", command: "db.open" },
        { key: "Ctrl+Alt+B", command: "browser.new" },
        { key: "Ctrl+Alt+I", command: "browser.incognito" },
        { key: "Ctrl+Alt+N", command: "tab.create" },
      ];
      const off = setUserShortcuts(list, LINUX);
      expect(off.length).toBe(2);
      expect(off[0]).toMatch(/browser\.new/);
      expect(off[1]).toMatch(/browser\.incognito/);
      expect(press(LINUX, [key("d", "ca"), key("n", "ca")]).runs).toStrictEqual(
        [{ id: "db.open" }, { id: "tab.create" }],
      );
      setBrowserEnabled(true);
      try {
        expect(setUserShortcuts(list, LINUX)).toStrictEqual([]);
        expect(
          press(LINUX, [key("b", "ca"), key("i", "ca")]).runs,
        ).toStrictEqual([{ id: "browser.new" }, { id: "browser.incognito" }]);
      } finally {
        setBrowserEnabled(false);
      }
    });

    it("ページに渡すキーに入る", () => {
      setUserShortcuts(
        [{ key: "Ctrl+Alt+N", command: "workspace.new" }],
        LINUX,
      );
      expect(
        interceptKeys(LINUX).some(
          (k) => k.ctrl && k.alt && k.key === "n" && !k.enter,
        ),
      ).toBeTruthy();
    });
  });

  describe("Detached Window のリーダー（#614）", () => {
    const ENV: Partial<Env> = { tree: detachedLeader(true), shortcuts: false };

    it("w t n は Main Window への頼み（n は空のタブを作る）、d はタブを戻す、p はペインの Dialog。それ以外のキーは何も動かさず出る", () => {
      for (const mac of [MAC, LINUX]) {
        const run = (k: string) =>
          press(mac, [LEADER_KEY(mac), key(k)], ENV).runs;
        expect(run("w")).toStrictEqual([{ id: "workspace.switch" }]);
        expect(run("t")).toStrictEqual([
          { id: "workspace.switch", arg: "tab" },
        ]);
        expect(run("n")).toStrictEqual([{ id: "tab.create" }]);
        expect(run("d")).toStrictEqual([{ id: "tab.detach" }]);
        expect(run("p")).toStrictEqual([{ id: "tab.panes" }]);
        expect(run("a")).toStrictEqual([]);
        expect(run("x")).toStrictEqual([]);
      }
    });

    it("ペインの Dialog を開けないタブには、p が無い", () => {
      const tree = detachedLeader(false);
      const r = press(LINUX, [LEADER_KEY(LINUX), key("p")], { tree });
      expect(r.runs).toStrictEqual([]);
      expect(menuRows([], LINUX, tree).some((m) => m.keys === "p")).toBe(false);
    });

    it("リーダーを通さない Shortcut は受けない（shortcuts が偽）。リーダーのキーは受ける", () => {
      const r = press(MAC, [key("w", "m")], ENV);
      expect(r.runs).toStrictEqual([]);
      expect(r.passed.length).toBe(1);
      expect(press(MAC, [LEADER_KEY(MAC)], ENV).state.leader).toStrictEqual([]);
    });
  });

  describe("設定の画面の Shortcut の一覧", () => {
    const ev = (key: string, code: string, extra: Partial<KeyLike> = {}) => ({
      key,
      code,
      ctrlKey: false,
      altKey: false,
      shiftKey: false,
      metaKey: false,
      ...extra,
    });
    const find = (key: string) => listShortcuts(MAC).find((s) => s.key === key);
    const reset = () => {
      setBrowserEnabled(false);
      setUserShortcuts([], MAC);
    };

    it("既定のものと、設定で足したものを並べる。設定で消した既定のものは、消していると分かる", () => {
      try {
        setUserShortcuts(
          [
            { key: "Ctrl+Alt+N", command: "workspace.new", source: 0 },
            { key: "Cmd+D", command: "none", source: 1 },
          ],
          MAC,
        );
        expect(find("Cmd+,")?.command).toBe("settings.open");
        expect(find("Cmd+,")?.source).toBeUndefined();
        expect(find("Ctrl+Alt+N")?.source).toBe(0);
        const off = listShortcuts(MAC).filter((s) => s.key === "Cmd+D");
        expect(off.map((s) => [s.command, s.source])).toStrictEqual([
          ["none", 1],
        ]);
        // 何を消しているかが分かる
        expect(off[0]?.label).not.toBe("");
      } finally {
        reset();
      }
    });

    it("ブラウザのときだけ別の操作になるキーも、1 行にまとめる", () => {
      try {
        setBrowserEnabled(true);
        const keys = listShortcuts(MAC).map((s) => s.key);
        expect(new Set(keys).size).toBe(keys.length);
        expect(find("Cmd+R")?.label ?? "").toMatch(/ \/ /);
      } finally {
        reset();
      }
    });

    it("選べる操作の名前は、どれも設定に書ける", () => {
      const list = commandChoices();
      expect(
        setUserShortcuts(
          list.map((c, i) => ({
            key: `Ctrl+Alt+${String.fromCharCode(0x4e00 + i)}`,
            command: c.command,
          })),
          MAC,
        ),
      ).toStrictEqual([]);
      reset();
      expect(list.every((c) => c.label !== "")).toBeTruthy();
    });

    it("押したキーを、設定の書き方にする", () => {
      const key = (e: KeyLike) => writeKey(e, MAC);
      expect(
        key(ev("D", "KeyD", { metaKey: true, shiftKey: true })),
      ).toStrictEqual({
        key: "Cmd+Shift+D",
      });
      // Option を押すと字が替わるキーは、物理キーの字にする
      expect(
        key(ev("˜", "KeyN", { ctrlKey: true, altKey: true })),
      ).toStrictEqual({
        key: "Ctrl+Alt+N",
      });
      expect(key(ev(",", "Comma", { metaKey: true }))).toStrictEqual({
        key: "Cmd+,",
      });
      expect(key(ev(" ", "Space", { ctrlKey: true }))).toStrictEqual({
        key: "Ctrl+Space",
      });
      // Option+Space は、Mac では空白でない字になる
      expect(key(ev("\u00a0", "Space", { altKey: true }))).toStrictEqual({
        key: "Alt+Space",
      });
      // 字のまま打てるなら、物理キーの字（QWERTY の Q の所）でなく、その字
      expect(key(ev("a", "KeyQ", { ctrlKey: true }))).toStrictEqual({
        key: "Ctrl+A",
      });
      expect(key(ev("Meta", "MetaLeft", { metaKey: true }))).toBeNull();
      expect(key(ev("a", "KeyA"))?.error).toBeTruthy();
      expect(
        key(ev("k", "KeyK", { metaKey: true }))?.error,
        "リーダー",
      ).toBeTruthy();
    });

    it("+ と = は同じキー。付けた操作は、既定の Shortcut に勝つ", () => {
      try {
        for (const e of [
          ev("+", "Equal", { metaKey: true, shiftKey: true }),
          ev("=", "Equal", { metaKey: true }),
        ]) {
          reset();
          const k = writeKey(e, MAC);
          expect(k).toStrictEqual({ key: "Cmd+=" });
          for (const written of [k?.key ?? "", "Cmd++", "Cmd+Shift++"]) {
            setUserShortcuts([{ key: written, command: "tab.new" }], MAC);
            expect(shortcutCommand(e, MAC), written).toStrictEqual({
              id: "tab.new",
            });
          }
        }
      } finally {
        reset();
      }
    });

    it("設定に別の書き方で書いてあるキーは、その書き方のまま書く", () => {
      try {
        setUserShortcuts([{ key: "ctrl+alt+n", command: "tab.new" }], MAC);
        expect(
          writeKey(ev("n", "KeyN", { ctrlKey: true, altKey: true }), MAC),
        ).toStrictEqual({ key: "ctrl+alt+n" });
      } finally {
        reset();
      }
    });
  });
}
