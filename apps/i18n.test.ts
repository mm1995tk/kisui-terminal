// App の画面の文の表（apps/<名前>/i18n/）が、kisui の表（ui/gui/src/i18n/）と同じ決まりを守ることを確かめる。
import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { tableOf } from "#gui/i18n/index.ts";
import { isOperationNameKey } from "#gui/i18n/operationNames.ts";
import { checkTables } from "#gui/i18n/tableChecks.ts";

/** Window の画面のコードを持つ App のフォルダ（apps/editor は Go で、画面のコードは ui/gui/frontend/ にまとめてある）。
 * 足したら、oxlint.config.ts の APPS・package.json の test・tsconfig.json・flake-treefmt.nix・
 * packaging/nix/kisui-terminal.nix の webSrc・.storybook/main.ts にも足す。 */
const APPS = [
  "browser",
  "db",
  "editor/ui/gui/frontend",
  "media",
  "terminal",
] as const;

type Table = Record<string, string>;

for (const app of APPS) {
  const { en } = (await import(`./${app}/i18n/en.ts`)) as { en: Table };
  const { ja } = (await import(`./${app}/i18n/ja.ts`)) as { ja: Table };
  const { OPERATION_NAME_KEYS } = (await import(
    `./${app}/i18n/operationNames.ts`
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
