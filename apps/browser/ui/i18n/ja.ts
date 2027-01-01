// 内蔵ブラウザの App の画面の文（日本語）。en.ts とキーをそろえる（tools/checks/window/sentences.test.ts が見張る）。
import type { en } from "./en.ts";

/** 内蔵ブラウザの App の文の表（日本語）。 */
export const ja: Record<keyof typeof en, string> = {
  "bookmarks.keys.delete": "delete",
  "bookmarks.foot.selected": "選んでいるブックマーク",
  "err.url.scheme": "開けるのは http と https の URL だけです: {url}",
  "err.url.otherMachine":
    "リモートのマシンのプログラムが開けるのは、そのマシンの localhost だけです: {url}",
  "err.url.fromPage":
    "ページの中からは、リモートのマシンの localhost を開けません: {url}（開くなら、URL バーに入れてください）",
  "err.url.proxyMachine":
    "このタブは自分のマシンの通信を記録しているので、ほかのマシンの localhost は開けません: {url}（新しいタブで開いてください）",
  "err.browser.cookieMismatch":
    "外のブラウザから写した Cookie の一部が、届いたとおりの属性で内蔵ブラウザに入りませんでした",
  "cannot.browser.noTab.title": "ブラウザのタブを出していません",
  "cannot.browser.noTab.text":
    "リーダーの t でタブを出すか、n で新しいタブを開いてください。",
  "cannot.browser.newTab.title": "このタブにはまだページがありません",
  "cannot.browser.newTab.text":
    "新しいタブのページのままです。先にページを開いてください。",
  "cannot.browser.login.title": "外のブラウザでログインできません",
  "cannot.browser.login.notAllowed":
    "{host} は [gui.browser] passkey_sites にありません。外のブラウザでログインするには、そこにサイトを書いて kisui-terminal を起動し直してください。",
  "cannot.browser.login.noSites":
    "[gui.browser] passkey_sites にサイトがありません。外のブラウザでログインするには、そこにサイトを書いて kisui-terminal を起動し直してください。",
  "cannot.browser.login.incognito":
    "シークレットのタブでは、外のブラウザでログインできません（写した Cookie が外のブラウザに残るため）。",
  "cannot.browser.open.title": "タブを開けません",
  "cannot.browser.open.text":
    "ワークスペースがありません。タブはワークスペースの下に開きます。",
  "err.page.open": "ページを開けませんでした",
  "browserWindow.label": "このブラウザのタブ",
  "browserWindow.list": "このページへの操作",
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
  "browserWindow.foot.nav": "移動",
  "browserWindow.foot.page": "このページ",
  "browserWindow.newTabTitle": "新しいタブ",
  "browserWindow.incognito": "シークレット",
  "browserWindow.loading": "読み込み中 {percent}%",
  "browserWindow.loadFailed": "読み込めませんでした",
  "browserWindow.proxy": "通信を記録中",
  "browserWindow.zoom": "表示 {percent}%",
  "browserWindow.why.noPage": "まだページがありません",
  "browserWindow.why.noBack": "戻る先がありません",
  "browserWindow.why.noForward": "進む先がありません",
  "browserWindow.why.notZoomed": "元の大きさです",
  "browserWindow.why.notLoading": "読み込み中ではありません",
  "newTab.name": "新しいタブ",
  "newTab.title": "New tab",
  "newTab.incognito": "New private tab",
  "newTab.incognito.note":
    "このタブで開いたページは、ログインもデータもディスクに残りません。",
  "newTab.search": "検索語か URL を入力",
  "newTab.hint":
    "Enter で開く（URL か、Google の検索。フォルダは開け閉め）· ↓ ↑（Ctrl+J/K）でブックマークを選ぶ · 打つとブックマークを絞り込む",
  "newTab.bookmarks": "ブックマーク",
  "newTab.empty.none":
    "ブックマークはまだありません。見ているページを {leader} a b で足せます。",
  "urlBar.label": "アドレスバー",
  "urlBar.loading": "読み込み中",
  "urlBar.placeholder": "検索語か URL を入力",
  "urlBar.invalid":
    "開けるのは http と https の URL だけです（ユーザー名やパスワードを含むものは開けません）",
  "browserCli.err.disabled":
    "内蔵ブラウザが無効なので、Browser tab はありません。使うには、Window が動いている PC の設定ファイルの [gui.browser] に enabled = true を書き、kisui-terminal を起動し直します（人に頼みます）。",
  "browserCli.err.reach":
    "{from} の Pane が、Window が動いている PC の Browser tab を使えるのは、Window の前の人が {from} を許している間だけです（Machine の Dialog で {from} を選び、p を押す）。人に頼んでください。",
  "browserCli.err.askEach":
    "この PC に、操作のたびに人に聞くと決めた Pane があるので、リモートの Machine は、この PC のブラウザで URL を開く・外のブラウザ・DevTools・ログインを開くことも、ページの URL・ページ内検索・ブックマークを受け取ることもできません。Window で人に頼んでください。",
  "browserCli.err.notBrowser":
    "Tab「{tab}」は Browser tab ではありません（kisui tab list に Tab の種類が出ます）",
  "browserCli.err.noView":
    "Tab「{tab}」には、まだページがありません。起動してから Window がその Tab を表示していない（ページは、Tab を初めて表示するときに作られる）か、まだ開いている途中です。人に Tab を表示してもらい（kisui tab show）、もう一度試してください。",
  "browserCli.err.noWorkspace":
    "この Pane の Workspace が Window に無いので、Browser tab を足せません。",
  "browserCli.err.url":
    "開けるのは、ホストのある http か https の URL だけです（ユーザー名とパスワードは含めない。4096 バイトまで）：「{url}」",
  "browser.opening": "{url} を開いています…",
  "browser.failed":
    "{url} を開けませんでした。リーダーの a u で URL を書き換えられます",
  "browser.hidden":
    "ダイアログ・Notice・案内を出している間は、ページを隠しています",
  "browser.underFloat":
    "浮かせたペインと重なるので、このページを隠しています。浮かせたペインをずらすか隠すと出ます",
  "browser.tooLow":
    "ペインが低すぎて、ページを出せません。ペインを高くすると出ます",
  "browser.detached": "このページは Detached Window に出しています",
  "pageAsk.asks": "{from} からの問い",
  "pageAsk.says": "{from} からの知らせ",
  "pageAsk.unknown": "このページ",
  "pageAsk.input": "ページへの答え",
  "pageAsk.ok": "OK",
  "pageAsk.block": "Stop questions",
  "browser.loadFailed.title": "このページを開けませんでした",
  "browser.loadFailed.retry": "Try again",
  "browser.loadFailed.certNote":
    "kisui-terminal は、証明書を信頼できないページは開きません。エラーを無視して開く方法もありません。",
  "browser.loadFailed.cert-untrusted":
    "サイトの証明書を信頼できません（自己署名・知らない発行元・別の名前に出した証明書など）。",
  "browser.loadFailed.cert-expired": "サイトの証明書の期限が切れています。",
  "browser.loadFailed.cert-not-yet-valid":
    "サイトの証明書は、まだ有効になっていません。このコンピューターの時計を確かめてください。",
  "browser.loadFailed.cert-name":
    "サイトの証明書は、開こうとした名前とは別の名前に出されています。",
  "browser.loadFailed.cert-other":
    "サイトとの安全な接続を作れませんでした（証明書の問題）。",
  "browser.loadFailed.host-not-found": "サーバーの名前が見つかりません。",
  "browser.loadFailed.refused": "サーバーが接続を断りました。",
  "browser.loadFailed.timed-out": "サーバーが時間内に答えませんでした。",
  "browser.loadFailed.offline":
    "このコンピューターはネットワークにつながっていません。",
  "browser.loadFailed.lost": "読み込みの途中で接続が切れました。",
  "browser.loadFailed.other": "ページを読み込めませんでした。",
  "toast.bookmarked": "ブックマークに足しました",
  "toast.browser.login":
    "外のブラウザで開きました。ログインしたら、kisui-terminal の拡張機能のボタンを押してください",
  "toast.bookmarks.firefoxKept":
    "Firefox のブックマークはここでは消せません（Firefox で消してください）",
  "bookmarks.title": "Bookmarks",
  "bookmarks.filter": "ブックマークを絞り込む",
  "bookmarks.filterPlaceholder": "題か URL で絞り込む",
  "bookmarks.list": "ブックマーク",
  "bookmarks.firefox": "Firefox",
  "bookmarks.root.toolbar": "ブックマークツールバー",
  "bookmarks.root.menu": "ブックマークメニュー",
  "bookmarks.root.unfiled": "他のブックマーク",
  "bookmarks.root.mobile": "モバイルのブックマーク",
  "bookmarks.empty.loading": "読み込んでいます…",
  "bookmarks.empty.failed": "ブックマークを読めませんでした",
  "bookmarks.empty.none":
    "ブックマークはまだありません。見ているページを {leader} a b で足せます。",
  "bookmarks.empty.noMatch": "当てはまるものがありません",
  "err.bookmarks.read": "kisui-terminal のブックマークを読めませんでした",
  "err.bookmarks.firefox":
    "Firefox のブックマークを読めませんでした: {reason}（{path}）",
  "err.bookmarks.firefoxPermission":
    "Firefox のブックマークを読めませんでした: {reason}（{path}）。「システム設定」→「プライバシーとセキュリティ」→「フルディスクアクセス」に kisui-terminal を足してください。",
  "err.bookmarks.save": "ブックマークを保存できませんでした",
  "err.devtools": "DevTools を開けませんでした",
  "find.label": "ページ内を検索",
  "find.placeholder": "ページ内を検索",
  "find.notFound": "見つかりません",
  "find.hint": "Enter で次・Shift+Enter で前・Esc で閉じる",
};
