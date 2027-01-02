// クリップボードの履歴と、読み取りの許可の文。
import type { Entries } from "./entry.ts";

export const clipboard = {
  "history.keys.paste": "paste",
  "history.keys.copy": "copy",
  "history.label": "Clipboard history",
  "history.filterPlaceholder": {
    ja: "文字を打って絞り込む",
    en: "Type to filter",
  },
  "history.filter": { ja: "絞り込み", en: "Filter" },
  "history.copied": { ja: "コピーしました", en: "Copied" },
  "history.list": { ja: "履歴", en: "History" },
  "clipboardAsk.label": {
    ja: "クリップボードの読み取り",
    en: "Clipboard read",
  },
  "clipboardAsk.title": "Allow reading the clipboard?",
  "clipboardAsk.text": {
    ja: "ターミナルの中のプログラムが、手元のクリップボードの中身を読もうとしています。ssh 先のプログラムでも同じ頼みができます。心当たりがなければ許さないでください。",
    en: "A program in the terminal is trying to read what is on the clipboard of this machine. A program on an ssh host can make the same request. If you do not recognize it, do not allow it.",
  },
  "clipboardAsk.kinds": {
    ja: "頼まれた種類：{kinds}",
    en: "Requested types: {kinds}",
  },
  "clipboardAsk.allow": "Allow reading",
  "clipboardAsk.history.title": "Allow reading the clipboard history?",
  "clipboardAsk.history.text": {
    ja: "この PC の Tab「{tab}」の Pane の中のコマンド（kisui clipboard history）が、クリップボードの履歴（前にコピーした文字。パスワードが入っていることもあります）を読もうとしています。頼んだ覚えがなければ許さないでください。",
    en: 'A command in a pane of the tab "{tab}" on this machine (kisui clipboard history) is trying to read the clipboard history: the text copied before, which can include passwords. If you did not ask for it, do not allow it.',
  },
  "clipboardAsk.history.range": {
    ja: "履歴に残っている文（新しいものから最大 20 件）を、それぞれ全部渡します。",
    en: "It gets every text kept in the history (up to the last 20), each in full.",
  },
  "history.ago.now": { ja: "たった今", en: "just now" },
  "history.ago.minutes": { ja: "{n} 分前", en: "{n} min ago" },
  "history.ago.hours": { ja: "{n} 時間前", en: "{n} h ago" },
  "history.empty.failed": {
    ja: "履歴を読めませんでした",
    en: "Could not read the history",
  },
  "history.empty.loading": { ja: "読み込んでいます", en: "Loading" },
  "history.empty.none": {
    ja: "履歴はまだありません",
    en: "There is no history yet",
  },
  "history.empty.noMatch": {
    ja: "当てはまるものがありません",
    en: "Nothing matches",
  },
  "clipboardCli.err.denied": {
    ja: "kisui-terminal で許されなかったので、クリップボードの履歴を読みませんでした",
    en: "The clipboard history was not read, because it was not allowed in kisui-terminal",
  },
  "clipboardApp.err.remote": {
    ja: "i を押してから {key} で貼り付けます（リモートの Machine のエディタは、この PC のクリップボードを読めません）",
    en: "Press i, then {key} to paste (an editor on a remote machine cannot read the clipboard of this computer)",
  },
  "clipboardApp.err.detached": {
    ja: "i を押してから {key} で貼り付けます（Detached Window のエディタは、クリップボードを読めません）",
    en: "Press i, then {key} to paste (an editor in a Detached Window cannot read the clipboard)",
  },
  "clipboardAsk.text.kind": { ja: "テキスト", en: "text" },
  "clipboardAsk.image.kind": { ja: "画像", en: "image" },
  "clipboardAsk.other.kind": { ja: "ほかの種類", en: "other types" },
  "clipboardAsk.join": { ja: "、", en: ", " },
  "clipboardAsk.none": { ja: "（指定なし）", en: "(none given)" },
} as const satisfies Entries;
