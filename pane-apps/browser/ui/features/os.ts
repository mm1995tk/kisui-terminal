// 内蔵ブラウザのタブ（#202）が、外（Tauri の native 側。pane-apps/browser/native/src/browser.rs）に頼むこと。
// 機能と画面はこの形だけを知る。本物は pane-apps/browser/ui/infrastructure/browser.ts にあり、registry/os.ts が渡す。

import type { DownloadDone } from "#desktop/features/apps/downloads.ts";
import type { InterceptKey } from "#desktop/features/commands/shortcuts.ts";
import type { KeyLike } from "#desktop/features/commands/gui_keys.ts";
import type { Bookmark } from "./bookmarks.ts";
import type { PageAnswer, PageAskEvent } from "./page_ask.ts";
import type { StoredTabs } from "./tabs.ts";

/** 画面の中の四角（CSS ピクセル。左上が原点）。タブのページを重ねる場所に使う。 */
export interface Bounds {
  x: number;
  y: number;
  w: number;
  h: number;
}

/**
 * タブのページを置く場所。native 側に渡す形（論理ピクセル。画面の viewport の左上が原点）。
 * `vw`・`vh` は、四角を測ったときの viewport の大きさ。native 側（macOS）は、これと画面の view の枠から、viewport が Window の
 * どこにあるかを決める（native/src/page_frame.rs。#442）。
 */
export interface Placement extends Bounds {
  vw: number;
  vh: number;
  /** ページの角の丸み（論理ピクセル。macOS だけ。ほかの OS は使わない） */
  r: number;
}

/** ページが新しい Window を開いた知らせ（#204）。tab は native 側が付けた新しいタブの id、opener は開いた元のタブ。 */
export interface TabPopup {
  opener: string;
  tab: string;
  url: string;
}

/** 知らせを聞くのをやめる関数。 */
type Off = () => void;

/**
 * `startPasskeyLogin` の答え。`opened` 待ちを覚えて外のブラウザで開いた・`no-sites` passkey_sites が無い・
 * `incognito` シークレットのタブ・`not-allowed` 許可サイトでない。
 */
export type PasskeyLogin = "opened" | "no-sites" | "incognito" | "not-allowed";

/** native 側が断った、ページの移動の種類（machine_host.rs の Move） */
export type RefusedMove = "page" | "newWindow" | "other";

