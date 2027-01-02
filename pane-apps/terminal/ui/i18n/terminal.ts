// ターミナルの文。
import type { Entries } from "#desktop/i18n/index.ts";

export const terminal = {
  "terminal.commandExited": {
    ja: "[コマンドかシェルが終わりました。Enter でシェルを開きます]",
    en: "[The command or shell has exited. Press Enter to open a shell]",
  },
  "terminal.drop.failed": {
    ja: "ファイルをターミナルに渡せませんでした",
    en: "Could not hand the file to the terminal",
  },
  "terminal.drop.folder": {
    ja: "フォルダは渡せません。ファイルを落としてください。",
    en: "A folder cannot be handed over. Drop files.",
  },
  "terminal.drop.tooLarge": {
    ja: "{name} は大きすぎます（1 つ {max} MB まで）",
    en: "{name} is too large (at most {max} MB each)",
  },
  "terminal.drop.oldServe": {
    ja: "このマシンの kisui serve は、ファイルを受け取れない古い版です。kisui-terminal と同じ版に入れ替わってから渡せます。",
    en: "The kisui serve on this machine is an older version that cannot take files. It can once it is replaced with the version of kisui-terminal.",
  },
} as const satisfies Entries;
