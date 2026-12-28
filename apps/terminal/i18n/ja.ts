// ターミナルの App の画面の文（日本語）。en.ts とキーをそろえる（apps/i18n.test.ts が見張る）。
import type { en } from "./en.ts";

/** ターミナルの App の文の表（日本語）。 */
export const ja: Record<keyof typeof en, string> = {
  "terminal.commandExited":
    "[コマンドかシェルが終わりました。Enter でシェルを開きます]",
};
