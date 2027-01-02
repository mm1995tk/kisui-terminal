// ページ：開けないとき・読み込み・ページからの問い・ページ内検索の文。
import type { Entries } from "#desktop/i18n/index.ts";

export const page = {
  "err.url.scheme": {
    ja: "開けるのは http と https の URL だけです: {url}",
    en: "Only http and https URLs can be opened: {url}",
  },
  "err.url.otherMachine": {
    ja: "リモートのマシンのプログラムが開けるのは、そのマシンの localhost だけです: {url}",
    en: "A program on a remote machine can open only the localhost of its own machine: {url}",
  },
  "err.url.fromPage": {
    ja: "ページの中からは、リモートのマシンの localhost を開けません: {url}（開くなら、URL バーに入れてください）",
    en: "A page cannot open the localhost of a remote machine by itself: {url} (to open it, enter it in the URL bar)",
  },
  "err.url.proxyMachine": {
    ja: "このタブは自分のマシンの通信を記録しているので、ほかのマシンの localhost は開けません: {url}（新しいタブで開いてください）",
    en: "This tab is recording the traffic of its own machine, so it cannot open the localhost of another machine: {url} (open it in a new tab)",
  },
  "err.browser.cookieMismatch": {
    ja: "外のブラウザから写した Cookie の一部が、届いたとおりの属性で内蔵ブラウザに入りませんでした",
    en: "Some cookies copied from the external browser were not stored in the built-in browser as sent",
  },
  "cannot.browser.noTab.title": {
    ja: "ブラウザのタブを出していません",
    en: "No browser tab is shown",
  },
  "cannot.browser.noTab.text": {
    ja: "リーダーの t でタブを出すか、n で新しいタブを開いてください。",
    en: "Show a tab with t in the leader, or open a new one with n.",
  },
  "cannot.browser.newTab.title": {
    ja: "このタブにはまだページがありません",
    en: "No page is open in this tab",
  },
  "cannot.browser.newTab.text": {
    ja: "新しいタブのページのままです。先にページを開いてください。",
    en: "This tab is still the new tab page. Open a page first.",
  },
  "cannot.browser.login.title": {
    ja: "外のブラウザでログインできません",
    en: "Cannot log in from the external browser",
  },
  "cannot.browser.login.notAllowed": {
    ja: "{host} は [gui.browser] passkey_sites にありません。外のブラウザでログインするには、そこにサイトを書いて kisui-terminal を起動し直してください。",
    en: "{host} is not in [gui.browser] passkey_sites. Add the site there and restart kisui-terminal to log in to it from the external browser.",
  },
  "cannot.browser.login.noSites": {
    ja: "[gui.browser] passkey_sites にサイトがありません。外のブラウザでログインするには、そこにサイトを書いて kisui-terminal を起動し直してください。",
    en: "No site is in [gui.browser] passkey_sites. Add the site there and restart kisui-terminal to log in to it from the external browser.",
  },
  "cannot.browser.login.incognito": {
    ja: "シークレットのタブでは、外のブラウザでログインできません（写した Cookie が外のブラウザに残るため）。",
    en: "A private tab cannot log in from the external browser (the copied cookies would stay in the external browser).",
  },
  "cannot.browser.open.title": {
    ja: "タブを開けません",
    en: "Cannot open a tab",
  },
  "cannot.browser.open.text": {
    ja: "ワークスペースがありません。タブはワークスペースの下に開きます。",
    en: "There is no workspace. A tab opens under a workspace.",
  },
  "err.page.open": {
    ja: "ページを開けませんでした",
    en: "Could not open the page",
  },
  "urlBar.label": { ja: "アドレスバー", en: "Address bar" },
  "urlBar.loading": { ja: "読み込み中", en: "Loading" },
  "urlBar.placeholder": {
    ja: "検索語か URL を入力",
    en: "Search or type a URL",
  },
  "urlBar.invalid": {
    ja: "開けるのは http と https の URL だけです（ユーザー名やパスワードを含むものは開けません）",
    en: "Only http and https URLs can be opened (not ones with a user name or password)",
  },
  "browser.opening": { ja: "{url} を開いています…", en: "Opening {url}…" },
  "browser.failed": {
    ja: "{url} を開けませんでした。リーダーの a u で URL を書き換えられます",
    en: "Could not open {url}. You can edit the URL with a u in the leader.",
  },
  "browser.hidden": {
    ja: "ダイアログ・Notice・案内を出している間は、ページを隠しています",
    en: "The page is hidden while a dialog, notice or guide is shown",
  },
  "browser.underFloat": {
    ja: "浮かせたペインと重なるので、このページを隠しています。浮かせたペインをずらすか隠すと出ます",
    en: "This page is hidden because the floating pane overlaps it. Move or hide the floating pane to see it",
  },
  "browser.tooLow": {
    ja: "ペインが低すぎて、ページを出せません。ペインを高くすると出ます",
    en: "The pane is too low to show the page. Make the pane taller to see it",
  },
  "browser.detached": {
    ja: "このページは Detached Window に出しています",
    en: "This page is shown in a Detached Window",
  },
  "pageAsk.asks": { ja: "{from} からの問い", en: "{from} asks:" },
  "pageAsk.says": { ja: "{from} からの知らせ", en: "{from} says:" },
  "pageAsk.unknown": { ja: "このページ", en: "This page" },
  "pageAsk.input": { ja: "ページへの答え", en: "Answer to the page" },
  "pageAsk.ok": "OK",
  "pageAsk.block": "Stop questions",
  "browser.loadFailed.title": {
    ja: "このページを開けませんでした",
    en: "Could not open this page",
  },
  "browser.loadFailed.retry": "Try again",
  "browser.loadFailed.certNote": {
    ja: "kisui-terminal は、証明書を信頼できないページは開きません。エラーを無視して開く方法もありません。",
    en: "kisui-terminal does not open a page whose certificate it cannot trust, and there is no way to open it anyway.",
  },
  "browser.loadFailed.cert-untrusted": {
    ja: "サイトの証明書を信頼できません（自己署名・知らない発行元・別の名前に出した証明書など）。",
    en: "The certificate of the site is not trusted (self-signed, issued by an unknown authority, or issued for another name).",
  },
  "browser.loadFailed.cert-expired": {
    ja: "サイトの証明書の期限が切れています。",
    en: "The certificate of the site has expired.",
  },
  "browser.loadFailed.cert-not-yet-valid": {
    ja: "サイトの証明書は、まだ有効になっていません。このコンピューターの時計を確かめてください。",
    en: "The certificate of the site is not valid yet. Check the clock of this computer.",
  },
  "browser.loadFailed.cert-name": {
    ja: "サイトの証明書は、開こうとした名前とは別の名前に出されています。",
    en: "The certificate of the site was issued for a different name than the one you opened.",
  },
  "browser.loadFailed.cert-other": {
    ja: "サイトとの安全な接続を作れませんでした（証明書の問題）。",
    en: "A secure connection to the site could not be made (a problem with its certificate).",
  },
  "browser.loadFailed.host-not-found": {
    ja: "サーバーの名前が見つかりません。",
    en: "The name of the server was not found.",
  },
  "browser.loadFailed.refused": {
    ja: "サーバーが接続を断りました。",
    en: "The server refused the connection.",
  },
  "browser.loadFailed.timed-out": {
    ja: "サーバーが時間内に答えませんでした。",
    en: "The server did not answer in time.",
  },
  "browser.loadFailed.offline": {
    ja: "このコンピューターはネットワークにつながっていません。",
    en: "This computer is not connected to the network.",
  },
  "browser.loadFailed.lost": {
    ja: "読み込みの途中で接続が切れました。",
    en: "The connection was cut while loading.",
  },
  "browser.loadFailed.other": {
    ja: "ページを読み込めませんでした。",
    en: "The page could not be loaded.",
  },
  "toast.browser.login": {
    ja: "外のブラウザで開きました。ログインしたら、kisui-terminal の拡張機能のボタンを押してください",
    en: "Opened in the external browser. After you log in, press the button of the kisui-terminal extension",
  },
  "err.devtools": {
    ja: "DevTools を開けませんでした",
    en: "Could not open DevTools",
  },
  "find.label": { ja: "ページ内を検索", en: "Find in page" },
  "find.placeholder": { ja: "ページ内を検索", en: "Find in page" },
  "find.notFound": { ja: "見つかりません", en: "Not found" },
  "find.hint": {
    ja: "Enter で次・Shift+Enter で前・Esc で閉じる",
    en: "Enter next · Shift+Enter previous · Esc close",
  },
} as const satisfies Entries;
