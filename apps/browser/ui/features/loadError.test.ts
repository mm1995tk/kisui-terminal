import { describe, expect, it } from "vitest";

import { isCertReason, reasonKey, toLoadError } from "./loadError.ts";

describe("reasonKey", () => {
  it("知らない分類は「そのほか」の文", () => {
    expect(reasonKey("brand-new")).toBe(reasonKey("other"));
    expect(reasonKey("toString")).toBe(reasonKey("other"));
  });
});

describe("isCertReason", () => {
  it("証明書の失敗だけ true", () => {
    expect(isCertReason("cert-untrusted")).toBe(true);
    expect(isCertReason("cert-name")).toBe(true);
    expect(isCertReason("refused")).toBe(false);
  });
});

describe("toLoadError", () => {
  it("知らせの URL・理由・説明を持つ", () => {
    expect(
      toLoadError(
        { url: "https://a.test/", reason: "cert-expired", detail: "x" },
        "https://b.test/",
      ),
    ).toStrictEqual({
      url: "https://a.test/",
      reason: "cert-expired",
      detail: "x",
    });
  });
  it("URL が空ならタブの URL、知らない理由は other", () => {
    expect(
      toLoadError({ url: "", reason: "zzz", detail: "" }, "https://b.test/"),
    ).toStrictEqual({ url: "https://b.test/", reason: "other", detail: "" });
  });
});
