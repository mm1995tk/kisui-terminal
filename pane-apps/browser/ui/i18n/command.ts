// `kisui browser` の返すエラーの文。
import type { Entries } from "#desktop/i18n/index.ts";

export const command = {
  "browserCli.err.disabled": {
    ja: "内蔵ブラウザが無効なので、Browser tab はありません。使うには、Window が動いている PC の設定ファイルの [gui.browser] に enabled = true を書き、kisui-terminal を起動し直します（人に頼みます）。",
    en: "The built-in browser is off, so there are no browser tabs. The user turns it on with enabled = true under [gui.browser] in the config file of the computer the window runs on, and starts kisui-terminal again.",
  },
  "browserCli.err.reach": {
    ja: "{from} の Pane が、Window が動いている PC の Browser tab を使えるのは、Window の前の人が {from} を許している間だけです（Machine の Dialog で {from} を選び、p を押す）。人に頼んでください。",
    en: "A pane of {from} may use the browser tabs of the computer the window runs on only while the person at the window allows {from}: in the machine dialog, choose {from} and press p. Ask the user.",
  },
  "browserCli.err.askEach": {
    ja: "この PC に、操作のたびに人に聞くと決めた Pane があるので、リモートの Machine は、この PC のブラウザで URL を開く・外のブラウザ・DevTools・ログインを開くことも、ページの URL・ページ内検索・ブックマークを受け取ることもできません。Window で人に頼んでください。",
    en: "A pane of this computer is set to ask the person every time, so a remote machine may not open a URL, the external browser, DevTools or a login in the browser of this computer, or read from it (the URL of a page, a find, the bookmarks). Ask the user to do it in the window.",
  },
  "browserCli.err.notBrowser": {
    ja: "Tab「{tab}」は Browser tab ではありません（kisui tab list に Tab の種類が出ます）",
    en: 'The tab "{tab}" is not a browser tab (kisui tab list prints the kind of each tab)',
  },
  "browserCli.err.noView": {
    ja: "Tab「{tab}」には、まだページがありません。起動してから Window がその Tab を表示していない（ページは、Tab を初めて表示するときに作られる）か、まだ開いている途中です。人に Tab を表示してもらい（kisui tab show）、もう一度試してください。",
    en: 'The tab "{tab}" has no page yet: the window has not shown it since it started (a page is made when the tab is first shown), or it is still opening. Ask the user to show the tab (kisui tab show), then try again.',
  },
  "browserCli.err.noWorkspace": {
    ja: "この Pane の Workspace が Window に無いので、Browser tab を足せません。",
    en: "The workspace of this pane is not in the window, so a browser tab cannot be added to it.",
  },
  "browserCli.err.url": {
    ja: "開けるのは、ホストのある http か https の URL だけです（ユーザー名とパスワードは含めない。4096 バイトまで）：「{url}」",
    en: 'Only an http or https URL with a host (no user name or password, at most 4096 bytes) can be opened: "{url}"',
  },
} as const satisfies Entries;
