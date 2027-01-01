import { T } from "../../i18n/index.ts";
import type { AppOutside } from "../modules/apps/view.ts";

/**
 * App の、URL を開く頼み（AppOutside.openUrl）。開けるのは Main Window の画面だけなので、いつも断る。人が押したリンクなら tell で
 * 人に知らせ、App の頼みなら App に理由を返す。
 */
export const refuseUrl =
  (tell: (why: string) => void): AppOutside["openUrl"] =>
  async (_url, by) => {
    const why = T("app.detachedUrl");
    if (by === "app") throw new Error(why);
    tell(why);
  };
