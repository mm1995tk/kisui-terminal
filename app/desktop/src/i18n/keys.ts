// キーの一覧とキーの書き方の文。
import type { Entries } from "./entry.ts";

export const keys = {
  "help.keys": "Key list",
  "shortcut.err.noKey": { ja: "キーがありません", en: "No key is given" },
  "shortcut.err.modifier": {
    ja: "修飾キー {m} は使えません（Cmd・Ctrl・Shift・Alt）",
    en: "The modifier {m} cannot be used (Cmd, Ctrl, Shift, Alt)",
  },
  "shortcut.err.key": {
    ja: "キー {key} は使えません（1 文字、Enter・Tab・Escape・Backspace・Space・矢印（Left など）・F1〜F12）",
    en: "The key {key} cannot be used (one character, Enter, Tab, Escape, Backspace, Space, the arrows (Left etc.), F1 to F12)",
  },
  "shortcut.err.needModifier": {
    ja: "Cmd・Ctrl・Alt のどれかが要ります（字だけのキーはターミナルに届かなくなるため）",
    en: "One of Cmd, Ctrl or Alt is required (a bare character would no longer reach the terminal)",
  },
  "shortcut.err.leader": {
    ja: "リーダーのキーと同じです",
    en: "Same as the leader key",
  },
  "shortcut.err.noCommand": {
    ja: "コマンド {command} はありません",
    en: "There is no command {command}",
  },
  "shortcut.err.twice": {
    ja: "同じキーを 2 回書いています",
    en: "The same key is written twice",
  },
  "keys.label": "Key list",
  "keys.lead": {
    ja: "{leader} を押してから、左のキーを順に押します（Esc で出る、Backspace で一段戻る）。右のショートカットは、{leader} を通さずに 1 回で押せます。",
    en: "Press {leader}, then the keys on the left in order (Esc leaves, Backspace goes up one level). The shortcuts on the right work in one press, without {leader}.",
  },
  "keys.col.after": "After {leader}",
  "keys.col.action": "Action",
  "keys.col.shortcut": "Shortcut",
  "keys.outside": {
    ja: "{key} は、kisui-terminal の外から、クリップボードの履歴の小さなウィンドウを出します。",
    en: "{key} opens a small clipboard history window from outside kisui-terminal.",
  },
  "keyspec.err": {
    ja: "キーの書き方が読めません: {key}",
    en: "Cannot read the key: {key}",
  },
} as const satisfies Entries;
