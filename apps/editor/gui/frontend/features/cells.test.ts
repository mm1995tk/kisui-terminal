import assert from "node:assert/strict";
import { describe, it } from "node:test";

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
    assert.deepEqual(runsOf("ab 日本語…●✅é"), [
      { kind: "plain", s: "ab ", w: 3 },
      { kind: "wide", s: "日本語", w: 6 },
      { kind: "plain", s: "…", w: 1 },
      { kind: "box", s: "●", w: 1 },
      { kind: "box", s: "✅", w: 2 },
      { kind: "plain", s: "é", w: 1 },
    ]);
    assert.deepEqual(runsOf(""), []);
  });

  it("apart は、送り幅の違う全角の文字だけを、箱に分ける", () => {
    assert.deepEqual(
      apart(runsOf("a漢〇字"), (c) => c === "〇"),
      runsOf("a漢").concat([
        { kind: "box", s: "〇", w: 2 },
        { kind: "wide", s: "字", w: 2 },
      ]),
    );
  });

  it("分解した形のアクセントとアイコンの字は 1 桁、色つきにした記号は 2 桁", () => {
    assert.equal(widthOf("e\u0301"), 1);
    assert.equal(widthOf("\ue0a0"), 1);
    assert.equal(widthOf("✈\ufe0f"), 2);
  });
});

describe("切る", () => {
  it("全角の途中では切らず、省いた印も幅に入れる", () => {
    assert.equal(cut("日本語", 5), "日本");
    assert.equal(cut("日本語", 5, "…"), "日本…");
    assert.equal(cut("abc", 3, "…"), "abc");
    assert.equal(cutStart("src/日本/a.go", 8, "…"), "…本/a.go");
  });
});

it("shj が幅を決めた 1 文字は、その幅に数え、先頭の桁にだけある", () => {
  const spans = [{ s: "a" }, { s: "か\u3099", w: 3 }, { s: "b" }];
  assert.equal(spansWidth(spans), 5);
  assert.deepEqual(
    [0, 1, 2, 3, 4].map((c) => charAt(spans, c)),
    ["a", "か\u3099", "", "", "b"],
  );
});

it("桁から始まる文字を引く。2 桁の文字の途中には無い（先頭の桁に描いてある）", () => {
  const spans = [{ s: "ab" }, { s: "日🇯🇵⚠\ufe0fx", fg: "syntax.name" }];
  assert.deepEqual(
    [0, 1, 2, 3, 4, 5, 6, 7, 8, 9].map((c) => charAt(spans, c)),
    ["a", "b", "日", "", "🇯🇵", "", "⚠\ufe0f", "", "x", ""],
  );
});