/** 内蔵ブラウザのタブについて、外（Tauri の native 側）に頼むこと。タブのページ（子の webview）の操作、覚えているタブとブックマークの読み書き、ページからの知らせ、ダウンロード。 */
export interface BrowserOs {
  /**
   * タブ（子の webview）を作る。作るだけで、キーは向けない。keys は、ページにキーがあっても受けるキー（リーダーと Shortcut）。
   * incognito はシークレットのタブ（#204。タブだけの、ディスクに残さないデータを使う）。
   * proxy は、通信を記録するプロキシ（#409）の待ち受け口（手元のマシンの 127.0.0.1 のポート）。あれば、そのタブだけの、
   * ディスクに残さないデータを使い、そのプロキシに通す webview を作る（通せなければ失敗する。macOS は 14 以降）。
   * proxyCa はそのプロキシの認証局の証明書（PEM）。タブは、これに連なる証明書だけを受け入れる（無ければ、どの証明書も受け入れない）。
   * proxyLoopback は、localhost などのページを開くときの別名（loopback.ts）。別名のページの中の、元の名前を指す通信と遷移を、別名に替える。
   */
  openTab(
    tab: string,
    url: string,
    keys: InterceptKey[],
    incognito: boolean,
    b: Placement,
    proxy?: number,
    proxyCa?: string,
    proxyLoopback?: string,
  ): Promise<void>;
  /**
   * タブで url を開くときに、ページに実際に開かせる URL（#203。native 側の open_url.rs の browser_resolve_url）。
   * `target` はタブのワークスペースのマシン。リモートのマシンの localhost 系なら、native 側が `kisui relay` の中継を用意して、
   * 手元の待ち受けの URL を返す（そのポートで誰も待っていなければ失敗する）。ほかはそのまま返す。
   */
  resolveTabUrl(target: string, url: string): Promise<string>;
  /**
   * ホストに書くマシンの名前（machine_host.ts）と、通信を記録しているタブの別名の土台（loopback.ts）を native 側に渡す。
   * ページが自分でほかのマシンの localhost を開こうとしたら、native 側が断る（machine_host.rs）。
   */
  tellMachineHosts(
    hosts: readonly { name: string; target: string }[],
    aliases: readonly string[],
  ): Promise<void>;
  /**
   * タブの位置と大きさを合わせる。Window の形が変わったときは、native 側（macOS）が、次にこれを呼ぶまで、自分でページを追従させる
   * （同じ場所を送り直さなくてよい。#442）。
   */
  moveTab(tab: string, b: Placement): Promise<void>;
  /** タブを見せる・隠す（隠すと、キーは kisui-terminal の画面に戻る）。 */
  showTabView(tab: string, visible: boolean): Promise<void>;
  /** タブのページにキーを向ける。ページが問いの答えを待っている間は、native 側はページでなく画面に向け、問いを送り直す（onTabAsk の keys）。 */
  focusTab(tab: string): Promise<void>;
  /** タブで URL を開く。 */
  goTab(tab: string, url: string): Promise<void>;
  /** 戻る・進む・読み込み直す。 */
  navTab(tab: string, action: "back" | "forward" | "reload"): Promise<void>;
  /** 読み込みを止める（#449）。ページは前のまま残る。 */
  stopTab(tab: string): Promise<void>;
  /**
   * ページの問い（onTabAsk で届いたもの）に答える。id がもう出ていない（ページが替わったなど）なら、何も起きず、今の問いがまた届く。
   */
  answerTab(tab: string, id: number, answer: PageAnswer): Promise<void>;
  /** ページの表示の大きさを変える（1 が元の大きさ。#205）。 */
  zoomTab(tab: string, zoom: number): Promise<void>;
  /**
   * ページ内を探す（#205）。mode は `first`（探す字を変えた。今の所から探し直す）・`next`・`prev`。見つかったかを返す。
   * 見つけた所はページの選択になり、そこまでスクロールする。端では折り返す。
   */
  findInTab(
    tab: string,
    text: string,
    mode: "first" | "next" | "prev",
  ): Promise<boolean>;
  /** タブのページの DevTools を開く（#205）。 */
  openTabDevtools(tab: string): Promise<void>;
  /** パスキーを待たずに、今のタブのサイトを外のブラウザで開き、そのサイトのログインを待つ（#276）。 */
  startPasskeyLogin(tab: string): Promise<PasskeyLogin>;
  /** 覚えたブックマーク（#205。すべてのワークスペースで共有）。 */
  loadBookmarks(): Promise<Bookmark[]>;
  /** Firefox のブックマーク（#543。読むだけ。Firefox が無ければ空）。 */
  loadFirefoxBookmarks(): Promise<unknown>;
  /** ブックマークを覚える（丸ごと置き換える）。 */
  saveBookmarks(bookmarks: readonly Bookmark[]): Promise<void>;
  /** タブを閉じる（子の webview を壊す）。 */
  closeTabView(tab: string): Promise<void>;
  /**
   * タブのページ（子の webview）だけを壊す（#614）。`closeTabView` と違い、タブが Detached Window にあっても、その Window は
   * 閉じず、タブも持たせたまま残す。ページを作り直すとき（通すプロキシが替わった）に使う。作り直すのは `openTab`
   * （タブが Detached Window にあれば、native 側は、その Window の中に隠したページを作り、置き場所はその Window の画面が決める）。
   */
  discardTabView(tab: string): Promise<void>;
  /** 覚えていたタブ。 */
  loadTabs(): Promise<StoredTabs>;
  /** 開いているタブを覚える。 */
  saveTabs(data: StoredTabs): Promise<void>;
  /** ページの読み込みが始まった・終わった（URL はそのときのもの）。返す関数で聞くのをやめる。 */
  onTabPage(
    h: (e: { tab: string; url: string; loading: boolean }) => void,
  ): Promise<Off>;
  /**
   * ページの読み込みが、ページが出る前に失敗した（#432。証明書が信頼できない・名前が引けない・つながらないなど）。
   * プロキシ（#409）に通したタブで、プロキシが行き先につながらなかったときも、これが来る。
   * ページは替わらず、前のページが残る。画面は、そのタブのページを隠して、url（開こうとした URL）と理由を出す。
   * 片付けるのは onTabLoadCleared が来たとき。reason は native 側の分類（load_error.ts の LoadReason）。
   */
  onTabLoadFailed(
    h: (e: {
      tab: string;
      url: string;
      reason: string;
      detail: string;
    }) => void,
  ): Promise<Off>;
  /**
   * 読み込みの失敗が終わった（#432）。次の読み込みを頼んだ（URL を開く・読み込み直す）か、ページが替わった（戻る・進むは、ページが替わったときに来る）。
   * 画面は、そのタブの失敗の表示を片付ける（頼んだ読み込みがまた失敗すれば、onTabLoadFailed が出直す）。
   */
  onTabLoadCleared(h: (e: { tab: string }) => void): Promise<Off>;
  /**
   * ページを読み込み中か・進み具合が変わった（#449。native 側が OS の WebView の状態を読む。ページが出る前の、つながるまでの間も来る）。
   * progress は 0〜100。画面は、URL バーの下の端に進み具合の線を出し、↻ を「×」に替える。
   */
  onTabLoading(
    h: (e: { tab: string; loading: boolean; progress: number }) => void,
  ): Promise<Off>;
  /** 戻る先・進む先があるかが変わった（#450。native 側が OS の WebView の履歴を読む）。画面は URL バーの ←・→ の見た目に使う。 */
  onTabHistory(
    h: (e: { tab: string; back: boolean; forward: boolean }) => void,
  ): Promise<Off>;
  /** ページが開こうとした URL を、native 側が断った（tellMachineHosts）。kind は移動の種類で、page はページ全体の移動、
   * newWindow は新しい Window、other は開き直してはいけないもの（iframe の中・フォームの POST・見分けられないもの）。ページは前のまま。 */
  onTabRefused(
    h: (e: { tab: string; url: string; kind: RefusedMove }) => void,
  ): Promise<Off>;
  /** ページにキーがある間に、修飾キーの無い Esc が押された（#449）。ページにも届く。読み込み中なら止めるのは画面が決める。 */
  onTabEscape(h: (e: { tab: string }) => void): Promise<Off>;
  /** ページにキーが来た（ページを押した・画面がキーを向けた。#753）。並べているほかの Pane から、キーの行き先の印を移すのに使う。 */
  onTabFocus(h: (e: { tab: string }) => void): Promise<Off>;
  /**
   * ページの地の色（ページの中身の後ろに見える色。CSS の色）。変わったときと、ページを置き直したあとに来る。macOS だけ。
   * 画面は、ページの後ろを同じ色で塗る（ページの枠が画面より遅れて動いても、すき間に暗い地が見えないように）。
   */
  onTabGround(h: (e: { tab: string; color: string }) => void): Promise<Off>;
  /** ページの題が変わった。 */
  onTabTitle(h: (e: { tab: string; title: string }) => void): Promise<Off>;
  /**
   * ページの favicon を読んだ（#237）。icon は 32×32 の PNG の data: URL（native 側が形を確かめたもの）。取れなければ ""。
   * ページの読み込みが始まったら、画面は前の favicon を消す（native 側は前のページの答えを捨てる）。
   */
  onTabFavicon(h: (e: { tab: string; icon: string }) => void): Promise<Off>;
  /** ページにキーがあるときに、リーダーか Shortcut が押された（native 側がキーを kisui-terminal の画面に移してから届く）。 */
  onTabKey(h: (e: KeyLike & { tab: string }) => void): Promise<Off>;
  /**
   * ページが新しい Window（`target=_blank` のリンク・`window.open`）を開いた（#204）。native 側はもう webview を作ってある。
   * 画面は、開いた元のタブと同じワークスペースに、新しいタブとして足す。
   */
  onTabPopup(h: (e: TabPopup) => void): Promise<Off>;
  /**
   * ページが自分を閉じた（`window.close()`。#204）。タブを持っていた Detached Window が閉じたときも来る（#608。Window が
   * 閉じると、そこにあったページも壊れる）。どちらも、画面はタブを閉じる。
   */
  onTabClosed(h: (e: { tab: string }) => void): Promise<Off>;
  /**
   * ページが `alert()`・`confirm()`・`prompt()` を呼んだ・その問いが無くなった（答えた・ページが替わった。ask が null）。
   * 答える（answerTab）まで、そのページは止まっている。1 つのページの問いは 1 つずつ来る。ページを置き直したときも、同じ問いがまた来る。
   */
  onTabAsk(h: (e: PageAskEvent) => void): Promise<Off>;
  /**
   * タブのページを持つ Window が替わった（#608）。label が Detached Window（タブを 1 つ表示する別の Window）のラベルなら、そこへ
   * 移った。null なら Main Window へ戻った。ページは作り直されない（native 側が、子の webview をそのまま移す）。
   * native 側は、移すとき・戻すときにページを隠す。戻ってきたページは、画面が置き直して見せる。
   */
  onTabDetached(
    h: (e: { tab: string; label: string | null }) => void,
  ): Promise<Off>;
  /** ダウンロードが終わった。 */
  onDownload(h: (e: DownloadDone) => void): Promise<Off>;
  /**
   * 外のブラウザから写した Cookie（パスキー。#206）が、渡したとおりの属性で内蔵ブラウザに入らなかった（#476）。
   * problems は食い違い 1 つごとの行（Cookie の名前・domain・path と、どの属性がどう違うか。値は含まない）。
   */
  onCookieMismatch(h: (problems: string[]) => void): Promise<Off>;
  /** ダウンロードしたファイルを、OS の既定のアプリで開く。 */
  openDownload(id: number): Promise<void>;
  /** ダウンロードしたファイルのフォルダを表示する。 */
  revealDownload(id: number): Promise<void>;
  /**
   * 重なりもの（Notice・リーダーの案内・キャラクター・メニュー）を、ページを縮めずにページの上に重ねられるかを native 側に聞く（macOS だけ true）。
   * true のとき、native 側は画面（メインの webview）の背景を透明にする。
   */
  enableOverlay(): Promise<boolean>;
  /**
   * 前に出すものを決める。overlay なら画面（キーも画面に向く）、そうでなければタブのページ。
   * enableOverlay が true のときだけ呼ぶ。
   */
  layerTab(tab: string, overlay: boolean): Promise<void>;
}
