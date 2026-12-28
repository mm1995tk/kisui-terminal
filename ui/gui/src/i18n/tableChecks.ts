// 文の表（en.ts と ja.ts の組）が守ることの検査。kisui の表（i18n.test.ts）と、各 App の表（apps/i18n.test.ts）のテストが使う（アプリは読まない）。
import assert from "node:assert/strict";
import { it } from "node:test";

import type { Lang } from "./index.ts";

const holes = (s: string) =>
  [...s.matchAll(/\{(\w+)\}/g)].map((m) => m[1]).sort();

/** 表 tables を確かめる `it` を並べる。isName は、日本語の画面でも英語のままにする操作の名前のキーか。 */
export function checkTables(
  { en, ja }: Record<Lang, Record<string, string>>,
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
