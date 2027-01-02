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

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  describe("Detached Window の App が、URL を開く頼み", () => {
    it("人が押したリンクは、開けないことを人に知らせ、App には失敗を返さない", async () => {
      const told: string[] = [];
      await refuseUrl((why) => void told.push(why))(
        "https://a.example/",
        "user",
      );
      expect(told).toStrictEqual([T("app.detachedUrl")]);
    });

    it("App の頼みは、理由を App に返し、画面には出さない", async () => {
      const told: string[] = [];
      await expect(
        refuseUrl((why) => void told.push(why))("https://a.example/", "app"),
      ).rejects.toMatchObject({ message: T("app.detachedUrl") });
      expect(told).toStrictEqual([]);
    });
  });
}
