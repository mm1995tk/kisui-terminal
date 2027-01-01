// 画面の文の表（en.ts と ja.ts の組）が守ること。kisui の表（desktop/src/i18n/）と、各 App の表（App の画面のコードの i18n/）を確かめる。
import assert from "node:assert/strict";
import { globSync } from "node:fs";
import { describe, it } from "node:test";

import { tableOf } from "#desktop/i18n/index.ts";
import { isOperationNameKey } from "#desktop/i18n/operationNames.ts";

import { root } from "./files.ts";

type Table = Record<string, string>;

const holes = (s: string) =>
  [...s.matchAll(/\{(\w+)\}/g)].map((m) => m[1]).sort();

/** 表の組を確かめる `it` を並べる。isName は、日本語の画面でも英語のままにする操作の名前のキーか。 */
function checkTables(
  { en, ja }: { en: Table; ja: Table },
  isName: (key: string) => boolean,
): void {
  it("英語と日本語で、キーが同じ", () => {
    assert.deepEqual(
      Object.keys(en).filter((k) => !Object.hasOwn(ja, k)),
      [],
      "日本語の表に無いキー",
    );
    assert.deepEqual(
      Object.keys(ja).filter((k) => !Object.hasOwn(en, k)),
      [],
      "英語の表に無いキー",
    );
  });

  it("英語と日本語で、{名前} の穴が同じ", () => {
    for (const k of Object.keys(en))
      assert.deepEqual(holes(en[k]), holes(ja[k] ?? ""), k);
  });

  it("どの文も空ではない", () => {
    for (const [l, table] of Object.entries({ en, ja }))
      for (const [k, v] of Object.entries(table))
        assert.notEqual(v.trim(), "", `${l}: ${k}`);
  });

  it("英語の表に日本語の字は無い", () => {
    for (const [k, v] of Object.entries(en))
      assert.doesNotMatch(v, /[぀-ヿ一-鿿]/, k);
  });

  it("操作の名前のキーは、日本語の表でも英語の表と同じ文（英語のまま）", () => {
    for (const k of Object.keys(en).filter(isName))
      assert.equal(ja[k], en[k], `${k}: 操作の名前は ja.ts でも英語のまま`);
  });
}

const shared: { en: Table; ja: Table } = {
  en: tableOf("en"),
  ja: tableOf("ja"),
};

describe("kisui の文の表", () => {
  checkTables(shared, isOperationNameKey);

  it("操作の名前のキーを見つけている", () => {
    const names = Object.keys(shared.en).filter(isOperationNameKey);
    assert.ok(names.length > 100, "操作の名前のキーが見つからない");
  });

  it("操作の名前でないキーの文（ヒント・Notice・エラーなど）は、日本語の表では日本語", () => {
    const sentences = Object.keys(shared.en).filter(
      (k) => !isOperationNameKey(k) && /[ぁ-ヿ一-鿿]/.test(shared.ja[k]),
    );
    assert.ok(sentences.length > 300, "説明の文が日本語になっていない");
  });
});

/** App の文の表のフォルダ（根からの相対） */
const dirs = globSync("apps/*/{ui,gui/frontend}/i18n", { cwd: root })
  .map((d) => d.replaceAll("\\", "/"))
  .sort();

it("App の文の表を見つけている", () => assert.ok(dirs.length > 0));

for (const dir of dirs) {
  const load = (file: string) => import(new URL(`${dir}/${file}`, root).href);
  const { en } = (await load("en.ts")) as { en: Table };
  const { ja } = (await load("ja.ts")) as { ja: Table };
  const { OPERATION_NAME_KEYS } = (await load("operationNames.ts")) as {
    OPERATION_NAME_KEYS: readonly string[];
  };

  describe(`${dir} の文の表`, () => {
    checkTables(
      { en, ja },
      (k) => isOperationNameKey(k) || OPERATION_NAME_KEYS.includes(k),
    );

    it("kisui の表と同じキーは無い（どちらの文が出るか分からなくなる）", () => {
      assert.deepEqual(
        Object.keys(en).filter((k) => Object.hasOwn(shared.en, k)),
        [],
      );
    });
  });
}
