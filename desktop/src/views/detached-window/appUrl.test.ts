import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { T } from "../../i18n/index.ts";
import { refuseUrl } from "./appUrl.ts";

describe("Detached Window の App が、URL を開く頼み", () => {
  it("人が押したリンクは、開けないことを人に知らせ、App には失敗を返さない", async () => {
    const told: string[] = [];
    await refuseUrl((why) => void told.push(why))("https://a.example/", "user");
    assert.deepEqual(told, [T("app.detachedUrl")]);
  });

  it("App の頼みは、理由を App に返し、画面には出さない", async () => {
    const told: string[] = [];
    await assert.rejects(
      refuseUrl((why) => void told.push(why))("https://a.example/", "app"),
      { message: T("app.detachedUrl") },
    );
    assert.deepEqual(told, []);
  });
});
