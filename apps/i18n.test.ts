// App の画面の文の表（apps/<名前>/…/frontend/i18n/）が、kisui の表（ui/gui/src/i18n/）と同じ決まりを守ることを確かめる。
import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { tableOf } from "#gui/i18n/index.ts";
import { isOperationNameKey } from "#gui/i18n/operationNames.ts";
import { checkTables } from "#gui/i18n/tableChecks.ts";

/** App と、その画面のコードの場所（cli/ や tui/ もある App だけ、ui/ の下を gui/ で分ける）。足したら、oxlint.config.ts の APPS と、
 * packaging/nix/kisui-terminal.nix の webSrc にも足す。 */
const APPS = {
  browser: "ui/frontend",
  db: "ui/gui/frontend",
  editor: "ui/gui/frontend",
  media: "ui/frontend",
  terminal: "ui/frontend",
};

type Table = Record<string, string>;

for (const [app, frontend] of Object.entries(APPS)) {
  const { en } = (await import(`./${app}/${frontend}/i18n/en.ts`)) as {
    en: Table;
  };
  const { ja } = (await import(`./${app}/${frontend}/i18n/ja.ts`)) as {
    ja: Table;
  };
  const { OPERATION_NAME_KEYS } = (await import(
    `./${app}/${frontend}/i18n/operationNames.ts`
  )) as { OPERATION_NAME_KEYS: readonly string[] };

  describe(`${app} の文の表`, () => {
    checkTables(
      { en, ja },
      (k) => isOperationNameKey(k) || OPERATION_NAME_KEYS.includes(k),
    );

    it("kisui の表と同じキーは無い（どちらの文が出るか分からなくなる）", () => {
      const shared = tableOf("en");
      assert.deepEqual(
        Object.keys(en).filter((k) => Object.hasOwn(shared, k)),
        [],
      );
    });
  });
}
