// ターミナルの App の画面の文（日本語）。en.ts とキーをそろえる（tools/checks/window/sentences.test.ts が見張る）。
import type { en } from "./en.ts";

/** ターミナルの App の文の表（日本語）。 */
export const ja: Record<keyof typeof en, string> = {
  "terminal.commandExited":
    "[コマンドかシェルが終わりました。Enter でシェルを開きます]",
  "terminal.drop.failed": "ファイルをターミナルに渡せませんでした",
  "terminal.drop.folder": "フォルダは渡せません。ファイルを落としてください。",
  "terminal.drop.tooLarge": "{name} は大きすぎます（1 つ {max} MB まで）",
  "terminal.drop.oldServe":
    "このマシンの kisui serve は、ファイルを受け取れない古い版です。kisui-terminal と同じ版に入れ替わってから渡せます。",
};
