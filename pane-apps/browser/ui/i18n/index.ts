// 内蔵ブラウザの App の画面の文を引く。App だけの文はこのフォルダに、kisui とも使う文は #desktop/i18n/ の表にある（書き方は #desktop/i18n/entry.ts）。
import { textOf, type Key as SharedKey } from "#desktop/i18n/index.ts";
import { bookmarks } from "./bookmarks.ts";
import { browserWindow } from "./browser_window.ts";
import { command } from "./command.ts";
import { newTab } from "./new_tab.ts";
import { page } from "./page.ts";

const entries = {
  ...bookmarks,
  ...browserWindow,
  ...command,
  ...newTab,
  ...page,
} as const;

/** この App が引けるキー（App の表と、kisui の表）。 */
export type Key = keyof typeof entries | SharedKey;

/** キーの文を、今の言語で返す。`{name}` の穴は params で埋める。 */
export const T = textOf(entries);
