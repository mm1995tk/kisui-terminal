import { afterEach, describe, it } from "node:test";
import assert from "node:assert/strict";
import { DEFAULT_LANG, lang, setLang, tableOf, textOf } from "./index.ts";
import { isOperationNameKey } from "./operationNames.ts";
import { checkTables } from "./tableChecks.ts";

afterEach(() => setLang(undefined));

describe("画面の文の表", () => {
  checkTables({ en: tableOf("en"), ja: tableOf("ja") }, isOperationNameKey);

  it("操作の名前のキーを見つけている", () => {
    const names = Object.keys(tableOf("en")).filter(isOperationNameKey);
    assert.ok(names.length > 100, "操作の名前のキーが見つからない");
  });

  it("操作の名前でないキーの文（ヒント・Notice・エラーなど）は、日本語の表では日本語", () => {
    const en = tableOf("en");
    const ja = tableOf("ja");
    const sentences = Object.keys(en).filter(
      (k) => !isOperationNameKey(k) && /[ぁ-ヿ一-鿿]/.test(ja[k]),
    );
    assert.ok(sentences.length > 300, "説明の文が日本語になっていない");
  });

  it("言語が無い・分からない値は英語、ja で日本語", () => {
    assert.equal(DEFAULT_LANG, "en");
    setLang(undefined);
    assert.equal(lang(), "en");
    setLang("fr");
    assert.equal(lang(), "en");
    setLang("ja");
    assert.equal(lang(), "ja");
    setLang("");
    assert.equal(lang(), "en");
  });

  it("textOf は、App の表のキーを App の表から、ほかのキーをここの表から引く", () => {
    const t = textOf({
      en: { "app.hello": "Hello {name}" },
      ja: { "app.hello": "こんにちは {name}" },
    });
    assert.equal(t("app.hello", { name: "a" }), "Hello a");
    assert.equal(t("button.cancel"), tableOf("en")["button.cancel"]);
    setLang("ja");
    assert.equal(t("app.hello", { name: "a" }), "こんにちは a");
  });
});
