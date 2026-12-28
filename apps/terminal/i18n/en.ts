// ターミナルの App の画面の文（English）。ja.ts とキーをそろえる（apps/i18n.test.ts が見張る）。
/** ターミナルの App の文の表（英語）。 */
export const en = {
  "terminal.commandExited":
    "[The command or shell has exited. Press Enter to open a shell]",
} as const satisfies Record<string, string>;
