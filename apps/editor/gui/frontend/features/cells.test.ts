import { describe, expect, it } from "vitest";

import {
  apart,
  charAt,
  cut,
  cutStart,
  runsOf,
  spansWidth,
  widthOf,
} from "./cells.ts";

describe("runsOf", () => {
  it("全角の並びは wide、等幅の字に無い記号は 1 文字ずつ箱にする", () => {
    expect(runsOf("ab 日本語…●✅é")).toStrictEqual([
      { kind: "plain", s: "ab ", w: 3 },
      { kind: "wide", s: "日本語", w: 6 },
      { kind: "plain", s: "…", w: 1 },
      { kind: "box", s: "●", w: 1 },
      { kind: "box", s: "✅", w: 2 },
      { kind: "plain", s: "é", w: 1 },
    ]);
    expect(runsOf("")).toStrictEqual([]);
  });

  it("apart は、送り幅の違う全角の文字だけを、箱に分ける", () => {
    expect(apart(runsOf("a漢〇字"), (c) => c === "〇")).toStrictEqual(
      runsOf("a漢").concat([
        { kind: "box", s: "〇", w: 2 },
        { kind: "wide", s: "字", w: 2 },
      ]),
    );
  });

  it("分解した形のアクセントとアイコンの字は 1 桁、色つきにした記号は 2 桁", () => {
    expect(widthOf("e\u0301")).toBe(1);
    expect(widthOf("\ue0a0")).toBe(1);
    expect(widthOf("✈\ufe0f")).toBe(2);
  });
});

describe("切る", () => {
  it("全角の途中では切らず、省いた印も幅に入れる", () => {
    expect(cut("日本語", 5)).toBe("日本");
    expect(cut("日本語", 5, "…")).toBe("日本…");
    expect(cut("abc", 3, "…")).toBe("abc");
    expect(cutStart("src/日本/a.go", 8, "…")).toBe("…本/a.go");
  });
});

it("shj が幅を決めた 1 文字は、その幅に数え、先頭の桁にだけある", () => {
  const spans = [{ s: "a" }, { s: "か\u3099", w: 3 }, { s: "b" }];
  expect(spansWidth(spans)).toBe(5);
  expect([0, 1, 2, 3, 4].map((c) => charAt(spans, c))).toStrictEqual([
    "a",
    "か\u3099",
    "",
    "",
    "b",
  ]);
});

it("桁から始まる文字を引く。2 桁の文字の途中には無い（先頭の桁に描いてある）", () => {
  const spans = [{ s: "ab" }, { s: "日🇯🇵⚠\ufe0fx", fg: "syntax.name" }];
  expect(
    [0, 1, 2, 3, 4, 5, 6, 7, 8, 9].map((c) => charAt(spans, c)),
  ).toStrictEqual(["a", "b", "日", "", "🇯🇵", "", "⚠\ufe0f", "", "x", ""]);
});
