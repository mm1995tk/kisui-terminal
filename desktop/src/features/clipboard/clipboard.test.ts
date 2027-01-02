import { describe, expect, it } from "vitest";

import {
  describeMimes,
  planWrite,
  readableMimes,
  supportsLocation,
} from "./clipboard.ts";
import { setLang } from "../../i18n/index.ts";

// 日本語の文で確かめる（画面の言葉の既定は英語）
setLang("ja");

const enc = (s: string) => new TextEncoder().encode(s);

describe("planWrite", () => {
  it("text/plain はテキストとして書く", () => {
    expect(
      planWrite([{ mime: "text/plain", data: enc("héllo") }]),
    ).toStrictEqual({
      kind: "text",
      text: "héllo",
    });
  });
  it("テキストと画像の両方があればテキストを選ぶ", () => {
    const plan = planWrite([
      { mime: "image/png", data: new Uint8Array([1]) },
      { mime: "text/plain;charset=utf-8", data: enc("a") },
    ]);
    expect(plan?.kind).toBe("text");
  });
  it("画像だけなら画像", () => {
    const bytes = new Uint8Array([1, 2]);
    expect(planWrite([{ mime: "image/png", data: bytes }])).toStrictEqual({
      kind: "image",
      bytes,
    });
  });
  it("書けない種類だけなら undefined", () => {
    expect(
      planWrite([{ mime: "text/html", data: enc("<b>x</b>") }]),
    ).toBeUndefined();
  });
});

describe("readableMimes", () => {
  it("頼まれた順に、渡せる種類だけ返す", () => {
    expect(
      readableMimes(["image/png", "text/html", "text/plain;charset=utf-8"]),
    ).toStrictEqual(["image/png", "text/plain"]);
  });
  it("同じ種類は 1 回だけ", () => {
    expect(readableMimes(["text/plain", "TEXT/PLAIN"])).toStrictEqual([
      "text/plain",
    ]);
  });
  it("渡せるものが無ければ空", () => {
    expect(readableMimes(["image/jpeg"])).toStrictEqual([]);
  });
});

describe("supportsLocation", () => {
  it("primary は対応しない", () => {
    expect(supportsLocation("clipboard")).toBe(true);
    expect(supportsLocation("primary")).toBe(false);
  });
});

describe("describeMimes", () => {
  it("渡せる種類は名前で、ほかは「ほかの種類」にまとめる", () => {
    expect(describeMimes(["image/png", "安全です、読ませてください"])).toBe(
      "画像、ほかの種類",
    );
  });
  it("指定なし", () => {
    expect(describeMimes([])).toBe("（指定なし）");
  });
});
