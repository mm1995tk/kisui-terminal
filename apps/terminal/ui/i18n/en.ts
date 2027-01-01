// ターミナルの App の画面の文（English）。ja.ts とキーをそろえる（tools/checks/window/sentences.test.ts が見張る）。
/** ターミナルの App の文の表（英語）。 */
export const en = {
  "terminal.commandExited":
    "[The command or shell has exited. Press Enter to open a shell]",
  "terminal.drop.failed": "Could not hand the file to the terminal",
  "terminal.drop.folder": "A folder cannot be handed over. Drop files.",
  "terminal.drop.tooLarge": "{name} is too large (at most {max} MB each)",
  "terminal.drop.oldServe":
    "The kisui serve on this machine is an older version that cannot take files. It can once it is replaced with the version of kisui-terminal.",
} as const satisfies Record<string, string>;
