import { afterEach, describe, it } from "node:test";
import assert from "node:assert/strict";
import { DEFAULT_LANG, lang, setLang, tableOf, textOf } from "./index.ts";

afterEach(() => setLang(undefined));

describe("画面の文を引く", () => {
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
