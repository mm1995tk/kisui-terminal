// アプリ全体：起動・設定ファイルの間違い・新しい版・トースト・Window に頼むコマンドの文。
import type { Entries } from "./entry.ts";

export const app = {
  "download.done.title": { ja: "ダウンロードしました", en: "Downloaded" },
  "download.done.text": {
    ja: "{name}（{dir}）。{leader} i o で開く、i f でフォルダを表示",
    en: "{name} ({dir}). {leader} i o to open it, i f to show the folder",
  },
  "download.reveal": "Show the folder",
  "download.open": "Open",
  "download.failed.title": {
    ja: "ダウンロードできませんでした",
    en: "Could not download",
  },
  "app.detachedUrl": {
    ja: "この Window からは、ブラウザで開けません。Tab を Main Window に戻すと開けます。",
    en: "This window cannot open it in a browser. Move the tab back to the main window to open it.",
  },
  "windowRun.err.unknown": {
    ja: "この版の Window は {command} を行えません。kisui-terminal を更新してください。",
    en: "This version of the window cannot do {command}. Update kisui-terminal.",
  },
  "windowRun.err.arg": {
    ja: "頼みに、使える引数 {name} がありません。",
    en: "The request has no usable argument {name}.",
  },
  "windowRun.err.localOnly": {
    ja: "{command} は、Window の動く PC の Pane からだけ頼めます。リモートの Machine の Pane からは頼めません。",
    en: "{command} can be asked only from a pane of the computer the window runs on, not from a pane of a remote machine.",
  },
  "globalCli.err.noNotified": {
    ja: "まだ通知を出した Pane がありません（または、その Pane はもうありません）",
    en: "No pane has shown a notification yet (or that pane is gone)",
  },
  "globalCli.err.otherDownload": {
    ja: "最後にダウンロードしたファイルは「{last}」で、「{name}」ではないので、開きませんでした。名前を確かめて、もう一度指してください。",
    en: 'The last downloaded file is "{last}", not "{name}", so nothing was opened. Check the name and give it again.',
  },
  "app.failed": {
    ja: "{app} が途中で終わりました。",
    en: "{app} stopped unexpectedly.",
  },
  "update.label": { ja: "新しい版", en: "New version" },
  "update.title": {
    ja: "新しい版 {version} があります",
    en: "Version {version} is available",
  },
  "update.text": {
    ja: "今は {current} です。更新すると、入れ替えて起動し直します（{leader} i u でも更新できます）。",
    en: "You are on {current}. Updating replaces the app and restarts it ({leader} i u also updates).",
  },
  "update.later": "Later",
  "update.busy": { ja: "更新しています…", en: "Updating…" },
  "update.install": "Update and restart",
  "configError.title": {
    ja: "設定ファイルに間違いがあります",
    en: "The config file has a mistake",
  },
  "configError.hint": {
    ja: "直してから、kisui-terminal を起動し直してください。",
    en: "Fix it, then start kisui-terminal again.",
  },
  "toast.copied": { ja: "コピーしました", en: "Copied" },
  "toast.workspaceContext.added": {
    ja: "Workspace context に足しました: {what}",
    en: "Added to the Workspace context: {what}",
  },
  "toast.workspaceContext.had": {
    ja: "Workspace context に、もうあります: {what}",
    en: "Already in the Workspace context: {what}",
  },
  "boot.error": {
    ja: "ターミナルの部品（coneko-term）を読み込めませんでした: {error}",
    en: "Could not load the terminal component (coneko-term): {error}",
  },
} as const satisfies Entries;
