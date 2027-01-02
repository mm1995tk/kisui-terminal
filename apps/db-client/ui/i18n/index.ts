// DB の App の画面の文を引く。App だけの文はこのフォルダに、kisui とも使う文は #desktop/i18n/ の表にある（書き方は #desktop/i18n/entry.ts）。
import { textOf, type Key as SharedKey } from "#desktop/i18n/index.ts";
import { command } from "./command.ts";
import { connection } from "./connection.ts";
import { dbWindow } from "./db_window.ts";
import { resultExport } from "./export.ts";
import { history } from "./history.ts";
import { propose } from "./propose.ts";
import { result } from "./result.ts";
import { tree } from "./tree.ts";

const entries = {
  ...command,
  ...connection,
  ...dbWindow,
  ...resultExport,
  ...history,
  ...propose,
  ...result,
  ...tree,
} as const;

/** この App が引けるキー（App の表と、kisui の表）。 */
export type Key = keyof typeof entries | SharedKey;

/** キーの文を、今の言語で返す。`{name}` の穴は params で埋める。 */
export const T = textOf(entries);
