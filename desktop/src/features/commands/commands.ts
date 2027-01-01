// コマンドの表（docs/key-design.md の 2 章の方針 7）。リーダー（Mac は Cmd+K、Linux は Ctrl+Shift+K）の木と、リーダーを通さず
// 1 回で押せる Shortcut を、ここ 1 か所に書く。リーダーを押すと出る案内（LeaderMenu.tsx）、`?` の一覧（KeyListDialog.tsx）、
// 実際にキーを受ける判定（route）は、どれもこの表から作る。だから案内と受けるキーはずれない。
//
// キーを足す・変えるときは LEADER を直す（足すだけなら、グループの children に leaf() を 1 つ足す）。
// 動きの中身は run.ts の runCommand が id で受ける。docs/key-design.md の表も一緒に直す。
// DOM には触らない（node --test で確かめられる）。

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
