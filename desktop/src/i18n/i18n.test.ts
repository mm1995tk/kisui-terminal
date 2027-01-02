import { afterEach, describe, expect, it } from "vitest";
import { DEFAULT_LANG, lang, setLang, T, textOf } from "./index.ts";

afterEach(() => setLang(undefined));

describe("画面の文を引く", () => {
  it("言語が無い・分からない値は英語、ja で日本語", () => {
    expect(DEFAULT_LANG).toBe("en");
    setLang(undefined);
    expect(lang()).toBe("en");
    setLang("fr");
    expect(lang()).toBe("en");
    setLang("ja");
    expect(lang()).toBe("ja");
    setLang("");
    expect(lang()).toBe("en");
  });

  it("textOf は、App の表のキーを App の表から、ほかのキーをここの表から引く", () => {
    const t = textOf({
      "app.hello": { ja: "こんにちは {name}", en: "Hello {name}" },
    });
    expect(t("app.hello", { name: "a" })).toBe("Hello a");
    expect(t("button.cancel")).toBe(T("button.cancel"));
    setLang("ja");
    expect(t("app.hello", { name: "a" })).toBe("こんにちは a");
  });
});
