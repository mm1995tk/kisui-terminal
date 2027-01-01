import assert from "node:assert/strict";
import { it } from "node:test";

import {
  byFile,
  kindMark,
  pathParts,
  splitAt,
  splitAtCol,
  textOf,
  toggleParts,
  trimEnd,
  typeWords,
} from "./listParts.ts";
import type { ListItem } from "../../schema/wire.ts";

it("並びを、色を残したまま、文字の数で 2 つに分ける", () => {
  const spans = [{ s: "日本/", fg: "a" }, { s: "a.go" }];
  assert.deepEqual(splitAt(spans, 3), [
    [{ s: "日本/", fg: "a" }],
    [{ s: "a.go" }],
  ]);
  assert.deepEqual(splitAt(spans, 1), [
    [{ s: "日", fg: "a" }],
    [{ s: "本/", fg: "a" }, { s: "a.go" }],
  ]);
  assert.deepEqual(splitAt(spans, 0), [[], spans]);
  // 2 つの符号で 1 文字の字も、1 文字に数える
  assert.deepEqual(splitAt([{ s: "𠮷野/x" }], 3), [
    [{ s: "𠮷野/" }],
    [{ s: "x" }],
  ]);
});

it("桁から後ろを、全角の字を割らずに出す", () => {
  const spans = [{ s: "日本 a" }, { s: "b", bg: "match" }];
  assert.equal(textOf(splitAtCol(spans, 5)), "ab");
  assert.equal(textOf(splitAtCol(spans, 3)), "本 ab");
  assert.equal(textOf(splitAtCol(spans, 0)), "日本 ab");
});

it("終わりの区切りの字だけを除く", () => {
  assert.equal(textOf(trimEnd([{ s: "a/" }, { s: "b/ " }])), "a/b");
  assert.deepEqual(trimEnd([]), []);
});

it("パスを、フォルダとファイル名に分ける", () => {
  assert.deepEqual(pathParts("a/b/c.go"), { dir: "a/b", name: "c.go" });
  assert.deepEqual(pathParts("c.go"), { dir: "", name: "c.go" });
});

it("種類の印と、型の文", () => {
  assert.deepEqual(kindMark("method"), { sign: "ƒ", tone: "func" });
  assert.deepEqual(kindMark("keyword"), { sign: "k", tone: "other" });
  const item = (kind: string, s: string): ListItem => ({
    label: [],
    detail: [{ s }],
    kind,
  });
  assert.equal(typeWords(item("func", "func(a int) error")), "(a int) error");
  assert.equal(typeWords(item("var", "error")), "error");
});

it("検索に合った行を、続いている同じファイルごとにまとめる", () => {
  const hit = (path: string, line: number): ListItem => ({
    label: [{ s: `${path}:${line}` }],
    about: { path, line },
  });
  const old: ListItem = { label: [{ s: "z.go:3" }] };
  assert.deepEqual(
    byFile([hit("a.go", 1), hit("a.go", 4), hit("b.go", 2), old]).map((g) => [
      g.file,
      ...g.hits.map((h) => [h.at, h.line]),
    ]),
    [
      ["a.go", [0, 1], [1, 4]],
      ["b.go", [2, 2]],
      ["z.go:3", [3, 0]],
    ],
  );
});

it("切り替えの項目を、印と名前に分ける", () => {
  assert.deepEqual(toggleParts("[Aa] Match case"), {
    sign: "Aa",
    name: "Match case",
  });
  assert.deepEqual(toggleParts("[.*]"), { sign: ".*", name: "" });
  assert.deepEqual(toggleParts("Aa"), { sign: "Aa", name: "" });
});
