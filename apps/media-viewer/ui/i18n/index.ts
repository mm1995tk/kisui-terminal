// 画像・動画・PDFの App の画面の文を引く。App だけの文は en.ts・ja.ts に、kisui とも使う文は #desktop/i18n/ の表にある。
import { textOf, type Key as SharedKey } from "#desktop/i18n/index.ts";
import { en } from "./en.ts";
import { ja } from "./ja.ts";

/** この App が引けるキー（App の表と、kisui の表）。 */
export type Key = keyof typeof en | SharedKey;

/** キーの文を、今の言語で返す。`{name}` の穴は params で埋める。 */
export const T = textOf({ en, ja });
